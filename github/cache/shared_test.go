package cache

import (
	"testing"

	"github.com/flanksource/gavel/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSharedReturnsDisabledWhenNoDSN(t *testing.T) {
	resetSharedStore(t)
	t.Setenv(EnvDSN, "")
	t.Setenv(EnvDisable, "")

	s := Shared()
	require.NotNil(t, s)
	assert.True(t, s.Disabled(), "no DSN means store is disabled")

}

func TestSharedRespectsDisableEnv(t *testing.T) {
	resetSharedStore(t)
	t.Setenv(EnvDSN, "postgres://invalid")
	t.Setenv(EnvDisable, "off")

	s := Shared()
	require.NotNil(t, s)
	assert.True(t, s.Disabled(), "GAVEL_GITHUB_CACHE=off must override DSN")
}

// resetSharedStore clears the package-level singleton so each test gets a
// fresh Open() pass, and points $HOME at a temp dir so Open's fallback to
// ~/.config/gavel/db.json can't pick up a real install on the developer's
// machine (which would launch embedded postgres and flip the "disabled"
// assertions). sync.Once has no Reset method so we replace the value.
func resetSharedStore(t *testing.T) {
	t.Helper()
	require.NoError(t, database.ResetDisabledSharedForTest())
	sharedStoreMu.Lock()
	sharedStore = nil
	sharedStoreMu.Unlock()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(EnvDatabaseDSN, "")
	t.Setenv(EnvDatabaseDisable, "")
}
