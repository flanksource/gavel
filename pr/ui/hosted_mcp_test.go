// Tests the hosted MCP endpoint end to end: a client signs in with an access token of the fake
// Clerk, starts sandbox runs of a pushed repository and follows them to their failures.
package ui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mcpClientID = "claude"

type mcpFixture struct {
	hostedRuns
	clerk *clerktest.Server
	url   string
}

func newMCPFixture(t *testing.T, clients ...string) mcpFixture {
	t.Helper()
	h := newHostedRuns(t, nil)
	clerk := clerktest.New(t, mcpClientID, clerktest.User{ID: "user_ada", Name: "Ada Lovelace", Email: "ada@example.com", OrgID: h.org.String(), OrgSlug: "alpha", OrgRole: "org:member"})
	clerk.Memberships = []clerktest.Membership{{OrgID: h.org.String(), OrgSlug: "alpha", OrgName: "Alpha", Role: "org:member"}}
	require.NoError(t, h.db.Exec(`UPDATE orgs SET issuer = ? WHERE id = ?`, clerk.URL, h.org).Error)
	require.NoError(t, h.db.Exec(`UPDATE users SET issuer = ?`, clerk.URL).Error)
	backend := api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}
	jwks := api.NewJWKSCache(clerk.URL+"/.well-known/jwks.json", clerk.Client(), 10*time.Minute)
	auth := &Authenticator{
		Session:   api.SessionVerifier{Issuer: clerk.URL, AuthorizedParties: []string{authPublicURL}, JWKS: jwks},
		Access:    api.NewAccessTokenVerifier(clerk.URL, "cli", jwks, backend, 10*time.Minute),
		Members:   api.NewMembers(h.db, backend, clerk.URL, 5*time.Minute),
		PublicURL: authPublicURL,
	}
	mux := http.NewServeMux()
	(&MCP{Auth: auth, Clients: clients, Issuer: clerk.URL, Dashboard: h.server.Handler(), Poll: 20 * time.Millisecond}).Register(mux)
	mux.Handle("/", auth.Middleware(h.server.Handler(), http.NotFoundHandler()))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return mcpFixture{hostedRuns: h, clerk: clerk, url: server.URL}
}

func (f mcpFixture) token() string { return f.clerk.AccessToken(time.Now().Add(time.Hour)) }

func (f mcpFixture) post(t *testing.T, path, token, body string, header ...string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, f.url+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, string(data)
}

// tool calls a tool and returns its text, and whether it is an error.
func (f mcpFixture) tool(t *testing.T, name string, arguments map[string]any) (string, bool) {
	t.Helper()
	request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": arguments}})
	require.NoError(t, err)
	resp, body := f.post(t, MCPPath, f.token(), string(request))
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	var answer struct {
		Result struct {
			IsError bool
			Content []struct{ Text string }
		}
	}
	require.NoError(t, json.Unmarshal([]byte(body), &answer), body)
	require.Len(t, answer.Result.Content, 1, body)
	return answer.Result.Content[0].Text, answer.Result.IsError
}

func (f mcpFixture) decoded(t *testing.T, name string, arguments map[string]any, into any) {
	t.Helper()
	text, failed := f.tool(t, name, arguments)
	require.False(t, failed, text)
	require.NoError(t, json.Unmarshal([]byte(text), into), text)
}

const mcpInitialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`

func TestHostedMCPAsksForAnAccessTokenOfItsClients(t *testing.T) {
	f := newMCPFixture(t, mcpClientID)
	challenge := `Bearer resource_metadata="` + authPublicURL + `/.well-known/oauth-protected-resource/mcp"`

	resp, body := f.post(t, MCPPath, "", mcpInitialize)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, body)
	assert.Equal(t, challenge, resp.Header.Get("WWW-Authenticate"))
	resp, _ = f.post(t, MCPPath+"/alpha", "", mcpInitialize)
	assert.Equal(t, strings.Replace(challenge, "/mcp", "/mcp/alpha", 1), resp.Header.Get("WWW-Authenticate"))

	metadata, err := http.Get(f.url + "/.well-known/oauth-protected-resource/mcp/alpha")
	require.NoError(t, err)
	defer metadata.Body.Close()
	var described map[string]any
	require.NoError(t, json.NewDecoder(metadata.Body).Decode(&described))
	assert.Equal(t, authPublicURL+"/mcp/alpha", described["resource"])
	assert.Equal(t, []any{f.clerk.URL}, described["authorization_servers"])

	now := time.Now()
	other := f.clerk.SignWithType("at+jwt", jwt.MapClaims{"sub": "user_ada", "iss": f.clerk.URL, "client_id": "someone-else", "jti": "x", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix()})
	revoked := f.token()
	f.clerk.RevokeAccessToken(revoked)
	for name, token := range map[string]string{"another client's": other, "a revoked": revoked, "an expired": f.clerk.AccessToken(now.Add(-time.Hour)), "a browser session's": f.clerk.SessionToken(authPublicURL, now.Add(time.Hour))} {
		resp, body := f.post(t, MCPPath, token, mcpInitialize)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "%s token: %s", name, body)
		assert.Contains(t, resp.Header.Get("WWW-Authenticate"), `error="invalid_token"`, name)
	}

	resp, body = f.post(t, MCPPath, f.token(), mcpInitialize, "Origin", "https://elsewhere.example")
	assert.Equal(t, http.StatusForbidden, resp.StatusCode, body)
	resp, body = f.post(t, MCPPath+"/beta", f.token(), mcpInitialize)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode, "not a member of beta: %s", body)

	resp, body = f.post(t, MCPPath+"/alpha", f.token(), mcpInitialize)
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	assert.Contains(t, body, `"name":"gavel"`)
	resp, body = f.post(t, MCPPath, f.token(), `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	var listed struct {
		Result struct{ Tools []struct{ Name string } }
	}
	require.NoError(t, json.Unmarshal([]byte(body), &listed))
	var names []string
	for _, tool := range listed.Result.Tools {
		names = append(names, tool.Name)
	}
	assert.ElementsMatch(t, []string{"projects", "branches", "test", "lint", "verify", "run_status", "run_log"}, names)

	req, err := http.NewRequest(http.MethodGet, f.url+"/api/projects", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+f.token())
	rest, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer rest.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, rest.StatusCode, "an MCP client's token opens nothing but MCP")
}

func TestHostedMCPVerifiesARef(t *testing.T) {
	f := newMCPFixture(t, api.AnyClient)
	repo := uuid.MustParse(strings.TrimPrefix(f.workspace, "repo:"))
	sha := pushFiles(t, f.executor.bareDir(repo), "feat/matrix", map[string]string{".gavel.yaml": matrixConfig})

	var projects struct{ Projects []string }
	f.decoded(t, "projects", nil, &projects)
	assert.Equal(t, []string{"app"}, projects.Projects)
	var branches struct{ Names []string }
	f.decoded(t, "branches", map[string]any{"project": "app"}, &branches)
	assert.Equal(t, []string{"feat/matrix", "main"}, branches.Names)

	var started mcpStarted
	f.decoded(t, "verify", map[string]any{"project": "app", "ref": "feat/matrix"}, &started)
	require.Len(t, started.Runs, 5)
	assert.Equal(t, authPublicURL+"/runs/"+started.Runs[0].RunID, started.Runs[0].Href)
	var status mcpStatus
	f.decoded(t, "run_status", map[string]any{"group": started.Group, "wait_seconds": 30}, &status)
	require.True(t, status.Done)
	assert.True(t, *status.Passed)
	require.Len(t, status.Runs, 5)
	assert.Equal(t, "DB=postgres,partition=unit", status.Runs[0].Cell)
	assert.Equal(t, sha, status.Runs[0].SHA)
	assert.Equal(t, "lint", status.Runs[4].Kind)

	var single mcpStarted
	f.decoded(t, "test", map[string]any{"project": "app", "ref": "main"}, &single)
	require.Len(t, single.Runs, 1)
	assert.Empty(t, single.Group)
	f.decoded(t, "run_status", map[string]any{"runs": []string{single.Runs[0].RunID}, "wait_seconds": 30}, &status)
	assert.True(t, status.Done)

	for name, c := range map[string]struct {
		tool      string
		arguments map[string]any
		message   string
	}{
		"an unknown ref":     {"test", map[string]any{"project": "app", "ref": "nope"}, `unknown ref "nope"`},
		"no ref":             {"test", map[string]any{"project": "app"}, `"ref"`},
		"an unknown project": {"lint", map[string]any{"project": "elsewhere", "ref": "main"}, "is not one of this organization's repositories"},
		"unknown runs":       {"run_status", map[string]any{"group": uuid.NewString()}, "no such runs"},
		"a run among others": {"run_status", map[string]any{"runs": []string{single.Runs[0].RunID, uuid.Nil.String()}}, "no run " + uuid.Nil.String()},
		"no run ID":          {"run_status", map[string]any{"runs": []string{"latest"}}, "is not a run ID"},
		"no runs":            {"run_status", nil, "give either the group or the runs"},
		"a path for a run":   {"run_log", map[string]any{"run": "../me"}, "is not a run ID"},
	} {
		text, failed := f.tool(t, c.tool, c.arguments)
		assert.True(t, failed, name)
		assert.Contains(t, text, c.message, name)
	}
}

func TestSnapshotFailuresTellWhatToFix(t *testing.T) {
	long := strings.Repeat("x", 2*mcpMaxMessage) + "the reason"
	failures := snapshotFailures(testui.Snapshot{Tests: []parsers.Test{{Name: "pkg", Failed: true, Children: []parsers.Test{
		{Name: "TestGood", Passed: true},
		{Name: "TestBad", Suite: []string{"Suite"}, Failed: true, File: "a_test.go", Line: 7, Message: long},
		{Name: "TestSlow", TimedOut: true, Stdout: "still running"},
	}}, {Name: "each", Failed: true, Message: "its own error", Children: []parsers.Test{{Name: "item", Passed: true}}}}})
	require.Len(t, failures, 3)
	assert.Equal(t, mcpFailure{Name: "each", Message: "its own error"}, failures[2])
	assert.Equal(t, "Suite > TestBad", failures[0].Name)
	assert.Equal(t, 7, failures[0].Line)
	assert.True(t, strings.HasSuffix(failures[0].Message, "the reason"))
	assert.LessOrEqual(t, len(failures[0].Message), mcpMaxMessage+len("…"))
	assert.Equal(t, mcpFailure{Name: "TestSlow", Message: "still running"}, failures[1])
}

func TestSnapshotFailuresLeaveOutWarnings(t *testing.T) {
	message := func(text string) *string { return &text }
	failures := snapshotFailures(testui.Snapshot{Lint: []*linters.LinterResult{{Linter: "ruff", Violations: []models.Violation{
		{File: "a.py", Severity: models.SeverityWarning, Message: message("a warning")},
		{File: "a.py", Severity: models.SeverityInfo, Message: message("a note")},
		{File: "a.py", Line: 3, Severity: models.SeverityError, Message: message("an error")},
		{File: "b.py", Message: message("no severity")},
	}}}})
	assert.Equal(t, []mcpFailure{{Name: "ruff", File: "a.py", Line: 3, Message: "an error"}, {Name: "ruff", File: "b.py", Message: "no severity"}}, failures)
}

func TestHostedMCPReadsOnlyTheEndOfALog(t *testing.T) {
	read := func(log string, lines int) []string {
		t.Helper()
		m := &MCP{Dashboard: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.Copy(w, strings.NewReader(log)) })}
		text, err := m.runLog(t.Context(), mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: map[string]any{"run": uuid.NewString(), "lines": lines}}})
		require.NoError(t, err)
		return strings.Split(text.(string), "\n")
	}
	assert.Equal(t, []string{"one", "two"}, read("one\ntwo\n", 5))
	single := read(strings.Repeat("a", mcpMaxLogBytes+1), 5)
	require.Len(t, single, 2)
	assert.Equal(t, "(beginning of line truncated)", single[0])
	assert.Equal(t, []string{"(1 earlier lines left out)", "two"}, read("one\ntwo\n", 1))
	assert.Equal(t, []string{"(400000 earlier lines left out)", "last"}, read(strings.Repeat("line\n", 400_000)+"last\n", 1))

	long := read("first\n"+strings.Repeat("é", mcpMaxLogBytes)+"end\n", 5)
	require.Len(t, long, 2)
	assert.Equal(t, "(1 earlier lines left out)", long[0])
	assert.True(t, strings.HasSuffix(long[1], "éend"))
	assert.LessOrEqual(t, len(long[1]), mcpMaxLogBytes)

	response := &bufferedResponse{header: http.Header{}, tail: 10}
	for range 100 {
		_, err := response.Write([]byte("four"))
		require.NoError(t, err)
		assert.LessOrEqual(t, response.body.Len(), 20)
	}
	written, err := response.Write([]byte(strings.Repeat("a\n", 1<<20)))
	require.NoError(t, err)
	assert.Equal(t, 2<<20, written)
	assert.Equal(t, 10, response.body.Len())
	assert.Less(t, response.body.Cap(), 1024, "only the end of one large write is kept")
	assert.Equal(t, 1<<20-5, response.dropped)
}
