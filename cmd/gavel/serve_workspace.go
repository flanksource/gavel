package main

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/serve/csicontroller"
	"github.com/flanksource/gavel/serve/workspacessh"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func serveWorkspaceAccess(ctx context.Context, opts DashboardOptions, root *http.ServeMux, s *workspacessh.Service, tokenKey []byte) error {
	key, err := proxygrant.ReadSigningKey(opts.ProxyGrantPrivateKey)
	if err != nil {
		return err
	}
	settings, err := redis.ParseURL(opts.proxyRedis)
	if err != nil {
		return fmt.Errorf("workspace history Redis configuration: %w", err)
	}
	client := redis.NewClient(settings)
	s.URL = strings.TrimRight(opts.PublicURL, "/")
	s.ProxyURL = strings.TrimRight(opts.ProxyURL, "/")
	s.Client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	s.ServiceToken = opts.proxyServiceToken
	s.Key = key
	s.Audience = opts.ProxyGrantAudience
	endpoints := &csicontroller.Endpoints{DB: s.DB, Sources: s.Sources, TokenKey: tokenKey, Verify: proxygrant.WorkspaceVerifyOptions{Key: key.Public().(ed25519.PublicKey), Issuer: s.URL, Audience: s.Audience}}
	root.Handle(csicontroller.SourcePath, endpoints.Handler())
	root.Handle("/api/workspace/access", s)
	root.HandleFunc("/api/proxy/token/exchange", s.Exchange)
	root.HandleFunc("/api/proxy/ssh/lookup", s.Exchange)
	go (workspacessh.History{DB: s.DB, Redis: client, Consumer: uuid.NewString()}).Run(ctx)
	return nil
}
