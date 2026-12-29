// Tests that a Server scoped to an organization reads and writes only that
// organization's rows in the GitHub cache, such as which PRs have been seen.
package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// openOrgDB migrates a fresh database and returns it, its GitHub cache, and a second org's ID.
func openOrgDB(t *testing.T) (*gorm.DB, *ghcache.Store, uuid.UUID) {
	t.Helper()
	dsn := commonsdbtest.ForT(t, databasetest.Migrated("gavel_prui_org")).DSN()
	t.Setenv(database.EnvDisable, "") // A sandbox job turns gavel's own database off.
	t.Setenv(database.LegacyEnvDisable, "")
	t.Setenv(database.EnvDSN, dsn)
	db, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	org := uuid.New()
	require.NoError(t, db.Gorm().Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, org, org.String()).Error)
	store, err := ghcache.Open()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	return db.Gorm(), store, org
}

func TestServerScopesSeenPRsToItsOrg(t *testing.T) {
	db, store, org := openOrgDB(t)
	local := &Server{githubCache: store}
	other := &Server{githubCache: store}
	other.SetOrg(org, db)
	prs := github.PRSearchResults{{Repo: "acme/app", Number: 1, UpdatedAt: time.Now().Add(-time.Hour)}}

	require.NoError(t, local.MarkSeen("acme/app", 1))
	assert.Empty(t, local.UnreadMap(prs), "the org that read the PR")
	assert.Equal(t, map[string]bool{"acme/app#1": true}, other.UnreadMap(prs), "another org hasn't read it")
}

func TestServerIndexesPRsUnderItsOrg(t *testing.T) {
	db, store, org := openOrgDB(t)
	other := &Server{githubCache: store, knownBots: map[string]struct{}{}}
	other.SetOrg(org, db)
	require.NoError(t, other.SetResults(github.PRSearchResults{{
		Repo: "acme/app", Number: 1, URL: "https://github.com/acme/app/pull/1", Title: "Fix", UpdatedAt: time.Now(),
	}}, false))

	key := ghcache.PRKey{Provider: "github", Repo: "acme/app", Number: 1}
	indexed, err := store.ForOrg(org).GetPRs([]ghcache.PRKey{key})
	require.NoError(t, err)
	assert.Contains(t, indexed, key, "the org whose poller found the PR")
	indexed, err = store.GetPRs([]ghcache.PRKey{key})
	require.NoError(t, err)
	assert.Empty(t, indexed, "the local org's index is untouched")
}

func TestServerIndexesPRsInTheCacheItsGitHubOptionsName(t *testing.T) {
	db, store, org := openOrgDB(t)
	// Without a process database the shared cache is disabled, so only the named cache can
	// hold the index.
	t.Setenv(database.EnvDSN, "")
	srv := NewServer(gavelctx.New(t.Context()), time.Minute, github.Options{Cache: store.ForOrg(org)}, SearchConfig{})
	srv.SetOrg(org, db)
	require.NoError(t, srv.SetResults(github.PRSearchResults{{
		Repo: "acme/app", Number: 1, URL: "https://github.com/acme/app/pull/1", Title: "Fix", UpdatedAt: time.Now(),
	}}, false))

	key := ghcache.PRKey{Provider: "github", Repo: "acme/app", Number: 1}
	indexed, err := store.ForOrg(org).GetPRs([]ghcache.PRKey{key})
	require.NoError(t, err)
	assert.Contains(t, indexed, key)
}

type faviconFixture struct{ http.RoundTripper }

func (f faviconFixture) Unwrap() http.RoundTripper { return f.RoundTripper }
func (f faviconFixture) Rewrap(next http.RoundTripper) http.RoundTripper {
	return faviconFixture{next}
}

func (f faviconFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host != "acme.example" {
		return f.RoundTripper.RoundTrip(req)
	}
	w := httptest.NewRecorder()
	if req.URL.Path == "/favicon.ico" {
		w.Header().Set("Content-Type", "image/png")
		_, err := io.WriteString(w, "icon")
		if err != nil {
			return nil, err
		}
	}
	return w.Result(), nil
}

func TestServerServesRepoFaviconsFromTheCacheItsGitHubOptionsName(t *testing.T) {
	db, store, org := openOrgDB(t)
	t.Setenv(database.EnvDSN, "")
	scoped := store.ForOrg(org)
	func() {
		original := http.DefaultTransport
		defer func() { http.DefaultTransport = original }()
		http.DefaultTransport = faviconFixture{original}
		_, _, err := scoped.FetchFavicon(t.Context(), "https://acme.example", ghcache.FaviconOptions{})
		require.NoError(t, err)
	}()
	srv := NewServer(gavelctx.New(t.Context()), time.Minute, github.Options{Cache: scoped}, SearchConfig{})
	srv.SetOrg(org, db)
	srv.publishResults(github.PRSearchResults{{Repo: "acme/app", Number: 1, RepoHomepageURL: "https://acme.example"}})

	response := httptest.NewRecorder()
	srv.handleRepoFavicon(response, httptest.NewRequest(http.MethodGet, "/api/repos/favicon?homepage=https://acme.example", nil))
	assert.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.Equal(t, "icon", response.Body.String())
}

func TestOrgConfigPersistsToOrgSettings(t *testing.T) {
	db, _, org := openOrgDB(t)
	original := settingsPath
	settingsPath = filepath.Join(t.TempDir(), "pr-ui-settings.json")
	t.Cleanup(func() { settingsPath = original })

	got, err := LoadOrgSearchConfig(t.Context(), db, org)
	require.NoError(t, err)
	assert.Equal(t, SearchConfig{}, got, "an org without settings gets the default")

	srv := &Server{refreshCh: make(chan struct{}, 1)}
	srv.SetOrg(org, db)
	rec := httptest.NewRecorder()
	srv.handleConfig(rec, httptest.NewRequest(http.MethodPost, "/api/config", strings.NewReader(`{"repos":["acme/app"],"org":"acme"}`)))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	got, err = LoadOrgSearchConfig(t.Context(), db, org)
	require.NoError(t, err)
	assert.Equal(t, SearchConfig{Repos: []string{"acme/app"}, Org: "acme"}, got)
	local, err := LoadOrgSearchConfig(t.Context(), db, tenant.LocalOrgID)
	require.NoError(t, err)
	assert.Equal(t, SearchConfig{}, local, "another org's settings are untouched")
	assert.NoFileExists(t, settingsPath, "an org's settings never reach the host's settings file")
}
