// Agent sessions: /api/agent-sessions lets any app that signs gavel's users in run chat turns in agent
// sandboxes as them, on their own model keys, with the tools of the app's MCP server. Callers are
// signed in by an access token Clerk issued to the app's OAuth client. That proves who the user is
// and which app asks, not that the user wants it to run agents: that takes a link they approve in the
// dashboard, which also says where the agents run (see agent_links.go).
package ui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	agentSessionsPath = "/api/agent-sessions"
	agentLinkPath     = agentSessionsPath + "/link"
	agentTurnsPath    = agentSessionsPath + "/turns"
	// agentLinkPagePath is the dashboard page where users approve an app and manage its link.
	agentLinkPagePath = "/link-app"
	// agentLinkMaxBytes bounds the bodies of link requests.
	agentLinkMaxBytes = 16 << 10
	// agentTurnsPerUser bounds the turns apps run at once as one user.
	agentTurnsPerUser = 3
)

// AgentSessions is the API's front door: it signs callers in, keeps their links and hands turns to
// the linked organization's dashboard.
type AgentSessions struct {
	Auth *Authenticator
	// Enabled is whether there is a sandbox to run agents in; without one the API answers 404.
	Enabled bool
	// LoginClient is gavel login's own OAuth client, whose tokens are not an app's.
	LoginClient string
	// Issuer is the Clerk instance apps sign users in to.
	Issuer string
	DB     *gorm.DB
	// Dashboard serves a request in the organization its context is scoped to.
	Dashboard http.Handler

	mu sync.Mutex
	// running counts the turns of each user.
	running map[uuid.UUID]int
}

// Register serves the API for apps and the one for the dashboard's own pages on mux.
func (a *AgentSessions) Register(mux *http.ServeMux) {
	notFound := func(w http.ResponseWriter, _ *http.Request) {
		writeAuthFailure(w, authFailure{http.StatusNotFound, "not_found", "there is no such agent session route here"})
	}
	mux.HandleFunc(agentSessionsPath+"/", notFound)
	mux.HandleFunc(agentLinksPath, notFound)
	mux.HandleFunc(agentLinksPath+"/", notFound)
	mux.HandleFunc(ProtectedResourcePath+agentSessionsPath, notFound)
	if !a.Enabled {
		return
	}
	resources := protectedResources{publicURL: a.Auth.PublicURL, issuer: a.Issuer}
	mux.HandleFunc("GET "+ProtectedResourcePath+agentSessionsPath, func(w http.ResponseWriter, _ *http.Request) { resources.describe(w, agentSessionsPath) })
	verifier := a.Auth.Access.ForClients(api.AnyClient)
	forApps := func(serve func(http.ResponseWriter, *http.Request, agentCaller) *authFailure) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			caller, failure := a.app(r, verifier)
			if failure == nil {
				failure = serve(w, r, caller)
			}
			if failure != nil {
				if failure.status == http.StatusUnauthorized {
					resources.challenge(w, r, agentSessionsPath)
				}
				writeAuthFailure(w, *failure)
			}
		}
	}
	mux.HandleFunc("PUT "+agentLinkPath, forApps(a.requestLink))
	mux.HandleFunc("GET "+agentLinkPath, forApps(a.showLink))
	mux.HandleFunc("DELETE "+agentLinkPath, forApps(a.dropLink))
	mux.HandleFunc("POST "+agentTurnsPath, forApps(a.turn))
	a.registerApproval(mux)
}

func (a *AgentSessions) links() agentLinks   { return agentLinks{DB: a.DB} }
func (a *AgentSessions) allowLoopback() bool { return loopbackServer(a.Auth.PublicURL) }

// agentCaller is a signed-in user and, for the API for apps, the OAuth client that signed them in.
type agentCaller struct {
	clerkUser string
	user      uuid.UUID
	client    string
}

// app identifies an app acting for a user, by the user's OAuth access token.
func (a *AgentSessions) app(r *http.Request, verifier *api.AccessTokenVerifier) (agentCaller, *authFailure) {
	// Apps call from their servers, which send no Origin; a web page does.
	if r.Header.Get("Origin") != "" {
		return agentCaller{}, &authFailure{http.StatusForbidden, "cross_site_request", "the agent session API takes no requests from web pages"}
	}
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return agentCaller{}, &authFailure{http.StatusUnauthorized, "unauthenticated", "send the user's OAuth access token as Authorization: Bearer <token>"}
	}
	clerkUser, client, err := verifier.VerifyClient(r.Context(), strings.TrimSpace(token))
	if err != nil {
		return agentCaller{}, classifyAuthError(r, err)
	}
	if client == a.LoginClient || client == api.AnyClient {
		return agentCaller{}, &authFailure{http.StatusUnauthorized, "unauthenticated", "the access token is not an app's: sign the user in with your app's own OAuth client"}
	}
	return a.caller(r, clerkUser, client)
}

func (a *AgentSessions) caller(r *http.Request, clerkUser, client string) (agentCaller, *authFailure) {
	user, err := a.Auth.Members.UserID(r.Context(), clerkUser)
	if err != nil {
		return agentCaller{}, classifyAuthError(r, err)
	}
	return agentCaller{clerkUser: clerkUser, user: user, client: client}, nil
}

type agentLinkRequest struct {
	Name    string `json:"name"`
	MCPURL  string `json:"mcpUrl"`
	MCPAuth string `json:"mcpAuth"`
}

func (r *agentLinkRequest) validate(allowLoopback bool) error {
	if r.MCPAuth == "" {
		r.MCPAuth = agentAuthToken
	}
	if r.MCPAuth != agentAuthToken && r.MCPAuth != agentAuthOAuth {
		return errors.New(`mcpAuth must be "token" or "oauth"`)
	}
	return errors.Join(checkAgentLinkName(r.Name), checkAgentMCPURL(r.MCPURL, allowLoopback))
}

// agentPlace is an organization or a workspace, as the APIs name them.
type agentPlace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// agentLinkState is what an app learns of its link.
type agentLinkState struct {
	Status         string      `json:"status"`
	Organization   *agentPlace `json:"organization"`
	Workspace      *agentPlace `json:"workspace"`
	ApprovalURL    string      `json:"approvalURL"`
	PersonalKey    bool        `json:"personalKey"`
	PersonalKeyURL string      `json:"personalKeyURL"`
	MCPAuth        string      `json:"mcpAuth"`
	// MCPSignedIn is whether turns of an oauth link can call the app's MCP server.
	MCPSignedIn bool `json:"mcpSignedIn"`
}

func (a *AgentSessions) requestLink(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	var body agentLinkRequest
	if failure := decodeAgentBody(w, r, agentLinkMaxBytes, &body); failure != nil {
		return failure
	}
	if err := body.validate(a.allowLoopback()); err != nil {
		return invalidRequest(err.Error())
	}
	link, revoked, grant, err := a.links().request(r.Context(), caller.user, caller.client, body)
	if err != nil {
		return agentLinkFailure("record the link", err)
	}
	a.revoke(r.Context(), caller.client, grant)
	if revoked {
		if err := a.links().stopTurns(r.Context(), caller.user, caller.client); err != nil {
			return agentUnavailable("stop the app's running turns", err)
		}
	}
	return a.answerLink(w, r, caller, link)
}

func (a *AgentSessions) showLink(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	link, err := a.links().get(r.Context(), caller.user, caller.client)
	if err != nil {
		return agentLinkFailure("read the link", err)
	}
	return a.answerLink(w, r, caller, link)
}

func (a *AgentSessions) dropLink(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	grant, err := a.links().remove(r.Context(), caller.user, caller.client)
	if err != nil {
		return agentUnavailable("unlink the app", err)
	}
	a.revoke(r.Context(), caller.client, grant)
	// Also when there was no link: an earlier removal may have failed to stop its turns.
	if err := a.links().stopTurns(r.Context(), caller.user, caller.client); err != nil {
		return agentUnavailable("stop the app's running turns", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (a *AgentSessions) answerLink(w http.ResponseWriter, r *http.Request, caller agentCaller, link agentLink) *authFailure {
	key, err := modelkeys.Store{DB: a.DB}.PersonalInUse(r.Context(), caller.user, hostedAgentProvider)
	if err != nil {
		return agentUnavailable("check the user's model key", err)
	}
	signIn, err := a.signInState(r.Context(), link)
	if err != nil {
		return agentUnavailable("read the user's sign-in to the app's tools", err)
	}
	page := a.linkPage(link)
	// The link's page also takes the user's model keys, once it is approved.
	out := agentLinkState{Status: link.Status, ApprovalURL: page, PersonalKey: key != nil, PersonalKeyURL: page,
		MCPAuth: link.MCPAuth, MCPSignedIn: signIn == agentSignInDone || signIn == agentSignInNotNeeded}
	var failure *authFailure
	if out.Organization, out.Workspace, failure = a.places(r, caller, link); failure != nil {
		return failure
	}
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, out)
	return nil
}

// linkPage is where link's user approves and manages it.
func (a *AgentSessions) linkPage(link agentLink) string {
	return strings.TrimSuffix(a.Auth.PublicURL, "/") + agentLinkPagePath + "?client=" + url.QueryEscape(link.ClientID)
}

// signInState is how an approved oauth link stands with its MCP server, and empty for any other.
func (a *AgentSessions) signInState(ctx context.Context, link agentLink) (string, error) {
	if !link.approved() || link.MCPAuth != agentAuthOAuth {
		return "", nil
	}
	return a.links().signInState(ctx, link)
}

// places names where link runs: neither for a pending link or an organization the user has left, and
// no workspace for a repository that is gone.
func (a *AgentSessions) places(r *http.Request, caller agentCaller, link agentLink) (organization, workspace *agentPlace, failure *authFailure) {
	if !link.approved() {
		return nil, nil, nil
	}
	orgs, err := a.Auth.Members.Orgs(r.Context(), caller.clerkUser)
	if err != nil {
		return nil, nil, classifyAuthError(r, err)
	}
	for _, org := range orgs {
		if org.ID != *link.OrgID {
			continue
		}
		workspaces, failure := a.workspaces(r.Context(), org.ID)
		if failure != nil {
			return nil, nil, failure
		}
		for _, candidate := range workspaces {
			if candidate.ID == *link.Workspace {
				workspace = &candidate
			}
		}
		return &agentPlace{ID: org.ID.String(), Name: org.Name}, workspace, nil
	}
	return nil, nil, nil
}

func (a *AgentSessions) workspaces(ctx context.Context, org uuid.UUID) ([]agentPlace, *authFailure) {
	projects, err := HostedWorkspaces{DB: a.DB}.Projects(ctx, org)
	if err != nil {
		return nil, agentUnavailable("list the organization's repositories", err)
	}
	out := make([]agentPlace, 0, len(projects))
	for _, project := range projects {
		out = append(out, agentPlace{ID: project.Dir, Name: project.Name})
	}
	return out, nil
}

// agentLinkFailure answers an error of agentLinks.
func agentLinkFailure(what string, err error) *authFailure {
	switch {
	case errors.Is(err, errNotLinked):
		return &authFailure{http.StatusNotFound, "not_linked", "the app has no link to this user's Gavel account"}
	case errors.Is(err, errLinkNameFixed):
		return &authFailure{http.StatusConflict, "name_fixed", "an approved link keeps its name; remove the link to ask for one under another name"}
	case errors.Is(err, errTooManyPending):
		return &authFailure{http.StatusTooManyRequests, "too_many_links", "too many apps already wait for this user's approval"}
	case errors.Is(err, errLinkChanged):
		return &authFailure{http.StatusConflict, "link_changed", "the app changed its request; check it again"}
	}
	return agentUnavailable(what, err)
}

// agentAccessKey marks a request AgentSessions hands to a dashboard with its agentAccess. The
// dashboard's own callers can't set it.
type agentAccessKey struct{}

func (a *AgentSessions) turn(w http.ResponseWriter, r *http.Request, caller agentCaller) *authFailure {
	link, err := a.links().get(r.Context(), caller.user, caller.client)
	if errors.Is(err, errNotLinked) {
		return &authFailure{http.StatusForbidden, "not_linked", "ask for a link and have the user approve it first"}
	}
	if err != nil {
		return agentUnavailable("read the link", err)
	}
	if !link.approved() {
		return &authFailure{http.StatusForbidden, "link_pending", "the user has not approved this app yet"}
	}
	scope, err := a.Auth.Members.ForOrg(r.Context(), caller.clerkUser, *link.OrgID)
	if err != nil {
		return classifyAuthError(r, err)
	}
	if !a.admit(caller.user) {
		return &authFailure{http.StatusTooManyRequests, "too_many_turns", "this user's apps already run as many turns as they may at once; wait for one to end"}
	}
	defer a.leave(caller.user)
	ctx := tenant.WithMembershipCheck(tenant.WithScope(r.Context(), scope), a.Auth.Members.CheckMembership)
	a.Dashboard.ServeHTTP(w, r.WithContext(context.WithValue(ctx, agentAccessKey{}, agentAccess{link: link, page: a.linkPage(link), allowLoopback: a.allowLoopback()})))
	return nil
}

func (a *AgentSessions) admit(user uuid.UUID) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running[user] >= agentTurnsPerUser {
		return false
	}
	if a.running == nil {
		a.running = map[uuid.UUID]int{}
	}
	a.running[user]++
	return true
}

func (a *AgentSessions) leave(user uuid.UUID) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running[user]--; a.running[user] <= 0 {
		delete(a.running, user)
	}
}
