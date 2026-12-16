// Serves substrate workspaces with --workspace-ssh: the CSI controller substrate calls for
// each actor's workspace and cache volumes, and the endpoints gavel-proxy's node plugin fetches
// sources and volume status from.
package main

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve/csicontroller"
	"gorm.io/gorm"
)

// serveWorkspaceVolumes starts the workspace CSI controller on --workspace-csi-addr until ctx
// ends, and mounts the node plugin's endpoints on root. Grants are signed with the proxy grant
// key, issuer and audience gavel-proxy verifies its SSH grants with.
func serveWorkspaceVolumes(ctx context.Context, opts DashboardOptions, db *gorm.DB, sources *sandbox.Sources, tokenKey []byte, root *http.ServeMux) error {
	key, err := proxygrant.ReadSigningKey(opts.ProxyGrantPrivateKey)
	if err != nil {
		return fmt.Errorf("--workspace-ssh: %w", err)
	}
	issuer := strings.TrimRight(opts.PublicURL, "/")
	registry := csicontroller.Registry{DB: db}
	endpoints := &csicontroller.Endpoints{
		DB: db, Sources: sources, Registry: registry, TokenKey: tokenKey, ServiceToken: opts.proxyServiceToken,
		Verify: proxygrant.WorkspaceVerifyOptions{Key: key.Public().(ed25519.PublicKey), Issuer: issuer, Audience: opts.ProxyGrantAudience},
	}
	root.Handle(csicontroller.SourcePath, endpoints.Handler())
	root.Handle(csicontroller.StatusPath, endpoints.Handler())
	listener, err := net.Listen("tcp", opts.WorkspaceCSIAddr)
	if err != nil {
		return fmt.Errorf("listen for the workspace CSI controller on %s: %w", opts.WorkspaceCSIAddr, err)
	}
	controller := &csicontroller.Controller{
		Registry: registry, Version: version,
		Signer: csicontroller.Signer{Key: key, Issuer: issuer, Audience: opts.ProxyGrantAudience, TokenKey: tokenKey},
	}
	go func() {
		if err := csicontroller.Serve(ctx, listener, controller); err != nil {
			logger.Errorf("%v", err)
		}
	}()
	logger.Infof("Workspace CSI controller %s listening on %s", csicontroller.DriverName, listener.Addr())
	return nil
}
