package records_test

import (
	"context"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures/records"
)

var _ = Describe("an event store", func() {
	var (
		dir   string
		store *records.EventStore
	)
	at := time.Now().UTC().Truncate(time.Millisecond)
	event := func(id string) records.Event {
		return records.Event{Key: "gh:" + id, ID: id, Source: "gh", Time: at, Group: "g", Content: `{"n":9007199254740993}`,
			Headers: map[string]string{"X-Kind": "push"}, Params: map[string]string{"q": "1"}, Cursor: "c" + id}
	}
	open := func() *records.EventStore {
		opened, err := records.OpenEvents(dir, filepath.Join(dir, "deploy.fixture.yaml"))
		Expect(err).NotTo(HaveOccurred())
		return opened
	}

	stored := func(ctx context.Context) []records.Event {
		var events []records.Event
		Expect(store.ScanEvents(ctx, func(e records.Event) error { events = append(events, e); return nil })).To(Succeed())
		return events
	}

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		store = open()
		DeferCleanup(func() { Expect(store.Close()).To(Succeed()) })
	})

	It("is empty before its first event", func(ctx context.Context) {
		Expect(stored(ctx)).To(BeEmpty())
		Expect(store.Batches(ctx)).To(BeEmpty())
	})

	It("stores an event once, and keeps it across a reopen", func(ctx context.Context) {
		Expect(store.Append(ctx, event("1"))).To(BeTrue())
		Expect(store.Append(ctx, event("1"))).To(BeFalse())
		Expect(store.Close()).To(Succeed())
		store = open()
		Expect(stored(ctx)).To(Equal([]records.Event{event("1")}))
		Expect(store.Append(ctx, event("1"))).To(BeFalse())
	})

	It("replaces a batch by its id", func(ctx context.Context) {
		batch := records.Batch{ID: "b", Status: records.BatchQueued, Events: []string{"gh:1"}, Created: at}
		Expect(store.Save(ctx, batch)).To(Succeed())
		batch.Status, batch.Attempt, batch.Started = records.BatchRunning, 1, &at
		Expect(store.Save(ctx, batch)).To(Succeed())
		Expect(store.Batches(ctx)).To(Equal([]records.Batch{batch}))
	})

	It("follows events stored before and after, from before the first one", func(ctx context.Context) {
		following, stop := context.WithCancel(ctx)
		got, done := make(chan string, 4), make(chan error, 1)
		go func() { done <- store.Follow(following, func(e records.Event) error { got <- e.ID; return nil }) }()
		Expect(store.Append(ctx, event("1"))).To(BeTrue())
		Eventually(got).WithTimeout(5 * time.Second).Should(Receive(Equal("1")))
		Expect(store.Append(ctx, event("2"))).To(BeTrue())
		Eventually(got).WithTimeout(5 * time.Second).Should(Receive(Equal("2")))
		stop()
		Eventually(done).Should(Receive(BeNil()))
	}, SpecTimeout(20*time.Second))

	It("is consumed by one opener at a time", func() {
		_, err := records.OpenEvents(dir, filepath.Join(dir, "deploy.fixture.yaml"))
		Expect(err).To(MatchError(ContainSubstring("consumed by another gavel")))
	})
})
