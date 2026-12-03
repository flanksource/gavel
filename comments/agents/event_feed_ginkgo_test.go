package agents_test

import (
	"context"
	"sync"

	"github.com/flanksource/gavel/comments"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// countingAccess is the fixture's host, counting each authorization by action.
type countingAccess struct {
	host
	mu      sync.Mutex
	actions map[string]int
}

func (a *countingAccess) Authorize(ctx context.Context, p comments.Principal, action string, t comments.Target) error {
	a.mu.Lock()
	a.actions[action]++
	a.mu.Unlock()
	return a.host.Authorize(ctx, p, action, t)
}

func (a *countingAccess) count(action string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.actions[action]
}

var _ = Describe("event feed", func() {
	const reads = 3
	var (
		ctx    context.Context
		f      *fixture
		access *countingAccess
		svc    *comments.Service
	)

	BeforeEach(func() {
		ctx = context.Background()
		f = newFixture(ctx, "comment-event-feed", nil)
		access = &countingAccess{actions: map[string]int{}}
		var err error
		svc, err = comments.New(comments.Options{Store: f.store, Access: access, Targets: host{}, Workflows: []comments.Workflow{comments.HumanReview()}})
		Expect(err).NotTo(HaveOccurred())
	})

	It("authorizes following the scope once however often a stream reads it, and still authorizes reading each event's comment", func() {
		created := f.create(ctx, "home", "Header overlaps the logo")
		feed, err := svc.EventFeed(ctx, scope)
		Expect(err).NotTo(HaveOccurred())
		var commentIDs []string
		for range reads {
			events, err := feed(ctx, 0, 200)
			Expect(err).NotTo(HaveOccurred())
			for _, event := range events {
				commentIDs = append(commentIDs, event.CommentID)
			}
		}
		Expect(commentIDs).To(Equal([]string{created.ID, created.ID, created.ID}))
		Expect([]int{access.count("events"), access.count("read")}).To(Equal([]int{1, reads}))
	})

	It("refuses to follow a scope the caller may not read", func() {
		_, err := svc.EventFeed(ctx, "gavel://project/elsewhere")
		Expect(err).To(MatchError(comments.ErrForbidden))
		Expect(access.count("read")).To(BeZero())
	})

	It("refuses a cursor or limit outside the feed's bounds", func() {
		feed, err := svc.EventFeed(ctx, scope)
		Expect(err).NotTo(HaveOccurred())
		for _, bounds := range [][2]int64{{-1, 10}, {0, 0}, {0, 201}} {
			_, err = feed(ctx, bounds[0], int(bounds[1]))
			Expect(err).To(MatchError(comments.ErrInvalid), "cursor %d limit %d", bounds[0], bounds[1])
		}
	})
})
