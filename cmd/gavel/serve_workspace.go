package main

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"fmt"
	"github.com/flanksource/gavel/serve/workspaceusage"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/flanksource/gavel/serve/workspacesource"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// serveWorkspaceSource gives s its connection to gavel-proxy, and serves gavel-proxy's nodes the
// source of the volumes s signs grants for.
func serveWorkspaceSource(opts DashboardOptions, root *http.ServeMux, s *workspaceauth.Service, tokenKey []byte) error {
	key, err := proxygrant.ReadSigningKey(opts.ProxyGrantPrivateKey)
	if err != nil {
		return err
	}
	s.URL = strings.TrimRight(opts.PublicURL, "/")
	s.ProxyURL = strings.TrimRight(cmp.Or(opts.SubstrateCacheProxyURL, opts.ProxyURL), "/")
	s.Client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	s.ServiceToken = opts.proxyServiceToken
	s.Key = key
	s.Audience = opts.ProxyGrantAudience
	endpoints := &workspacesource.Endpoints{DB: s.DB, Sources: s.Sources, TokenKey: tokenKey, Verify: proxygrant.WorkspaceVerifyOptions{Key: key.Public().(ed25519.PublicKey), Issuer: s.URL, Audience: s.Audience}}
	root.Handle(workspacesource.SourcePath, endpoints.Handler())
	return nil
}

// serveWorkspaceAccess serves SSH workspaces' access grants from s, and keeps their usage.
func serveWorkspaceAccess(ctx context.Context, opts DashboardOptions, root *http.ServeMux, s *workspaceauth.Service) error {
	settings, err := redis.ParseURL(opts.proxyRedis)
	if err != nil {
		return fmt.Errorf("workspace history Redis configuration: %w", err)
	}
	client := redis.NewClient(settings)
	root.Handle("/api/workspace/access", s)
	root.HandleFunc("/api/proxy/token/exchange", s.Exchange)
	root.HandleFunc("/api/proxy/ssh/lookup", s.Exchange)
	go (workspaceusage.History{DB: s.DB, Redis: client, Consumer: uuid.NewString()}).Run(ctx)
	return nil
}
