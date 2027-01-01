package agents_test

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
	commentapi "github.com/flanksource/gavel/comments/clicky"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// setRunField rewrites one field of thread id's stored agentRun, as time or a
// dead process would leave it.
func (f *fixture) setRunField(id, field string, value any) {
	GinkgoHelper()
	encoded, err := json.Marshal(value)
	Expect(err).NotTo(HaveOccurred())
	result := f.db.Exec("UPDATE comments SET payload = jsonb_set(payload, ?::text[], ?::jsonb) WHERE id = ?", "{content,agentRun,"+field+"}", string(encoded), id)
	Expect(result.Error).NotTo(HaveOccurred())
	Expect(result.RowsAffected).To(BeEquivalentTo(1))
}

// age makes thread id's hand-off look requested d ago.
func (f *fixture) age(id string, d time.Duration) {
	GinkgoHelper()
	f.setRunField(id, "requestedAt", time.Now().UTC().Add(-d))
}

func (f *fixture) reconcile(ctx context.Context) {
	GinkgoHelper()
	Expect(f.svc.ReconcileDeliveries(ctx)).To(Succeed())
}

var (
	toLive1  = comments.DeliverTarget{Kind: "session", SessionID: "live-1"}
	freshRun = comments.DeliverTarget{Kind: "run", Prompt: "editor-comments", Fresh: true}
)

func takingOver(target comments.DeliverTarget) comments.DeliverTarget {
	target.Takeover = true
	return target
}

var _ = Describe("Handing a thread to another agent", func() {
	It("refuses a batch when a non-lead thread changes hands after admission", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_batch_overlap", nil)
		a, b := f.create(ctx, "a", "First"), f.create(ctx, "b", "Second")
		f.bridge.BeforeLive = func() {
			f.bridge.BeforeLive = nil
			Expect(f.deliver(ctx, b, "single", freshRun)).To(Succeed())
		}
		_, err := f.svc.DeliverBatch(ctx, comments.DeliverBatchRequest{
			RequestID: "batch", Target: toLive1,
			Threads: []comments.DeliverThread{{ID: a.ID, ExpectedVersion: a.Version}, {ID: b.ID, ExpectedVersion: b.Version}},
		})
		Expect(err).To(HaveOccurred())
		sent, launched := f.bridge.Snapshot()
		Expect(sent).To(BeEmpty())
		Expect(launched).To(HaveLen(1))
		Expect(f.runOf(ctx, b.ID)().SessionID).To(Equal("managed-1"))
	})

	It("keeps the managed run stoppable after sending to its own session", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_nudge_stop", nil)
		thread := f.create(ctx, "a", "Nudge")
		Expect(f.deliver(ctx, thread, "first", freshRun)).To(Succeed())
		Expect(f.deliver(ctx, thread, "again", comments.DeliverTarget{Kind: "session", SessionID: "managed-1"})).To(Succeed())
		Expect(f.deliver(ctx, thread, "take", takingOver(freshRun))).To(Succeed())
		Expect(f.bridge.StoppedRuns()).To(Equal([]string{"run-1"}))
	})

	It("keeps the recipient busy after another agent replies", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_other_reply", nil)
		thread := f.create(ctx, "a", "Waiting")
		Expect(f.deliver(ctx, thread, "send", toLive1)).To(Succeed())
		other := commentapi.WithActor(ctx, comments.Actor{Kind: "agent", ID: "claude:live-2"})
		_, err := f.svc.Act(other, comments.ActionRequest{ID: thread.ID, ExpectedVersion: f.get(ctx, thread.ID).Version, Action: "reply", Body: "Old answer"})
		Expect(err).NotTo(HaveOccurred())
		Expect(f.deliver(ctx, thread, "next", freshRun)).To(MatchError(comments.ErrAgentBusy))
	})

	It("is refused while a managed run works on it, and taking over stops that run before the next starts", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_takeover", nil)
		thread := f.create(ctx, "a", "Draw the diagram")
		Expect(f.deliver(ctx, thread, "first", freshRun)).To(Succeed())
		before := f.runOf(ctx, thread.ID)()
		Expect(f.deliver(ctx, thread, "second", freshRun)).To(MatchError(comments.ErrAgentBusy))
		_, launched := f.bridge.Snapshot()
		Expect(launched).To(HaveLen(1))
		Expect(f.runOf(ctx, thread.ID)()).To(Equal(before))

		Expect(f.deliver(ctx, thread, "takeover", takingOver(freshRun))).To(Succeed())
		run := f.runOf(ctx, thread.ID)()
		Expect([]any{f.bridge.StoppedRuns(), run.State, run.SessionID}).To(Equal([]any{[]string{"run-1"}, "sent", "managed-2"}))
	})

	It("refuses a reply mentioning another agent before storing it, and leaves the working run recorded", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_busy_mention", nil)
		thread := f.create(ctx, "a", "Draw the diagram")
		Expect(f.deliver(ctx, thread, "first", freshRun)).To(Succeed())
		before := f.get(ctx, thread.ID)
		_, err := f.svc.Act(ctx, comments.ActionRequest{ID: thread.ID, ExpectedVersion: before.Version, Action: "reply", Body: "@rename-pass take this one"})
		Expect(err).To(MatchError(comments.ErrAgentBusy))
		Expect(f.get(ctx, thread.ID)).To(Equal(before))
	})

	It("is refused to an AI too, which might choose another agent than the one working on it", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_busy_routing", nil)
		thread := f.create(ctx, "a", "Draw the diagram")
		Expect(f.deliver(ctx, thread, "first", freshRun)).To(Succeed())
		Expect(f.deliver(ctx, thread, "route", comments.DeliverTarget{Kind: comments.DeliverAI})).To(MatchError(comments.ErrAgentBusy))
		Expect(f.deliver(ctx, thread, "takeover", takingOver(comments.DeliverTarget{Kind: comments.DeliverAI}))).To(Succeed())
		Expect(f.bridge.StoppedRuns()).To(Equal([]string{"run-1"}))
	})

	It("sends it again into the session that already has it without a takeover", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_same_session", nil)
		thread := f.create(ctx, "a", "Nudge")
		Expect(f.deliver(ctx, thread, "first", toLive1)).To(Succeed())
		Expect(f.deliver(ctx, thread, "again", toLive1)).To(Succeed())
		sent, _ := f.bridge.Snapshot()
		Expect(sent).To(HaveLen(2))
	})

	It("is refused while a session gavel did not start has it, until that session replied or ended", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_foreign_session", nil)
		agent := commentapi.WithActor(ctx, comments.Actor{Kind: "agent", ID: "claude:live-1"})
		answered, ended := f.create(ctx, "a", "Answered"), f.create(ctx, "b", "Ended")
		for _, c := range []comments.Comment{answered, ended} {
			Expect(f.deliver(ctx, c, "send-"+c.ID, toLive1)).To(Succeed())
			Expect(f.deliver(ctx, c, "refused-"+c.ID, freshRun)).To(MatchError(comments.ErrAgentBusy))
		}
		_, err := f.svc.Act(agent, comments.ActionRequest{ID: answered.ID, ExpectedVersion: f.get(ctx, answered.ID).Version, Action: "reply", Body: "Which colour?"})
		Expect(err).NotTo(HaveOccurred())
		Expect(f.deliver(ctx, answered, "after-reply", freshRun)).To(Succeed())
		Expect(f.bridge.End("live-1")).To(Succeed())
		Expect(f.deliver(ctx, ended, "after-end", freshRun)).To(Succeed())
	})

	It("leaves a run that also works on other threads running when one of them is taken over", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_shared_takeover", nil)
		group := comments.DeliverTarget{Kind: "run", Prompt: "editor-comments", GroupKey: "page:shared"}
		first, second := f.create(ctx, "a", "First"), f.create(ctx, "b", "Second")
		Expect(f.deliver(ctx, first, "first", group)).To(Succeed())
		Expect(f.deliver(ctx, second, "second", group)).To(Succeed())
		Expect(f.deliver(ctx, first, "takeover", takingOver(freshRun))).To(Succeed())
		Expect([]any{f.bridge.StoppedRuns(), f.runOf(ctx, first.ID)().SessionID, f.runOf(ctx, second.ID)().SessionID}).
			To(Equal([]any{[]string(nil), "managed-2", "managed-1"}))

		_, launched := f.bridge.Snapshot()
		moved := f.runOf(ctx, first.ID)()
		launched[0].OnComplete(captaincli.PromptRunSummary{Error: "earlier agent failed"})
		Expect(f.runOf(ctx, first.ID)()).To(Equal(moved), "the earlier agent's outcome is not the new one's")
	})

	It("answers a replayed delivery without treating its own run as another agent", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_replay", nil)
		thread := f.create(ctx, "a", "Once")
		Expect(f.deliver(ctx, thread, "same", freshRun)).To(Succeed())
		Expect(f.deliver(ctx, thread, "same", freshRun)).To(Succeed())
		_, launched := f.bridge.Snapshot()
		Expect(launched).To(HaveLen(1))
	})
})

var _ = Describe("Reconciling deliveries", func() {
	It("counts a recipient reply posted during the final liveness check", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_last_reply", nil)
		thread := f.create(ctx, "a", "Finish")
		Expect(f.deliver(ctx, thread, "send", toLive1)).To(Succeed())
		f.age(thread.ID, time.Hour)
		f.bridge.BeforeLive = func() {
			f.bridge.BeforeLive = nil
			agent := commentapi.WithActor(ctx, comments.Actor{Kind: "agent", ID: "claude:live-1"})
			_, err := f.svc.Act(agent, comments.ActionRequest{ID: thread.ID, ExpectedVersion: f.get(ctx, thread.ID).Version, Action: "reply", Body: "Done"})
			Expect(err).NotTo(HaveOccurred())
			Expect(f.bridge.End("live-1")).To(Succeed())
		}
		f.reconcile(ctx)
		Expect(f.runOf(ctx, thread.ID)().State).To(Equal("done"))
	})

	It("fails a delivered thread whose session ended without replying, and closes one it answered", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_settle", nil)
		silent, answered, working := f.create(ctx, "a", "Silent"), f.create(ctx, "b", "Answered"), f.create(ctx, "c", "Working")
		Expect(f.deliver(ctx, silent, "silent", toLive1)).To(Succeed())
		Expect(f.deliver(ctx, answered, "answered", toLive1)).To(Succeed())
		Expect(f.deliver(ctx, working, "working", comments.DeliverTarget{Kind: "session", SessionID: "live-2"})).To(Succeed())
		_, err := f.svc.Act(commentapi.WithActor(ctx, comments.Actor{Kind: "agent", ID: "claude:live-1"}), comments.ActionRequest{ID: answered.ID, ExpectedVersion: f.get(ctx, answered.ID).Version, Action: "reply", Body: "Fixed"})
		Expect(err).NotTo(HaveOccurred())
		for _, c := range []comments.Comment{silent, answered, working} {
			f.age(c.ID, time.Hour)
		}
		f.reconcile(ctx)
		Expect(f.runOf(ctx, silent.ID)().State).To(Equal("sent"), "its session is still live")

		Expect(f.bridge.End("live-1")).To(Succeed())
		f.reconcile(ctx)
		run := f.runOf(ctx, silent.ID)()
		Expect([]string{run.State, run.Error}).To(Equal([]string{"error", "rename-pass ended without replying"}))
		Expect([]string{f.runOf(ctx, answered.ID)().State, f.runOf(ctx, working.ID)().State}).To(Equal([]string{"done", "sent"}))
	})

	It("records what captain recorded of a run this process never heard the end of, and leaves one still running", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_orphan", nil)
		f.bridge.DeferEvents = true
		orphan, finished, active := f.create(ctx, "a", "Orphaned"), f.create(ctx, "b", "Finished"), f.create(ctx, "c", "Starting")
		for _, c := range []comments.Comment{orphan, finished, active} {
			Expect(f.deliver(ctx, c, "run-"+c.ID, freshRun)).To(Succeed())
			f.age(c.ID, time.Hour)
		}
		f.bridge.EndRun("run-1", captaincli.PromptRunStatus{Error: "reclaimed: driver has exited"})
		f.bridge.EndRun("run-2", captaincli.PromptRunStatus{Success: true})
		f.reconcile(ctx)
		run := f.runOf(ctx, orphan.ID)()
		Expect([]string{run.State, run.Error, f.runOf(ctx, finished.ID)().State, f.runOf(ctx, active.ID)().State}).
			To(Equal([]string{"error", "reclaimed: driver has exited", "done", "queued"}))
	})

	It("fails a hand-off captain was never given once its delivery can no longer be running", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_never_given", nil)
		f.bridge.DeferEvents = true
		thread := f.create(ctx, "a", "Interrupted")
		Expect(f.deliver(ctx, thread, "send", freshRun)).To(Succeed())
		f.setRunField(thread.ID, "runId", "")
		f.reconcile(ctx)
		Expect(f.runOf(ctx, thread.ID)().State).To(Equal("queued"))
		f.age(thread.ID, time.Hour)
		f.reconcile(ctx)
		Expect(f.runOf(ctx, thread.ID)().Error).To(ContainSubstring("interrupted before an agent confirmed it"))
	})

	It("leaves a comment waiting however long an AI takes to choose its session, and fails it when the choice was never made", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_routing", nil)
		choosing, abandoned := f.create(ctx, "a", "Still choosing"), f.create(ctx, "b", "Never chosen")
		for _, c := range []comments.Comment{choosing, abandoned} {
			Expect(f.deliver(ctx, c, "route-"+c.ID, comments.DeliverTarget{Kind: comments.DeliverAI})).To(Succeed())
			f.age(c.ID, time.Hour)
		}
		f.bridge.EndRun("run-2", captaincli.PromptRunStatus{Success: true})
		f.reconcile(ctx)
		run := f.runOf(ctx, abandoned.ID)()
		Expect([]string{f.runOf(ctx, choosing.ID)().State, run.State, run.Error}).
			To(Equal([]string{"queued", "error", "the AI ended without delivering this comment"}))
	})

	It("retries a delivery that reached no agent when its retry is due, up to the last attempt", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_retry", nil)
		f.bridge.FailDeliver = "session live-1 has no reachable channel"
		thread := f.create(ctx, "a", "Try again")
		Expect(f.deliver(ctx, thread, "send", toLive1)).To(MatchError(comments.ErrDelivery))
		for attempt := range 3 {
			run := f.runOf(ctx, thread.ID)()
			Expect([]any{run.State, run.Attempt, run.RetryAt != nil}).To(Equal([]any{"error", attempt, true}), "attempt %d", attempt)
			version := f.get(ctx, thread.ID).Version
			f.reconcile(ctx)
			Expect(f.get(ctx, thread.ID).Version).To(Equal(version), "attempt %d is not due yet", attempt+1)
			f.setRunField(thread.ID, "retryAt", time.Now().Add(-time.Second))
			f.reconcile(ctx)
		}
		last := f.runOf(ctx, thread.ID)()
		Expect([]any{last.State, last.Attempt, last.RetryAt}).To(Equal([]any{"error", 3, (*time.Time)(nil)}))
	})

	It("delivers on a due retry once the session can be reached, and not after a person sent it elsewhere", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_retry_success", nil)
		f.bridge.FailDeliver = "no channel"
		retried, moved := f.create(ctx, "a", "Retried"), f.create(ctx, "b", "Moved")
		for _, c := range []comments.Comment{retried, moved} {
			Expect(f.deliver(ctx, c, "send-"+c.ID, toLive1)).To(MatchError(comments.ErrDelivery))
			f.setRunField(c.ID, "retryAt", time.Now().Add(-time.Second))
		}
		f.bridge.FailDeliver = ""
		Expect(f.deliver(ctx, moved, "elsewhere", comments.DeliverTarget{Kind: "session", SessionID: "live-2"})).To(Succeed())
		f.reconcile(ctx)
		f.reconcile(ctx)
		sent, _ := f.bridge.Snapshot()
		sessions := []string{}
		for _, d := range sent {
			sessions = append(sessions, d.SessionID)
		}
		Expect(sessions).To(Equal([]string{"live-2", "live-1"}))
		Expect([]string{f.runOf(ctx, retried.ID)().State, f.runOf(ctx, moved.ID)().SessionID}).To(Equal([]string{"sent", "live-2"}))
	})

	It("never retries by itself a send the agent may have received", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_uncertain", nil)
		f.bridge.FailDeliver, f.bridge.FailDeliverErr = "socket closed mid-write", captaincli.ErrDeliveryUnconfirmed
		thread := f.create(ctx, "a", "Maybe sent")
		Expect(f.deliver(ctx, thread, "send", toLive1)).To(MatchError(comments.ErrDelivery))
		Expect(f.runOf(ctx, thread.ID)().RetryAt).To(BeNil())
		op, err := f.store.OperationByRequest(ctx, "tenant-agents", "send")
		Expect(err).NotTo(HaveOccurred())
		Expect(op.State).To(Equal("unknown"))
		Expect(f.deliver(ctx, thread, "next", freshRun)).To(MatchError(comments.ErrAgentBusy))
	})

	queue := func(ctx context.Context, f *fixture, c comments.Comment) comments.Operation {
		GinkgoHelper()
		op, err := f.svc.Queue(ctx, comments.QueueRequest{CommentID: c.ID, ExpectedVersion: c.Version, Kind: comments.DeliverAgent, RequestID: "left-" + c.ID, Payload: json.RawMessage(`{"kind":"session","sessionId":"live-1","edits":"direct"}`)})
		Expect(err).NotTo(HaveOccurred())
		return op
	}
	created := func(f *fixture, op comments.Operation, ago time.Duration) {
		GinkgoHelper()
		Expect(f.db.Exec("UPDATE comment_operations SET payload = jsonb_set(payload, '{createdAt}', to_jsonb(?::text)) WHERE id = ?", time.Now().UTC().Add(-ago).Format(time.RFC3339Nano), op.ID).Error).To(Succeed())
	}

	It("sends a delivery a stopped process queued but never started, and fails one queued too long ago", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_pending", nil)
		recent, old, current := f.create(ctx, "a", "Recent"), f.create(ctx, "b", "Old"), f.create(ctx, "c", "Current")
		created(f, queue(ctx, f, recent), 2*time.Minute)
		created(f, queue(ctx, f, old), time.Hour)
		queue(ctx, f, current)
		f.reconcile(ctx)
		Expect([]string{f.runOf(ctx, recent.ID)().State, f.runOf(ctx, current.ID)().State}).To(Equal([]string{"sent", ""}))
		run := f.runOf(ctx, old.ID)()
		Expect(run.State).To(Equal("error"))
		Expect(run.Error).To(ContainSubstring("was not started within"))
	})

	It("records a delivery whose process died while sending, and frees its thread", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_expired", nil)
		thread := f.create(ctx, "a", "Died midway")
		op := queue(ctx, f, thread)
		_, err := f.store.Claim(ctx, comments.ClaimRequest{TenantID: "tenant-agents", OperationID: op.ID, Lease: time.Minute})
		Expect(err).NotTo(HaveOccurred())
		Expect(f.deliver(ctx, thread, "locked", toLive1)).To(MatchError(comments.ErrConflict))
		Expect(f.db.Exec("UPDATE comment_operations SET lease_until = now() - interval '1 second' WHERE id = ?", op.ID).Error).To(Succeed())
		queue(ctx, f, f.create(ctx, "b", "Expire the first lease while queueing"))
		f.reconcile(ctx)
		expired, err := f.store.ExpireOperations(ctx, "tenant-agents")
		Expect(err).NotTo(HaveOccurred())
		Expect(expired).To(BeEmpty())
		Expect(f.runOf(ctx, thread.ID)()).To(And(HaveField("State", "error"), HaveField("Error", ContainSubstring("lease"))))
		Expect(f.deliver(ctx, thread, "unlocked", toLive1)).To(Succeed(), fmt.Sprintf("thread %s accepts another delivery", thread.ID))
	})
})
