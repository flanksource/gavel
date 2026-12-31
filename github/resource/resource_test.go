package resource

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/listcache"

	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestResources(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "GitHub collections")
}

var _ = Describe("Resource reads", func() {
	var req Request
	BeforeEach(func() {
		req = Request{Name: "example", Scope: tenant.LocalOrgID.String() + ":identity:", ID: uuid.NewString(), TTL: time.Minute}
	})
	It("backs off nested scheduled loads while allowing a foreground retry", func(ctx SpecContext) {
		req.Name = "scheduled-retry"
		scheduled := limit.WithPriority(ctx, limit.Scheduled)
		calls := 0
		failure := errors.New("source unavailable")
		load := func(LoadContext) (string, error) {
			calls++
			return "", failure
		}
		_, err := Read(scheduled, req, load)
		Expect(err).To(MatchError(failure))
		_, err = Read(scheduled, req, load)
		_, deferred := errors.AsType[*collection.RefreshDeferred](err)
		Expect(deferred).To(BeTrue())
		Expect(calls).To(Equal(1))
		Expect(Read(ctx, req, func(LoadContext) (string, error) { return "recovered", nil })).To(Equal("recovered"))
		req.Refresh = true
		Expect(Read(scheduled, req, func(LoadContext) (string, error) { return "confirmed", nil })).To(Equal("confirmed"))
	})

	It("returns isolated snapshots and only calls the loader for cold and forced reads", func(ctx SpecContext) {
		calls := 0
		load := func(LoadContext) ([]int, error) { calls++; return []int{calls}, nil }
		data, err := Read(ctx, req, load)
		Expect(err).NotTo(HaveOccurred())
		data[0] = 99
		Expect(Read(ctx, req, load)).To(Equal([]int{1}))
		req.Force = true
		Expect(Read(ctx, req, load)).To(Equal([]int{2}))
		denied := errors.New("no permission")
		_, err = Read(ctx, req, func(LoadContext) ([]int, error) { return nil, denied })
		Expect(err).To(MatchError(denied))
		saved, ok, err := Peek[[]int](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(saved).To(Equal([]int{2}))
		Expect(Delete[[]int](ctx, req)).To(Succeed())
		_, found, err := Peek[[]int](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeFalse())
	})
	It("rechecks membership and cancellation even on warm reads", func(ctx SpecContext) {
		Expect(Put(ctx, req, []int{1})).To(Succeed())
		revoked := errors.New("revoked")
		denied := tenant.WithMembershipCheck(ctx, func(context.Context, tenant.Scope) error { return revoked })
		_, _, err := Peek[[]int](denied, req)
		Expect(err).To(MatchError(revoked))
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		_, _, err = Peek[[]int](canceled, req)
		Expect(err).To(MatchError(context.Canceled))
	})

	It("coalesces concurrent misses and reads through a shared store after reopening", func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		open := func() context.Context {
			c := &catalog{store: store.ChangeStore}
			DeferCleanup(c.close)
			return context.WithValue(ctx, catalogKey{}, c)
		}
		var calls atomic.Int32
		release := make(chan struct{})
		load := func(LoadContext) ([]int, error) {
			calls.Add(1)
			<-release
			return []int{5}, nil
		}
		first := open()
		const count = 12
		results := make(chan error, count)
		for range count {
			go func() {
				_, err := Read(first, req, load)
				results <- err
			}()
		}
		Eventually(calls.Load).Should(BeNumerically(">", 0))
		close(release)
		for range count {
			Eventually(results).Should(Receive(BeNil()))
		}
		Expect(Read(open(), req, load)).To(Equal([]int{5}))
		Expect(calls.Load()).To(Equal(int32(1)))
	})

	It("isolates cancellation between callers sharing a cold read", func(ctx SpecContext) {
		leader, cancel := context.WithCancel(ctx)
		defer cancel()
		started := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			_, err := Read(leader, req, func(ctx LoadContext) ([]int, error) {
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			})
			done <- err
		}()
		Eventually(started).Should(BeClosed())
		timer := time.AfterFunc(50*time.Millisecond, cancel)
		defer timer.Stop()
		Expect(Read(ctx, req, func(LoadContext) ([]int, error) { return []int{7}, nil })).To(Equal([]int{7}))
		Eventually(done).Should(Receive(MatchError(context.Canceled)))
	})

	It("publishes changes only when a revalidation changes the payload", func(ctx SpecContext) {
		req.Name = "changes-" + uuid.NewString()
		rows, _, err := bind[[]int](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		feed := rows.Changes()
		value := 1
		load := func(LoadContext) ([]int, error) { return []int{value}, nil }
		Expect(Read(ctx, req, load)).To(Equal([]int{1}))
		req.Force = true
		Expect(Read(ctx, req, load)).To(Equal([]int{1}))
		value = 2
		Expect(Read(ctx, req, load)).To(Equal([]int{2}))
		Expect(feed.Read(ctx, "", 10)).To(HaveLen(2))
	})

	It("partitions credentials and refuses mismatched tenant context", func(ctx SpecContext) {
		Expect(Put(ctx, req, []int{1})).To(Succeed())
		other := req
		other.Scope = tenant.LocalOrgID.String() + ":other:"
		_, found, err := Peek[[]int](ctx, other)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeFalse())
		hosted := tenant.WithScope(ctx, tenant.Scope{OrgID: uuid.New()})
		_, _, err = Peek[[]int](hosted, req)
		Expect(err).To(HaveOccurred())
	})
})
