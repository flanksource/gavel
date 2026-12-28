// Starts the workspace admission webhook for `gavel serve --auth clerk --workspace-webhook-addr`.
package main

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/serve/admission"
	"gorm.io/gorm"
)

// startWorkspaceWebhook serves the workspace webhook on its own TLS listener, with grants signed by
// the key, issuer and audience gavel-proxy verifies the others with, and run tokens by tokenKey.
func startWorkspaceWebhook(ctx context.Context, opts DashboardOptions, db *gorm.DB, tokenKey []byte) error {
	key, err := proxygrant.ReadSigningKey(opts.ProxyGrantPrivateKey)
	if err != nil {
		return err
	}
	client, _, err := connection.KubeconfigConnection{}.Populate(dbcontext.NewContext(ctx))
	if err != nil {
		return fmt.Errorf("connect to Kubernetes for the workspace webhook: %w", err)
	}
	webhook, err := admission.New(admission.Config{
		Signer:  admission.Signer{Key: key, Issuer: strings.TrimRight(opts.PublicURL, "/"), Audience: opts.ProxyGrantAudience, RunTokenKey: tokenKey},
		Catalog: admission.DBCatalog{DB: db}, Namespaces: admission.KubeNamespaces{Client: client},
		JobNamespace: opts.SandboxNamespace, PrepareImage: opts.WorkspacePrepareImage,
	})
	if err != nil {
		return err
	}
	return admission.Serve(ctx, opts.WorkspaceWebhookAddr, webhook, &admission.Certificates{
		Client: client, Namespace: opts.WorkspaceWebhookNamespace, Secret: opts.WorkspaceWebhookSecret,
		Service: opts.WorkspaceWebhookService, Webhook: opts.WorkspaceWebhookConfig,
	})
}

// validateWorkspaceWebhook checks the workspace webhook's settings when --workspace-webhook-addr
// enables it. It signs gavel-proxy grants but never calls gavel-proxy, so it needs no service token.
func (o DashboardOptions) validateWorkspaceWebhook(add func(format string, args ...any)) {
	if o.WorkspaceWebhookAddr == "" {
		if o.WorkspaceWebhookNamespace != "" || o.WorkspacePrepareImage != "" {
			add("--workspace-webhook-namespace and --workspace-prepare-image need --workspace-webhook-addr")
		}
		return
	}
	if o.Auth != authClerk {
		add("--workspace-webhook-addr serves hosted organizations' pods and needs --auth clerk")
	}
	if _, port, err := net.SplitHostPort(o.WorkspaceWebhookAddr); err != nil || port == "" {
		add("--workspace-webhook-addr must be host:port like :9443, got %q", o.WorkspaceWebhookAddr)
	}
	for _, setting := range []struct{ flag, value string }{
		{"--proxy-grant-private-key", o.ProxyGrantPrivateKey}, {"--proxy-grant-audience", o.ProxyGrantAudience},
		{"--workspace-webhook-namespace", o.WorkspaceWebhookNamespace}, {"--workspace-webhook-service", o.WorkspaceWebhookService},
		{"--workspace-webhook-secret", o.WorkspaceWebhookSecret}, {"--workspace-webhook-config", o.WorkspaceWebhookConfig},
		{"--workspace-prepare-image", o.WorkspacePrepareImage}, {"--sandbox-namespace", o.SandboxNamespace},
	} {
		if setting.value == "" {
			add("--workspace-webhook-addr requires %s", setting.flag)
		}
	}
}
