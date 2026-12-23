package agents_test

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	captainsession "github.com/flanksource/captain/pkg/session"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/agents"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// routing drives the tools of one AI routing run as its agent would.
type routing struct {
	run captaincli.PromptInvocation
	ids []any
}

func (r routing) call(ctx context.Context, name string, input map[string]any) (map[string]any, error) {
	GinkgoHelper()
	i := slices.IndexFunc(r.run.Tools, func(t api.ToolDefinition) bool { return t.Name == name })
	Expect(i).To(BeNumerically(">=", 0), "the routing run has no tool "+name)
	out, err := r.run.Tools[i].Handler(ctx, input)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(map[string]any{"result": out})
	Expect(err).NotTo(HaveOccurred())
	var decoded map[string]any
	Expect(json.Unmarshal(encoded, &decoded)).To(Succeed())
	return decoded, nil
}

func (r routing) sessions(ctx context.Context) []string {
	GinkgoHelper()
	listed, err := r.call(ctx, "list_sessions", map[string]any{})
	Expect(err).NotTo(HaveOccurred())
	ids := []string{}
	for _, session := range listed["result"].([]any) {
		ids = append(ids, session.(map[string]any)["id"].(string))
	}
	return ids
}

func (r routing) deliver(ctx context.Context, session string) error {
	_, err := r.call(ctx, "deliver_to_session", map[string]any{"threads": r.ids, "sessionId": session, "reason": "It is changing this page"})
	return err
}

var _ = Describe("AI delivery", Ordered, func() {
	var f *fixture
	var worktree, elsewhere string
	hourAgo := time.Now().Add(-time.Hour).UTC()
	monthAgo := time.Now().Add(-30 * 24 * time.Hour).UTC()

	BeforeAll(func(ctx SpecContext) {
		rule := comments.Route{Source: "db:path:pages/ruled", Target: comments.DeliverTarget{Kind: "run", Prompt: "editor-comments", Edits: comments.EditsPropose, RunOptions: json.RawMessage(`{"instructions":"Be brief"}`)}}
		f = newFixture(ctx, "comment_ai_delivery", pageRules{rules: map[string]comments.Route{"ruled": rule}})
		root := GinkgoT().TempDir()
		worktree, elsewhere = filepath.Join(root, "feature"), GinkgoT().TempDir()
		for _, args := range [][]string{
			{"init", "-q"},
			{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init"},
			{"worktree", "add", "-q", worktree},
		} {
			out, err := exec.CommandContext(ctx, "git", append([]string{"-C", f.dir}, args...)...).CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}
		f.bridge.Sessions = append(f.bridge.Sessions,
			captaincli.SessionRecord{ID: "in-worktree", Source: "claude", Model: "claude-opus", Slug: "feature-work", Live: &captaincli.SessionLiveWire{CWD: worktree}},
			captaincli.SessionRecord{ID: "unrelated", Source: "claude", Model: "claude-opus", Slug: "other-repo", Live: &captaincli.SessionLiveWire{CWD: elsewhere}},
			captaincli.SessionRecord{ID: "recent-codex", Source: "codex", Model: "gpt-codex", Title: "Restyle the table", CWD: worktree, EndedAt: &hourAgo},
			captaincli.SessionRecord{ID: "old", Source: "claude", Model: "claude-opus", CWD: f.dir, EndedAt: &monthAgo},
			captaincli.SessionRecord{ID: "gone", Source: "claude", Model: "claude-opus", CWD: filepath.Join(root, "removed"), EndedAt: &hourAgo},
		)
	})
	AfterEach(func() { f.bridge.FailDeliver, f.bridge.FailDeliverErr = "", nil })

	// routed creates a thread per body on page and sends them to AI delivery.
	routed := func(ctx context.Context, page string, target comments.DeliverTarget, bodies ...string) (routing, []comments.Comment) {
		GinkgoHelper()
		target.Kind = comments.DeliverAI
		var threads []comments.Comment
		request := comments.DeliverBatchRequest{RequestID: "ai-" + page + bodies[0], Target: target}
		r := routing{}
		for _, body := range bodies {
			c := f.create(ctx, page, body)
			threads = append(threads, c)
			r.ids = append(r.ids, c.ID)
			request.Threads = append(request.Threads, comments.DeliverThread{ID: c.ID, ExpectedVersion: c.Version})
		}
		_, err := f.svc.DeliverBatch(ctx, request)
		Expect(err).NotTo(HaveOccurred())
		_, launched := f.bridge.Snapshot()
		r.run = launched[len(launched)-1]
		Expect(r.run.Reference).To(Equal("comments-route"))
		return r, threads
	}

	// handOn records what a person handing thread id to live-2 does.
	handOn := func(ctx context.Context, id string) {
		GinkgoHelper()
		latest := f.get(ctx, id)
		content, err := json.Marshal(map[string]any{"agentRun": agents.AgentRun{SessionID: "live-2", RequestedAt: time.Now().UTC(), State: "sent"}})
		Expect(err).NotTo(HaveOccurred())
		_, err = f.svc.Act(ctx, comments.ActionRequest{ID: id, ExpectedVersion: latest.Version, Action: "metadata", Content: content})
		Expect(err).NotTo(HaveOccurred())
	}

	It("lists the live and recent sessions of the project and its worktrees, and neither other repositories' nor its own runs", func(ctx SpecContext) {
		r, threads := routed(ctx, "listing", comments.DeliverTarget{}, "Align the header")
		Expect(r.sessions(ctx)).To(ConsistOf("live-1", "live-2", "in-worktree", "recent-codex"))
		waiting := f.runOf(ctx, threads[0].ID)()
		Expect([]any{waiting.State, waiting.SessionID, waiting.Target.Label, f.get(ctx, threads[0].ID).Assignee}).
			To(Equal([]any{"queued", "", "Choosing a session", (*comments.Actor)(nil)}))
	})

	It("delivers to a live session in a sibling worktree, records why, and does so only once", func(ctx SpecContext) {
		r, threads := routed(ctx, "worktree", comments.DeliverTarget{}, "Rename the tab")
		Expect(r.deliver(ctx, "in-worktree")).To(Succeed())
		sent, _ := f.bridge.Snapshot()
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{sent[len(sent)-1].SessionID, run.State, run.SessionID, run.Reason}).
			To(Equal([]any{"in-worktree", "sent", "in-worktree", "It is changing this page"}))
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
		r.run.OnComplete(captaincli.PromptRunSummary{Success: true})
		Expect(f.runOf(ctx, threads[0].ID)().State).To(Equal("sent"))
	})

	It("refuses a session outside the project and a thread it was not given", func(ctx SpecContext) {
		r, _ := routed(ctx, "refused", comments.DeliverTarget{}, "Fix the footer")
		Expect(r.deliver(ctx, "unrelated")).To(MatchError(ContainSubstring("not one of this project's live or recent sessions")))
		r.ids = []any{f.create(ctx, "refused", "Someone else's").ID}
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
	})

	It("resumes a recent session gavel did not start in its own directory and on its own model", func(ctx SpecContext) {
		r, threads := routed(ctx, "resume", comments.DeliverTarget{}, "The table overflows")
		Expect(r.deliver(ctx, "recent-codex")).To(Succeed())
		_, launched := f.bridge.Snapshot()
		resumed := launched[len(launched)-1]
		var vars map[string]any
		Expect(json.Unmarshal([]byte(resumed.Options.Vars), &vars)).To(Succeed())
		Expect([]any{resumed.Options.Resume, resumed.Options.Spec.Name, vars["dir"], f.runOf(ctx, threads[0].ID)().SessionID}).
			To(Equal([]any{"recent-codex", "gpt-codex", worktree, "recent-codex"}))
	})

	It("starts a session with the page rule's run when none fits, leaving the scope's shared session alone", func(ctx SpecContext) {
		shared, before := f.store.GroupSession(ctx, "tenant-agents", scope, "comments:shared")
		r, threads := routed(ctx, "ruled", comments.DeliverTarget{}, "Add a FAQ")
		start := map[string]any{"threads": r.ids, "reason": "Nothing works on this"}
		_, err := r.call(ctx, "start_session", start)
		Expect(err).To(MatchError(ContainSubstring("call list_sessions first")))
		r.sessions(ctx)
		_, err = r.call(ctx, "start_session", start)
		Expect(err).NotTo(HaveOccurred())
		_, launched := f.bridge.Snapshot()
		started := launched[len(launched)-1]
		var vars map[string]any
		Expect(json.Unmarshal([]byte(started.Options.Vars), &vars)).To(Succeed())
		Expect([]any{started.Reference, started.Fresh, vars["propose"]}).To(Equal([]any{"editor-comments", true, true}))
		Expect(vars["message"]).To(ContainSubstring("Be brief"))
		started.OnComplete(captaincli.PromptRunSummary{Success: true})
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{run.State, run.Reason, run.Edits}).To(Equal([]any{"done", "Nothing works on this", comments.EditsPropose}))
		after, afterErr := f.store.GroupSession(ctx, "tenant-agents", scope, "comments:shared")
		Expect([]any{after, afterErr}).To(Equal([]any{shared, before}))
	})

	It("carries the edits policy to the session it chooses", func(ctx SpecContext) {
		r, threads := routed(ctx, "propose", comments.DeliverTarget{Edits: comments.EditsPropose}, "Reword the label")
		Expect(r.deliver(ctx, "live-1")).To(Succeed())
		sent, _ := f.bridge.Snapshot()
		Expect(sent[len(sent)-1].Text).To(ContainSubstring("--edits '"))
		Expect(f.runOf(ctx, threads[0].ID)().Edits).To(Equal(comments.EditsPropose))
	})

	It("splits a batch across sessions", func(ctx SpecContext) {
		r, threads := routed(ctx, "batch", comments.DeliverTarget{}, "First thing", "Second thing")
		both := r.ids
		r.ids = both[:1]
		Expect(r.deliver(ctx, "live-1")).To(Succeed())
		r.ids = both[1:]
		Expect(r.deliver(ctx, "live-2")).To(Succeed())
		Expect([]string{f.runOf(ctx, threads[0].ID)().SessionID, f.runOf(ctx, threads[1].ID)().SessionID}).To(Equal([]string{"live-1", "live-2"}))
	})

	It("records an error on a thread the run ended without delivering", func(ctx SpecContext) {
		r, threads := routed(ctx, "undelivered", comments.DeliverTarget{}, "Fix the logo")
		r.run.OnComplete(captaincli.PromptRunSummary{Error: "model unavailable"})
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{run.State, run.SessionID}).To(Equal([]any{"error", ""}))
		Expect(run.Error).To(ContainSubstring("model unavailable"))
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("has ended")))
	})

	It("records why the sessions could not be listed instead of starting a new one", func(ctx SpecContext) {
		r, threads := routed(ctx, "unlisted", comments.DeliverTarget{}, "Fix the icon")
		_, before := f.bridge.Snapshot()
		f.bridge.FailRecent = errors.New("database is down")
		DeferCleanup(func() { f.bridge.FailRecent = nil })
		_, err := r.call(ctx, "list_sessions", map[string]any{})
		Expect(err).To(MatchError(ContainSubstring("database is down")))
		_, err = r.call(ctx, "start_session", map[string]any{"threads": r.ids, "reason": "No list"})
		Expect(err).To(HaveOccurred())
		r.run.OnComplete(captaincli.PromptRunSummary{Success: true})
		_, after := f.bridge.Snapshot()
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{run.State, len(after)}).To(Equal([]any{"error", len(before)}))
		Expect(run.Error).To(ContainSubstring("database is down"))
	})

	It("lets the run choose another session after a delivery that sent nothing", func(ctx SpecContext) {
		r, threads := routed(ctx, "retry", comments.DeliverTarget{}, "Fix the banner")
		f.bridge.FailDeliver = "no channel"
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("no channel")))
		f.bridge.FailDeliver = ""
		Expect(r.deliver(ctx, "live-2")).To(Succeed())
		Expect(f.runOf(ctx, threads[0].ID)().SessionID).To(Equal("live-2"))
	})

	It("does not deliver a thread again once a session may have it", func(ctx SpecContext) {
		r, threads := routed(ctx, "unconfirmed", comments.DeliverTarget{}, "Fix the badge")
		f.bridge.FailDeliver, f.bridge.FailDeliverErr = "socket closed", captaincli.ErrDeliveryUnconfirmed
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("may already have it")))
		f.bridge.FailDeliver, f.bridge.FailDeliverErr = "", nil
		Expect(r.deliver(ctx, "live-2")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{run.State, run.SessionID}).To(Equal([]any{"error", "live-1"}))
	})

	It("yields to a person who hands the thread on while it is choosing", func(ctx SpecContext) {
		r, threads := routed(ctx, "overtaken", comments.DeliverTarget{}, "Fix the menu")
		latest := f.get(ctx, threads[0].ID)
		_, err := f.svc.Deliver(ctx, comments.DeliverRequest{CommentID: latest.ID, ExpectedVersion: latest.Version, RequestID: "by-hand", Target: comments.DeliverTarget{Kind: "session", SessionID: "live-2"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("handed to another agent")))
		r.run.OnComplete(captaincli.PromptRunSummary{Success: true})
		run := f.runOf(ctx, threads[0].ID)()
		Expect([]any{run.State, run.SessionID}).To(Equal([]any{"sent", "live-2"}))
	})

	It("sends nothing when a person hands the thread on between its check and its claim", func(ctx SpecContext) {
		r, threads := routed(ctx, "raced", comments.DeliverTarget{}, "Fix the tooltip")
		before, _ := f.bridge.Snapshot()
		calls := 0
		f.bridge.BeforeLive = func() {
			// The tool lists sessions, then the delivery looks its session up after checking the thread.
			if calls++; calls == 2 {
				handOn(ctx, threads[0].ID)
			}
		}
		DeferCleanup(func() { f.bridge.BeforeLive = nil })
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("handed to another agent")))
		after, _ := f.bridge.Snapshot()
		Expect([]any{calls >= 2, len(after), f.runOf(ctx, threads[0].ID)().SessionID, f.get(ctx, threads[0].ID).Assignee}).
			To(Equal([]any{true, len(before), "live-2", (*comments.Actor)(nil)}))
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
	})

	It("keeps yielding to a person who hands the thread on while a delivery of its own is failing", func(ctx SpecContext) {
		r, threads := routed(ctx, "overtaken-failing", comments.DeliverTarget{}, "Fix the drawer")
		f.bridge.FailDeliver = "no channel"
		f.bridge.BeforeDeliver = func() {
			f.bridge.BeforeDeliver = nil
			handOn(ctx, threads[0].ID)
		}
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("no channel")))
		f.bridge.FailDeliver = ""
		Expect(r.deliver(ctx, "live-1")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
		Expect(f.runOf(ctx, threads[0].ID)().SessionID).To(Equal("live-2"))
	})

	It("does not deliver a thread again when recording an accepted delivery fails", func(ctx SpecContext) {
		r, _ := routed(ctx, "unrecorded", comments.DeliverTarget{}, "Fix the toast")
		f.bridge.BeforeDeliver = func() {
			f.bridge.BeforeDeliver = nil
			Expect(f.db.Exec("ALTER TABLE comment_agent_sessions RENAME TO comment_agent_sessions_away").Error).To(Succeed())
		}
		err := r.deliver(ctx, "live-1")
		Expect(f.db.Exec("ALTER TABLE comment_agent_sessions_away RENAME TO comment_agent_sessions").Error).To(Succeed())
		Expect(err).To(MatchError(ContainSubstring("may already have it")))
		Expect(r.deliver(ctx, "live-2")).To(MatchError(ContainSubstring("not one of the threads left to deliver")))
	})

	It("refuses a batch whose threads inherit different runs, unless its target sets one", func(ctx SpecContext) {
		ruled, plain := f.create(ctx, "ruled", "On the ruled page"), f.create(ctx, "plain", "On another page")
		request := comments.DeliverBatchRequest{RequestID: "mixed", Target: comments.DeliverTarget{Kind: comments.DeliverAI, Edits: comments.EditsDirect},
			Threads: []comments.DeliverThread{{ID: ruled.ID, ExpectedVersion: ruled.Version}, {ID: plain.ID, ExpectedVersion: plain.Version}}}
		_, err := f.svc.DeliverBatch(ctx, request)
		Expect(err).To(MatchError(ContainSubstring("inherit different agent prompts")))
		request.RequestID, request.Target.Prompt, request.Target.RunOptions = "mixed-set", "editor-comments", json.RawMessage(`{}`)
		_, err = f.svc.DeliverBatch(ctx, request)
		Expect(err).NotTo(HaveOccurred())
	})

	It("shows a session's latest messages and where related threads went", func(ctx SpecContext) {
		first, _ := routed(ctx, "related", comments.DeliverTarget{}, "Tighten the hero")
		Expect(first.deliver(ctx, "live-1")).To(Succeed())
		f.bridge.Details = map[string]captaincli.SessionGetResult{"live-1": {Sessions: []captaincli.SessionGetItem{{Detail: &captainsession.Session{Messages: []captainsession.Message{
			{Role: "user", Parts: []captainsession.Part{{Type: "text", Text: "Rename the button"}}},
			{Role: "assistant", Parts: []captainsession.Part{{Type: "tool", ToolName: "Edit", Input: json.RawMessage(`{"file_path":"hero.tsx"}`)}}},
		}}}}}}
		r, _ := routed(ctx, "related", comments.DeliverTarget{}, "Hero again")
		related, err := r.call(ctx, "list_related_threads", map[string]any{})
		Expect(err).NotTo(HaveOccurred())
		Expect(related["result"]).To(ConsistOf(And(HaveKeyWithValue("body", "Tighten the hero"), HaveKeyWithValue("sessionId", "live-1"))))
		shown, err := r.call(ctx, "get_session", map[string]any{"sessionId": "live-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(shown["result"].(map[string]any)["messages"]).To(Equal([]any{
			map[string]any{"role": "user", "text": "Rename the button"},
			map[string]any{"role": "assistant", "text": `[Edit] {"file_path":"hero.tsx"}`},
		}))
	})

	It("is reached by @ai, and by a draft's default target unless the draft mentions someone", func(ctx SpecContext) {
		preview := func(body string) comments.CreateDeliveryPreview {
			GinkgoHelper()
			got, err := f.svc.PreviewCreateDelivery(ctx, comments.CreateDeliveryDraft{Target: pageTarget("draft"), Body: body,
				Delivery: &comments.CreateDeliveryChoice{DefaultTarget: &comments.DeliverTarget{Kind: comments.DeliverAI}}})
			Expect(err).NotTo(HaveOccurred())
			return got
		}
		byDefault, mentioned := preview("Fix it"), preview("@rename-pass fix it")
		Expect([]any{byDefault.Route.Target.Kind, byDefault.Session, byDefault.Mention, mentioned.Route.Target.SessionID, mentioned.Mention}).
			To(Equal([]any{comments.DeliverAI, (*comments.AgentSession)(nil), false, "live-1", true}))
		c := f.create(ctx, "mention-ai", "@ai fix the spacing")
		Eventually(func() string { return f.runOf(ctx, c.ID)().Target.Label }).WithTimeout(10 * time.Second).Should(Equal("Choosing a session"))
	})

	It("is what a comment agent with delivery ai routes to, without its group", func() {
		target, err := agents.AgentTarget(verify.CommentAgent{Prompt: "slides-review", Group: "docs", Edits: verify.CommentEditsPropose, Delivery: verify.CommentDeliveryAI})
		Expect(err).NotTo(HaveOccurred())
		Expect(target).To(Equal(comments.DeliverTarget{Kind: comments.DeliverAI, Prompt: "slides-review", Edits: comments.EditsPropose}))
		Expect(target.Validate()).To(Succeed())
	})

	It("refuses a target that also names a session, group or fresh run", func(ctx SpecContext) {
		for _, target := range []comments.DeliverTarget{{SessionID: "live-1"}, {GroupKey: "page:x"}, {Fresh: true}} {
			target.Kind = comments.DeliverAI
			Expect(target.Validate()).To(MatchError(comments.ErrInvalid))
		}
	})
})
