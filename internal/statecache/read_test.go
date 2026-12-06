package statecache

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/swr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStateCache(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel state cache")
}

var _ = Describe("passive CLI reads", func() {
	It("serves a stale row and loads only the missing row", func() {
		now := time.Now().Add(-time.Hour)
		shared := cache.NewMemory().(cache.ConditionalStore)
		svc := &service{shared: shared}
		policy, err := policyFor(Todo)
		Expect(err).NotTo(HaveOccurred())
		family, err := swr.New[json.RawMessage](swr.Config{Shared: shared, Policy: policy, Now: func() time.Time { return now }})
		Expect(err).NotTo(HaveOccurred())
		const present, missing = "todo-previously-read", "todo-first-read"
		scope := swr.Scope{Prefix: "gavel:state:v1:test:t:local-example:todo", Group: "workspace"}
		ctx := CLI(context.Background(), func(age time.Duration) { Expect(age).To(BeNumerically(">=", time.Hour)) })
		_, err = loadBatch(ctx, family, scope, []string{present}, func(context.Context, []string) (map[string]swr.Loaded[string], error) {
			return map[string]swr.Loaded[string]{present: {Data: "cached summary", Revision: "1"}}, nil
		})
		Expect(err).NotTo(HaveOccurred())
		now = now.Add(time.Hour)
		ids := []string{present, missing}
		request := Request[string]{Domain: Todo, Keys: ids, Load: func(_ context.Context, requested []string) (map[string]swr.Loaded[string], error) {
			Expect(requested).To(Equal([]string{missing}))
			return map[string]swr.Loaded[string]{missing: {Data: "source summary", Revision: "1"}}, nil
		}}
		rows, err := readBatch(ctx, svc, family, scope, request, ids, lookup(ctx, family, scope, Todo, ids))
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(Equal(map[string]string{present: "cached summary", missing: "source summary"}))
		hints, err := shared.ZRangeByScore(ctx, scope.ControlKey("pending"), cache.NegInf, cache.PosInf)
		Expect(err).NotTo(HaveOccurred())
		Expect(hints).To(Equal([]string{present}))
	})
})
