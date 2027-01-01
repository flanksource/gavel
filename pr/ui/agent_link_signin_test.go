// Tests signing a user in to the MCP server of an app they linked, against a real MCP server and a
// fake sign-in service that, as many do, takes each refresh token once.
package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/mcpauth"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	signInRoute = "/api/agent-links/sign-in"
	signInCode  = "code-secret-1"
)

// signInApp is an app whose MCP server asks for a sign-in, at a service of its own.
type signInApp struct {
	agentApp
	base string

	state    sync.Mutex
	meta     map[string]any
	clients  int
	issued   int
	renewals int
	ended    bool
	down     bool
	revoked  []string
	called   []string
	onToken  func()
}

func newSignInApp(t *testing.T) *signInApp {
	t.Helper()
	app := &signInApp{}
	tools := server.NewMCPServer("books", "1", server.WithToolCapabilities(false))
	tools.AddTool(mcp.NewTool("accounts"), func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("Cash for " + app.access()), nil
	})
	transport := server.NewStreamableHTTPServer(tools, server.WithStateLess(true), server.WithDisableLocalhostProtection(true))
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"resource": app.url, "authorization_servers": []string{app.base}})
	})
	mux.HandleFunc("/.well-known/oauth-authorization-server", func(w http.ResponseWriter, _ *http.Request) { _ = json.NewEncoder(w).Encode(app.meta) })
	mux.HandleFunc("/register", func(w http.ResponseWriter, _ *http.Request) {
		app.clients++
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"client_id": "gavel-at-books", "token_endpoint_auth_method": "none"})
	})
	mux.HandleFunc("/token", app.token)
	mux.HandleFunc("/revoke", func(_ http.ResponseWriter, r *http.Request) {
		app.state.Lock()
		defer app.state.Unlock()
		app.revoked = append(app.revoked, r.PostFormValue("token"))
	})
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		app.state.Lock()
		app.called = append(app.called, r.Header.Get("Authorization"))
		app.state.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+app.access() {
			w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+app.base+`/.well-known/oauth-protected-resource/mcp"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		transport.ServeHTTP(w, r)
	})
	served := httptest.NewServer(mux)
	t.Cleanup(served.Close)
	app.base, app.url = served.URL, served.URL+"/mcp"
	app.meta = map[string]any{
		"issuer": app.base, "authorization_endpoint": app.base + "/authorize", "token_endpoint": app.base + "/token",
		"registration_endpoint": app.base + "/register", "revocation_endpoint": app.base + "/revoke", "code_challenge_methods_supported": []string{"S256"},
	}
	return app
}

func (a *signInApp) access() string {
	a.state.Lock()
	defer a.state.Unlock()
	return fmt.Sprintf("access-secret-%d", a.issued)
}

func (a *signInApp) token(w http.ResponseWriter, r *http.Request) {
	if a.onToken != nil {
		a.onToken()
	}
	a.state.Lock()
	defer a.state.Unlock()
	if a.down {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	refresh := r.PostFormValue("grant_type") == "refresh_token"
	if refresh {
		a.renewals++
	}
	if a.ended || refresh && r.PostFormValue("refresh_token") != fmt.Sprintf("refresh-secret-%d", a.issued) || !refresh && r.PostFormValue("code") != signInCode {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant", "error_description": "no " + r.PostFormValue("code")})
		return
	}
	a.issued++
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": fmt.Sprintf("access-secret-%d", a.issued), "refresh_token": fmt.Sprintf("refresh-secret-%d", a.issued),
		"token_type": "bearer", "expires_in": 3600})
}

func oauthLink(app *signInApp) string {
	return encoded(map[string]any{"name": "Books", "mcpUrl": app.url, "mcpAuth": "oauth"})
}

// linkOAuth links app for ada, who hasn't signed in to it yet.
func (f *agentSessionsFixture) linkOAuth(t *testing.T, app *signInApp) {
	t.Helper()
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: oauthLink(app)})
	require.Equal(t, http.StatusOK, status, body)
	status, body = f.browse(t, agentTestRequest{method: http.MethodPost, path: agentLinksRoute + "/approve?client=" + agentAppID, body: f.approval(&app.agentApp, map[string]any{"mcpAuth": "oauth"})})
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, `"mcpSignIn":"required"`)
}

// begin starts ada's sign-in and returns its state, as the sign-in service gets it.
func (f *agentSessionsFixture) begin(t *testing.T) string {
	t.Helper()
	status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: signInRoute + "?client=" + agentAppID})
	require.Equal(t, http.StatusOK, status, body)
	var signIn agentSignIn
	require.NoError(t, json.Unmarshal([]byte(body), &signIn))
	page, err := url.Parse(signIn.URL)
	require.NoError(t, err)
	assert.Equal(t, page.Host, signIn.Host)
	assert.Equal(t, agentPublicURL+"/link-app/callback", page.Query().Get("redirect_uri"))
	return page.Query().Get("state")
}

func answerTo(state string) string {
	return encoded(map[string]any{"query": "?" + url.Values{"code": {signInCode}, "state": {state}}.Encode()})
}

func (f *agentSessionsFixture) finish(t *testing.T, state string) (int, string) {
	t.Helper()
	return f.browse(t, agentTestRequest{method: http.MethodPost, path: signInRoute + "/finish", body: answerTo(state)})
}

func (f *agentSessionsFixture) signIn(t *testing.T) {
	t.Helper()
	status, body := f.finish(t, f.begin(t))
	require.Equal(t, http.StatusOK, status, body)
	require.Contains(t, body, `"mcpSignIn":"signed_in"`)
}

func (f *agentSessionsFixture) adasGrant(t *testing.T) (agentGrantStore, mcpauth.Grant) {
	t.Helper()
	link, err := agentLinks{DB: f.db}.get(t.Context(), f.ada, agentAppID)
	require.NoError(t, err)
	store := agentGrantStore{db: f.db, link: link, seen: func(mcpauth.Grant) {}}
	grant, err := store.Load(t.Context())
	require.NoError(t, err)
	return store, grant
}

// expire makes the access token of ada's sign-in one that must be renewed.
func (f *agentSessionsFixture) expire(t *testing.T) {
	t.Helper()
	store, _ := f.adasGrant(t)
	_, err := store.Renew(t.Context(), func(_ context.Context, grant mcpauth.Grant) (mcpauth.Grant, error) {
		grant.ExpiresAt = time.Now().Add(-time.Hour)
		return grant, nil
	})
	require.NoError(t, err)
}

func (f *agentSessionsFixture) refusedTurn(t *testing.T, changes map[string]any) (int, string) {
	t.Helper()
	return f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(changes)})
}

var withoutToken = map[string]any{"mcpToken": ""}

func TestAgentTurnsRunOnTheirUsersOwnSignIn(t *testing.T) {
	logged := logtest.Capture(t)
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	app := newSignInApp(t)
	f.linkOAuth(t, app)

	status, body := f.refusedTurn(t, withoutToken)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Contains(t, body, `"error":"mcp_sign_in_required"`)
	assert.Contains(t, body, agentPublicURL+"/link-app?client="+agentAppID)
	status, body = f.refusedTurn(t, nil)
	assert.Equal(t, http.StatusBadRequest, status, "a token of the app's: %s", body)
	_, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Contains(t, body, `"mcpAuth":"oauth","mcpSignedIn":false`)

	f.signIn(t)
	_, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Contains(t, body, `"mcpAuth":"oauth","mcpSignedIn":true`)
	events := f.turn(t, agentAppID, withoutToken)
	assert.Contains(t, events, agentEvent{Kind: api.EventToolResult, Text: "Cash for [redacted]", ToolCallID: "call-1", Success: true})
	assert.Equal(t, "Bearer access-secret-1", app.called[len(app.called)-1])

	f.signIn(t)
	assert.Equal(t, 1, app.clients, "gavel registers once")
	for _, secret := range []string{"access-secret", "refresh-secret", signInCode} {
		f.assertNowhere(t, logged.String(), secret)
	}
}

func TestAgentSignInBelongsToTheLinksUser(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	state := f.begin(t)
	ada := f.clerk.User
	f.asGrace()
	status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: signInRoute + "?client=" + agentAppID})
	assert.Equal(t, http.StatusNotFound, status, body)
	status, body = f.finish(t, state)
	assert.Equal(t, http.StatusNotFound, status, body)
	assert.Contains(t, body, `"error":"sign_in_expired"`)
	f.clerk.User = ada
	for path, body := range map[string]string{signInRoute + "?client=" + agentAppID: "", signInRoute + "/finish": answerTo(state)} {
		status, answer := f.browse(t, agentTestRequest{method: http.MethodPost, path: path, body: body}, func(r *http.Request) {
			r.Header.Del("Cookie")
			r.Header.Set("Authorization", "Bearer "+f.tokenOf(agentAppID))
		})
		assert.Contains(t, []int{http.StatusUnauthorized, http.StatusForbidden}, status, "the app itself: %s", answer)
	}
	assert.Zero(t, app.issued)

	status, body = f.finish(t, state)
	require.Equal(t, http.StatusOK, status, body)
	status, _ = f.finish(t, state)
	assert.Equal(t, http.StatusNotFound, status, "an answer is taken once")
	state = f.begin(t)
	require.NoError(t, f.db.Exec(`UPDATE agent_link_sign_ins SET flow_expires_at = now() - interval '1 second'`).Error)
	status, _ = f.finish(t, state)
	assert.Equal(t, http.StatusNotFound, status, "after its ten minutes")
	assert.Equal(t, 1, app.issued)
}

func TestAgentSignInRejectsAnEarlierApprovalDuringExchange(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	state := f.begin(t)
	started, resume := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	defer release()
	app.onToken = sync.OnceFunc(func() {
		close(started)
		<-resume
	})
	done := make(chan int, 1)
	go func() {
		defer close(done)
		status, _ := f.finish(t, state)
		done <- status
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("token exchange did not start")
	}
	status, _ := f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
	require.Equal(t, http.StatusNoContent, status)
	f.linkOAuth(t, app)
	next := f.begin(t)
	release()
	require.Equal(t, http.StatusConflict, <-done)
	assert.Equal(t, []string{"refresh-secret-1"}, app.revoked)
	_, grant := f.adasGrant(t)
	assert.Empty(t, grant.AccessToken)
	status, body := f.finish(t, next)
	require.Equal(t, http.StatusOK, status, body)
}

func TestAgentSignInEndsWithTheLinkItWasFor(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	state := f.begin(t)
	status, _ := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(&app.agentApp)})
	require.Equal(t, http.StatusOK, status)
	status, _ = f.finish(t, state)
	assert.Equal(t, http.StatusNotFound, status, "the app asked for another kind of link meanwhile")

	f.linkOAuth(t, app)
	f.signIn(t)
	store, before := f.adasGrant(t)
	require.NoError(t, (agentLinks{DB: f.db}).noSignIn(t.Context(), store.link, true))
	_, after := f.adasGrant(t)
	assert.Equal(t, before.AccessToken, after.AccessToken, "a delayed refusal must preserve the newer sign-in")
	status, body := f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPut, path: agentLinkRoute, body: linkBody(&app.agentApp)})
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"status":"pending"`, "another mcpAuth needs approval again")
	assert.Equal(t, []string{"refresh-secret-1"}, app.revoked)

	f.linkOAuth(t, app)
	f.signIn(t)
	status, _ = f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
	require.Equal(t, http.StatusNoContent, status)
	assert.Equal(t, []string{"refresh-secret-1", "refresh-secret-2"}, app.revoked, "unlinking revokes it")
	var kept int64
	require.NoError(t, f.db.Raw(`SELECT count(*) FROM agent_link_sign_ins`).Scan(&kept).Error)
	assert.Zero(t, kept)

	// A sign-in whose link changed while it was finished isn't kept.
	f.linkOAuth(t, app)
	f.begin(t)
	links := agentLinks{DB: f.db}
	link, err := links.get(t.Context(), f.ada, agentAppID)
	require.NoError(t, err)
	link.MCPURL = "https://elsewhere.example.com/mcp"
	assert.ErrorIs(t, links.finishSignIn(t.Context(), link, mcpauth.Grant{AccessToken: "x"}), errLinkChanged)
}

func TestAgentSignInOutlivesAnEarlierApprovalsNoSignIn(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	links := agentLinks{DB: f.db}
	earlier, err := links.get(t.Context(), f.ada, agentAppID)
	require.NoError(t, err)
	status, body := f.browse(t, agentTestRequest{method: http.MethodDelete, path: agentLinksRoute + "/app?client=" + agentAppID})
	require.Equal(t, http.StatusNoContent, status, body)
	assert.ErrorIs(t, links.noSignIn(t.Context(), earlier, false), errNotLinked, "the link is gone")
	f.linkOAuth(t, app)
	f.signIn(t)
	store, before := f.adasGrant(t)
	assert.ErrorIs(t, links.noSignIn(t.Context(), earlier, false), errLinkChanged)
	_, after := f.adasGrant(t)
	assert.Equal(t, before.AccessToken, after.AccessToken)
	state, err := links.signInState(t.Context(), store.link)
	require.NoError(t, err)
	assert.Equal(t, agentSignInDone, state)
}

func TestAgentSignInIsNeededAgainAfterAnAbandonedOne(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	links := agentLinks{DB: f.db}
	link, err := links.get(t.Context(), f.ada, agentAppID)
	require.NoError(t, err)
	require.NoError(t, links.noSignIn(t.Context(), link, false))
	f.begin(t)
	refusedState := func() string {
		require.NoError(t, links.noSignIn(t.Context(), link, true))
		state, err := links.signInState(t.Context(), link)
		require.NoError(t, err)
		return state
	}
	assert.Equal(t, agentSignInNotNeeded, refusedState(), "a sign-in is under way")
	require.NoError(t, f.db.Exec(`UPDATE agent_link_sign_ins SET flow_expires_at = now() - interval '1 second'`).Error)
	assert.Equal(t, agentSignInRequired, refusedState(), "the sign-in was abandoned")
}

func TestAgentSignInIsRenewedOnceForAllItsTurns(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	f.signIn(t)

	f.expire(t)
	var wait sync.WaitGroup
	for range 2 {
		wait.Go(func() {
			resp := f.request(t, t.Context(), f.tokenOf(agentAppID), agentTestRequest{method: http.MethodPost, path: agentTurnRoute, body: f.turnBody(withoutToken)})
			_ = resp.Body.Close()
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
	wait.Wait()
	assert.Equal(t, 1, app.renewals)

	f.expire(t)
	app.down = true
	status, body := f.refusedTurn(t, withoutToken)
	assert.Equal(t, http.StatusBadGateway, status, body)
	_, grant := f.adasGrant(t)
	assert.Equal(t, "refresh-secret-2", grant.RefreshToken, "an outage ends nothing")

	app.down, app.ended = false, true
	for range 2 {
		status, body = f.refusedTurn(t, withoutToken)
		assert.Equal(t, http.StatusForbidden, status)
		assert.Contains(t, body, `"error":"mcp_sign_in_required"`)
	}
	_, body = f.browse(t, agentTestRequest{method: http.MethodGet, path: agentLinksRoute})
	assert.Contains(t, body, `"mcpSignIn":"required"`)
}

func TestAgentGrantOpensOnlyForItsOwnLink(t *testing.T) {
	useModelKeyKeeper(t)
	ada, grace := uuid.New(), uuid.New()
	owner := agentLinkOwner{User: ada, Client: agentAppID, MCPURL: "https://books.example.com/mcp"}
	sealed, err := sealForLink(t.Context(), owner, mcpauth.Grant{AccessToken: "x"})
	require.NoError(t, err)
	assert.NotContains(t, string(sealed), "books.example.com")
	var grant mcpauth.Grant
	require.NoError(t, openForLink(t.Context(), owner, sealed, &grant))
	assert.Equal(t, "x", grant.AccessToken)
	for _, other := range []agentLinkOwner{
		{User: grace, Client: owner.Client, MCPURL: owner.MCPURL}, {User: ada, Client: agentOtherAppID, MCPURL: owner.MCPURL}, {User: ada, Client: owner.Client, MCPURL: "https://evil.example/mcp"},
	} {
		assert.ErrorContains(t, openForLink(t.Context(), other, sealed, &grant), "another link")
	}
}

func TestAgentSignInOfAnOpenServerIsNotNeeded(t *testing.T) {
	f := newAgentSessionsFixture(t)
	f.givePersonalKey(t)
	f.sandbox.run = answers
	app := newSignInApp(t)
	open := newAgentApp(t, "accounts")
	app.agentApp.url = open.url
	f.linkOAuth(t, app)
	status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: signInRoute + "?client=" + agentAppID})
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, `{"status":"not_needed"}`, body)
	_, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Contains(t, body, `"mcpSignedIn":true`)
	f.turn(t, agentAppID, withoutToken)
	headers, _ := open.called()
	assert.Empty(t, strings.Join(headers, ""), "no token is sent")

	open.refuse = true
	status, body = f.refusedTurn(t, withoutToken)
	assert.Equal(t, http.StatusForbidden, status, "it asks for a sign-in now: %s", body)
	_, body = f.call(t, f.tokenOf(agentAppID), agentTestRequest{method: http.MethodGet, path: agentLinkRoute})
	assert.Contains(t, body, `"mcpSignedIn":false`)
}

func TestAgentSignInServiceMustBePublic(t *testing.T) {
	f := newAgentSessionsFixture(t)
	app := newSignInApp(t)
	f.linkOAuth(t, app)
	for name, endpoint := range map[string]string{
		"authorization_endpoint": "https://10.0.0.1/authorize", "registration_endpoint": "https://169.254.169.254/register",
		"token_endpoint": "http://accounts.example.com/token", "revocation_endpoint": "http://accounts.example.com/revoke",
	} {
		before := app.meta[name]
		app.meta[name] = endpoint
		status, body := f.browse(t, agentTestRequest{method: http.MethodPost, path: signInRoute + "?client=" + agentAppID})
		assert.Equal(t, http.StatusBadGateway, status, "%s: %s", name, body)
		app.meta[name] = before
	}
	// Off a development server, the same service on this machine is not reached at all.
	app.called = nil
	_, _, err := mcpauth.Config{Name: "Gavel", RedirectURL: "https://gavel.example.com/link-app/callback", HTTP: agentGuardedClient(false, agentSignInRequestTimeout)}.
		Begin(t.Context(), app.url, mcpauth.Client{})
	assert.ErrorContains(t, err, "refuses")
	assert.Empty(t, app.called)
}
