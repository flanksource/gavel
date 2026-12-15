// Tests the /api/model-keys routes: every member sees which keys the organization has and which its
// runs use, only admins add, edit, switch and delete them, keys never come back out, and none mode
// explains the keys are hosted-only.
package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/flanksource/commons-db/secret"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/platform"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const modelKeysTestAPIKey = "sk-ant-api03-route-test-key-WXYZ"

func useModelKeyKeeper(t *testing.T) {
	t.Helper()
	previous := secret.KMSConnection
	secret.KMSConnection = modelkeys.KeeperConnection([]byte("a secret of at least thirty-two bytes"))
	secret.InvalidateKeeper()
	t.Cleanup(func() {
		secret.KMSConnection = previous
		secret.InvalidateKeeper()
	})
}

// addModelKey adds org a key of kind with value, the one its runs use, failing t if the store refuses it.
func addModelKey(t *testing.T, keys modelkeys.Store, org uuid.UUID, kind, value string) {
	t.Helper()
	_, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Team", Kind: kind, Value: value})
	require.NoError(t, err)
}

func TestModelKeyRoutes(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	admin, member := uuid.New(), uuid.New()
	for id, clerk := range map[uuid.UUID]string{admin: "user_admin", member: "user_member"} {
		require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, clerk).Error)
	}
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	handler := srv.Handler()
	call := func(user uuid.UUID, role, method, path, body string) (int, string) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &user, Role: role}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	status, body := call(member, "org:member", http.MethodGet, "/api/model-keys", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"kinds":[
		{"name":"anthropic-api-key","provider":"anthropic","label":"Anthropic API key","keyPrefix":"sk-ant-api","host":"api.anthropic.com","header":"x-api-key","env":"ANTHROPIC_API_KEY","check":true},
		{"name":"anthropic-personal-key","provider":"anthropic","label":"Anthropic personal key","keyPrefix":"sk-ant-usr","host":"api.anthropic.com","header":"x-api-key","env":"ANTHROPIC_API_KEY","check":true},
		{"name":"anthropic-service-account-key","provider":"anthropic","label":"Anthropic service account key","keyPrefix":"sk-ant-svc","host":"api.anthropic.com","header":"x-api-key","env":"ANTHROPIC_API_KEY","check":true},
		{"name":"claude-code-oauth-token","provider":"anthropic","label":"Claude Code OAuth token","keyPrefix":"sk-ant-oat","host":"api.anthropic.com","header":"Authorization","prefix":"Bearer ","env":"CLAUDE_CODE_OAUTH_TOKEN","check":false},
		{"name":"openrouter-api-key","provider":"openrouter","label":"OpenRouter API key","keyPrefix":"sk-or-v1-","host":"openrouter.ai","header":"Authorization","prefix":"Bearer ","env":"ANTHROPIC_AUTH_TOKEN","check":true}],
		"keys":[],"canEdit":false}`, body)
	status, body = call(admin, "org:admin", http.MethodGet, "/api/model-keys", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, `"canEdit":true`)

	add := `{"name":"Team","kind":"anthropic-api-key","key":"` + modelKeysTestAPIKey + `"}`
	status, body = call(member, "org:member", http.MethodPost, "/api/model-keys", add)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, "only an organization admin can change its model keys")

	status, body = call(admin, "org:admin", http.MethodPost, "/api/model-keys", add)
	require.Equal(t, http.StatusCreated, status, body)
	assert.NotContains(t, body, "route-test-key")
	var team modelkeys.Summary
	require.NoError(t, json.Unmarshal([]byte(body), &team))
	assert.Equal(t, "Team", team.Name)
	assert.Equal(t, "anthropic", team.Provider)
	assert.Equal(t, "anthropic-api-key", team.Kind)
	assert.Equal(t, "WXYZ", team.Hint)
	assert.True(t, team.InUse)
	assert.Equal(t, &admin, team.UpdatedBy)
	value, err := modelkeys.Store{DB: db}.Value(t.Context(), org, team.ID)
	require.NoError(t, err)
	assert.Equal(t, modelKeysTestAPIKey, value)

	status, body = call(admin, "org:admin", http.MethodPost, "/api/model-keys", `{"name":"Spare","kind":"anthropic-api-key","key":"`+modelKeysTestAPIKey+`"}`)
	require.Equal(t, http.StatusCreated, status, body)
	var spare modelkeys.Summary
	require.NoError(t, json.Unmarshal([]byte(body), &spare))
	assert.False(t, spare.InUse)

	for name, test := range map[string]struct {
		method, path, body string
		status             int
		want               string
	}{
		"invalid key":  {http.MethodPost, "/api/model-keys", `{"name":"X","kind":"claude-code-oauth-token","key":"` + modelKeysTestAPIKey + `"}`, http.StatusBadRequest, `a Claude Code OAuth token starts with \"sk-ant-oat\"`},
		"unknown kind": {http.MethodPost, "/api/model-keys", `{"name":"X","kind":"nope","key":"x"}`, http.StatusBadRequest, `unknown kind \"nope\"`},
		"name taken":   {http.MethodPost, "/api/model-keys", add, http.StatusBadRequest, `the organization has a key named \"Team\"`},
		"invalid JSON": {http.MethodPost, "/api/model-keys", `{`, http.StatusBadRequest, "invalid JSON"},
		"invalid id":   {http.MethodPatch, "/api/model-keys/nope", `{"name":"X"}`, http.StatusBadRequest, `invalid model key id \"nope\"`},
		"unknown id":   {http.MethodPatch, "/api/model-keys/" + uuid.NewString(), `{"name":"X"}`, http.StatusNotFound, "has no model key"},
		"in use":       {http.MethodDelete, "/api/model-keys/" + team.ID.String(), "", http.StatusConflict, `runs use \"Team\"; name the key they use instead`},
		"bad takeOver": {http.MethodDelete, "/api/model-keys/" + team.ID.String() + "?takeOver=nope", "", http.StatusBadRequest, `invalid takeOver \"nope\"`},
	} {
		status, body := call(admin, "org:admin", test.method, test.path, test.body)
		assert.Equal(t, test.status, status, name)
		assert.Contains(t, body, test.want, name)
		assert.NotContains(t, body, "route-test-key", name)
	}

	status, body = call(admin, "org:admin", http.MethodPatch, "/api/model-keys/"+spare.ID.String(), `{"name":"Console fallback"}`)
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, `"name":"Console fallback"`)

	for _, path := range []string{"/api/model-keys/" + spare.ID.String() + "/use", "/api/model-keys/" + spare.ID.String()} {
		method := http.MethodPost
		if !strings.HasSuffix(path, "/use") {
			method = http.MethodDelete
		}
		status, body = call(member, "org:member", method, path, "")
		assert.Equal(t, http.StatusForbidden, status, path)
		assert.Contains(t, body, "only an organization admin can change its model keys", path)
	}
	status, body = call(admin, "org:admin", http.MethodPost, "/api/model-keys/"+spare.ID.String()+"/use", "")
	require.Equal(t, http.StatusNoContent, status, body)

	status, body = call(member, "org:member", http.MethodGet, "/api/model-keys", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.NotContains(t, body, "route-test-key")
	var listed struct{ Keys []modelkeys.Summary }
	require.NoError(t, json.Unmarshal([]byte(body), &listed))
	require.Len(t, listed.Keys, 2)
	assert.Equal(t, "Console fallback", listed.Keys[0].Name, "the key runs use first")
	assert.True(t, listed.Keys[0].InUse)

	status, body = call(admin, "org:admin", http.MethodDelete, "/api/model-keys/"+spare.ID.String()+"?takeOver="+team.ID.String(), "")
	require.Equal(t, http.StatusNoContent, status, body)
	status, body = call(admin, "org:admin", http.MethodDelete, "/api/model-keys/"+team.ID.String(), "")
	require.Equal(t, http.StatusNoContent, status, body)
	status, body = call(admin, "org:admin", http.MethodDelete, "/api/model-keys/"+team.ID.String(), "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "has no model key "+team.ID.String())
}

func TestModelKeysAreHostedOnly(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{}).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/model-keys", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "model keys are only used by hosted sandbox runs")
}

func TestModelKeyCheckRoute(t *testing.T) {
	db, _, org := openOrgDB(t)
	anthropic := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("x-api-key") {
		case modelKeysTestAPIKey:
		case "sk-ant-api03-unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	t.Cleanup(anthropic.Close)
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	srv.SetModelKeyChecker(modelkeys.Checker{Client: anthropic.Client(), BaseURL: anthropic.URL})
	handler := srv.Handler()
	check := func(role, body string) (int, string) {
		t.Helper()
		user := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/api/model-keys/check", strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &user, Role: role}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	status, body := check("org:admin", `{"kind":"anthropic-api-key","key":"`+modelKeysTestAPIKey+`"}`)
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"accepted":true,"message":"Anthropic accepted the key."}`, body)
	status, body = check("org:admin", `{"kind":"anthropic-api-key","key":"sk-ant-api03-revoked"}`)
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"accepted":false,"message":"Anthropic refused the key: it isn't a key Anthropic knows, or it was revoked."}`, body)

	for name, test := range map[string]struct {
		role, body string
		status     int
		want       string
	}{
		"member":      {"org:member", `{"kind":"anthropic-api-key","key":"` + modelKeysTestAPIKey + `"}`, http.StatusForbidden, "only an organization admin can change its model keys"},
		"invalid key": {"org:admin", `{"kind":"anthropic-api-key","key":"sk-ant-oat01-x"}`, http.StatusBadRequest, `an Anthropic API key starts with \"sk-ant-api\"`},
		"no check":    {"org:admin", `{"kind":"claude-code-oauth-token","key":"sk-ant-oat01-x"}`, http.StatusUnprocessableEntity, "gavel can't check this kind of key"},
		"unavailable": {"org:admin", `{"kind":"anthropic-api-key","key":"sk-ant-api03-unavailable"}`, http.StatusBadGateway, "couldn't check the key: Anthropic answered HTTP 503"},
	} {
		status, body := check(test.role, test.body)
		assert.Equal(t, test.status, status, name)
		assert.Contains(t, body, test.want, name)
	}
}

func TestPlatformAdminsSeeAnOrganizationsModelKeys(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	addModelKey(t, modelkeys.Store{DB: db}, org, "anthropic-api-key", modelKeysTestAPIKey)
	p := &PlatformAPI{Store: platform.Store{DB: db, Issuer: "https://clerk.example"}}
	base := servePlatform(t, p, uuid.New(), true) + "/api/platform/orgs/"

	var got struct {
		Kinds   []modelkeys.Kind
		Keys    []modelkeys.Summary
		CanEdit bool
	}
	require.Equal(t, http.StatusOK, platformGet(t, base+org.String()+"/model-keys", &got))
	require.Len(t, got.Keys, 1)
	assert.Equal(t, "Team", got.Keys[0].Name)
	assert.Equal(t, "WXYZ", got.Keys[0].Hint)
	assert.True(t, got.Keys[0].InUse)
	assert.Len(t, got.Kinds, len(modelkeys.Kinds))
	assert.False(t, got.CanEdit, "platform admins read an organization's keys; its admins change them")

	var failure map[string]string
	assert.Equal(t, http.StatusBadRequest, platformGet(t, base+"nope/model-keys", &failure))
	assert.Equal(t, `organization ID "nope" is not a UUID`, failure["error"])
}
