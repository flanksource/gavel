// Tests a key's session limits: what an admin sets on a key, what it refuses, and how they lower a
// step's own caps without raising them.
package modelkeys_test

import (
	"testing"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAKeysSessionLimitsAreSetListedAndTakenAway(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)

	set, err := f.store.SetSessionLimits(t.Context(), f.acme, team.ID, modelkeys.SessionLimits{Cost: 5, MaxTurns: 40, MaxTokens: 8000, RequestTimeout: "2m"})
	require.NoError(t, err)
	assert.Equal(t, modelkeys.SessionLimits{Cost: 5, MaxTurns: 40, MaxTokens: 8000, RequestTimeout: "2m"}, set.SessionLimits)
	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	assert.Equal(t, set.SessionLimits, keys[0].SessionLimits)
	inUse, ok, err := f.store.InUseOf(t.Context(), f.acme, "anthropic")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, set.SessionLimits, inUse.SessionLimits, "a run reads them with the key it uses")

	cleared, err := f.store.SetSessionLimits(t.Context(), f.acme, team.ID, modelkeys.SessionLimits{})
	require.NoError(t, err)
	assert.Zero(t, cleared.SessionLimits)
}

func TestSetSessionLimitsRefusesWhatCaptainCantCap(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	for limits, want := range map[modelkeys.SessionLimits]string{
		{Cost: -1}:               "invalid budget cost -1 (must be >= 0)",
		{MaxTurns: 101}:          "invalid maxTurns 101 (valid: 0-100, 0=runtime default)",
		{MaxTokens: -5}:          "invalid maxTokens -5 (must be >= 0)",
		{RequestTimeout: "soon"}: `invalid budget requestTimeout "soon": time: invalid duration "soon"`,
		{RequestTimeout: "0s"}:   `invalid budget requestTimeout "0s" (must be > 0)`,
	} {
		_, err := f.store.SetSessionLimits(t.Context(), f.acme, team.ID, limits)
		require.ErrorIs(t, err, modelkeys.ErrInvalidSessionLimits, want)
		assert.EqualError(t, err, "set the session limits of organization "+f.acme.String()+"'s anthropic key \"Team\": invalid session limits: "+want)
	}
}

func TestSessionLimitsLowerAStepsCapsWithoutRaisingThem(t *testing.T) {
	limits := modelkeys.SessionLimits{Cost: 5, MaxTurns: 40, MaxTokens: 8000}
	assert.Equal(t, api.Budget{Cost: 5, MaxTurns: 40, MaxTokens: 8000, Timeout: "30m"}, limits.Lower(api.Budget{Timeout: "30m"}), "a step naming no caps gets the key's")
	assert.Equal(t, api.Budget{Cost: 2, MaxTurns: 40, MaxTokens: 4000}, limits.Lower(api.Budget{Cost: 2, MaxTurns: 90, MaxTokens: 4000}), "the lower of each")
	assert.Equal(t, api.Budget{Cost: 2, MaxTurns: 90}, modelkeys.SessionLimits{}.Lower(api.Budget{Cost: 2, MaxTurns: 90}), "a key without limits leaves the step's")

	timeout := modelkeys.SessionLimits{RequestTimeout: "2m"}
	assert.Equal(t, api.Budget{RequestTimeout: "2m"}, timeout.Lower(api.Budget{}), "a step naming no request timeout gets the key's")
	assert.Equal(t, api.Budget{RequestTimeout: "90s"}, timeout.Lower(api.Budget{RequestTimeout: "90s"}), "a shorter one of the step's stays")
	assert.Equal(t, api.Budget{RequestTimeout: "2m"}, timeout.Lower(api.Budget{RequestTimeout: "5m"}), "a longer one gives way")
}
