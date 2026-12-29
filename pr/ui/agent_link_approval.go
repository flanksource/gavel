// The dashboard's side of agent links: /api/agent-links lets a user see the apps that ask to run
// agents as them, approve one for an organization and repository of theirs, move it, and unlink it.
// Any app can sign gavel's users in, so this is what keeps an app from approving itself: only a
// browser session is taken here, never an OAuth access token, and changes only from the dashboard's
// own pages.
package ui

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// The app is named in ?client=: Clerk's client IDs can be URLs, whose slashes proxies decode in
	// a path.
	agentLinksPath          = "/api/agent-links"
	agentLinkViewPath       = agentLinksPath + "/app"
	agentLinkApprovePath    = agentLinksPath + "/approve"
	agentLinkWorkspacesPath = agentLinksPath + "/workspaces"
)

// agentLinkView is a link as its user sees it.
type agentLinkView struct {
	ClientID string `json:"clientId"`
	Name     string `json:"name"`
	MCPURL   string `json:"mcpUrl"`
	MCPHost  string `json:"mcpHost"`
	Status   string `json:"status"`
	MCPAuth  string `json:"mcpAuth"`
	// MCPSignIn is required, signed_in or not_needed for an approved oauth link, else empty.
	MCPSignIn    string      `json:"mcpSignIn"`
	Organization *agentPlace `json:"organization"`
	Workspace    *agentPlace `json:"workspace"`
	CreatedAt    time.Time   `json:"createdAt"`
	ApprovedAt   *time.Time  `json:"approvedAt"`
}

func (a *AgentSessions) registerApproval(mux *http.ServeMux) {
	forUsers := func(serve func(http.ResponseWriter, *http.Request, agentCaller) *authFailure) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			caller, failure := a.browser(r)
			if failure == nil {
				w.Header().Set("Cache-Control", "no-store")
				failure = serve(w, r, caller)
			}
			if failure != nil {
				writeAuthFailure(w, *failure)
			}
		}
	}
	mux.HandleFunc("GET "+agentLinksPath, forUsers(a.listLinks))
	mux.HandleFunc("GET "+agentLinkViewPath, forUsers(a.viewLink))
	mux.HandleFunc("POST "+agentLinkApprovePath, forUsers(a.approveLink))
	mux.HandleFunc("DELETE "+agentLinkViewPath, forUsers(a.dropLink))
	mux.HandleFunc("POST "+agentSignInPath, forUsers(a.beginSignIn))
	mux.HandleFunc("POST "+agentSignInFinishPath, forUsers(a.finishSignIn))
	mux.HandleFunc("GET "+agentLinkWorkspacesPath, forUsers(a.listWorkspaces))
}

// browser identifies the user of a dashboard page. A change must come from the dashboard's own
// origin even when its session is sent as a bearer token, which leaves out the Chrome extensions
// that other writes trust.
func (a *AgentSessions) browser(r *http.Request) (agentCaller, *authFailure) {
	identity, failure := a.Auth.verify(r)
	if failure != nil {
		return agentCaller{}, failure
	}
	if identity.Session == nil {
		return agentCaller{}, &authFailure{http.StatusForbidden, "browser_only", "apps are linked by their user in the Gavel dashboard, not with an access token"}
	}
	if origin := r.Header.Get("Origin"); unsafeMethod(r.Method) && origin != strings.TrimSuffix(a.Auth.PublicURL, "/") && (origin != "" || r.Header.Get("Sec-Fetch-Site") != "same-origin") {
		return agentCaller{}, &authFailure{http.StatusForbidden, "cross_site_request", "apps are linked only from the Gavel dashboard's own pages"}
	}
	return a.caller(r, identity.UserID, r.URL.Query().Get("client"))
}

func (a *AgentSessions) listLinks(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	links, err := a.links().list(r.Context(), caller.user)
	if err != nil {
		return agentUnavailable("list your linked apps", err)
	}
	out := make([]agentLinkView, 0, len(links))
	for _, link := range links {
		view, failure := a.view(r, caller, link)
		if failure != nil {
			return failure
		}
		out = append(out, view)
	}
	respondJSON(w, http.StatusOK, out)
	return nil
}

func (a *AgentSessions) viewLink(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	link, err := a.links().get(r.Context(), caller.user, caller.client)
	if err != nil {
		return agentLinkFailure("read the link", err)
	}
	return a.answerView(w, r, caller, link)
}

func (a *AgentSessions) view(r *http.Request, caller agentCaller, link agentLink) (agentLinkView, *authFailure) {
	u, err := url.Parse(link.MCPURL)
	if err != nil {
		return agentLinkView{}, agentUnavailable("read the link", err)
	}
	signIn, err := a.signInState(r.Context(), link)
	if err != nil {
		return agentLinkView{}, agentUnavailable("read your sign-in to the app's tools", err)
	}
	organization, workspace, failure := a.places(r, caller, link)
	return agentLinkView{ClientID: link.ClientID, Name: link.Name, MCPURL: link.MCPURL, MCPHost: u.Host, Status: link.Status, MCPAuth: link.MCPAuth, MCPSignIn: signIn,
		Organization: organization, Workspace: workspace, CreatedAt: link.CreatedAt, ApprovedAt: link.ApprovedAt}, failure
}

func (a *AgentSessions) answerView(w http.ResponseWriter, r *http.Request, caller agentCaller, link agentLink) *authFailure {
	view, failure := a.view(r, caller, link)
	if failure != nil {
		return failure
	}
	respondJSON(w, http.StatusOK, view)
	return nil
}

// approveLink approves the app the user saw, for an organization they belong to and one of its
// repositories. Approving again moves the link, which stops its turns.
func (a *AgentSessions) approveLink(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	var approval agentLinkApproval
	if failure := decodeAgentBody(w, r, agentLinkMaxBytes, &approval); failure != nil {
		return failure
	}
	if approval.Organization == uuid.Nil || approval.Workspace == "" {
		return invalidRequest("pick an organization and a repository")
	}
	workspaces, failure := a.memberWorkspaces(r, caller, approval.Organization)
	if failure != nil {
		return failure
	}
	if !slices.ContainsFunc(workspaces, func(workspace agentPlace) bool { return workspace.ID == approval.Workspace }) {
		return &authFailure{http.StatusNotFound, "unknown_workspace", "the organization has no such repository"}
	}
	link, moved, err := a.links().approve(r.Context(), caller.user, caller.client, approval)
	if err != nil {
		return agentLinkFailure("approve the link", err)
	}
	if moved {
		if err := a.links().stopTurns(r.Context(), caller.user, caller.client); err != nil {
			return agentUnavailable("stop the app's running turns", err)
		}
	}
	return a.answerView(w, r, caller, link)
}

// memberWorkspaces lists the repositories of org, which the caller must belong to.
func (a *AgentSessions) memberWorkspaces(r *http.Request, caller agentCaller, org uuid.UUID) ([]agentPlace, *authFailure) {
	scope, err := a.Auth.Members.ForOrg(r.Context(), caller.clerkUser, org)
	if err != nil {
		return nil, classifyAuthError(r, err)
	}
	return a.workspaces(r.Context(), scope.OrgID)
}

func (a *AgentSessions) listWorkspaces(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	org, err := uuid.Parse(r.URL.Query().Get("organization"))
	if err != nil {
		return invalidRequest("organization must be an organization's ID")
	}
	workspaces, failure := a.memberWorkspaces(r, caller, org)
	if failure != nil {
		return failure
	}
	respondJSON(w, http.StatusOK, workspaces)
	return nil
}
