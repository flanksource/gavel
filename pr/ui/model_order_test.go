// Tests how model menus order captain's catalog: by model name, then version, newest first, an
// alias before the dated snapshot of the same version.
package ui

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/flanksource/captain/pkg/api/registry"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModelsOrderByNameThenNewestVersion(t *testing.T) {
	models := []registry.KnownModel{
		{ID: "claude-sonnet-4-5", Provider: "anthropic", Family: "sonnet", Version: "4.5"},
		{ID: "claude-opus-4-5-20251101", Provider: "anthropic", Family: "opus", Version: "4.5-20251101"},
		{ID: "claude-opus-5-5", Provider: "anthropic", Family: "opus", Version: "5.5"},
		{ID: "claude-opus-4-5", Provider: "anthropic", Family: "opus", Version: "4.5"},
		{ID: "claude-opus-5", Provider: "anthropic", Family: "opus", Version: "5"},
		{ID: "claude-opus-4-10", Provider: "anthropic", Family: "opus", Version: "4.10"},
		{ID: "claude-haiku-5-5", Provider: "anthropic", Family: "haiku", Version: "5.5"},
		{ID: "gpt-5.6-sol", Provider: "openai", Family: "gpt", Version: "5.6-sol"},
		{ID: "gpt-5.6", Provider: "openai", Family: "gpt", Version: "5.6"},
		{ID: "gpt-6.2-sol", Provider: "openai", Family: "gpt", Version: "6.2-sol"},
		{ID: "gpt-6.3-astra", Provider: "openai", Family: "gpt", Version: "6.3-astra"},
		{ID: "gpt-5.5", Provider: "openai", Family: "gpt", Version: "5.5"},
		{ID: "gemini-3.5-flash", Provider: "google", Family: "gemini", Version: "3.5-flash"},
		{ID: "gemini-flash-latest", Provider: "google", Family: "gemini", Version: "flash-latest"},
		{ID: "gemini-3.8-flash", Provider: "google", Family: "gemini", Version: "3.8-flash"},
		{ID: "gemini-2.5-pro", Provider: "google", Family: "gemini", Version: "2.5-pro"},
		{ID: "deepseek-v4-pro", Provider: "deepseek", Family: "deepseek", Version: "v4-pro"},
		{ID: "deepseek-v3-pro", Provider: "deepseek", Family: "deepseek", Version: "v3-pro"},
	}
	slices.SortStableFunc(models, compareModels)
	var ids []string
	for _, m := range models {
		ids = append(ids, m.ID)
	}
	assert.Equal(t, []string{
		"claude-haiku-5-5",
		"claude-opus-5-5", "claude-opus-5", "claude-opus-4-10", "claude-opus-4-5", "claude-opus-4-5-20251101",
		"claude-sonnet-4-5",
		"deepseek-v4-pro", "deepseek-v3-pro",
		"gemini-flash-latest", "gemini-3.8-flash", "gemini-3.5-flash",
		"gemini-2.5-pro",
		"gpt-5.6", "gpt-5.5",
		"gpt-6.3-astra",
		"gpt-6.2-sol", "gpt-5.6-sol",
	}, ids)
}

// opusOrder is the catalog's Opus models in the order a menu lists them.
var opusOrder = []string{"claude-opus-5-6", "claude-opus-5-5", "claude-opus-5", "claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6", "claude-opus-4-5", "claude-opus-4-5-20251101"}

// only keeps the ids that start with prefix, in order.
func only(ids []string, prefix string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !strings.HasPrefix(id, prefix) })
}

func TestTheModelsABudgetCanNameAreOrderedByNameThenNewestVersion(t *testing.T) {
	h := newHostedRuns(t, nil)
	status, body := hostedGet(t, h.base, "/api/models", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got ModelsResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	var ids []string
	for _, m := range got.Models {
		ids = append(ids, m.ID)
	}
	assert.Equal(t, opusOrder, only(ids, "claude-opus-"))
	assert.Less(t, slices.Index(ids, "claude-haiku-5-5"), slices.Index(ids, "claude-opus-5-6"), "Haiku before Opus")
	assert.Less(t, slices.Index(ids, "claude-opus-4-5-20251101"), slices.Index(ids, "claude-sonnet-5-6"), "every Opus before Sonnet")
}

func TestTheHostedModelMenuIsOrderedByNameThenNewestVersion(t *testing.T) {
	useModelKeyKeeper(t)
	h := newHostedRuns(t, nil)
	addModelKey(t, modelkeys.Store{DB: h.db}, h.org, "anthropic-api-key", "sk-ant-api03-model-menu-order")
	status, body := hostedGet(t, h.base, "/api/chat/models", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	// The menu names each model as the dashboard's picker reads it.
	var got []struct {
		Runtime struct {
			Model string `json:"model"`
		} `json:"runtime"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	var ids []string
	for _, m := range got {
		ids = append(ids, m.Runtime.Model)
	}
	// The menu offers each family's preferred model; by release date Sonnet 5.5 would come before Opus 5.5.
	assert.Equal(t, []string{"claude-fable-5-2", "claude-haiku-5-5", "claude-opus-5-6", "claude-sonnet-5-6"}, ids)
}
