// Tests linking a GitHub App installation to an organization: the install redirect, the
// setup callback's checks (state, user, access, ownership), and repository sync.
package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/githubtest"
	"github.com/flanksource/gavel/github/installations"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubLink(t *testing.T) {
	db, _, org := openOrgDB(t)
	ada, otherOrg := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_123')`, ada).Error)
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', 'org_other', 'Elsewhere')`, otherOrg).Error)

	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	clerk.GitHubToken = "ghu_ada"
	gh := githubtest.New(t)
	acme := github.InstallationAccount{Login: "acme", Type: "Organization"}
	gh.Install(42, acme, github.InstallationRepo{ID: 1, FullName: "acme/api", DefaultBranch: "main"})
	gh.Install(43, acme)
	gh.Install(99, github.InstallationAccount{Login: "stranger", Type: "User"})
	gh.GrantUser("ghu_ada", 42, 43)
	app := gh.App(t)
	store := installations.Store{DB: db, App: app}
	key := []byte(strings.Repeat("k", 32))
	link := &GitHubLink{App: app, Store: store, Clerk: api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}, SecretKey: key}
	handler := link.Handler()

	serve := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &ada}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	setup := func(installation, state string) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(map[string]string{"installation_id": installation, "state": state})
		require.NoError(t, err)
		return serve(http.MethodPost, "/api/github/setup", string(body))
	}
	state := installations.SignState(key, org, ada, time.Now())

	t.Run("install answers GitHub's install page with a signed state", func(t *testing.T) {
		rec := serve(http.MethodPost, "/api/github/install", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body struct{ URL string }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		target, err := url.Parse(body.URL)
		require.NoError(t, err)
		assert.Equal(t, "https://github.com/apps/gavel-test/installations/new", target.Scheme+"://"+target.Host+target.Path)
		got, err := installations.VerifyState(key, target.Query().Get("state"), time.Now())
		require.NoError(t, err)
		assert.Equal(t, org, got.Org)
		assert.Equal(t, ada, got.User)
	})

	t.Run("app says the organization has no installation linked", func(t *testing.T) {
		rec := serve(http.MethodGet, "/api/github/app", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.JSONEq(t, `{"configured": true, "connected": false}`, rec.Body.String())
	})

	t.Run("setup refuses what it can't trust", func(t *testing.T) {
		for name, test := range map[string]struct {
			rec    *httptest.ResponseRecorder
			status int
			want   string
		}{
			"bad state":       {setup("42", "forged"), http.StatusBadRequest, "isn't valid"},
			"another user":    {setup("42", installations.SignState(key, org, uuid.New(), time.Now())), http.StatusForbidden, "started by another user or organization"},
			"another org":     {setup("42", installations.SignState(key, otherOrg, ada, time.Now())), http.StatusForbidden, "started by another user or organization"},
			"no installation": {setup("", state), http.StatusBadRequest, "approve"},
			"not JSON":        {serve(http.MethodPost, "/api/github/setup", "installation_id=42"), http.StatusBadRequest, "JSON"},
			"not the user's":  {setup("99", state), http.StatusForbidden, "your GitHub account can't access installation 99"},
			"not a number":    {setup("abc", state), http.StatusBadRequest, `abc`},
		} {
			assert.Equal(t, test.status, test.rec.Code, name)
			assert.Contains(t, test.rec.Body.String(), test.want, name)
		}
		ids, err := store.Installations(t.Context(), org)
		require.NoError(t, err)
		assert.Empty(t, ids, "nothing was linked")
	})

	t.Run("setup links the installation, syncs its repositories and lists them", func(t *testing.T) {
		rec := setup("42", state)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.JSONEq(t, `{"repositories":["acme/api"]}`, rec.Body.String())
		repos, err := store.Repos(t.Context(), org)
		require.NoError(t, err)
		assert.Equal(t, []string{"acme/api"}, repos)
	})

	t.Run("setup refuses an installation another org linked", func(t *testing.T) {
		require.NoError(t, store.Link(t.Context(), otherOrg, ada, github.Installation{ID: 43, Account: acme}))
		rec := setup("43", state)
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Contains(t, rec.Body.String(), "linked to another organization")
	})

	t.Run("installations lists what the user's GitHub account can reach, and who has each", func(t *testing.T) {
		gh.Install(44, github.InstallationAccount{Login: "ada", Type: "User", AvatarURL: "https://avatars.githubusercontent.com/u/44"}, github.InstallationRepo{ID: 3, FullName: "ada/tools", DefaultBranch: "main"})
		gh.GrantUser("ghu_ada", 42, 43, 44)
		rec := serve(http.MethodGet, "/api/github/installations", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.JSONEq(t, `[
			{"id": 42, "account": "acme", "accountType": "Organization", "status": "linked"},
			{"id": 43, "account": "acme", "accountType": "Organization", "status": "linked_elsewhere"},
			{"id": 44, "account": "ada", "accountType": "User", "avatarUrl": "https://avatars.githubusercontent.com/u/44", "status": "available"}
		]`, rec.Body.String())
	})

	t.Run("app says this gavel has a GitHub App, and the organization an installation linked", func(t *testing.T) {
		rec := serve(http.MethodGet, "/api/github/app", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.JSONEq(t, `{"configured": true, "connected": true}`, rec.Body.String())
	})

	t.Run("installations tells a user whose account isn't connected to GitHub how to connect it", func(t *testing.T) {
		clerk.GitHubToken = ""
		t.Cleanup(func() { clerk.GitHubToken = "ghu_ada" })
		rec := serve(http.MethodGet, "/api/github/installations", "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.JSONEq(t, `{
			"error": "Your account isn't connected to GitHub. Connect GitHub in your account settings, then try again.",
			"code": "github_not_connected"
		}`, rec.Body.String())
	})

	t.Run("link refuses what it can't trust", func(t *testing.T) {
		for name, test := range map[string]struct {
			id     string
			status int
			want   string
		}{
			"not the user's": {"99", http.StatusForbidden, "your GitHub account can't access installation 99"},
			"another org's":  {"43", http.StatusConflict, "linked to another organization"},
			"not a number":   {"abc", http.StatusBadRequest, `abc`},
		} {
			rec := serve(http.MethodPost, "/api/github/installations/"+test.id+"/link", "")
			assert.Equal(t, test.status, rec.Code, name)
			assert.Contains(t, rec.Body.String(), test.want, name)
		}
	})

	t.Run("link links an installation the user can reach, without a trip through GitHub", func(t *testing.T) {
		rec := serve(http.MethodPost, "/api/github/installations/44/link", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.JSONEq(t, `{"repositories":["acme/api","ada/tools"]}`, rec.Body.String())
	})

	t.Run("sync re-reads every installation's repositories", func(t *testing.T) {
		gh.Install(42, acme, github.InstallationRepo{ID: 1, FullName: "acme/api", DefaultBranch: "main"}, github.InstallationRepo{ID: 2, FullName: "acme/web", DefaultBranch: "main"})
		rec := serve(http.MethodPost, "/api/github/sync", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body struct{ Repositories []string }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, []string{"acme/api", "acme/web", "ada/tools"}, body.Repositories)
	})
}

func TestGitHubWithoutAnApp(t *testing.T) {
	handler := GitHubWithoutApp()
	serve := func(method, target string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
		return rec
	}

	rec := serve(http.MethodGet, "/api/github/app")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"configured": false, "connected": false}`, rec.Body.String())

	for _, route := range []struct{ method, target string }{
		{http.MethodGet, "/api/github/installations"},
		{http.MethodPost, "/api/github/install"},
		{http.MethodPost, "/api/github/installations/42/link"},
	} {
		rec := serve(route.method, route.target)
		assert.Equal(t, http.StatusServiceUnavailable, rec.Code, route.target)
		assert.JSONEq(t, `{
			"error": "This gavel has no GitHub App configured; ask its operator to set one up.",
			"code": "github_app_not_configured"
		}`, rec.Body.String(), route.target)
	}
}
