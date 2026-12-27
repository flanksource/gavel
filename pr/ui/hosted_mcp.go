// The hosted dashboard's MCP server: /mcp lets an MCP client, such as Claude, test, lint and verify
// a git ref of an organization's repositories in sandbox jobs, as the member who signed it in. Each
// tool calls the dashboard's own routes, so what those check holds here too.
package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	// MCPPath serves the MCP endpoint. MCPPath/<organization> acts in that organization, for a
	// member of several whose client can't send X-Gavel-Org.
	MCPPath = "/mcp"
	// MCPMetadataPath serves the OAuth metadata (RFC 9728) of the endpoint, which follows it.
	MCPMetadataPath = "/.well-known/oauth-protected-resource"

	mcpMaxRequest = 1 << 20
	// mcpMaxWait keeps a waiting call under the minute many clients and proxies allow one.
	mcpMaxWait     = 50 * time.Second
	mcpMaxLogLines = 2000
	mcpMaxLogBytes = 256 << 10
	// mcpMaxFailures and mcpMaxMessage bound what run_status tells of one run's failures.
	mcpMaxFailures = 25
	mcpMaxMessage  = 800

	mcpInstructions = "Gavel tests and lints an organization's git repositories in sandbox jobs. " +
		"test, lint and verify start the jobs for a git ref and return at once; follow them with run_status and its wait_seconds until done is true. " +
		"A repository whose .gavel.yaml has a test matrix, partitions or shards gets one job per cell, run in parallel. " +
		"Commits must be pushed first: uncommitted and unpushed work can't be tested here."
)

// MCP is the hosted MCP endpoint. It answers only OAuth access tokens Clerk issued to Clients.
type MCP struct {
	Auth *Authenticator
	// Clients are the OAuth client IDs whose tokens are accepted, or api.AnyClient.
	Clients []string
	// Issuer is the Clerk instance MCP clients sign in to.
	Issuer string
	// Dashboard serves a request in the organization its context is scoped to.
	Dashboard http.Handler
	// Poll is how often a waiting run_status looks again; 0 is every 2 seconds.
	Poll time.Duration
}

// Register serves the endpoint and its metadata on mux, beside the dashboard's own sign-in.
func (m *MCP) Register(mux *http.ServeMux) {
	verifier := *m.Auth
	verifier.Access = m.Auth.Access.ForClients(m.Clients...)
	transport := m.transport()
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { m.serve(w, r, &verifier, transport) })
	mux.Handle(MCPPath, serve)
	mux.Handle(MCPPath+"/{org}", serve)
	mux.HandleFunc("GET "+MCPMetadataPath+MCPPath, m.metadata)
	mux.HandleFunc("GET "+MCPMetadataPath+MCPPath+"/{org}", m.metadata)
}

func (m *MCP) metadata(w http.ResponseWriter, r *http.Request) {
	// It holds nothing of a user's, and browser-based clients read it from their own origin.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	respondJSON(w, http.StatusOK, map[string]any{
		"resource": m.resource(r), "authorization_servers": []string{m.Issuer}, "resource_name": "Gavel",
		"scopes_supported": []string{"openid", "profile", "email", "offline_access"}, "bearer_methods_supported": []string{"header"},
	})
}

func (m *MCP) publicURL() string { return strings.TrimSuffix(m.Auth.PublicURL, "/") }

// endpointPath is the path of the endpoint r is about.
func endpointPath(r *http.Request) string {
	if org := r.PathValue("org"); org != "" {
		return MCPPath + "/" + url.PathEscape(org)
	}
	return MCPPath
}

func (m *MCP) resource(r *http.Request) string { return m.publicURL() + endpointPath(r) }

func (m *MCP) serve(w http.ResponseWriter, r *http.Request, auth *Authenticator, next http.Handler) {
	// Clients that aren't web pages send no Origin; a page on another site does.
	if origin := r.Header.Get("Origin"); origin != "" && origin != m.publicURL() {
		writeAuthFailure(w, authFailure{http.StatusForbidden, "cross_site_request", "the MCP endpoint takes no requests from web pages"})
		return
	}
	var caller api.ClerkIdentity
	var failure *authFailure
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		failure = &authFailure{http.StatusUnauthorized, "unauthenticated", "sign in with OAuth to use Gavel over MCP"}
	} else {
		user, err := auth.Access.Verify(r.Context(), strings.TrimSpace(token))
		if err != nil {
			failure = classifyAuthError(r, err)
		} else {
			caller.UserID = user
		}
	}
	if org := r.PathValue("org"); org != "" {
		r.Header.Set("X-Gavel-Org", org)
	}
	var scope tenant.Scope
	if failure == nil {
		if scope, failure = auth.scope(r, caller); failure != nil && failure.code == "no_active_org" {
			failure.message += "; or connect to " + m.publicURL() + MCPPath + "/<organization>"
		}
	}
	if failure != nil {
		if failure.status == http.StatusUnauthorized {
			challenge := "Bearer "
			if r.Header.Get("Authorization") != "" {
				challenge += `error="invalid_token", `
			}
			w.Header().Set("WWW-Authenticate", challenge+fmt.Sprintf("resource_metadata=%q", m.publicURL()+MCPMetadataPath+endpointPath(r)))
		}
		writeAuthFailure(w, *failure)
		return
	}
	ctx := tenant.WithMembershipCheck(tenant.WithScope(r.Context(), scope), auth.Members.CheckMembership)
	r = r.WithContext(ctx)
	r.Body = http.MaxBytesReader(w, r.Body, mcpMaxRequest)
	next.ServeHTTP(w, r)
}

func (m *MCP) transport() http.Handler {
	version := Build.Version
	if version == "" {
		version = "dev"
	}
	s := server.NewMCPServer("gavel", version, server.WithToolCapabilities(false), server.WithInstructions(mcpInstructions), server.WithRecovery())
	project := mcp.WithString("project", mcp.Required(), mcp.Description("Repository as the projects tool names it, such as owner/name."))
	ref := mcp.WithString("ref", mcp.Required(), mcp.Description("Branch, tag, commit SHA or pull/<number>/head. It must be on a branch or tag of the repository."))
	cells := mcp.WithArray("cells", mcp.WithStringItems(), mcp.Description("Only these test cells of the commit's .gavel.yaml, such as DB=postgres,partition=unit; omit to run all of them."))
	reads := []mcp.ToolOption{mcp.WithReadOnlyHintAnnotation(true), mcp.WithDestructiveHintAnnotation(false), mcp.WithOpenWorldHintAnnotation(false)}
	starts := []mcp.ToolOption{mcp.WithReadOnlyHintAnnotation(false), mcp.WithDestructiveHintAnnotation(false), mcp.WithOpenWorldHintAnnotation(false)}
	add := func(name, description string, handler func(context.Context, mcp.CallToolRequest) (any, error), options ...mcp.ToolOption) {
		s.AddTool(mcp.NewTool(name, append([]mcp.ToolOption{mcp.WithDescription(description)}, options...)...), mcpHandler(name, handler))
	}
	add("projects", "List the organization's repositories.", m.projects, reads...)
	add("branches", "List a repository's branches and its default branch.", m.branches, append(reads, project)...)
	add("test", "Test a git ref of a repository in sandbox jobs, one per test cell its .gavel.yaml configures. Returns the runs it started.",
		m.start(projectActionTest), append(starts, project, ref, cells)...)
	add("lint", "Lint a git ref of a repository in a sandbox job. Returns the run it started.",
		m.start(projectActionLint), append(starts, project, ref)...)
	add("verify", "Test and lint a git ref of a repository in sandbox jobs, to say whether it is good to merge. Returns the runs it started.",
		m.start(hostedActionVerify), append(starts, project, ref, cells)...)
	add("run_status", "Say how runs are doing: whether all are done and passed, and each failed test and lint error. Give the group or the run IDs test, lint or verify returned.",
		m.runStatus, append(reads,
			mcp.WithString("group", mcp.Description("Group ID of the runs one call started.")),
			mcp.WithArray("runs", mcp.WithStringItems(), mcp.Description("Run IDs, in place of a group.")),
			mcp.WithInteger("wait_seconds", mcp.Min(0), mcp.Max(mcpMaxWait.Seconds()), mcp.Description("Wait up to this long for the runs to finish before answering.")))...)
	add("run_log", "Read the end of a finished run's log.", m.runLog, append(reads,
		mcp.WithString("run", mcp.Required(), mcp.Description("Run ID.")),
		mcp.WithInteger("lines", mcp.Min(1), mcp.Max(mcpMaxLogLines), mcp.Description("How many lines from the end; 200 by default.")))...)
	// mcp-go's own check refuses proxied requests that reach it over loopback; serve checks the
	// Origin instead. Nothing is pushed to a client, so there is no stream to open.
	return server.NewStreamableHTTPServer(s, server.WithStateLess(true), server.WithDisableStreaming(true), server.WithDisableLocalhostProtection(true))
}

// mcpHandler answers a tool call with handler's text, or its value as JSON.
func mcpHandler(name string, handler func(context.Context, mcp.CallToolRequest) (any, error)) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		value, err := handler(ctx, request)
		scope := tenant.Current(ctx)
		logger.Infof("mcp: org=%s user=%s tool=%s ok=%t", scope.OrgID, scope.UserID, name, err == nil)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if text, ok := value.(string); ok {
			return mcp.NewToolResultText(text), nil
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encode the result of %s: %w", name, err)
		}
		return mcp.NewToolResultStructured(json.RawMessage(encoded), string(encoded)), nil
	}
}

// call serves one of the dashboard's routes in ctx's organization, as ctx's user.
func (m *MCP) call(ctx context.Context, method, path string, body any) ([]byte, error) {
	return m.respond(ctx, method, path, body, &bufferedResponse{header: http.Header{}, status: http.StatusOK})
}

// respond is call, with the answer going through response.
func (m *MCP) respond(ctx context.Context, method, path string, body any, response *bufferedResponse) ([]byte, error) {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, path, payload)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	m.Dashboard.ServeHTTP(response, request)
	if response.status >= http.StatusBadRequest {
		var failure struct{ Error string }
		if json.Unmarshal(response.body.Bytes(), &failure) == nil && failure.Error != "" {
			return nil, errors.New(failure.Error)
		}
		return nil, fmt.Errorf("%s %s: HTTP %d", method, path, response.status)
	}
	return response.body.Bytes(), nil
}

func (m *MCP) get(ctx context.Context, path string, into any) error {
	data, err := m.call(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("read the answer of %s: %w", path, err)
	}
	return nil
}

func projectPath(name, rest string) string {
	return "/api/projects/" + url.PathEscape(name) + rest
}

func (m *MCP) projects(ctx context.Context, _ mcp.CallToolRequest) (any, error) {
	var projects []struct {
		Name string `json:"name"`
	}
	if err := m.get(ctx, "/api/projects", &projects); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(projects))
	for _, project := range projects {
		names = append(names, project.Name)
	}
	return map[string]any{"projects": names}, nil
}

func (m *MCP) branches(ctx context.Context, request mcp.CallToolRequest) (any, error) {
	project, err := request.RequireString("project")
	if err != nil {
		return nil, err
	}
	data, err := m.call(ctx, http.MethodGet, projectPath(project, "/branches"), nil)
	return json.RawMessage(data), err
}

// mcpStarted is what a tool that starts runs answers.
type mcpStarted struct {
	Group string             `json:"group,omitempty"`
	Runs  []projectActionRun `json:"runs"`
	Next  string             `json:"next"`
}

func (m *MCP) start(action projectAction) func(context.Context, mcp.CallToolRequest) (any, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (any, error) {
		project, err := request.RequireString("project")
		if err != nil {
			return nil, err
		}
		ref, err := request.RequireString("ref")
		if err != nil {
			return nil, err
		}
		if ref == "" {
			return nil, errors.New("ref is empty: name a branch, a tag or a commit")
		}
		data, err := m.call(ctx, http.MethodPost, projectPath(project, "/actions"),
			projectActionRequest{Action: action, Ref: ref, Cells: request.GetStringSlice("cells", nil)})
		if err != nil {
			return nil, err
		}
		var status projectActionStatus
		if err := json.Unmarshal(data, &status); err != nil {
			return nil, fmt.Errorf("read the started runs: %w", err)
		}
		started := mcpStarted{Group: status.Group, Runs: status.Runs, Next: "call run_status with this group and wait_seconds until done is true"}
		if len(started.Runs) == 0 {
			kind := action
			if kind == hostedActionVerify {
				kind = projectActionTest
			}
			started.Runs = []projectActionRun{{RunID: status.RunID, Kind: string(kind), Href: status.Href}}
			started.Next = "call run_status with this run ID and wait_seconds until done is true"
		}
		for i := range started.Runs {
			started.Runs[i].Href = m.publicURL() + started.Runs[i].Href
		}
		return started, nil
	}
}

// mcpRun is one run as run_status tells of it.
type mcpRun struct {
	RunID   string `json:"runId"`
	Kind    string `json:"kind"`
	Cell    string `json:"cell,omitempty"`
	Project string `json:"project,omitempty"`
	SHA     string `json:"sha,omitempty"`
	Status  string `json:"status"`
	// Message says why the run waits or never ran.
	Message  string       `json:"message,omitempty"`
	ExitCode *int         `json:"exitCode,omitempty"`
	Failures []mcpFailure `json:"failures,omitempty"`
	// MoreFailures counts the failures left out.
	MoreFailures int    `json:"moreFailures,omitempty"`
	Href         string `json:"href"`
}

// mcpFailure is a failed test or a lint violation.
type mcpFailure struct {
	Name    string `json:"name"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message,omitempty"`
}

type mcpStatus struct {
	Done bool `json:"done"`
	// Passed is set once the runs are done.
	Passed *bool    `json:"passed,omitempty"`
	Runs   []mcpRun `json:"runs"`
}

func (m *MCP) runStatus(ctx context.Context, request mcp.CallToolRequest) (any, error) {
	group, ids := request.GetString("group", ""), request.GetStringSlice("runs", nil)
	query := url.Values{}
	switch {
	case (group == "") == (len(ids) == 0):
		return nil, errors.New("give either the group or the runs that test, lint or verify returned")
	case group != "":
		query.Set("group", group)
	default:
		for i, id := range ids {
			run, err := uuid.Parse(id)
			if err != nil {
				return nil, fmt.Errorf("%q is not a run ID", id)
			}
			ids[i] = run.String()
		}
		ids = slices.Compact(slices.Sorted(slices.Values(ids)))
		if len(ids) > sandboxRunsLimit {
			return nil, fmt.Errorf("%d runs are more than the %d one call tells of", len(ids), sandboxRunsLimit)
		}
		query["id"] = ids
	}
	wait := min(time.Duration(max(request.GetInt("wait_seconds", 0), 0))*time.Second, mcpMaxWait)
	deadline := time.Now().Add(wait)
	poll := m.Poll
	if poll == 0 {
		poll = 2 * time.Second
	}
	for {
		var runs []sandboxRun
		if err := m.get(ctx, "/api/sandbox-runs?"+query.Encode(), &runs); err != nil {
			return nil, err
		}
		if len(runs) == 0 {
			return nil, errors.New("this organization has no such runs")
		}
		for _, id := range ids {
			if !slices.ContainsFunc(runs, func(run sandboxRun) bool { return run.ID.String() == id }) {
				return nil, fmt.Errorf("this organization has no run %s", id)
			}
		}
		done := !slices.ContainsFunc(runs, func(run sandboxRun) bool { return !run.ended() })
		if done || !time.Now().Add(poll).Before(deadline) {
			return m.status(ctx, runs, done)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
}

// ended reports a run that reports nothing more.
func (r sandboxRun) ended() bool {
	return r.Lost || !slices.Contains([]string{"queued", "provisioning", "running"}, r.Status)
}

func (m *MCP) status(ctx context.Context, runs []sandboxRun, done bool) (mcpStatus, error) {
	status := mcpStatus{Done: done, Runs: make([]mcpRun, 0, len(runs))}
	passed := true
	// The newest run comes first; read in the order they started.
	for _, run := range slices.Backward(runs) {
		var spec struct{ Cell string }
		if err := json.Unmarshal(run.Spec, &spec); err != nil {
			return status, fmt.Errorf("read the spec of run %s: %w", run.ID, err)
		}
		view := mcpRun{
			RunID: run.ID.String(), Kind: run.Kind, Cell: spec.Cell, Project: run.Repo, SHA: run.SHA,
			Status: run.Phase, Message: run.StatusMessage, ExitCode: run.ExitCode, Href: m.publicURL() + "/runs/" + run.ID.String(),
		}
		if run.Lost {
			view.Status = "lost"
		}
		if run.Status != "succeeded" {
			passed = false
		}
		if run.ended() && run.Status != "succeeded" {
			for _, result := range run.ResultRuns {
				var snapshot testui.Snapshot
				if err := m.get(ctx, projectPath(run.Repo, "/ci-runs/"+url.PathEscape(result)), &snapshot); err != nil {
					return status, fmt.Errorf("read the results of run %s: %w", run.ID, err)
				}
				view.Failures = append(view.Failures, snapshotFailures(snapshot)...)
			}
			if more := len(view.Failures) - mcpMaxFailures; more > 0 {
				view.Failures, view.MoreFailures = view.Failures[:mcpMaxFailures], more
			}
		}
		status.Runs = append(status.Runs, view)
	}
	if done {
		status.Passed = &passed
	}
	return status, nil
}

// snapshotFailures are the failed tests, lint violations and errors of a results snapshot. Warnings
// and notes fail no run.
func snapshotFailures(snapshot testui.Snapshot) []mcpFailure {
	var failures []mcpFailure
	if snapshot.Error != "" {
		failures = append(failures, mcpFailure{Name: "run", Message: clip(snapshot.Error)})
	}
	var walk func(tests []parsers.Test)
	walk = func(tests []parsers.Test) {
		for _, test := range tests {
			before := len(failures)
			walk(test.Children)
			// A parent whose children all pass can still fail of its own.
			if !test.Failed && !test.TimedOut || len(failures) > before {
				continue
			}
			message := test.Message
			if message == "" {
				message = test.Stderr
			}
			if message == "" {
				message = test.Stdout
			}
			failures = append(failures, mcpFailure{Name: test.FullName(), File: test.File, Line: test.Line, Message: clip(message)})
		}
	}
	walk(snapshot.Tests)
	for _, linter := range snapshot.Lint {
		if linter == nil || linter.Skipped {
			continue
		}
		if linter.Error != "" {
			failures = append(failures, mcpFailure{Name: linter.Linter, Message: clip(linter.Error)})
		}
		for _, violation := range linter.Violations {
			if violation.Severity == models.SeverityWarning || violation.Severity == models.SeverityInfo {
				continue
			}
			failure := mcpFailure{Name: linter.Linter, File: violation.File, Line: violation.Line}
			if violation.Message != nil {
				failure.Message = clip(*violation.Message)
			}
			failures = append(failures, failure)
		}
	}
	return failures
}

// clip keeps the end of a long message, where a failure says what went wrong.
func clip(message string) string {
	message = strings.TrimSpace(message)
	if len(message) <= mcpMaxMessage {
		return message
	}
	return "…" + strings.ToValidUTF8(message[len(message)-mcpMaxMessage:], "")
}

func (m *MCP) runLog(ctx context.Context, request mcp.CallToolRequest) (any, error) {
	run, err := request.RequireString("run")
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(run)
	if err != nil {
		return nil, fmt.Errorf("%q is not a run ID", run)
	}
	log := &bufferedResponse{header: http.Header{}, status: http.StatusOK, tail: mcpMaxLogBytes}
	if _, err := m.respond(ctx, http.MethodGet, "/api/sandbox-runs/"+id.String()+"/log", nil, log); err != nil {
		return nil, err
	}
	log.trim()
	lines := strings.Split(strings.TrimRight(strings.ToValidUTF8(log.body.String(), ""), "\n"), "\n")
	keep := min(max(request.GetInt("lines", 200), 1), mcpMaxLogLines)
	left := max(len(lines)-keep, 0)
	if lines = lines[left:]; left+log.dropped > 0 {
		lines = append([]string{fmt.Sprintf("(%d earlier lines left out)", left+log.dropped)}, lines...)
	} else if log.truncated {
		lines = append([]string{"(beginning of line truncated)"}, lines...)
	}
	return strings.Join(lines, "\n"), nil
}
