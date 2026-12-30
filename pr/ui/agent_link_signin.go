// Signing a user in to the MCP server of an app they linked, for links with "mcpAuth": "oauth". The
// OAuth itself is captain's (package mcpauth). Every address in it comes from the app, whom nobody
// vetted, so all of it goes through the guard of agent_session_mcp.go, and the user is shown the host
// they are about to sign in at.
package ui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/mcpauth"
	"github.com/flanksource/commons/logger"
)

const (
	// agentSignInPagePath is the dashboard page sign-in services send users back to. It hands the
	// answer to agentSignInFinishPath, as the session cookie may lapse while the user is away.
	agentSignInPagePath   = agentLinkPagePath + "/callback"
	agentSignInPath       = agentLinksPath + "/sign-in"
	agentSignInFinishPath = agentSignInPath + "/finish"
	// agentSignInRequestTimeout bounds one request to a sign-in service.
	agentSignInRequestTimeout = 15 * time.Second
	// agentSignInSetupTimeout bounds finding a sign-in service and registering with it.
	agentSignInSetupTimeout = 45 * time.Second
	agentRevokeTimeout      = 5 * time.Second
)

func warnAgentLink(what, client string, err error) {
	logger.Warnf("agent link of client %q: %s: %v", client, what, err)
}

func (a *AgentSessions) signInConfig() mcpauth.Config {
	return mcpauth.Config{Name: "Gavel", RedirectURL: strings.TrimSuffix(a.Auth.PublicURL, "/") + agentSignInPagePath,
		HTTP: agentGuardedClient(a.allowLoopback(), agentSignInRequestTimeout)}
}

// revoke tells grant's sign-in service it is over, if it can be told soon.
func (a *AgentSessions) revoke(ctx context.Context, client string, grant *mcpauth.Grant) {
	if grant == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), agentRevokeTimeout)
	defer cancel()
	if err := grant.Revoke(ctx, agentGuardedClient(a.allowLoopback(), agentRevokeTimeout)); err != nil {
		known := &signedIn{secrets: map[string]bool{}}
		known.note(*grant)
		warnAgentLink("revoke its sign-in", client, errors.New(known.redact(err.Error())))
	}
}

// agentSignIn is where a user signs in to an MCP server, once Status is required.
type agentSignIn struct {
	Status string `json:"status"`
	URL    string `json:"url,omitempty"`
	Host   string `json:"host,omitempty"`
}

// beginSignIn finds where the link's MCP server signs users in.
func (a *AgentSessions) beginSignIn(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	link, err := a.links().get(r.Context(), caller.user, caller.client)
	if err != nil {
		return agentLinkFailure("read the link", err)
	}
	if !link.approved() || link.MCPAuth != agentAuthOAuth {
		return &authFailure{http.StatusConflict, "no_sign_in", "only an approved app whose tools need a sign-in has one"}
	}
	earlier, err := agentGrantStore{db: a.DB, link: link, seen: func(mcpauth.Grant) {}}.Load(r.Context())
	if err != nil {
		// Signing in again is how a user gets over a grant that no longer opens.
		warnAgentLink("read its earlier sign-in", link.ClientID, err)
	}
	ctx, cancel := context.WithTimeout(r.Context(), agentSignInSetupTimeout)
	defer cancel()
	flow, page, err := a.signInConfig().Begin(ctx, link.MCPURL, earlier.Client)
	if errors.Is(err, mcpauth.ErrNoSignIn) {
		if err := a.links().noSignIn(r.Context(), link, false); err != nil {
			return agentLinkFailure("record that the app's tools need no sign-in", err)
		}
		respondJSON(w, http.StatusOK, agentSignIn{Status: agentSignInNotNeeded})
		return nil
	}
	var host string
	if err == nil {
		host, err = a.signInHost(page)
	}
	if err != nil {
		warnAgentLink("begin a sign-in to its MCP server", link.ClientID, err)
		message := "the app's tool server could not say where to sign in"
		if errors.Is(err, mcpauth.ErrNoRegistration) {
			message = "the app's sign-in service doesn't let Gavel register itself; ask the app's maker to allow dynamic client registration"
		}
		return &authFailure{http.StatusBadGateway, "sign_in_unavailable", message}
	}
	if err := a.links().beginSignIn(r.Context(), link, flow); err != nil {
		return agentUnavailable("start the sign-in", err)
	}
	respondJSON(w, http.StatusOK, agentSignIn{Status: agentSignInRequired, URL: page, Host: host})
	return nil
}

// signInHost is the host of the page a user is about to be sent to, in the form they are shown.
func (a *AgentSessions) signInHost(page string) (string, error) {
	u, err := url.Parse(page)
	if err != nil {
		return "", errors.New("the sign-in page's address is unreadable")
	}
	if strings.ContainsFunc(u.Host, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return "", errors.New("the sign-in page's host is not in its xn-- form")
	}
	if a.allowLoopback() && loopbackHost(u.Hostname()) {
		return u.Host, nil
	}
	if u.Scheme != "https" {
		return "", errors.New("the sign-in page is not https")
	}
	return u.Host, checkPublicHost(u.Hostname())
}

type agentSignInAnswer struct {
	// Query is what the sign-in service added to agentSignInPagePath.
	Query string `json:"query"`
}

// finishSignIn takes the answer of a sign-in service to a sign-in the caller began.
func (a *AgentSessions) finishSignIn(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	var body agentSignInAnswer
	if failure := decodeAgentBody(w, r, agentLinkMaxBytes, &body); failure != nil {
		return failure
	}
	answer, err := url.ParseQuery(strings.TrimPrefix(body.Query, "?"))
	if err != nil {
		return invalidRequest("the sign-in service's answer is unreadable")
	}
	link, flow, err := a.links().takeSignIn(r.Context(), caller.user, answer.Get("state"))
	switch {
	case errors.Is(err, errSignInUnknown):
		return &authFailure{http.StatusNotFound, "sign_in_expired", "this sign-in is over or was already used; start it again"}
	case err != nil:
		return agentLinkFailure("read the sign-in", err)
	}
	ctx, cancel := context.WithTimeout(r.Context(), agentSignInSetupTimeout)
	defer cancel()
	grant, err := a.signInConfig().Finish(ctx, flow, answer)
	if err != nil {
		warnAgentLink("finish a sign-in to its MCP server", link.ClientID, errors.New(redactAnswer(err.Error(), answer, flow)))
		return &authFailure{http.StatusBadGateway, "sign_in_failed", "the sign-in was declined or did not work; start it again"}
	}
	if err := a.links().finishSignIn(r.Context(), link, grant); err != nil {
		a.revoke(r.Context(), link.ClientID, &grant)
		return agentLinkFailure("keep the sign-in", err)
	}
	return a.answerView(w, r, caller, link)
}

// redactAnswer removes from text everything a sign-in service sent through the browser, and what the
// flow keeps secret.
func redactAnswer(text string, answer url.Values, flow mcpauth.Flow) string {
	secrets := []string{flow.State, flow.Verifier, flow.Client.Secret}
	for _, values := range answer {
		secrets = append(secrets, values...)
	}
	for _, value := range secrets {
		if value != "" {
			text = strings.ReplaceAll(text, value, "[redacted]")
		}
	}
	return text
}
