// Tests what a key's runs may call: the models and efforts an admin enables on it, as captain's
// catalog knows them, and its default model and effort, which runs use in place of others.
package modelkeys_test

import (
	"testing"

	"github.com/flanksource/gavel/modelkeys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAKeyEnablesEveryModelUntilAnAdminNarrowsIt(t *testing.T) {
	f := newFixture(t)
	key := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	assert.Equal(t, modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{}}, key.ModelSettings)

	settings := modelkeys.ModelSettings{
		Models: []modelkeys.EnabledModel{
			{Model: "claude-opus-5-5", Efforts: []string{"high", "max"}},
			{Model: "claude-haiku-5-5"},
		},
		DefaultModel:  "claude-haiku-5-5",
		DefaultEffort: "medium",
	}
	saved, err := f.store.SetModels(t.Context(), f.acme, key.ID, settings)
	require.NoError(t, err)
	assert.Equal(t, settings, saved.ModelSettings)
	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, settings, keys[0].ModelSettings)

	saved, err = f.store.SetModels(t.Context(), f.acme, key.ID, modelkeys.ModelSettings{DefaultEffort: "low"})
	require.NoError(t, err)
	assert.Equal(t, modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{}, DefaultEffort: "low"}, saved.ModelSettings,
		"no models enables every model again, and a default effort needs no default model")
}

func TestAKeyEnablesOnlyItsProvidersModelsAndTheEffortsTheyTake(t *testing.T) {
	f := newFixture(t)
	anthropic := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	openAI := f.add(t, f.acme, "Platform", "openai-api-key", openAIAPIKey, false)
	openRouter := f.add(t, f.acme, "Router", "openrouter-api-key", openRouterAPIKey, false)
	enable := func(models ...modelkeys.EnabledModel) modelkeys.ModelSettings {
		return modelkeys.ModelSettings{Models: models, DefaultModel: models[0].Model}
	}

	for name, test := range map[string]struct {
		key      modelkeys.Summary
		settings modelkeys.ModelSettings
		want     string
	}{
		"another provider's": {anthropic, enable(modelkeys.EnabledModel{Model: "gpt-5.5"}),
			"invalid model settings: gpt-5.5 is an OpenAI model, not one of Anthropic's"},
		"unknown": {anthropic, enable(modelkeys.EnabledModel{Model: "claude-mystery"}),
			"invalid model settings: captain knows no Anthropic model claude-mystery"},
		"twice": {anthropic, enable(modelkeys.EnabledModel{Model: "claude-opus-5-5"}, modelkeys.EnabledModel{Model: "claude-opus-5-5"}),
			"invalid model settings: claude-opus-5-5 is enabled twice"},
		"an effort it doesn't take": {openAI, enable(modelkeys.EnabledModel{Model: "gpt-5.5", Efforts: []string{"high", "max"}}),
			"invalid model settings: gpt-5.5 takes no max effort; it takes low, medium, high, xhigh"},
		"no effort": {anthropic, enable(modelkeys.EnabledModel{Model: "claude-opus-4-6", Efforts: []string{"turbo"}}),
			"invalid model settings: turbo is no effort; efforts are low, medium, high, xhigh, max, ultra"},
		"no default": {anthropic, modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{{Model: "claude-opus-5-5"}}},
			"invalid model settings: name a default model, which runs use in place of a model the key doesn't enable"},
		"a default it doesn't enable": {anthropic, modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{{Model: "claude-opus-5-5"}}, DefaultModel: "claude-haiku-5-5"},
			"invalid model settings: the default model claude-haiku-5-5 isn't one the key enables"},
		"a default effort it doesn't enable": {anthropic, modelkeys.ModelSettings{
			Models: []modelkeys.EnabledModel{{Model: "claude-haiku-5-5", Efforts: []string{"low"}}}, DefaultModel: "claude-haiku-5-5", DefaultEffort: "high"},
			"invalid model settings: the default effort high isn't one the key enables for claude-haiku-5-5"},
		"an OpenRouter model without its vendor": {openRouter, enable(modelkeys.EnabledModel{Model: "qwen3-coder"}),
			"invalid model settings: an OpenRouter model is vendor/model, such as qwen/qwen3-coder, not qwen3-coder"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := f.store.SetModels(t.Context(), f.acme, test.key.ID, test.settings)
			require.ErrorIs(t, err, modelkeys.ErrInvalidModels)
			assert.EqualError(t, err, test.want)
		})
	}

	unlisted := modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{{Model: "claude-opus-4-6", Efforts: []string{"ultra"}}}, DefaultModel: "claude-opus-4-6"}
	_, err := f.store.SetModels(t.Context(), f.acme, anthropic.ID, unlisted)
	require.NoError(t, err, "captain lists no efforts for claude-opus-4-6, so any effort is one it may take")
	router := modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{{Model: "qwen/qwen3-coder"}}, DefaultModel: "qwen/qwen3-coder"}
	_, err = f.store.SetModels(t.Context(), f.acme, openRouter.ID, router)
	require.NoError(t, err, "OpenRouter's models are its vendors', which captain's catalog doesn't list")
	_, err = f.store.SetModels(t.Context(), f.other, anthropic.ID, unlisted)
	require.ErrorIs(t, err, modelkeys.ErrNotFound, "another organization's key")
}

func TestARunOnAKeyRunsOnItsDefaultInPlaceOfAModelOrEffortTheKeyDoesntEnableOrNone(t *testing.T) {
	narrowed := modelkeys.ModelSettings{
		Models: []modelkeys.EnabledModel{
			{Model: "claude-opus-5-5", Efforts: []string{"high", "max"}},
			{Model: "claude-haiku-5-5"},
			{Model: "claude-opus-4-6"},
		},
		DefaultModel: "claude-haiku-5-5", DefaultEffort: "medium",
	}
	for name, test := range map[string]struct {
		settings              modelkeys.ModelSettings
		model, effort         string
		wantModel, wantEffort string
	}{
		"every model":                         {modelkeys.ModelSettings{}, "claude-sonnet-5-5", "max", "claude-sonnet-5-5", "max"},
		"an enabled model and effort":         {narrowed, "claude-opus-5-5", "max", "claude-opus-5-5", "max"},
		"every effort the model takes":        {narrowed, "claude-haiku-5-5", "xhigh", "claude-haiku-5-5", "xhigh"},
		"one the catalog lists no efforts of": {narrowed, "claude-opus-4-6", "ultra", "claude-opus-4-6", "ultra"},
		"no effort":                           {narrowed, "claude-haiku-5-5", "", "claude-haiku-5-5", "medium"},
		"no effort on every model":            {modelkeys.ModelSettings{DefaultEffort: "high"}, "claude-sonnet-5-5", "", "claude-sonnet-5-5", "high"},
		"no effort, and no default":           {modelkeys.ModelSettings{}, "claude-sonnet-5-5", "", "claude-sonnet-5-5", ""},
		"no default effort the model takes":   {modelkeys.ModelSettings{DefaultEffort: "ultra"}, "claude-haiku-5-5", "", "claude-haiku-5-5", ""},
		"a model it doesn't enable":           {narrowed, "claude-sonnet-5-5", "xhigh", "claude-haiku-5-5", "xhigh"},
		"an effort the default doesn't take":  {narrowed, "claude-sonnet-5-5", "ultra", "claude-haiku-5-5", "medium"},
		"an effort it doesn't enable":         {narrowed, "claude-opus-5-5", "low", "claude-opus-5-5", "high"},
		"no effort where it enables some":     {narrowed, "claude-opus-5-5", "", "claude-opus-5-5", "high"},
		"an effort the model doesn't take, with the default's enabled": {
			modelkeys.ModelSettings{Models: []modelkeys.EnabledModel{{Model: "claude-opus-5-5", Efforts: []string{"medium", "high"}}}, DefaultModel: "claude-opus-5-5", DefaultEffort: "high"},
			"claude-opus-5-5", "low", "claude-opus-5-5", "high"},
	} {
		model, effort := test.settings.RunsOn(test.model, test.effort)
		assert.Equal(t, test.wantModel, model, name)
		assert.Equal(t, test.wantEffort, effort, name)
	}
}
