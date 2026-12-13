package resource

import (
	"sync"
	"time"

	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Resource seeds", func() {
	It("keeps a newer update and emits no change for unchanged or rejected seeds", func(ctx SpecContext) {
		req := Request{Name: "seed-test", Scope: tenant.LocalOrgID.String() + ":identity:", ID: uuid.NewString(), TTL: time.Minute}
		c, _, err := bind[string](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		feed := c.Changes()
		replace := func(existing string) bool { return existing != "complete" }
		Expect(Seed(ctx, req, "queued", replace)).To(Succeed())
		Expect(Seed(ctx, req, "queued", replace)).To(Succeed())

		started, done := make(chan struct{}), make(chan struct{})
		seeded := make(chan error, 1)
		var once sync.Once
		DeferCleanup(func() { once.Do(func() { close(done) }) })
		go func() {
			seeded <- Seed(ctx, req, "in_progress", func(existing string) bool {
				if existing == "queued" {
					close(started)
					<-done
				}
				return replace(existing)
			})
		}()

		Eventually(started).Should(BeClosed())
		Expect(Seed(ctx, req, "complete", replace)).To(Succeed())
		once.Do(func() { close(done) })
		Eventually(seeded).Should(Receive(BeNil()))
		value, found, err := Peek[string](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(value).To(Equal("complete"))
		Expect(feed.Read(ctx, "", 10)).To(HaveLen(2))
	})
})
