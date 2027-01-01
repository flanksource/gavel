package agents_test

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/agents"
	promptlibrary "github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// brokenTouch is a session store that cannot record a delivery into a live session.
type brokenTouch struct{ agents.SessionStore }

type failingStop struct{ agents.Bridge }

func (failingStop) Stop(context.Context, string) error { return context.DeadlineExceeded }

type interruptedRead struct {
	comments.Store
	thread string
}

func (s *interruptedRead) Get(ctx context.Context, tenant, id string) (comments.Comment, error) {
	if id == s.thread {
		s.thread = ""
		return comments.Comment{}, errors.New("read interrupted")
	}
	return s.Store.Get(ctx, tenant, id)
}

func (brokenTouch) TouchSession(context.Context, string, string, string, time.Time) error {
	return errors.New("database restarted")
}

func (f *fixture) deliver(ctx context.Context, c comments.Comment, requestID string, target comments.DeliverTarget) error {
	GinkgoHelper()
	_, err := f.svc.Deliver(ctx, comments.DeliverRequest{CommentID: c.ID, ExpectedVersion: f.get(ctx, c.ID).Version, RequestID: requestID, Target: target})
	return err
}

var _ = Describe("Deliveries that lose their session or their caller", func() {
	It("keeps the previous run when stopping it fails", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_failed_stop", nil)
		thread := f.create(ctx, "a", "Keep working")
		Expect(f.deliver(ctx, thread, "first", freshRun)).To(Succeed())
		before := f.runOf(ctx, thread.ID)()
		sources, err := promptlibrary.HostSources(nil)
		Expect(err).NotTo(HaveOccurred())
		delivery, err := agents.Delivery(agents.Options{Bridge: failingStop{f.bridge}, Groups: f.store, PromptSources: sources, Workdir: func(context.Context, comments.Target) (string, error) { return f.dir, nil }})
		Expect(err).NotTo(HaveOccurred())
		f.svc = f.service(comments.Options{Delivery: delivery})
		Expect(f.deliver(ctx, thread, "take", takingOver(freshRun))).To(MatchError(comments.ErrDelivery))
		Expect(f.runOf(ctx, thread.ID)()).To(Equal(before))
		Expect(f.deliver(ctx, thread, "next", freshRun)).To(MatchError(comments.ErrAgentBusy))
	})

	It("records retry metadata on every batch member after a transient read failure", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_batch_read", nil)
		a, b := f.create(ctx, "a", "First"), f.create(ctx, "b", "Second")
		target := toLive1
		target.Edits = comments.EditsDirect
		payload, err := json.Marshal(comments.DeliverOperation{DeliverTarget: target, Threads: []string{a.ID, b.ID}, Attempt: 1})
		Expect(err).NotTo(HaveOccurred())
		delivery := f.newDelivery(f.svc.WithStore(&interruptedRead{Store: f.store, thread: b.ID}))
		_, err = delivery.Execute(ctx, comments.Operation{ID: "retry", CommentID: a.ID, Payload: payload, CreatedAt: time.Now().UTC()})
		Expect(err).To(MatchError(comments.ErrNotSent))
		for _, id := range []string{a.ID, b.ID} {
			run := f.runOf(ctx, id)()
			Expect([]any{run.OperationID, run.Attempt, run.RetryAt != nil}).To(Equal([]any{"retry", 1, true}))
		}
	})

	group := comments.DeliverTarget{Kind: "run", Prompt: "editor-comments", GroupKey: "page:resilience"}

	It("has captain replace a group's session it cannot resume, on the group's model, and the group follows it", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_dead_resume", nil)
		modelled := group
		modelled.RunOptions = json.RawMessage(`{"spec":{"model":"agent:opus"}}`)
		Expect(f.deliver(ctx, f.create(ctx, "a", "Start the group"), "start", modelled)).To(Succeed())
		Expect(f.bridge.End("managed-1")).To(Succeed())

		f.bridge.DeferEvents = true
		thread := f.create(ctx, "b", "Resume the group")
		Expect(f.deliver(ctx, thread, "resume", modelled)).To(Succeed())
		_, launched := f.bridge.Snapshot()
		Expect([]string{launched[1].Options.Resume, launched[1].Options.ResumeFallback}).To(Equal([]string{"managed-1", "agent:opus"}))

		for _, reported := range []string{"managed-1", "replacement"} {
			launched[1].OnEvent(0, api.Event{Kind: api.EventSystem, SessionID: reported})
			recorded, err := f.store.GroupSession(ctx, "tenant-agents", scope, group.GroupKey)
			Expect(err).NotTo(HaveOccurred())
			run := f.runOf(ctx, thread.ID)()
			Expect([]string{run.State, run.SessionID, run.RunID, recorded}).To(Equal([]string{"sent", reported, "run-2", reported}))
		}
	})

	It("does not replace a session the sender chose when it cannot be resumed", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_dead_choice", nil)
		Expect(f.deliver(ctx, f.create(ctx, "a", "Start the group"), "start", group)).To(Succeed())
		Expect(f.bridge.End("managed-1")).To(Succeed())
		f.bridge.DeferEvents = true
		thread := f.create(ctx, "b", "Continue that one")
		Expect(f.deliver(ctx, thread, "chosen", comments.DeliverTarget{Kind: "session", SessionID: "managed-1"})).To(Succeed())
		_, launched := f.bridge.Snapshot()
		Expect(launched[1].Options.ResumeFallback).To(BeEmpty())
		launched[1].OnComplete(captaincli.PromptRunSummary{Error: "No conversation found"})
		_, after := f.bridge.Snapshot()
		run := f.runOf(ctx, thread.ID)()
		Expect([]any{len(after), run.State, run.Error}).To(Equal([]any{2, "error", "No conversation found"}))
	})

	It("resumes a managed session that ended between being listed live and receiving the thread", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_ended_midway", nil)
		Expect(f.deliver(ctx, f.create(ctx, "a", "Start the group"), "start", group)).To(Succeed())
		f.bridge.EndBeforeSend = true
		thread := f.create(ctx, "b", "Into the live one")
		Expect(f.deliver(ctx, thread, "midway", group)).To(Succeed())
		_, launched := f.bridge.Snapshot()
		run := f.runOf(ctx, thread.ID)()
		Expect(launched).To(HaveLen(2))
		Expect([]any{launched[1].Options.Resume, run.State, run.SessionID}).To(Equal([]any{"managed-1", "sent", "managed-1"}))
		Expect(run.RunID).To(Equal("run-2"))
	})

	It("says the agent may have a thread, and never retries it by itself, when recording the delivery afterwards fails", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_post_send", nil)
		sources, err := promptlibrary.HostSources(nil)
		Expect(err).NotTo(HaveOccurred())
		newDelivery, err := agents.Delivery(agents.Options{Bridge: f.bridge, Groups: brokenTouch{f.store}, PromptSources: sources, Workdir: func(context.Context, comments.Target) (string, error) { return f.dir, nil }})
		Expect(err).NotTo(HaveOccurred())
		f.svc = f.service(comments.Options{Delivery: newDelivery})
		thread := f.create(ctx, "a", "Already delivered")
		Expect(f.deliver(ctx, thread, "send", comments.DeliverTarget{Kind: "session", SessionID: "live-1"})).To(MatchError(comments.ErrDelivery))
		f.reconcile(ctx)
		sent, _ := f.bridge.Snapshot()
		run := f.runOf(ctx, thread.ID)()
		Expect(sent).To(HaveLen(1))
		Expect(run.Error).To(ContainSubstring("may have received"))
		Expect([]any{run.State, run.RetryAt}).To(Equal([]any{"error", (*time.Time)(nil)}))
	})

	It("finishes recording a delivery whose caller disconnected while it was being sent", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_caller_gone", nil)
		caller, disconnect := context.WithCancel(ctx)
		f.bridge.SetHold(func(stage string) {
			if stage == "deliver" {
				disconnect()
			}
		})
		thread := f.create(ctx, "a", "Slow session")
		_, _ = f.svc.Deliver(caller, comments.DeliverRequest{CommentID: thread.ID, ExpectedVersion: thread.Version, RequestID: "gone", Target: comments.DeliverTarget{Kind: "session", SessionID: "live-1"}})
		Expect(f.runOf(ctx, thread.ID)().State).To(Equal("sent"))
	})

	It("records a started session for its group even when one thread of the batch can no longer be updated", func(ctx SpecContext) {
		f := newFixture(ctx, "comment_batch_partial", nil)
		f.bridge.DeferEvents = true
		gone, kept := f.create(ctx, "a", "Deleted meanwhile"), f.create(ctx, "a", "Still open")
		_, err := f.svc.DeliverBatch(ctx, comments.DeliverBatchRequest{RequestID: "batch", Target: group, Threads: []comments.DeliverThread{{ID: gone.ID, ExpectedVersion: gone.Version}, {ID: kept.ID, ExpectedVersion: kept.Version}}})
		Expect(err).NotTo(HaveOccurred())
		_, err = f.svc.Act(ctx, comments.ActionRequest{ID: gone.ID, ExpectedVersion: f.get(ctx, gone.ID).Version, Action: "delete"})
		Expect(err).NotTo(HaveOccurred())
		_, launched := f.bridge.Snapshot()
		launched[0].OnEvent(0, api.Event{Kind: api.EventSystem, SessionID: "managed-1"})
		recorded, err := f.store.GroupSession(ctx, "tenant-agents", scope, group.GroupKey)
		Expect(err).NotTo(HaveOccurred())
		run := f.runOf(ctx, kept.ID)()
		Expect([]string{recorded, run.State, run.SessionID}).To(Equal([]string{"managed-1", "sent", "managed-1"}))
	})
})
