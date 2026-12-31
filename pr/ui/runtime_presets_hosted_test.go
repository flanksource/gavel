// Tests a hosted organization's runtime preset library: every member reads its presets and
// captain's built-ins and the LLM tokens they name, only admins change them, and they live in the
// organization's namespace.
package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHostedRuntimePresetRoutes(t *testing.T) {
	useHostedTenancy(t)
	db, _, org := openOrgDB(t)
	captain, err := captaindb.Use(db)
	require.NoError(t, err)
	_, err = captain.CreateRuntimePreset(t.Context(), uuid.NewString(), captaindb.RuntimePresetInput{Name: "other-reviewer", Scope: api.SpecLayerContext, Presets: []string{}})
	require.NoError(t, err)
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	require.NoError(t, os.MkdirAll(filepath.Join(config, "captain", "presets"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(config, "captain", "presets", "home-reviewer.yaml"), []byte("name: home-reviewer\nscope: context\nspec: {}\npresets: []\n"), 0o600))

	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	handler := srv.Handler()
	call := func(role, method, path, body string) (int, string) {
		t.Helper()
		user := uuid.New()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &user, Role: role}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	preset := `{"name":"reviewer","scope":"context","spec":{"model":"agent:sonnet"}}`
	status, body := call("org:member", http.MethodPost, "/api/settings/runtime-presets", preset)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, "only an organization admin can change its runtime presets")
	status, body = call("org:admin", http.MethodPost, "/api/settings/runtime-presets", preset)
	require.Equal(t, http.StatusCreated, status, body)
	var created runtimeprofiles.Preset
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	stored, err := captain.ListRuntimePresets(t.Context(), org.String())
	require.NoError(t, err)
	require.Len(t, stored, 1, "the preset is the organization's")
	assert.Equal(t, "reviewer", stored[0].Name)

	status, body = call("org:member", http.MethodGet, "/api/settings/runtime-presets", "")
	require.Equal(t, http.StatusOK, status, body)
	var library runtimePresetLibraryResponse
	require.NoError(t, json.Unmarshal([]byte(body), &library))
	names := map[string]runtimeprofiles.SourceKind{}
	for _, listed := range library.Presets {
		names[listed.Name] = listed.Source.Kind
	}
	assert.Equal(t, runtimeprofiles.SourceDB, names["reviewer"])
	assert.NotContains(t, names, "other-reviewer", "another organization's")
	assert.NotContains(t, names, "home-reviewer", "serve's own")
	assert.Contains(t, names, "Read-only", "captain's built-ins")
	assert.False(t, library.CanEdit, "a member only reads the organization's presets")
	status, body = call("org:admin", http.MethodGet, "/api/settings/runtime-presets", "")
	require.Equal(t, http.StatusOK, status, body)
	require.NoError(t, json.Unmarshal([]byte(body), &library))
	assert.True(t, library.CanEdit, "an admin changes the organization's presets")

	update := `{"name":"reviewer","scope":"context","spec":{"model":"agent:opus"}}`
	path := "/api/settings/runtime-presets/" + created.ID
	status, _ = call("org:member", http.MethodPut, path, update)
	assert.Equal(t, http.StatusForbidden, status)
	status, body = call("org:admin", http.MethodPut, path, update)
	require.Equal(t, http.StatusOK, status, body)

	status, body = call("org:member", http.MethodPost, "/api/settings/runtime-presets/resolve", `{"selected":["reviewer"],"presets":[]}`)
	assert.NotEqual(t, http.StatusNotFound, status, "members preview presets: %s", body)

	status, _ = call("org:member", http.MethodDelete, path, "")
	assert.Equal(t, http.StatusForbidden, status)
	status, body = call("org:admin", http.MethodDelete, path, "")
	require.Equal(t, http.StatusNoContent, status, body)
	stored, err = captain.ListRuntimePresets(t.Context(), org.String())
	require.NoError(t, err)
	assert.Empty(t, stored)
}

func TestHostedRuntimePresetKeyRoutes(t *testing.T) {
	useHostedTenancy(t)
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	keys := modelkeys.Store{DB: db}
	team, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Team", Kind: "anthropic-api-key", Value: modelKeysTestAPIKey, InUse: true})
	require.NoError(t, err)
	research, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Research", Kind: "anthropic-api-key", Value: modelKeysTestAPIKey})
	require.NoError(t, err)
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	handler := srv.Handler()
	call := func(role, method, path, body string) (int, string) {
		t.Helper()
		user := uuid.New()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &user, Role: role}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	refusal := func(body string) string {
		t.Helper()
		var refused struct{ Error string }
		require.NoError(t, json.Unmarshal([]byte(body), &refused), body)
		return refused.Error
	}
	status, body := call("org:admin", http.MethodPost, "/api/settings/runtime-presets", `{"name":"reviewer","scope":"user","spec":{"model":"agent:sonnet"}}`)
	require.Equal(t, http.StatusCreated, status, body)
	var reviewer runtimeprofiles.Preset
	require.NoError(t, json.Unmarshal([]byte(body), &reviewer))

	named := `{"anthropic":"` + research.ID.String() + `"}`
	status, body = call("org:member", http.MethodPut, "/api/preset-model-keys/"+reviewer.ID, named)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Equal(t, "only an organization admin can change its model keys", refusal(body))
	status, body = call("org:admin", http.MethodPut, "/api/preset-model-keys/reviewer", named)
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, named, body, "a preset named by its name names its keys under its id")
	status, body = call("org:member", http.MethodGet, "/api/preset-model-keys", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"`+reviewer.ID+`":`+named+`}`, body)

	status, body = call("org:admin", http.MethodPut, "/api/preset-model-keys/home-reviewer", named)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Equal(t, `the organization has no runtime preset "home-reviewer"`, refusal(body))
	status, body = call("org:admin", http.MethodPut, "/api/preset-model-keys/"+reviewer.ID, `{"openai":"`+team.ID.String()+`"}`)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, `invalid model key: "Team" is an Anthropic key, not an OpenAI key`, refusal(body))

	status, body = call("org:admin", http.MethodDelete, "/api/model-keys/"+research.ID.String(), "")
	assert.Equal(t, http.StatusConflict, status)
	assert.Equal(t, `model key in use: 1 preset names "Research"; name the key it uses instead`, refusal(body))

	status, body = call("org:admin", http.MethodDelete, "/api/settings/runtime-presets/"+reviewer.ID, "")
	require.Equal(t, http.StatusNoContent, status, body)
	all, err := keys.AllPresetKeys(t.Context(), org)
	require.NoError(t, err)
	assert.Empty(t, all, "a deleted preset names no keys")
}

func TestHostedRuntimePresetsRunAnOpenRouterModelAlone(t *testing.T) {
	useHostedTenancy(t)
	db, _, org := openOrgDB(t)
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	handler := srv.Handler()
	call := func(method, path, body string) (int, string) {
		t.Helper()
		user := uuid.New()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(tenant.WithScope(req.Context(), tenant.Scope{OrgID: org, UserID: &user, Role: "org:admin"}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	refusal := func(body string) string {
		t.Helper()
		var refused struct{ Error string }
		require.NoError(t, json.Unmarshal([]byte(body), &refused), body)
		return refused.Error
	}
	const withFallbacks = "an OpenRouter model can't have fallbacks: OpenRouter's token takes the place of Anthropic's key in Claude, so a run on it calls no other model; remove the preset's fallback models"
	const asFallback = "an OpenRouter model can't be a fallback: OpenRouter's token takes the place of Anthropic's key in Claude, so select it as the preset's model, with no fallbacks"

	status, body := call(http.MethodPost, "/api/settings/runtime-presets", `{"name":"chained","scope":"user","spec":{"model":"openrouter/qwen/qwen3-coder","fallbacks":["agent:sonnet"]}}`)
	assert.Equal(t, http.StatusBadRequest, status, body)
	assert.Equal(t, withFallbacks, refusal(body))
	status, body = call(http.MethodPost, "/api/settings/runtime-presets", `{"name":"chained","scope":"user","spec":{"model":"agent:sonnet","fallbacks":["openrouter/qwen/qwen3-coder"]}}`)
	assert.Equal(t, http.StatusBadRequest, status, body)
	assert.Equal(t, asFallback, refusal(body))

	status, body = call(http.MethodPost, "/api/settings/runtime-presets", `{"name":"qwen","scope":"user","spec":{"model":"openrouter/qwen/qwen3-coder"}}`)
	require.Equal(t, http.StatusCreated, status, body)
	var qwen runtimeprofiles.Preset
	require.NoError(t, json.Unmarshal([]byte(body), &qwen))
	status, body = call(http.MethodPut, "/api/settings/runtime-presets/"+qwen.ID, `{"name":"qwen","scope":"user","spec":{"model":"openrouter/qwen/qwen3-coder,agent:sonnet"}}`)
	assert.Equal(t, http.StatusBadRequest, status, body)
	assert.Equal(t, withFallbacks, refusal(body))
}
