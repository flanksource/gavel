// Tests agent links: an app asks for one with its user's access token, and only that user, in the
// browser, approves it for an organization and repository of theirs.
package ui

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	agentLinkRoute  = "/api/agent-sessions/link"
	agentTurnRoute  = "/api/agent-sessions/turns"
	agentLinksRoute = "/api/agent-links"
	// agentMetadataRoute tells an app where to sign users in.
	agentMetadataRoute = "/.well-known/oauth-protected-resource/api/agent-sessions"
)

// browse sends a request as the dashboard's page does for whoever is signed in to the fake Clerk,
// unless change alters it.
func (f *agentSessionsFixture) browse(t *testing.T, input agentTestRequest, change ...func(*http.Request)) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), input.method, f.url+input.path, strings.NewReader(input.body))
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: f.clerk.SessionToken(agentPublicURL, time.Now().Add(time.Hour))})
	req.Header.Set("Origin", agentPublicURL)
	for _, alter := range change {
		alter(req)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(data)
}

func encoded(value map[string]any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func linkBody(app *agentApp) string {
	return encoded(map[string]any{"name": "Books", "mcpUrl": app.url})
}

func (f *agentSessionsFixture) approval(app *agentApp, changes map[string]any) string {
	body := map[string]any{"name": "Books", "mcpUrl": app.url, "mcpAuth": "token", "organization": f.org.String(), "workspace": f.workspace}
	for name, value := range changes {
		body[name] = value
	}
	return encoded(body)
}

// link links client for ada, as the app and she would.
func (f *agentSessionsFixture) link(t *testing.T, client string, app *agentApp) {
	t.Helper()
	status, body := f.call(t, f.tokenOf(client), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(app)})
	require.Equal(t, http.StatusOK, status, body)
	status, body = f.browse(t, agentTestRequest{method: http.MethodPost, path: agentLinksRoute + "/approve?client=" + url.QueryEscape(client), body: f.approval(app, nil)})
	require.Equal(t, http.StatusOK, status, body)
}

// asGrace signs grace, another member of the organization, in to the fake Clerk.
func (f *agentSessionsFixture) asGrace() {
	f.clerk.User = clerktest.User{ID: "user_grace", Name: "Grace Hopper", Email: "grace@example.com", OrgID: f.org.String(), OrgSlug: "alpha", OrgRole: "org:member"}
}

func TestAgentLinkIsApprovedByItsUserInTheBrowser(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	token := f.tokenOf(agentAppID)
	status, body := f.call(t, token, agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, `"error":"not_linked"`)
	status, body = f.call(t, token, agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, `"error":"not_linked"`)

	page := agentPublicURL + "/link-app?client=" + agentAppID
	pending := `{"status":"pending","organization":null,"workspace":null,"approvalURL":"` + page + `","personalKey":true,"personalKeyURL":"` + page + `","mcpAuth":"token","mcpSignedIn":false}`
	status, body = f.call(t, token, agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.app)})
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, pending, body)
	status, body = f.call(t, token, agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, `"error":"link_pending"`)

	status, body = f.browse(t, agentTestRequest{method: http.MethodGet, path: agentLinksRoute + "/app?client=" + agentAppID})
	require.Equal(t, http.StatusOK, status, body)
	var view agentLinkView
	require.NoError(t, json.Unmarshal([]byte(body), &view))
	assert.Equal(t, []string{agentAppID, "Books", f.app.url, "pending"}, []string{view.ClientID, view.Name, view.MCPURL, view.Status})
	assert.Equal(t, strings.TrimSuffix(strings.TrimPrefix(f.app.url, "http://"), "/mcp"), view.MCPHost)
	status, body = f.browse(t, agentTestRequest{method: http.MethodGet, path: "/api/agent-links/workspaces?organization=" + f.org.String()})
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `[{"id":"`+f.workspace+`","name":"app"}]`, body)
	status, body = f.browse(t, agentTestRequest{method: http.MethodPost, path: agentLinksRoute + "/approve?client=" + agentAppID, body: f.approval(f.app, nil)})
	require.Equal(t, http.StatusOK, status, body)

	approved := `{"status":"approved","organization":{"id":"` + f.org.String() + `","name":"Alpha"},"workspace":{"id":"` + f.workspace + `","name":"app"},"approvalURL":"` + page + `","personalKey":true,"personalKeyURL":"` + page + `","mcpAuth":"token","mcpSignedIn":false}`
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		status, body = f.call(t, token, agentTestRequest{method: method, path: agentLinkRoute, body: linkBody(f.app)})
		require.Equal(t, http.StatusOK, status, body)
		assert.JSONEq(t, approved, body, "%s of the same link keeps it approved", method)
	}
	status, body = f.call(t, token, agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: encoded(map[string]any{"name": "Gavel", "mcpUrl": f.app.url})})
	assert.Equal(t, http.StatusConflict, status)
	assert.Contains(t, body, `"error":"name_fixed"`)

	status, body = f.call(t, token, agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.other)})
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, pending, body, "another MCP URL needs approval again")
	status, _ = f.call(t, token, agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusForbidden, status)

	status, _ = f.call(t, token, agentTestRequest{method: http.MethodDelete, path: agentLinkRoute})
	assert.Equal(t, http.StatusNoContent, status)
	status, _ = f.call(t, token, agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Equal(t, http.StatusNotFound, status)
}

func TestAgentAppCannotApproveItself(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentOtherAppID, f.other)
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.app)})
	require.Equal(t, http.StatusOK, status, body)
	bearer := func(token string) func(*http.Request) {
		return func(r *http.Request) {
			r.Header.Del("Cookie")
			r.Header.Set("Authorization", "Bearer "+token)
		}
	}
	callers := map[string]func(*http.Request){
		"the app's token":           bearer(f.tokenOf(agentAppID)),
		"gavel login's token":       bearer(f.tokenOf(agentLoginClient)),
		"the token as a cookie":     func(r *http.Request) { r.Header.Set("Cookie", sessionCookie+"="+f.tokenOf(agentAppID)) },
		"no one":                    func(r *http.Request) { r.Header.Del("Cookie") },
		"another site's page":       func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		"a Chrome extension":        func(r *http.Request) { r.Header.Set("Origin", "chrome-extension://abc") },
		"a page without its origin": func(r *http.Request) { r.Header.Del("Origin") },
	}
	f.auth.TrustAnyChromeExtension = true
	for _, request := range []agentTestRequest{
		{http.MethodPost, agentLinksRoute + "/approve?client=" + agentAppID, f.approval(f.app, nil)},
		{http.MethodDelete, agentLinksRoute + "/app?client=" + agentOtherAppID, ""},
		{http.MethodGet, agentLinksRoute, ""}, {http.MethodGet, agentLinksRoute + "/app?client=" + agentAppID, ""},
	} {
		for name, change := range callers {
			crossSite := strings.HasPrefix(name, "another") || strings.HasPrefix(name, "a Chrome") || strings.HasPrefix(name, "a page")
			if request.method == http.MethodGet && crossSite {
				continue // The browser keeps the answer from the other site.
			}
			status, body := f.browse(t, request, change)
			assert.Contains(t, []int{http.StatusUnauthorized, http.StatusForbidden}, status, "%s %s by %s: %s", request.method, request.path, name, body)
			assert.NotContains(t, body, f.app.url)
		}
	}
	var links []string
	require.NoError(t, f.db.Raw(`SELECT client_id || ' ' || status FROM agent_links ORDER BY 1`).Scan(&links).Error)
	assert.Equal(t, []string{"app pending", "other-app approved"}, links)
}

func TestAgentLinkApprovalNamesWhatItsUserSaw(t *testing.T) {
	f := newAgentSessionsFixture(t)
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.app)})
	require.Equal(t, http.StatusOK, status, body)
	outside := uuid.New()
	require.NoError(t, f.db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, slug, name) VALUES (?, ?, 'org_out', 'out', 'Out')`, outside, f.clerk.URL).Error)
	for name, test := range map[string]struct {
		changes map[string]any
		status  int
		code    string
	}{
		"another URL":                    {map[string]any{"mcpUrl": f.other.url}, http.StatusConflict, "link_changed"},
		"another name":                   {map[string]any{"name": "Other"}, http.StatusConflict, "link_changed"},
		"no organization":                {map[string]any{"organization": uuid.Nil}, http.StatusBadRequest, "invalid_request"},
		"no repository":                  {map[string]any{"workspace": ""}, http.StatusBadRequest, "invalid_request"},
		"an organization they aren't in": {map[string]any{"organization": outside}, http.StatusForbidden, "not_a_member"},
		"another's repository":           {map[string]any{"workspace": "repo:" + uuid.NewString()}, http.StatusNotFound, "unknown_workspace"},
	} {
		status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: agentLinksRoute + "/approve?client=" + agentAppID, body: f.approval(f.app, test.changes)})
		assert.Equal(t, test.status, status, "%s: %s", name, body)
		assert.Contains(t, body, `"error":"`+test.code+`"`, name)
	}
	status, _ = f.browse(t, agentTestRequest{method: http.MethodGet, path: "/api/agent-links/workspaces?organization=" + outside.String()})
	assert.Equal(t, http.StatusForbidden, status)
}

func TestAgentLinksBelongToTheirUser(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.link(t, agentAppID, f.app)
	f.asGrace()
	token := f.tokenFor("user_grace", agentAppID)
	status, body := f.call(t, token, agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Equal(t, http.StatusNotFound, status, body)
	status, body = f.call(t, token, agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, `"error":"not_linked"`)
	status, body = f.browse(t, agentTestRequest{method: http.MethodGet, path: agentLinksRoute})
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `[]`, body)
	for method, path := range map[string]string{http.MethodGet: "/app", http.MethodPost: "/approve"} {
		status, body = f.browse(t, agentTestRequest{method: method, path: agentLinksRoute + path + "?client=" + agentAppID, body: f.approval(f.app, nil)})
		assert.Equal(t, http.StatusNotFound, status, body)
	}
	status, _ = f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
	assert.Equal(t, http.StatusNoContent, status)
	var owners []uuid.UUID
	require.NoError(t, f.db.Raw(`SELECT user_id FROM agent_links`).Scan(&owners).Error)
	assert.Equal(t, []uuid.UUID{f.ada}, owners, "ada's link is untouched")
}

func TestAgentSessionsRefuseWhatIsNoAppOfTheirs(t *testing.T) {
	f := newAgentSessionsFixture(t)
	for name, token := range map[string]string{
		"no": "", "gavel login's": f.tokenOf(agentLoginClient), "a clientless": f.tokenOf(""), "a client named *": f.tokenOf("*"),
		"a browser session's": f.clerk.SessionToken(agentPublicURL, time.Now().Add(time.Hour)),
	} {
		for _, request := range []agentTestRequest{{http.MethodPut, agentLinkRoute, linkBody(f.app)}, {http.MethodPost, agentTurnRoute, f.turnBody(nil)}} {
			resp := f.request(t, t.Context(), token, request)
			_ = resp.Body.Close()
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "%s token", name)
			assert.Contains(t, resp.Header.Get("WWW-Authenticate"), `resource_metadata="`+agentPublicURL+agentMetadataRoute+`"`, name)
		}
	}
	status, body := f.call(t, "", agentTestRequest{method: http.MethodGet, path: agentMetadataRoute})
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"resource":"`+agentPublicURL+`/api/agent-sessions","authorization_servers":["`+f.clerk.URL+`"],"resource_name":"Gavel",
		"scopes_supported":["openid","profile","email","offline_access"],"bearer_methods_supported":["header"]}`, body)
	for name, body := range map[string]map[string]any{
		"no name": {"mcpUrl": f.app.url}, "a hidden character": {"name": "Books\u202e", "mcpUrl": f.app.url}, "a long name": {"name": strings.Repeat("x", 81), "mcpUrl": f.app.url},
		"a private address": {"name": "Books", "mcpUrl": "https://10.0.0.1/mcp"}, "an organization": {"name": "Books", "mcpUrl": f.app.url, "organization": f.org.String()},
	} {
		status, answer := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: encoded(body)})
		assert.Equal(t, http.StatusBadRequest, status, "%s: %s", name, answer)
	}
	f.link(t, agentOtherAppID, f.app)
	var pendingToken string
	for range agentLinksPendingMax {
		pendingToken = f.tokenOf(uuid.NewString())
		status, body := f.call(t, pendingToken, agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.app)})
		require.Equal(t, http.StatusOK, status, body)
	}
	status, body = f.call(t, pendingToken, agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.other)})
	require.Equal(t, http.StatusOK, status, body)
	status, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.app)})
	assert.Equal(t, http.StatusTooManyRequests, status, body)
	status, body = f.call(t, f.tokenOf(agentOtherAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.other)})
	assert.Equal(t, http.StatusTooManyRequests, status, body)

	status, answer := hostedCall(t, f.base, http.MethodPost, agentTurnRoute, f.ada, "org:member", map[string]any{})
	assert.Equal(t, http.StatusNotFound, status, "the dashboard's own callers can't run turns: %v", answer)
	off := http.NewServeMux()
	(&AgentSessions{}).Register(off)
	for _, path := range []string{agentLinkRoute, agentTurnRoute, agentMetadataRoute, agentLinksRoute, agentLinksRoute + "/app"} {
		rec := httptest.NewRecorder()
		off.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusNotFound, rec.Code, "%s without a sandbox", path)
	}
}

func TestAgentTurnsNeedMembershipOfTheLinkedOrganization(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.link(t, agentAppID, f.app)
	require.NoError(t, f.db.Exec(`DELETE FROM org_memberships WHERE user_id = ?`, f.ada).Error)
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusForbidden, status, body)
	assert.Contains(t, body, `"error":"not_a_member"`)
	status, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"organization":null,"workspace":null`)

	require.NoError(t, f.db.Exec(`DELETE FROM repos WHERE org_id = ?`, f.org).Error)
	require.NoError(t, f.db.Exec(`DELETE FROM orgs WHERE id = ?`, f.org).Error)
	var links int64
	require.NoError(t, f.db.Raw(`SELECT count(*) FROM agent_links`).Scan(&links).Error)
	assert.Zero(t, links, "deleting the organization removes the link")

	require.NoError(t, f.db.Exec(`INSERT INTO agent_links (user_id, client_id, name, mcp_url) VALUES (?, 'x', 'x', 'x')`, f.grace).Error)
	require.NoError(t, f.db.Exec(`DELETE FROM users WHERE id = ?`, f.grace).Error)
	require.NoError(t, f.db.Raw(`SELECT count(*) FROM agent_links`).Scan(&links).Error)
	assert.Zero(t, links, "deleting the user removes theirs")
}

// waits is a turn that works until it is stopped.
func waits(ctx context.Context, in promptrun.Input) (promptrun.Result, error) {
	in.OnEvent(1, api.Event{Kind: api.EventText, Text: "working"})
	<-ctx.Done()
	return promptrun.Result{}, ctx.Err()
}

func TestAgentTurnStopsWhenItsLinkIsRemovedOrChanged(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = waits
	for name, change := range map[string]func(){
		"the request disconnects after removal": func() {
			links := agentLinks{DB: f.db}
			_, err := links.remove(t.Context(), f.ada, agentAppID)
			require.NoError(t, err)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			require.NoError(t, links.stopTurns(ctx, f.ada, agentAppID))
		},
		"retry after a committed URL change": func() {
			_, _, err := (agentLinks{DB: f.db}).request(t.Context(), f.ada, agentAppID, agentLinkRequest{Name: "Books", MCPURL: f.other.url, MCPAuth: agentAuthToken})
			require.NoError(t, err)
			status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.other)})
			require.Equal(t, http.StatusOK, status, body)
		},
		"retry after a committed move": func() {
			require.NoError(t, f.db.Exec("UPDATE agent_links SET approved_at = clock_timestamp() WHERE client_id = ?", agentAppID).Error)
			status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: agentLinksRoute + "/approve?client=" + agentAppID, body: f.approval(f.app, nil)})
			require.Equal(t, http.StatusOK, status, body)
		},
		"the user unlinks the app": func() {
			status, body := f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
			assert.Equal(t, http.StatusNoContent, status, body)
		},
		"the app changes its MCP URL": func() {
			status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(f.other)})
			assert.Equal(t, http.StatusOK, status, body)
		},
	} {
		f.link(t, agentAppID, f.app)
		resp := f.request(t, t.Context(), f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
		require.Equal(t, http.StatusOK, resp.StatusCode, name)
		lines := bufio.NewScanner(resp.Body)
		for lines.Scan() && !strings.Contains(lines.Text(), "working") {
		}
		f.link(t, agentAppID, f.app)
		var running int
		require.NoError(t, f.db.Raw(`SELECT count(*) FROM captain_prompt_runs WHERE origin = ? AND finished_at IS NULL`, agentSessionOrigin).Scan(&running).Error)
		require.Equal(t, 1, running, "repeating the current approval keeps its turn running")
		change()
		last := ""
		for lines.Scan() {
			if strings.HasPrefix(lines.Text(), "data: ") {
				last = lines.Text()
			}
		}
		_ = resp.Body.Close()
		assert.Contains(t, last, "The sandbox run was cancelled.", name)
	}
}

func TestAgentTurnIsRefusedWhenItsLinkGoesWhileItStarts(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	f.link(t, agentAppID, f.app)
	f.app.onList = func() {
		assert.NoError(t, f.db.Exec(`DELETE FROM agent_links`).Error)
	}
	events := f.turn(t, agentAppID, nil)
	assert.Equal(t, []agentEvent{{Kind: api.EventSystem, Text: "Starting a sandbox"}, {Kind: api.EventError, Error: "The app is no longer linked to this workspace."}}, events)
	assert.Empty(t, f.sandbox.specs, "nothing ran")
}

func TestAgentTurnsOfAUserAreLimited(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = waits
	f.link(t, agentAppID, f.app)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	for range agentTurnsPerUser {
		resp := f.request(t, ctx, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(nil)})
	assert.Equal(t, http.StatusTooManyRequests, status)
	assert.Contains(t, body, `"error":"too_many_turns"`)
}

func TestAgentLinkPageCannotBeFramed(t *testing.T) {
	s := &Server{}
	s.SetHostedMode(true)
	setFixtureDashboard(t, s)
	for _, path := range []string{"/link-app?client=app", "/link-app/callback", "/prs", "/todos/new", "/todos/new?embed=1"} {
		rec := httptest.NewRecorder()
		s.handleRoute(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rec.Code, path)
		assert.Equal(t, "frame-ancestors 'none'", rec.Header().Get("Content-Security-Policy"), path)
		assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"), path)
	}
	local := &Server{}
	setFixtureDashboard(t, local)
	rec := httptest.NewRecorder()
	local.handleRoute(rec, httptest.NewRequest(http.MethodGet, "/todos/new?embed=1", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Header().Get("X-Frame-Options"))
	assert.Empty(t, rec.Header().Get("Content-Security-Policy"))
}
