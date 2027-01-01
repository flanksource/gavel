// Tests the agent session API end to end, short of substrate itself: an app's user, signed in with an
// access token of the fake Clerk, runs turns whose environment is played by a script in this process
// and whose tools come from a real MCP server standing in for the app's.
package ui

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	gavelapi "github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	agentAppID      = "app"
	agentOtherAppID = "other-app"
	agentMCPToken   = "app-user-token-4242"
	// agentLoginClient is gavel login's own OAuth client.
	agentLoginClient = "cli"
	// agentPublicURL is a development server's, whose apps may be on this machine too.
	agentPublicURL = "http://localhost:9092"
)

// scriptedSandbox plays captain's substrate sandbox and the agent in its environment.
type scriptedSandbox struct {
	run func(ctx context.Context, in promptrun.Input) (promptrun.Result, error)

	mu sync.Mutex
	// handed is all that would reach the environment: the runs' options and specs.
	handed []string
	specs  []api.Spec
}

type scriptedRun struct {
	*scriptedSandbox
	options map[string]any
}

func (r scriptedRun) Kind() api.SandboxKind { return api.SandboxSubstrate }
func (r scriptedRun) Prepare(context.Context, *api.Spec) (*api.SandboxSession, error) {
	return &api.SandboxSession{}, nil
}
func (r scriptedRun) Close() error              { return nil }
func (r scriptedRun) IsolatesWorkspace() bool   { return true }
func (r scriptedRun) ProvidesEgressProxy() bool { return true }
func (r scriptedRun) RunRemote(ctx context.Context, in promptrun.Input, started func(api.Spec) error) (promptrun.Result, error) {
	encoded, err := json.Marshal([]any{r.options, in.Resolved, in.Config.Tools, in.HostData, in.SeedTranscripts})
	if err != nil {
		return promptrun.Result{}, err
	}
	r.mu.Lock()
	r.handed, r.specs = append(r.handed, string(encoded)), append(r.specs, in.Resolved.Spec)
	r.mu.Unlock()
	if err := started(in.Resolved.Spec); err != nil {
		return promptrun.Result{}, err
	}
	return r.run(ctx, in)
}

// agentApp is an app's MCP server, and the bearer tokens it was called with.
type agentApp struct {
	url string
	mu  sync.Mutex
	// refuse, when set, answers every request with 401 and echoes its token.
	refuse  bool
	onList  func()
	headers []string
	calls   []map[string]any
}

func newAgentApp(t *testing.T, tool string) *agentApp {
	t.Helper()
	app := &agentApp{}
	s := server.NewMCPServer("app", "1", server.WithToolCapabilities(false))
	s.AddTool(mcp.NewTool(tool, mcp.WithDescription("List accounts"), mcp.WithString("q")), func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		app.mu.Lock()
		app.calls = append(app.calls, request.GetArguments())
		app.mu.Unlock()
		if request.GetString("q", "") == "bad" {
			return mcp.NewToolResultError("no such account for " + agentMCPToken), nil
		}
		return mcp.NewToolResultText("Cash for " + agentMCPToken), nil
	})
	transport := server.NewStreamableHTTPServer(s, server.WithStateLess(true), server.WithDisableLocalhostProtection(true))
	served := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(strings.NewReader(string(body)))
		app.mu.Lock()
		app.headers = append(app.headers, r.Header.Get("Authorization"))
		refuse, onList := app.refuse, app.onList
		app.mu.Unlock()
		if refuse {
			http.Error(w, "bad token "+r.Header.Get("Authorization"), http.StatusUnauthorized)
			return
		}
		if onList != nil && strings.Contains(string(body), "tools/list") {
			onList()
		}
		transport.ServeHTTP(w, r)
	}))
	t.Cleanup(served.Close)
	app.url = served.URL + "/mcp"
	return app
}

func (a *agentApp) called() ([]string, []map[string]any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.headers...), append([]map[string]any(nil), a.calls...)
}

type agentSessionsFixture struct {
	hostedRuns
	clerk      *clerktest.Server
	url        string
	handler    http.Handler
	auth       *Authenticator
	sandbox    *scriptedSandbox
	app, other *agentApp
	keys       modelkeys.Store
}

func newAgentSessionsFixture(t *testing.T) *agentSessionsFixture {
	t.Helper()
	useModelKeyKeeper(t)
	f := &agentSessionsFixture{sandbox: &scriptedSandbox{}, app: newAgentApp(t, "accounts"), other: newAgentApp(t, "invoices")}
	api.RegisterSandbox(api.SandboxSubstrate, func(config api.SandboxConfig) (api.Sandbox, error) {
		return scriptedRun{f.sandbox, config.Options}, nil
	})
	t.Cleanup(func() { api.RegisterSandbox(api.SandboxSubstrate, substraterun.Substrate) })
	f.hostedRuns = serveHostedRuns(t, map[string]any{"image": "runner"}, func(d *sandbox.Dispatcher) {
		d.Keys = modelkeys.Store{DB: d.DB}
		d.CredentialURI = func(run uuid.UUID, provider string) string {
			return "ate-secret://gavel/beta/" + run.String() + "/" + provider
		}
	})
	f.keys = modelkeys.Store{DB: f.db}
	f.clerk = clerktest.New(t, agentLoginClient, clerktest.User{ID: "user_ada", Name: "Ada Lovelace", Email: "ada@example.com", OrgID: f.org.String(), OrgSlug: "alpha", OrgRole: "org:member"})
	f.clerk.Memberships = []clerktest.Membership{{OrgID: f.org.String(), OrgSlug: "alpha", OrgName: "Alpha", Role: "org:member"}}
	require.NoError(t, f.db.Exec(`UPDATE orgs SET issuer = ? WHERE id = ?`, f.clerk.URL, f.org).Error)
	require.NoError(t, f.db.Exec(`UPDATE users SET issuer = ?`, f.clerk.URL).Error)
	backend := gavelapi.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: f.clerk.BackendClient()}
	jwks := gavelapi.NewJWKSCache(f.clerk.URL+"/.well-known/jwks.json", f.clerk.Client(), 10*time.Minute)
	auth := &Authenticator{
		Session:   gavelapi.SessionVerifier{Issuer: f.clerk.URL, AuthorizedParties: []string{agentPublicURL}, JWKS: jwks},
		Access:    gavelapi.NewAccessTokenVerifier(f.clerk.URL, agentLoginClient, jwks, backend, 10*time.Minute),
		Members:   gavelapi.NewMembers(f.db, backend, f.clerk.URL, 5*time.Minute),
		PublicURL: agentPublicURL,
	}
	mux := http.NewServeMux()
	(&AgentSessions{Auth: auth, Enabled: true, LoginClient: agentLoginClient, Issuer: f.clerk.URL, DB: f.db, Dashboard: f.server.Handler()}).Register(mux)
	mux.Handle("/", auth.Middleware(f.server.Handler(), http.NotFoundHandler()))
	served := httptest.NewServer(mux)
	f.handler = mux
	t.Cleanup(served.Close)
	f.url, f.auth = served.URL, auth
	return f
}

// tokenOf is an access token issued to client for ada.
func (f *agentSessionsFixture) tokenOf(client string) string { return f.tokenFor("user_ada", client) }

func (f *agentSessionsFixture) tokenFor(user, client string) string {
	now := time.Now()
	return f.clerk.SignWithType("at+jwt", jwt.MapClaims{"sub": user, "iss": f.clerk.URL, "client_id": client, "jti": uuid.NewString(), "exp": now.Add(time.Hour).Unix(), "iat": now.Unix()})
}

type agentTestRequest struct {
	method, path, body string
}

func (f *agentSessionsFixture) request(t *testing.T, ctx context.Context, token string, input agentTestRequest) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, input.method, f.url+input.path, strings.NewReader(input.body))
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func (f *agentSessionsFixture) call(t *testing.T, token string, input agentTestRequest) (int, string) {
	t.Helper()
	resp := f.request(t, t.Context(), token, input)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(data)
}

func (f *agentSessionsFixture) turnBody(changes map[string]any) string {
	body := map[string]any{"prompt": "What is in cash?", "mcpToken": agentMCPToken}
	for name, value := range changes {
		body[name] = value
	}
	encoded, _ := json.Marshal(body)
	return string(encoded)
}

// turn runs a turn as ada through client, and returns its events.
func (f *agentSessionsFixture) turn(t *testing.T, client string, changes map[string]any) []agentEvent {
	t.Helper()
	resp := f.request(t, t.Context(), f.tokenOf(client), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(changes)})
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(data))
	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	var events []agentEvent
	for _, block := range strings.Split(strings.TrimSpace(string(data)), "\n\n") {
		if raw, ok := strings.CutPrefix(block, "data: "); ok {
			var event agentEvent
			require.NoError(t, json.Unmarshal([]byte(raw), &event), raw)
			events = append(events, event)
		}
	}
	return events
}

func (f *agentSessionsFixture) givePersonalKey(t *testing.T) modelkeys.Summary {
	t.Helper()
	key, err := f.keys.SetPersonal(t.Context(), f.ada, "claude-code-oauth-token", "sk-ant-oat01-agent-session-9876")
	require.NoError(t, err)
	return key
}

// answers is a turn that calls the app's tools and answers, in agent session sandboxSessionID.
func answers(ctx context.Context, in promptrun.Input) (promptrun.Result, error) {
	emit := func(event api.Event) { in.OnEvent(1, event) }
	emit(api.Event{Kind: api.EventTurnStart})
	emit(api.Event{Kind: api.EventSystem, Tool: "SessionInit", SessionID: sandboxSessionID, Model: "claude-sonnet-5", Input: map[string]any{"tools": []any{"Read"}}})
	for id, query := range map[string]string{"call-1": "cash", "call-2": "bad"} {
		for _, tool := range in.Config.Tools {
			emit(api.Event{Kind: api.EventToolUse, Tool: "mcp__captain__" + tool.Name, ToolCallID: id, Input: map[string]any{"q": query}})
			output, err := tool.Handler(ctx, map[string]any{"q": query})
			if err != nil {
				output = err.Error()
			}
			emit(api.Event{Kind: api.EventToolResult, ToolCallID: id, Text: output.(string), Success: err == nil})
		}
	}
	emit(api.Event{Kind: api.EventText, Text: "Cash is 42."})
	emit(api.Event{Kind: api.EventResult, Success: true, CostUSD: 0.25, Usage: &api.Usage{InputTokens: 10, OutputTokens: 5}, Input: map[string]any{"result": "Cash is 42."}})
	in.OnTranscript("claude", "-workspace-src/"+sandboxSessionID+".jsonl", []byte(sandboxTranscript))
	return promptrun.Result{Passed: true, SessionID: sandboxSessionID, Response: &api.Response{Text: "Cash is 42."}}, nil
}

func TestAgentTurnsAreCheckedBeforeTheyRun(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	addModelKey(t, f.keys, f.org, "anthropic-api-key", modelKeysTestAPIKey)
	refused := func(name, body string, wantStatus int, wantCode string) {
		t.Helper()
		status, answer := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: body})
		assert.Equal(t, wantStatus, status, "%s: %s", name, answer)
		assert.Contains(t, answer, `"error":"`+wantCode+`"`, name)
		assert.NotContains(t, answer, agentMCPToken, name)
	}
	refused("on the organization's key", f.turnBody(nil), http.StatusConflict, "no_personal_key")
	f.givePersonalKey(t)
	for name, changes := range map[string]map[string]any{
		"a workspace": {"workspace": f.workspace}, "no prompt": {"prompt": " "}, "no token": {"mcpToken": ""},
		"a token with a newline": {"mcpToken": "a\nb"}, "a spec": {"spec": map[string]any{}}, "an MCP URL": {"mcpUrl": "https://evil.example"},
		"a negative cost": {"maxCostUsd": -1}, "another provider's model": {"model": "gpt-5"},
	} {
		refused(name, f.turnBody(changes), http.StatusBadRequest, "invalid_request")
	}
	refused("two values", f.turnBody(nil)+"{}", http.StatusBadRequest, "invalid_request")
	refused("too large", f.turnBody(map[string]any{"prompt": strings.Repeat("x", 1<<20)}), http.StatusRequestEntityTooLarge, "request_too_large")
	refused("an unknown model", f.turnBody(map[string]any{"model": "claude-none"}), http.StatusBadRequest, "model_unavailable")
	refused("an unknown session", f.turnBody(map[string]any{"sessionId": sandboxSessionID}), http.StatusNotFound, "unknown_session")

	logged := logtest.Capture(t)
	f.app.refuse = true
	refused("an MCP server that refuses the token", f.turnBody(nil), http.StatusBadGateway, "mcp_unavailable")
	assert.NotContains(t, logged.String(), agentMCPToken)
	var runs int64
	require.NoError(t, f.db.Raw(`SELECT (SELECT count(*) FROM sandbox_runs) + (SELECT count(*) FROM captain_prompt_runs)`).Scan(&runs).Error)
	assert.Zero(t, runs)
}

func TestAgentTurnStreamsTheAgentAndItsAppsTools(t *testing.T) {
	logged := logtest.Capture(t)
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	resp := f.request(t, t.Context(), f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(map[string]any{"system": "You keep the books.", "maxCostUsd": 2})})
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	stream := string(raw)

	assert.True(t, strings.HasPrefix(stream, `data: {"kind":"system","text":"Starting a sandbox"}`+"\n\n"), stream)
	assert.Contains(t, stream, `data: {"kind":"system","sessionId":"`+sandboxSessionID+`","model":"claude-sonnet-5"}`)
	assert.Contains(t, stream, `"kind":"tool_use","tool":"accounts","input":{"q":"cash"},"toolCallId":"call-1"`)
	assert.Contains(t, stream, `{"kind":"tool_result","text":"Cash for [redacted]","toolCallId":"call-1","success":true}`)
	assert.Contains(t, stream, `{"kind":"tool_result","text":"no such account for [redacted]","toolCallId":"call-2"}`)
	assert.True(t, strings.HasSuffix(stream, `data: {"kind":"result","success":true,"sessionId":"`+sandboxSessionID+`","usage":{"inputTokens":10,"outputTokens":5},"costUsd":0.25}`+"\n\n"), stream)
	assert.NotContains(t, stream, "turn_start")

	headers, calls := f.app.called()
	for _, header := range headers {
		assert.Equal(t, "Bearer "+agentMCPToken, header)
	}
	assert.ElementsMatch(t, []map[string]any{{"q": "cash"}, {"q": "bad"}}, calls)

	spec := f.sandbox.specs[0]
	assert.Equal(t, api.AccessReadOnly, spec.Permissions.Access)
	assert.Equal(t, 2.0, spec.Budget.Cost)
	assert.Equal(t, "You keep the books.", spec.Prompt.System)
	var run struct{ State, Origin, Initiator, Client, Workspace, Personal, Step string }
	require.NoError(t, f.db.Raw(`SELECT run.state, run.origin, run.metadata->>'initiator' AS initiator, run.metadata->>'clientId' AS client, run.metadata->>'workspace' AS workspace,
		job.spec->>'personalKey' AS personal, job.spec->>'step' AS step
		FROM captain_prompt_runs run JOIN sandbox_runs job ON job.id = run.id`).Scan(&run).Error)
	assert.Equal(t, []string{"succeeded", "gavel.agent-session", f.ada.String(), agentAppID, f.workspace, "true", "agent-session"},
		[]string{run.State, run.Origin, run.Initiator, run.Client, run.Workspace, run.Personal, run.Step})
	f.assertNowhere(t, logged.String()+stream, agentMCPToken)
	f.assertNowhere(t, "", f.app.url, "agent_links")
}

// assertNowhere checks that secret is in none of what serve stores of runs or hands their
// environment, nor in also. The tables in except may hold it.
func (f *agentSessionsFixture) assertNowhere(t *testing.T, also, secret string, except ...string) {
	t.Helper()
	settleRuns(t, f.db)
	assert.NotContains(t, also, secret)
	assert.NotContains(t, strings.Join(f.sandbox.handed, "\n"), secret, "the sandbox")
	var tables []string
	require.NoError(t, f.db.Raw(`SELECT quote_ident(tablename) FROM pg_tables WHERE schemaname = 'public'`).Scan(&tables).Error)
	require.Contains(t, tables, "captain_prompt_runs")
	for _, table := range tables {
		if slices.Contains(except, table) {
			continue
		}
		var found int64
		require.NoError(t, f.db.Raw(`SELECT count(*) FROM `+table+` AS row_of_table WHERE position(? IN row_to_json(row_of_table)::text) > 0`, secret).Scan(&found).Error, table)
		assert.Zero(t, found, "table %s", table)
	}
	require.NoError(t, filepath.WalkDir(f.dataDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		assert.NotContains(t, string(data), secret, path)
		return err
	}))
}

func TestAgentTurnsGetOnlyTheirOwnAppsTools(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.link(t, agentOtherAppID, f.other)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	events := f.turn(t, agentOtherAppID, nil)
	assert.Contains(t, events, agentEvent{Kind: api.EventToolUse, Tool: "invoices", ToolCallID: "call-1", Input: map[string]any{"q": "cash"}})
	headers, _ := f.app.called()
	assert.Empty(t, headers, "the other app's server is never reached")
}

func TestAgentTurnsResumeOnlyTheirOwnSessions(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	f.link(t, agentOtherAppID, f.other)
	f.turn(t, agentAppID, nil)
	resume := map[string]any{"sessionId": sandboxSessionID}
	status, body := f.call(t, f.tokenOf(agentOtherAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(resume)})
	assert.Equal(t, http.StatusNotFound, status, "another app's token: %s", body)
	for _, field := range []string{"initiator", "orgId", "clientId", "workspace"} {
		var was string
		require.NoError(t, f.db.Raw(`SELECT metadata->>? FROM captain_prompt_runs`, field).Scan(&was).Error)
		set := func(value string) {
			require.NoError(t, f.db.Exec(`UPDATE captain_prompt_runs SET metadata = metadata || jsonb_build_object(?::text, ?::text)`, field, value).Error)
		}
		set("someone else's")
		status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(resume)})
		assert.Equal(t, http.StatusNotFound, status, "%s: %s", field, body)
		assert.Contains(t, body, `"error":"unknown_session"`, field)
		set(was)
	}

	events := f.turn(t, agentAppID, resume)
	assert.Equal(t, api.EventResult, events[len(events)-1].Kind, "%+v", events)
	require.Len(t, f.sandbox.specs, 2)
	assert.Equal(t, sandboxSessionID, f.sandbox.specs[1].SessionID)
	assert.Contains(t, f.sandbox.handed[1], "-workspace-src/"+sandboxSessionID+".jsonl", "the environment starts with the session's transcript")

	require.NoError(t, safefs.SafeRemove(TranscriptsDir(f.dataDir), safefs.RemoveContext{AllowedRoot: f.dataDir}))
	status, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(resume)})
	assert.Equal(t, http.StatusConflict, status, body)
	assert.Contains(t, body, `"error":"session_expired"`)
}

func TestAgentTurnsResumeOnlySessionsOfTheirApproval(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	f.turn(t, agentAppID, nil)
	status, body := f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
	require.Equal(t, http.StatusNoContent, status, body)
	f.link(t, agentAppID, f.app)
	status, body = f.refusedTurn(t, map[string]any{"sessionId": sandboxSessionID})
	assert.Equal(t, http.StatusNotFound, status, body)
	assert.Contains(t, body, `"error":"unknown_session"`)
	assert.Len(t, f.sandbox.specs, 1, "nothing of the earlier approval ran again")
}

func TestAgentTurnNeverMovesToTheOrganizationsKey(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	addModelKey(t, f.keys, f.org, "anthropic-api-key", modelKeysTestAPIKey)
	key := f.givePersonalKey(t)
	var once sync.Once
	f.app.onList = func() {
		once.Do(func() { assert.NoError(t, f.keys.DeletePersonal(context.Background(), f.ada, key.ID)) })
	}
	f.sandbox.run = answers
	events := f.turn(t, agentAppID, nil)
	assert.Equal(t, []agentEvent{{Kind: api.EventSystem, Text: "Starting a sandbox"},
		{Kind: api.EventError, Error: "The agent could not start: you no longer have a model key of your own in your Gavel profile."}}, events)
	assert.Empty(t, f.sandbox.specs, "nothing ran")
	var used int64
	require.NoError(t, f.db.Raw(`SELECT count(*) FROM sandbox_run_model_keys`).Scan(&used).Error)
	assert.Zero(t, used)
}

func TestAgentTurnEndsWithOneTerminalEvent(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	secret := errors.New("dial env.internal:443: refused")
	for name, test := range map[string]struct {
		events []api.Event
		err    error
		want   agentEvent
	}{
		"fails without one":    {nil, secret, agentEvent{Kind: api.EventError, Error: "Gavel could not start the agent. Try again or ask an admin to check the sandbox configuration."}},
		"fails after text":     {[]api.Event{{Kind: api.EventText, Text: "hi"}}, secret, agentEvent{Kind: api.EventError, Error: "The agent started but failed to finish. Try again."}},
		"settlement fails":     {[]api.Event{{Kind: api.EventResult, Success: true, Text: "answer"}}, errors.New("settlement failed"), agentEvent{Kind: api.EventError, Text: "answer", Error: "The agent started but failed to finish. Try again."}},
		"branch discard fails": {[]api.Event{{Kind: api.EventResult, Success: true, Text: "reply"}}, errors.New("discard branch failed"), agentEvent{Kind: api.EventError, Text: "reply", Error: "The agent started but failed to finish. Try again."}},
		"says nothing":         {nil, nil, agentEvent{Kind: api.EventError, Error: "The agent finished without an answer. Try again."}},
		"interrupted":          {[]api.Event{{Kind: api.EventInterrupted, Reason: "max turns"}}, secret, agentEvent{Kind: api.EventInterrupted, Reason: "max turns"}},
		"several results": {[]api.Event{{Kind: api.EventResult}, {Kind: api.EventText, Text: "more"}, {Kind: api.EventResult, Success: true, SessionID: "s-1"}}, nil,
			agentEvent{Kind: api.EventResult, Success: true, SessionID: "s-1"}},
	} {
		f.sandbox.run = func(_ context.Context, in promptrun.Input) (promptrun.Result, error) {
			for _, event := range test.events {
				in.OnEvent(1, event)
			}
			return promptrun.Result{Passed: test.err == nil}, test.err
		}
		events := f.turn(t, agentAppID, nil)
		terminal := 0
		for _, event := range events {
			if event.Kind == api.EventResult || event.Kind == api.EventError || event.Kind == api.EventInterrupted {
				terminal++
			}
		}
		assert.Equal(t, 1, terminal, "%s: %+v", name, events)
		assert.Equal(t, test.want, events[len(events)-1], name)
	}
}

func TestAgentTurnStopsWhenItsClientLeaves(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	cleaned := make(chan struct{})
	f.sandbox.run = func(ctx context.Context, in promptrun.Input) (promptrun.Result, error) {
		defer close(cleaned)
		in.OnEvent(1, api.Event{Kind: api.EventSystem, SessionID: sandboxSessionID})
		in.OnEvent(1, api.Event{Kind: api.EventText, Text: "working"})
		<-ctx.Done()
		return promptrun.Result{}, ctx.Err()
	}
	ctx, leave := context.WithCancel(t.Context())
	resp := f.request(t, ctx, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	defer resp.Body.Close()
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() && !strings.Contains(lines.Text(), "working") {
	}
	require.NoError(t, lines.Err(), "events arrive while the run works")

	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(map[string]any{"sessionId": sandboxSessionID})})
	assert.Equal(t, http.StatusConflict, status, "its transcript isn't kept yet: %s", body)
	assert.Contains(t, body, `"error":"session_busy"`)

	leave()
	f.requireCancelled(t, cleaned)
}

type failingAgentFlusher struct{ *httptest.ResponseRecorder }

func (w failingAgentFlusher) FlushError() error {
	if strings.Contains(w.Body.String(), "working") {
		return io.ErrClosedPipe
	}
	return nil
}

func TestAgentTurnStopsWhenFlushFails(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.givePersonalKey(t)
	cleaned := make(chan struct{})
	f.sandbox.run = func(ctx context.Context, in promptrun.Input) (promptrun.Result, error) {
		defer close(cleaned)
		in.OnEvent(1, api.Event{Kind: api.EventText, Text: "working"})
		<-ctx.Done()
		return promptrun.Result{}, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, agentTurnRoute, strings.NewReader(f.turnBody(nil)))
	req.Header.Set("Authorization", "Bearer "+f.tokenOf(agentAppID))
	w := failingAgentFlusher{httptest.NewRecorder()}
	f.handler.ServeHTTP(w, req)
	require.Contains(t, w.Body.String(), "working")
	require.NoError(t, ctx.Err(), "flush failure must stop the run before the request ends")
	f.requireCancelled(t, cleaned)
}

func (f *agentSessionsFixture) requireCancelled(t *testing.T, cleaned <-chan struct{}) {
	t.Helper()
	select {
	case <-cleaned:
	case <-time.After(30 * time.Second):
		t.Fatal("the run was not stopped")
	}
	var states struct{ Run, Job string }
	require.Eventually(t, func() bool {
		require.NoError(t, f.db.Raw(`SELECT run.state AS run, job.status AS job FROM captain_prompt_runs run JOIN sandbox_runs job ON job.id = run.id`).Scan(&states).Error)
		return states.Run == "cancelled" && states.Job == "cancelled"
	}, 30*time.Second, 50*time.Millisecond, "%+v", &states)
}

func TestAgentTurnModelIsClaudes(t *testing.T) {
	for name, test := range map[string]struct {
		asked      string
		configured api.Model
		want       string
	}{
		"asked":                       {"claude-opus-5", api.Model{Name: "claude-sonnet-5"}, "claude-opus-5"},
		"the repository's":            {"", api.Model{Name: "claude-sonnet-5", Fallbacks: api.ModelList{{Name: "gpt-5"}}}, "claude-sonnet-5"},
		"not another provider's":      {"", api.Model{Name: "gpt-5"}, "claude"},
		"not OpenRouter's":            {"", api.Model{Name: "openrouter/anthropic/claude-sonnet-5"}, "claude"},
		"the default without a model": {"", api.Model{}, "claude"},
	} {
		got, err := agentTurnModel(test.asked, test.configured)
		require.NoError(t, err, name)
		assert.Equal(t, api.Model{Name: test.want, Mode: api.ModeAgent}, got, name)
	}
}
