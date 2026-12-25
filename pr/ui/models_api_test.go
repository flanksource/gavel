// Tests /api/models: the models a budget can name, captain's catalog and those the organization
// called, and which of them a model pattern matches.
package ui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMembersSeeTheModelsABudgetCanName(t *testing.T) {
	h := newHostedRuns(t, nil)
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, h.db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, h.db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, h.org).Error)
	require.NoError(t, h.db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	for i, model := range []string{"claude-sonnet-5", "acme/fine-tune"} {
		require.NoError(t, h.db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, created_at)
			VALUES (?, ?, ?, ?, 'USD', 1, now())`, uuid.New(), turn, i, model).Error)
	}

	status, body := hostedGet(t, h.base, "/api/models", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got ModelsResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	byID := map[string]ModelChoice{}
	for _, model := range got.Models {
		byID[model.ID] = model
	}
	assert.Equal(t, ModelChoice{ID: "claude-opus-5-5", Label: "Claude Opus 5.5", Provider: "anthropic",
		Efforts: []string{"low", "medium", "high", "xhigh", "max"}}, byID["claude-opus-5-5"], "captain's catalog, with the efforts the model takes")
	assert.Empty(t, byID["claude-opus-4-6"].Efforts, "captain lists none for it")
	assert.Equal(t, []string{"sol"}, byID["gpt-6.2-sol"].Aliases)
	assert.True(t, byID["claude-sonnet-5"].Used, "a catalog model the organization called")
	assert.Equal(t, ModelChoice{ID: "acme/fine-tune", Used: true}, byID["acme/fine-tune"], "a model the organization called that captain doesn't know")
	assert.Nil(t, got.Matches, "no pattern, no preview")
}

func TestAModelPatternPreviewsTheModelsItMatches(t *testing.T) {
	h := newHostedRuns(t, nil)

	status, body := hostedGet(t, h.base, "/api/models?pattern="+url.QueryEscape("CLAUDE-OPUS-5*"), h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got ModelsResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, []string{"claude-opus-5", "claude-opus-5-5", "claude-opus-5-6"}, got.Matches, "matched whatever the case")

	status, body = hostedGet(t, h.base, "/api/models?pattern=claude-opus-5", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	got = ModelsResponse{}
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, []string{"claude-opus-5"}, got.Matches, "without * only that model")

	status, body = hostedGet(t, h.base, "/api/models?pattern=nothing-like-it", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	got = ModelsResponse{}
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, []string{}, got.Matches, "a pattern matching none says so")
}
