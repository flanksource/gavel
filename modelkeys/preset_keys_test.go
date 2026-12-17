// Tests the LLM tokens an organization's runtime presets name: each a key of the organization's
// for its provider, replaced whole, and asked for again before a key one names is deleted.
package modelkeys_test

import (
	"testing"

	"github.com/flanksource/gavel/modelkeys"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const reviewer = "preset:db:reviewer"

func TestAPresetNamesAKeyOfEachProviderItsRunsUse(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	research := f.add(t, f.acme, "Research", "anthropic-api-key", serviceKey, false)
	codex := f.add(t, f.acme, "Codex", "openai-api-key", openAIAPIKey, true)

	keys, err := f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Empty(t, keys, "a preset names none until an admin names them")

	require.NoError(t, f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"anthropic": research.ID, "openai": codex.ID}))
	keys, err = f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Equal(t, map[string]uuid.UUID{"anthropic": research.ID, "openai": codex.ID}, keys)
	all, err := f.store.AllPresetKeys(t.Context(), f.acme)
	require.NoError(t, err)
	assert.Equal(t, map[string]map[string]uuid.UUID{reviewer: keys}, all)

	require.NoError(t, f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"anthropic": team.ID}))
	keys, err = f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Equal(t, map[string]uuid.UUID{"anthropic": team.ID}, keys, "setting them replaces them whole")

	require.NoError(t, f.store.DeletePresetKeys(t.Context(), f.acme, reviewer))
	keys, err = f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestAPresetNamesOnlyItsOrganizationsKeyOfTheProvider(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	theirs := f.add(t, f.other, "Theirs", "anthropic-api-key", apiKey, true)

	err := f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"openai": team.ID})
	require.ErrorIs(t, err, modelkeys.ErrInvalidKey)
	assert.EqualError(t, err, `invalid model key: preset `+reviewer+` names "Team" for OpenAI, but it is an Anthropic key`)
	err = f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"anthropic": theirs.ID})
	require.ErrorIs(t, err, modelkeys.ErrNotFound, "another organization's")
	keys, err := f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Empty(t, keys, "a refused set changes nothing")
}

func TestDeletingAKeyAPresetNamesNamesTheKeyItUsesInstead(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	research := f.add(t, f.acme, "Research", "anthropic-api-key", serviceKey, false)
	console := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	require.NoError(t, f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"anthropic": research.ID}))

	err := f.store.Delete(t.Context(), f.acme, research.ID, nil)
	require.ErrorIs(t, err, modelkeys.ErrInUse)
	assert.EqualError(t, err, `model key in use: 1 preset names "Research"; name the key it uses instead`)

	require.NoError(t, f.store.Delete(t.Context(), f.acme, research.ID, &console.ID))
	keys, err := f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Equal(t, map[string]uuid.UUID{"anthropic": console.ID}, keys, "the preset uses the key named instead")
}

func TestDeletingTheOnlyKeyOfItsProviderThatAPresetNamesLeavesThePresetNone(t *testing.T) {
	f := newFixture(t)
	codex := f.add(t, f.acme, "Codex", "openai-api-key", openAIAPIKey, true)
	require.NoError(t, f.store.SetPresetKeys(t.Context(), f.acme, reviewer, map[string]uuid.UUID{"openai": codex.ID}))

	require.NoError(t, f.store.Delete(t.Context(), f.acme, codex.ID, nil))
	keys, err := f.store.PresetKeys(t.Context(), f.acme, reviewer)
	require.NoError(t, err)
	assert.Empty(t, keys)
}
