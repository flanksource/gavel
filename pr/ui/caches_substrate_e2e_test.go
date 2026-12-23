// Runs share their organization's caches on a live Substrate cluster with gavel-proxy installed when
// GAVEL_SANDBOX_SUBSTRATE_TEST=1 and GAVEL_PROXY_URL is set (setup in docs/sandbox.md): what a push
// check of one repository downloads, another's finds in its cache.
package ui

import (
	"bytes"
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"maps"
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

// cacheTemplates makes the templates of orgs' runs from cluster's, with GAVEL_SUBSTRATE_IMAGE when it
// is set, and deletes them after the test.
func cacheTemplates(t *testing.T, cluster substratetest.Cluster, db *gorm.DB, orgs ...uuid.UUID) *sandbox.OrgTemplates {
	t.Helper()
	client, err := substrate.Dial(substrate.Options{EnvAPI: cluster.EnvAPI, Control: cluster.Control, ControlTokenFile: cluster.TokenFile, Atespace: "ate-env"})
	require.NoError(t, err)
	templates := &sandbox.OrgTemplates{DB: db, Client: client, Atespace: "ate-env", Base: cluster.Template, Image: os.Getenv("GAVEL_SUBSTRATE_IMAGE"), Gavel: "e2e"}
	t.Cleanup(func() {
		defer func() { _ = client.Close() }()
		for _, org := range orgs {
			for _, resolve := range []func(context.Context, uuid.UUID) (sandbox.OrgTemplate, error){templates.Resolve, templates.ResolveWithCache} {
				template, err := resolve(context.Background(), org)
				if assert.NoError(t, err) {
					assert.NoError(t, client.DeleteTemplate(context.Background(), template.Name))
				}
			}
		}
	})
	return templates
}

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

// cachedApp is a repository whose build needs a Go module and an npm package.
var cachedApp = map[string]string{
	"go.mod":       "module example.com/app\n\ngo 1.26\n\nrequire github.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518\n",
	"go.sum":       "github.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518 h1:UBg1xk+oAsIVbFuGg6hdfAm7EvCv3EL80vFxJNsslqw=\ngithub.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=\n",
	"app.go":       "package app\n\nimport _ \"github.com/google/uuid\"\n",
	"package.json": `{"name": "app", "private": true, "dependencies": {"is-number": "7.0.0"}}`,
	"pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      is-number:
        specifier: 7.0.0
        version: 7.0.0

packages:

  is-number@7.0.0:
    resolution: {integrity: sha512-41Cifkg6e8TylSpdtTpeLVMqvSBEVzTttHvERD741+pnZ8ANv0004MRL43QKPDlK9cGvNp6NZWZUBlbGXYxxng==}
    engines: {node: '>=0.12.0'}

snapshots:

  is-number@7.0.0: {}
`,
}

// branchApp needs a Go module cachedApp doesn't.
var branchApp = map[string]string{
	"go.mod": "module example.com/branch\n\ngo 1.26\n\nrequire github.com/pkg/errors v0.9.1\n",
	"go.sum": "github.com/pkg/errors v0.9.1 h1:FEBLx1zS214owpjy7qsBeixbURkuhQAwrK5UwLGTwt4=\ngithub.com/pkg/errors v0.9.1/go.mod h1:bwawxfHBFNV+L2hUp1rHADufV3IMtnDRdf1r5NINEl0=\n",
	"app.go": "package branch\n\nimport _ \"github.com/pkg/errors\"\n",
}

func TestRunsShareTheirOrganizationsCachesOnSubstrate(t *testing.T) {
	cluster := substratetest.FromEnv(t)
	db, store, org := openOrgDB(t)
	require.NoError(t, db.Exec(`UPDATE orgs SET slug = 'acme' WHERE id = ?`, org).Error)
	other := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name, slug) VALUES (?, 'https://clerk.example', ?, 'Globex', 'globex')`, other, other.String()).Error)
	dataDir := t.TempDir()
	sources := &sandbox.Sources{DataDir: dataDir}
	dispatcher := substrateDispatcher(t, cluster, &RunsAPI{DB: db, Cache: store, Sources: sources})
	proxy := cacheProxy(t, db, sources, dispatcher.TokenKey)
	dispatcher.Cache = proxy
	dispatcher.Templates = cacheTemplates(t, cluster, db, org, other)
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	type check struct {
		org     uuid.UUID
		name    string
		files   map[string]string
		ref     string
		command string
	}
	// start runs c as a push check, and returns its exit code, its output and what its events say
	// of the cache.
	start := func(c check) func() (int, string, []string) {
		files := maps.Clone(c.files)
		if files == nil {
			files = map[string]string{}
		}
		command, err := json.Marshal(c.command)
		require.NoError(t, err)
		files[".gavel.yaml"] = "ssh:\n  cmd: " + string(command) + "\n"
		repo, sha := pushedRepoWith(t, db, c.org, dataDir, c.name, files)
		return func() (int, string, []string) {
			var output bytes.Buffer
			started := time.Now()
			run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: c.org, UserID: &user}, sandbox.RunSpec{Kind: "push-check", RepoID: repo, Ref: cmp.Or(c.ref, "refs/heads/main"), SHA: sha}, &output)
			require.NoError(t, err)
			result, err := run.Wait(ctx)
			require.NoError(t, err, output.String())
			var events []string
			require.NoError(t, db.Raw(`SELECT message FROM sandbox_run_events WHERE run_id = ? AND kind = 'cache'`, run.ID).Scan(&events).Error)
			t.Logf("%s exited %d after %s", c.name, result.ExitCode, time.Since(started).Round(100*time.Millisecond))
			return result.ExitCode, output.String(), events
		}
	}
	mounted := []string{"mounting the organization's caches at /cache"}
	passes := func(t *testing.T, c check) string {
		t.Helper()
		code, output, events := start(c)()
		require.Equal(t, mounted, events)
		require.Zero(t, code, output)
		return output
	}

	t.Run("a run finds what another repository's run of the default branch downloaded and linted", func(t *testing.T) {
		passes(t, check{org: org, name: "branch", files: branchApp, ref: "refs/heads/feature", command: `go build ./... && ls /cache/go-mod/github.com/pkg`})
		output := passes(t, check{org: org, name: "first", files: cachedApp, command: `test ! -d /cache/go-mod/github.com && go build ./... && golangci-lint run && pnpm install --frozen-lockfile && ls /cache/go-mod/github.com/google`})
		assert.Contains(t, output, "uuid@v1.6.1", "the module is downloaded into the mounted cache")

		// The node adds the first check's downloads to the organization's caches after its environment
		// is deleted, when it next looks for deleted volumes.
		offline := start(check{org: org, name: "second", files: cachedApp, command: `GOPROXY=off go build ./... && ls /cache/golangci-lint/*/*-a >/dev/null && pnpm install --frozen-lockfile --reporter append-only`})
		for {
			code, output, events := offline()
			require.Equal(t, mounted, events)
			if code == 0 {
				// pnpm reads the package's metadata from the registry even so, to check its age.
				assert.Contains(t, output, "reused 1, downloaded 0", "pnpm takes the package from the mounted store")
				return
			}
			select {
			case <-ctx.Done():
			case <-time.After(10 * time.Second):
			}
			require.NoError(t, ctx.Err(), "the first check's downloads never reached the second's cache: %s", output)
		}
	})

	t.Run("what a run of another branch downloaded isn't shared", func(t *testing.T) {
		passes(t, check{org: org, name: "third", command: `test -d /cache/go-mod/github.com/google && test ! -d /cache/go-mod/github.com/pkg`})
	})

	t.Run("another organization's caches start empty", func(t *testing.T) {
		passes(t, check{org: other, name: "app", command: `test -w /cache/go-mod && test ! -d /cache/go-mod/github.com && ! ls /cache/golangci-lint/*/*-a`})
	})

	t.Run("a run goes without the caches when gavel-proxy is down", func(t *testing.T) {
		down := *proxy
		down.ProxyURL = "https://localhost:1"
		dispatcher.Cache = &down
		code, output, events := start(check{org: org, name: "alone", files: cachedApp, command: `test ! -e /cache && go build ./...`})()
		assert.Zero(t, code, output)
		if assert.Len(t, events, 1) {
			assert.Regexp(t, `^running without the shared cache: give gavel-proxy the limits of organization .*connection refused`, events[0])
		}
	})
	// Its actor exists by then, so the run needs another environment under the same name.
	t.Run("a run goes without the caches when gavel-proxy refuses its actor", func(t *testing.T) {
		_, untrusted, err := ed25519.GenerateKey(nil)
		require.NoError(t, err)
		refusing := *proxy
		refusing.Key = untrusted
		dispatcher.Cache = &refusing
		code, output, events := start(check{org: org, name: "refused", files: cachedApp, command: `test ! -e /cache && go build ./...`})()
		assert.Zero(t, code, output)
		if assert.Len(t, events, 2) {
			assert.Equal(t, mounted[0], events[0])
			assert.Regexp(t, `^running without the shared cache: register actor `, events[1])
		}
	})
}
