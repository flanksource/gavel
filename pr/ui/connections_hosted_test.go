// Tests a hosted organization's connection routes: members list its git connections, admins keep
// them in its encrypted catalog, and nothing but git types is stored.
package ui

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/flanksource/commons-db/connection/catalog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAHostedOrgKeepsItsGitConnections(t *testing.T) {
	useHostedTenancy(t)
	db, _, org := openOrgDB(t)
	useLocalConnectionKeeper(t)
	t.Setenv("GAVEL_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("h"), 32)))
	admin, member := uuid.New(), uuid.New()
	for name, id := range map[string]uuid.UUID{"admin": admin, "member": member} {
		require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, "user_"+name).Error)
	}
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	base := serveActingAs(t, srv, org)
	acme := map[string]any{"name": "acme", "type": "github", "password": "gh_hosted", "properties": map[string]any{"organization": "acme"}}

	status, body := hostedCall(t, base, http.MethodPost, "/api/connections", member, "org:member", acme)
	assert.Equal(t, http.StatusForbidden, status, "a member can't add a connection: %v", body)

	status, body = hostedCall(t, base, http.MethodPost, "/api/connections", admin, "org:admin", acme)
	require.Equal(t, http.StatusOK, status, body)
	var row catalog.Record
	require.NoError(t, db.Where("org_id = ?", org).First(&row).Error)
	assert.Equal(t, "github", row.Type)
	assert.True(t, strings.HasPrefix(row.KeyID, "configured-"), "encrypted with the configured keeper: %s", row.KeyID)
	assert.NotContains(t, string(row.Payload), "gh_hosted")

	status, listed := hostedRaw(t, base, http.MethodGet, "/api/connections", member)
	require.Equal(t, http.StatusOK, status, listed)
	assert.Contains(t, listed, `"acme"`, "a member lists the org's connections")
	assert.NotContains(t, listed, "gh_hosted")

	status, body = hostedCall(t, base, http.MethodPost, "/api/connections", admin, "org:admin",
		map[string]any{"name": "warehouse", "type": "postgres", "url": "postgres://10.0.0.5/app"})
	assert.Equal(t, http.StatusBadRequest, status, body)
	assert.Contains(t, body["error"], "a hosted organization keeps only git connections (git, github, gitlab, azure_devops), not postgres")
	status, body = hostedCall(t, base, http.MethodPatch, "/api/connections/"+row.ID.String(), admin, "org:admin", map[string]any{"type": "http"})
	assert.Equal(t, http.StatusBadRequest, status, body)
	assert.Contains(t, body["error"], "not http")

	status, body = hostedCall(t, base, http.MethodPost, "/api/connections/"+row.ID.String()+"/validate", admin, "org:admin", nil)
	assert.Equal(t, http.StatusNotFound, status, "validating dials the connection, which hosted mode doesn't yet guard: %v", body)

	require.NoError(t, db.Exec(`INSERT INTO repos (org_id, name, source, connection_id, provider_repo_id) VALUES (?, 'acme/api', 'git', ?, 'https://example.com/acme/api.git')`,
		org, row.ID).Error)
	deleteRequest, err := http.NewRequest(http.MethodDelete, base+"/api/connections/"+row.ID.String(), nil)
	require.NoError(t, err)
	deleteRequest.Header.Set("X-Test-User", admin.String())
	deleteRequest.Header.Set("X-Test-Role", "org:admin")
	deleted, err := http.DefaultClient.Do(deleteRequest)
	require.NoError(t, err)
	require.NoError(t, deleted.Body.Close())
	require.Equal(t, http.StatusNoContent, deleted.StatusCode)
	var repos int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM repos WHERE org_id = ?`, org).Scan(&repos).Error)
	assert.Zero(t, repos, "deleting the connection removes the repositories only it brings")
}

// useLocalConnectionKeeper encrypts the test's connection catalog with an explicit local_kms
// keeper. Without one the platform default applies, which on macOS is the Keychain KEK (see
// connections.Keeper), so a test would depend on the developer's Keychain.
func useLocalConnectionKeeper(t *testing.T) {
	t.Helper()
	t.Setenv("GAVEL_SECRET_KEEPER_CONNECTION", "local_kms://"+base64.URLEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
}
