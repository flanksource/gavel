// Tests a hosted organization's runtime preset library: every member reads its presets and
// captain's built-ins, only admins change them, and they live in the organization's namespace.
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
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHostedRuntimePresetRoutes(t *testing.T) {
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
