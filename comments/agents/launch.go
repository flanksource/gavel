package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
	commentapi "github.com/flanksource/gavel/comments/clicky"
	"github.com/google/uuid"
)

// RunOptions are a run target's runOptions in captain's run-request shape:
// Presets replace the prompt frontmatter's when set, Spec is layered over the
// frontmatter, Variables feed the template below the host's own, and
// Instructions are appended to the thread the session is given.
type RunOptions struct {
	Presets      []string       `json:"presets,omitempty"`
	Spec         *api.Spec      `json:"spec,omitempty"`
	Variables    map[string]any `json:"variables,omitempty"`
	Instructions string         `json:"instructions,omitempty"`
}

// HostVariables are the template variables every run sets; a run's own
// variables of the same name are overridden.
// propose is true when the delivery's edits policy is comments.EditsPropose.
var HostVariables = []string{"dir", "scope", "target", "actor", "gavelExecutable", "message", "propose"}

func decodeRunOptions(raw json.RawMessage) (RunOptions, error) {
	var options RunOptions
	if len(raw) == 0 {
		return options, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&options); err != nil && !errors.Is(err, io.EOF) {
		return RunOptions{}, fmt.Errorf("%w: runOptions: %v", comments.ErrInvalid, err)
	}
	return options, nil
}

// sessionRequest is a managed session for threads (one scope's, the first
// leading), or with none for the page Target ahead of its threads: what it
// runs, as which agent, where.
type sessionRequest struct {
	Threads []comments.Comment
	// Target is the page a session without threads starts for; one with threads works on the first's.
	Target comments.Target
	// Name titles the run's task; empty names it after its prompt.
	Name    string
	Dir     string
	Agent   comments.Actor
	Prompt  string
	Options RunOptions
	// Edits is the delivery's edits policy: comments.EditsDirect or EditsPropose.
	Edits string
}

// launch starts a new managed session for the threads.
func (d delivery) launch(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) (AgentRun, error) {
	run := AgentRun{RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: targetLabel(target)}, Edits: target.Edits}
	session := comments.ManagedSession{ScopeURI: threads[0].Target.ScopeURI, GroupKey: target.GroupKey, Prompt: target.Prompt, RunOptions: target.RunOptions, Label: firstLine(threads[0].Body)}
	return d.start(ctx, threadStart(threads, session, run, target.Fresh))
}

// resume restarts an ended managed session with its recorded prompt and run
// options, resuming its conversation with the threads under this delivery's edits policy.
func (d delivery) resume(ctx context.Context, threads []comments.Comment, session comments.ManagedSession, edits string) (AgentRun, error) {
	run := AgentRun{SessionID: session.ID, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: session.Label}, Edits: edits}
	return d.start(ctx, threadStart(threads, session, run, false))
}

// sessionStart is what start launches: Session on Target of Tenant, for
// Threads, or with none ahead of the page's threads.
type sessionStart struct {
	Tenant  string
	Target  comments.Target
	Threads []comments.Comment
	Session comments.ManagedSession
	Run     AgentRun
	Fresh   bool
	// Started receives the session id the run reports, or why it reported none; nil when no one waits.
	Started chan<- startOutcome
}

func threadStart(threads []comments.Comment, session comments.ManagedSession, run AgentRun, fresh bool) sessionStart {
	return sessionStart{Tenant: threads[0].TenantID, Target: threads[0].Target, Threads: threads, Session: session, Run: run, Fresh: fresh}
}

// start claims the threads for a new gavel agent and launches session's prompt
// for them, resuming session.ID when set, recording the session it reports.
func (d delivery) start(ctx context.Context, s sessionStart) (AgentRun, error) {
	s.Run = d.stamp(s.Run)
	dir, err := d.sessionDir(ctx, s.Target, s.Session)
	if err != nil {
		return s.Run, err
	}
	agent := comments.Actor{Kind: "agent", ID: "gavel:" + uuid.NewString(), Label: "Gavel agent"}
	s.Run.ActorID = agent.ID
	if s.Threads, err = d.claim(ctx, s.Threads, agent, s.Run); err != nil {
		return s.Run, err
	}
	prepared, err := d.prepare(ctx, s, agent, dir)
	if err != nil {
		return s.Run, err
	}
	run, err := d.Bridge.Launch(prepared.ctx, prepared.invocation)
	if err != nil {
		return s.Run, fmt.Errorf("starting an agent session for %s: %w", startedFor(s), err)
	}
	return prepared.recorder.launched(run.RunID)
}

// sessionDir is where session runs. A resumed one runs where it always has: its
// transcript, and the worktree it was changing, belong to that directory.
func (d delivery) sessionDir(ctx context.Context, target comments.Target, session comments.ManagedSession) (string, error) {
	if session.ID != "" && session.CWD != "" {
		return session.CWD, nil
	}
	return d.Workdir(ctx, target)
}

// preparedRun is a session's prompt run ready for captain to launch under ctx,
// whose recorder keeps the threads up to date with it.
type preparedRun struct {
	ctx        context.Context
	invocation captaincli.PromptInvocation
	recorder   *runRecorder
}

// prepare builds the run s starts as agent in dir. A group's session that
// captain cannot resume is replaced by a new one on the same model, which the
// group follows; one a person chose is not.
func (d delivery) prepare(ctx context.Context, s sessionStart, agent comments.Actor, dir string) (*preparedRun, error) {
	session := s.Session
	options, err := decodeRunOptions(session.RunOptions)
	if err != nil {
		return nil, err
	}
	name := ""
	if len(s.Threads) == 0 {
		name = session.Label
	}
	invocation, err := d.invocation(sessionRequest{Threads: s.Threads, Target: s.Target, Name: name, Dir: dir, Agent: agent, Prompt: session.Prompt, Options: options, Edits: s.Run.Edits})
	if err != nil {
		return nil, err
	}
	invocation.Options.Resume = session.ID
	if session.GroupKey != "" {
		invocation.SessionKey = s.Tenant + "/" + session.ScopeURI + "/" + session.GroupKey
		if session.ID != "" {
			invocation.Options.ResumeFallback = fallbackModel(session, options)
		}
	}
	invocation.Fresh = s.Fresh
	// The session outlives this request; it keeps the request's values (the
	// host's database, principal and prompt sources) but not its cancellation.
	background, err := d.promptRunContext(context.WithoutCancel(ctx), dir)
	if err != nil {
		return nil, err
	}
	session.CWD = dir
	recorder := &runRecorder{delivery: d, ctx: background, tenant: s.Tenant, threads: s.Threads, run: s.Run, session: session, started: s.Started}
	invocation.OnEvent, invocation.OnComplete = recorder.event, recorder.complete
	return &preparedRun{ctx: background, invocation: invocation, recorder: recorder}, nil
}

// fallbackModel is the model a session that cannot be resumed is replaced on:
// the one its run options choose, else the one it reported running.
func fallbackModel(session comments.ManagedSession, options RunOptions) string {
	if options.Spec != nil && options.Spec.Name != "" {
		return options.Spec.Name
	}
	return session.Model
}

// startedFor names what a session starts for in a message: its threads, or its page.
func startedFor(s sessionStart) string {
	if len(s.Threads) == 0 {
		return "page " + s.Target.URI
	}
	return threadIDs(s.Threads)
}

// invocation is the prompt run a session starts (or previews): the chosen
// prompt with the host's variables over the request's, and the thread tools
// attached whatever the prompt declares.
func (d delivery) invocation(session sessionRequest) (captaincli.PromptInvocation, error) {
	gavel, err := os.Executable()
	if err != nil {
		return captaincli.PromptInvocation{}, fmt.Errorf("locate the gavel executable for the session: %w", err)
	}
	o := messageOptions{BaseURL: d.BaseURL, Edits: session.Edits, Dir: session.Dir, Instructions: session.Options.Instructions}
	lead, message, tools := session.Target, readyMessage(session.Target, o), []api.ToolDefinition(nil)
	if len(session.Threads) > 0 {
		lead, tools = session.Threads[0].Target, threadTools(d.service, session.Threads, session.Agent, session.Edits)
		if message, err = sessionMessage(session.Threads, o); err != nil {
			return captaincli.PromptInvocation{}, err
		}
	}
	vars := maps.Clone(session.Options.Variables)
	if vars == nil {
		vars = map[string]any{}
	}
	maps.Copy(vars, map[string]any{
		"dir": session.Dir, "scope": lead.ScopeURI, "target": lead.URI,
		"actor": commentapi.EncodeActor(session.Agent), "gavelExecutable": gavel, "message": message,
		"propose": session.Edits == comments.EditsPropose, "waiting": len(session.Threads) == 0,
	})
	encoded, err := json.Marshal(vars)
	if err != nil {
		return captaincli.PromptInvocation{}, fmt.Errorf("encode the session's variables: %w", err)
	}
	options := captaincli.AIPromptOptions{Vars: string(encoded), Spec: runSpec(session.Options.Spec, session.Edits)}
	if session.Options.Presets != nil {
		options.Presets, options.PresetsSet = session.Options.Presets, true
	}
	prompt, name := strings.TrimSpace(session.Prompt), session.Name
	if name == "" {
		name = prompt
	}
	return captaincli.PromptInvocation{
		Reference: prompt, Name: name, Options: options,
		// The session's input is its variables; the host's own stdin is never the prompt's.
		Stdin: strings.NewReader(""),
		Tools: tools,
	}, nil
}

// proposeDeniedTools are the file-writing tools a propose-mode run never gets:
// gavel commits its edits from propose_change itself.
var proposeDeniedTools = []string{"Edit", "Write", "MultiEdit", "NotebookEdit"}

// runSpec is the request layer a session runs with over its prompt's
// frontmatter: the run's own spec, with proposeDeniedTools denied in propose
// mode (a request layer's tool keys win over the frontmatter's).
func runSpec(spec *api.Spec, edits string) *api.Spec {
	if edits != comments.EditsPropose {
		return spec
	}
	deny := api.Spec{Permissions: api.Permissions{Tools: api.Tools{}}}
	for _, tool := range proposeDeniedTools {
		deny.Permissions.Tools[tool] = api.ToolPolicyDeny
	}
	if spec == nil {
		return &deny
	}
	merged := spec.Merge(deny)
	return &merged
}

// promptRunContext resolves prompts as captain does in dir (the project's
// .captain/prompts, ~/.captain/prompts and configured dirs) plus the delivery's
// host sources: gavel's library, the host layer and the host's tool catalog.
func (d delivery) promptRunContext(ctx context.Context, dir string) (context.Context, error) {
	ctx, err := captaincli.PromptContext(captaincli.ContextWithPromptSources(ctx, d.PromptSources), dir)
	if err != nil {
		return nil, fmt.Errorf("resolve prompts in %s: %w", dir, err)
	}
	return ctx, nil
}

// threadIDs names the threads in a message: "thread <id>" or "threads <id>, <id>".
func threadIDs(threads []comments.Comment) string {
	ids := make([]string, 0, len(threads))
	for _, thread := range threads {
		ids = append(ids, thread.ID)
	}
	if len(ids) == 1 {
		return "thread " + ids[0]
	}
	return "threads " + strings.Join(ids, ", ")
}

func firstLine(text string) string {
	return strings.TrimSpace(strings.SplitN(strings.TrimSpace(text), "\n", 2)[0])
}
