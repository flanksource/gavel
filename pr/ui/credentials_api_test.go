// Tests /api/credentials/fetch: the credential provider gets an organization's model key only
// with its token, for an active, recent run, asked for by that run's own substrate environment.
package ui

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCredentialFetch(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	keyless := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Keyless')`, keyless, keyless.String()).Error)
	addModelKey(t, modelkeys.Store{DB: db}, org, "anthropic-api-key", modelKeysTestAPIKey)
	run := func(org uuid.UUID, status string, age time.Duration) uuid.UUID {
		id := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, spec, created_at)
			VALUES (?, ?, 'agent', ?, 'substrate', '{"kind":"agent"}', now() - make_interval(secs => ?))`, id, org, status, age.Seconds()).Error)
		return id
	}
	running, queued := run(org, "running", time.Minute), run(org, "queued", 0)
	finished, abandoned := run(org, "succeeded", time.Minute), run(org, "running", 76*time.Minute)
	noKey := run(keyless, "running", time.Minute)
	personal := run(org, "running", time.Minute)
	require.NoError(t, db.Exec(`UPDATE sandbox_runs SET spec = '{"kind":"agent","personalKey":true}' WHERE id = ?`, personal).Error)

	logged := logtest.Capture(t)
	api := &CredentialsAPI{DB: db, Keys: modelkeys.Store{DB: db}, Atespace: "ate-env", RunLifetime: 75 * time.Minute, Token: "provider-token"}
	handler := api.Handler()
	fetch := func(token string, run uuid.UUID, provider, actor string) (int, string) {
		t.Helper()
		body := `{"run":"` + run.String() + `","provider":"` + provider + `","actor":"` + actor + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch", strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	actor := func(run uuid.UUID) string { return sandbox.SubstrateActor("ate-env", run) }

	status, body := fetch("provider-token", running, "anthropic", actor(running))
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"value":"`+modelKeysTestAPIKey+`"}`, body)
	status, body = fetch("provider-token", queued, "anthropic", actor(queued))
	assert.Equal(t, http.StatusOK, status, "a job can call the model before its run is recorded as running: %s", body)

	for name, test := range map[string]struct {
		token, provider, actor string
		run                    uuid.UUID
		status                 int
		want                   string
	}{
		"no token":        {"", "anthropic", actor(running), running, http.StatusUnauthorized, "send the credential provider's token as Authorization: Bearer"},
		"wrong token":     {"other-token", "anthropic", actor(running), running, http.StatusUnauthorized, "not the credential provider's token"},
		"unknown run":     {"provider-token", "anthropic", actor(uuid.Nil), uuid.Nil, http.StatusNotFound, "sandbox run not found"},
		"finished run":    {"provider-token", "anthropic", actor(finished), finished, http.StatusForbidden, "run " + finished.String() + " is succeeded, not active"},
		"abandoned run":   {"provider-token", "anthropic", actor(abandoned), abandoned, http.StatusForbidden, "run " + abandoned.String() + " started over 1h15m0s ago"},
		"another actor":   {"provider-token", "anthropic", actor(queued), running, http.StatusForbidden, "isn't run " + running.String() + "'s environment"},
		"other atespace":  {"provider-token", "anthropic", sandbox.SubstrateActor("other", running), running, http.StatusForbidden, "isn't run " + running.String() + "'s environment"},
		"personal key":    {"provider-token", "anthropic", actor(personal), personal, http.StatusForbidden, "is held to its user's own model key"},
		"no org key":      {"provider-token", "anthropic", actor(noKey), noKey, http.StatusNotFound, "has no anthropic key"},
		"no provider key": {"provider-token", "openai", actor(running), running, http.StatusNotFound, "has no openai key"},
	} {
		status, body := fetch(test.token, test.run, test.provider, test.actor)
		assert.Equal(t, test.status, status, name)
		assert.Contains(t, body, test.want, name)
		assert.NotContains(t, body, "route-test-key", name)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch", strings.NewReader(`{`))
	req.Header.Set("Authorization", "Bearer provider-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "invalid JSON")

	assert.Contains(t, logged.String(), "credential fetch for run "+running.String()+": organization "+org.String()+"'s anthropic key")
	assert.Contains(t, logged.String(), "credential fetch for run "+finished.String()+"'s anthropic key refused: run "+finished.String()+" is succeeded, not active")
	assert.NotContains(t, logged.String(), "route-test-key", "the key is never logged")
}

func TestCredentialFetchGivesARunTheKeyItStartedWith(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	keys := modelkeys.Store{DB: db}
	team, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Team", Kind: "anthropic-api-key", Value: modelKeysTestAPIKey})
	require.NoError(t, err)
	spare, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Spare", Kind: "anthropic-api-key", Value: "sk-ant-api03-route-test-spare-0000"})
	require.NoError(t, err)
	run := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, spec) VALUES (?, ?, 'agent', 'running', 'substrate', '{"kind":"agent"}')`, run, org).Error)
	require.NoError(t, keys.Pin(t.Context(), run, []modelkeys.Summary{team}))
	require.NoError(t, keys.Use(t.Context(), org, spare.ID))

	api := &CredentialsAPI{DB: db, Keys: keys, Atespace: "ate-env", RunLifetime: 75 * time.Minute, Token: "provider-token"}
	req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch",
		strings.NewReader(`{"run":"`+run.String()+`","provider":"anthropic","actor":"`+sandbox.SubstrateActor("ate-env", run)+`"}`))
	req.Header.Set("Authorization", "Bearer provider-token")
	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"value":"`+modelKeysTestAPIKey+`"}`, rec.Body.String(), "the key the run started with, not the one runs use now")
}

func TestCredentialFetchRefusesAnOrganizationWhoseModelBudgetIsUsedUp(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	addModelKey(t, modelkeys.Store{DB: db}, org, "anthropic-api-key", modelKeysTestAPIKey)
	run := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, spec, created_at)
		VALUES (?, ?, 'agent', 'running', 'substrate', '{"kind":"agent"}', now())`, run, org).Error)
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, org).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, created_at)
		VALUES (?, ?, 0, 'claude-sonnet', 'USD', 5000, now())`, uuid.New(), turn).Error)
	api := &CredentialsAPI{DB: db, Keys: modelkeys.Store{DB: db}, Atespace: "ate-env", RunLifetime: 75 * time.Minute, Token: "provider-token", Budgets: &budget.Store{DB: db}}
	var fetchFor func(run uuid.UUID) (int, string)
	fetch := func() (int, string) { return fetchFor(run) }
	fetchFor = func(run uuid.UUID) (int, string) {
		body := `{"run":"` + run.String() + `","provider":"anthropic","actor":"` + sandbox.SubstrateActor("ate-env", run) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer provider-token")
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	status, body := fetch()
	require.Equal(t, http.StatusOK, status, "without a budget the key is handed out: %s", body)

	_, err := budget.Store{DB: db}.Set(t.Context(), org, nil, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now/M"})
	require.NoError(t, err)
	status, body = fetch()
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, "this organization has used 5000 tokens of its 5000 tokens budget")
	assert.NotContains(t, body, modelKeysTestAPIKey)

	user, own := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	personal, err := modelkeys.Store{DB: db}.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-route-test-key-9876")
	require.NoError(t, err)
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, user_id, kind, status, backend, spec, created_at)
		VALUES (?, ?, ?, 'agent', 'running', 'substrate', '{"kind":"agent"}', now())`, own, org, user).Error)
	require.NoError(t, modelkeys.Store{DB: db}.Pin(t.Context(), own, []modelkeys.Summary{personal}))
	status, body = fetchFor(own)
	assert.Equal(t, http.StatusForbidden, status, "the organization's budget counts the calls on Ada's own key too")
	assert.Contains(t, body, "this organization has used 5000 tokens of its 5000 tokens budget")
	assert.NotContains(t, body, "sk-ant-oat01-route-test-key-9876")
}

func TestCredentialFetchRefusesATokenWhoseBudgetIsUsedUp(t *testing.T) {
	useModelKeyKeeper(t)
	db, _, org := openOrgDB(t)
	keys := modelkeys.Store{DB: db}
	team, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Team", Kind: "anthropic-api-key", Value: modelKeysTestAPIKey})
	require.NoError(t, err)
	team, err = keys.SetBudget(t.Context(), org, team.ID, &modelkeys.Budget{Resource: budget.Tokens, Amount: 5000, Window: "now/M"})
	require.NoError(t, err)
	run := func() uuid.UUID {
		id := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, spec) VALUES (?, ?, 'agent', 'running', 'substrate', '{"kind":"agent"}')`, id, org).Error)
		return id
	}
	pinned, unpinned := run(), run()
	require.NoError(t, keys.Pin(t.Context(), pinned, []modelkeys.Summary{team}))
	api := &CredentialsAPI{DB: db, Keys: keys, Atespace: "ate-env", RunLifetime: 75 * time.Minute, Token: "provider-token", Budgets: &budget.Store{DB: db}}
	fetch := func(run uuid.UUID) (int, string) {
		body := `{"run":"` + run.String() + `","provider":"anthropic","actor":"` + sandbox.SubstrateActor("ate-env", run) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer provider-token")
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	status, body := fetch(pinned)
	require.Equal(t, http.StatusOK, status, "its budget has room: %s", body)

	session, turn := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id, run_id) VALUES (?, ?, ?)`, session, org, pinned).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, provider, currency, input_tokens, created_at)
		VALUES (?, ?, 0, 'claude-sonnet', 'anthropic', 'USD', 5000, now())`, uuid.New(), turn).Error)
	for _, run := range []uuid.UUID{pinned, unpinned} {
		status, body = fetch(run)
		assert.Equal(t, http.StatusForbidden, status, body)
		assert.Contains(t, body, `budget used up: this organization's Anthropic LLM token \"Team\" has used 5000 tokens of its 5000 tokens budget since `)
		assert.NotContains(t, body, modelKeysTestAPIKey)
	}
}

func TestCredentialFetchGivesAGitHubRepositorysRunATokenThatOnlyReads(t *testing.T) {
	db, _, org := openOrgDB(t)
	require.NoError(t, db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type) VALUES (2, ?, 'acme', 'Organization')`, org).Error)
	var linked struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id, installation_id) VALUES (?, 'acme/app', 'github', 1, 2) RETURNING id`, org).Scan(&linked).Error)
	pushed := pushedRepo(t, db, org, t.TempDir(), "tool")
	run := func(spec string) uuid.UUID {
		id := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, spec, created_at)
			VALUES (?, ?, 'test', 'running', 'substrate', ?, now())`, id, org, spec).Error)
		return id
	}
	onGitHub := run(`{"kind":"test","repoId":"` + linked.ID.String() + `"}`)
	onGavel := run(`{"kind":"test","repoId":"` + pushed.String() + `"}`)
	repoless := run(`{"kind":"agent"}`)

	logged := logtest.Capture(t)
	var minted []int64
	api := &CredentialsAPI{DB: db, Keys: modelkeys.Store{DB: db}, Atespace: "ate-env", RunLifetime: 75 * time.Minute, Token: "provider-token",
		GitHubToken: func(_ context.Context, installation int64) (string, error) {
			minted = append(minted, installation)
			return "ghs_reads", nil
		}}
	fetch := func(api *CredentialsAPI, run uuid.UUID) (int, string) {
		t.Helper()
		body := `{"run":"` + run.String() + `","provider":"github","actor":"` + sandbox.SubstrateActor("ate-env", run) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/credentials/fetch", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer provider-token")
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	status, body := fetch(api, onGitHub)
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"value":"`+base64.StdEncoding.EncodeToString([]byte("x-access-token:ghs_reads"))+`"}`, body,
		"what git sends GitHub as Authorization: Basic")
	assert.Equal(t, []int64{2}, minted, "from the installation the run's repository is linked through")

	status, body = fetch(api, onGavel)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "repository tool was pushed to gavel, not linked from GitHub, so its runs get no GitHub token")
	status, body = fetch(api, repoless)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "run "+repoless.String()+" runs no repository, so it gets no GitHub token")
	appless := *api
	appless.GitHubToken = nil
	status, body = fetch(&appless, onGitHub)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "this gavel has no GitHub App, so its runs get no GitHub token")

	assert.Contains(t, logged.String(), "credential fetch for run "+onGitHub.String()+": a read-only token of acme/app's GitHub App installation 2")
	assert.NotContains(t, logged.String(), "ghs_reads", "the token is never logged")
}
