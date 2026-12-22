// Runs share their organization's caches on a live Substrate cluster with gavel-proxy installed when
// GAVEL_SANDBOX_SUBSTRATE_TEST=1 and GAVEL_PROXY_URL is set (setup in docs/sandbox.md): what a push
// check of one repository downloads, another's finds in its cache.
package ui

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/substratetest"
	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/flanksource/gavel/serve/workspacesource"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// cacheProxy is the cluster's gavel-proxy at GAVEL_PROXY_URL. GAVEL_PROXY_SECRETS is a directory of
// its CA (ca.crt), service-token and grant.key, and the certificate source.crt and source.key of
// GAVEL_PROXY_SOURCE_URL, gavel's address as gavel-proxy knows it, which this host serves at
// GAVEL_PROXY_SOURCE_LISTEN.
func cacheProxy(t *testing.T, db *gorm.DB, sources *sandbox.Sources, tokenKey []byte) *workspaceauth.Service {
	t.Helper()
	proxyURL := os.Getenv("GAVEL_PROXY_URL")
	if proxyURL == "" {
		t.Skip("set GAVEL_PROXY_URL with gavel-proxy installed as docs/sandbox.md describes to run the cache e2e")
	}
	secrets := os.Getenv("GAVEL_PROXY_SECRETS")
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(secrets, name))
		require.NoError(t, err)
		return data
	}
	key, err := proxygrant.ReadSigningKey(filepath.Join(secrets, "grant.key"))
	require.NoError(t, err)
	roots := x509.NewCertPool()
	require.True(t, roots.AppendCertsFromPEM(read("ca.crt")))
	service := &workspaceauth.Service{
		DB: db, Sources: sources, Key: key, URL: os.Getenv("GAVEL_PROXY_SOURCE_URL"), Audience: "gavel-proxy", ProxyURL: proxyURL,
		ServiceToken: string(read("service-token")), CachesOnly: true,
		Client: &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}},
	}

	certificate, err := tls.LoadX509KeyPair(filepath.Join(secrets, "source.crt"), filepath.Join(secrets, "source.key"))
	require.NoError(t, err)
	endpoints := &workspacesource.Endpoints{DB: db, Sources: sources, TokenKey: tokenKey, Verify: proxygrant.WorkspaceVerifyOptions{
		Key: key.Public().(ed25519.PublicKey), Issuer: service.URL, Audience: service.Audience,
	}}
	listener, err := net.Listen("tcp", os.Getenv("GAVEL_PROXY_SOURCE_LISTEN"))
	require.NoError(t, err)
	server := &http.Server{Handler: endpoints.Handler()}
	go func() {
		_ = server.Serve(tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{certificate}}))
	}()
	t.Cleanup(func() { _ = server.Close() })
	return service
}

func TestRunsShareTheirOrganizationsCachesOnSubstrate(t *testing.T) {
	cluster := substratetest.FromEnv(t)
	db, store, org := openOrgDB(t)
	require.NoError(t, db.Exec(`UPDATE orgs SET slug = 'acme' WHERE id = ?`, org).Error)
	dataDir := t.TempDir()
	sources := &sandbox.Sources{DataDir: dataDir}
	dispatcher := substrateDispatcher(t, cluster, &RunsAPI{DB: db, Cache: store, Sources: sources})
	dispatcher.Cache = cacheProxy(t, db, sources, dispatcher.TokenKey)
	client, err := substrate.Dial(substrate.Options{EnvAPI: cluster.EnvAPI, Control: cluster.Control, ControlTokenFile: cluster.TokenFile, Atespace: "ate-env"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	dispatcher.Templates = &sandbox.OrgTemplates{DB: db, Client: client, Atespace: "ate-env", Base: cluster.Template, Image: os.Getenv("GAVEL_SUBSTRATE_IMAGE"), Gavel: "e2e"}
	t.Cleanup(func() {
		for _, resolve := range []func(context.Context, uuid.UUID) (sandbox.OrgTemplate, error){dispatcher.Templates.Resolve, dispatcher.Templates.ResolveWithCache} {
			template, err := resolve(context.Background(), org)
			if assert.NoError(t, err) {
				assert.NoError(t, client.DeleteTemplate(context.Background(), template.Name))
			}
		}
	})
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()

	// check runs a push check of repository name, which needs one module, with command.
	check := func(name, command string) func() (int, string) {
		repo, sha := pushedRepoWith(t, db, org, dataDir, name, map[string]string{
			"go.mod":      "module example.com/app\n\ngo 1.26\n\nrequire github.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518\n",
			"go.sum":      "github.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518 h1:UBg1xk+oAsIVbFuGg6hdfAm7EvCv3EL80vFxJNsslqw=\ngithub.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=\n",
			"app.go":      "package app\n\nimport _ \"github.com/google/uuid\"\n",
			".gavel.yaml": "ssh:\n  cmd: " + command + "\n",
		})
		return func() (int, string) {
			var output bytes.Buffer
			started := time.Now()
			run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org, UserID: &user}, sandbox.RunSpec{Kind: "push-check", RepoID: repo, Ref: "refs/heads/main", SHA: sha}, &output)
			require.NoError(t, err)
			result, err := run.Wait(ctx)
			require.NoError(t, err, output.String())
			var events []string
			require.NoError(t, db.Raw(`SELECT message FROM sandbox_run_events WHERE run_id = ? AND kind = 'cache'`, run.ID).Scan(&events).Error)
			require.Equal(t, []string{"mounting the organization's caches at /cache"}, events)
			t.Logf("%s exited %d after %s", name, result.ExitCode, time.Since(started).Round(100*time.Millisecond))
			return result.ExitCode, output.String()
		}
	}

	code, output := check("first", `test ! -d /cache/go-mod/github.com && go build ./... && ls /cache/go-mod/github.com/google`)()
	require.Zero(t, code, output)
	assert.Contains(t, output, "uuid@v1.6.1", "the module is downloaded into the mounted cache")

	// The node adds the first check's module to the organization's caches after its environment is
	// deleted, when it next looks for deleted volumes.
	offline := check("second", `GOPROXY=off go build ./...`)
	for {
		code, output = offline()
		if code == 0 {
			return
		}
		require.Contains(t, output, "module lookup disabled by GOPROXY=off")
		select {
		case <-ctx.Done():
			t.Fatalf("the first check's module never reached the second's cache: %s", output)
		case <-time.After(10 * time.Second):
		}
	}
}
