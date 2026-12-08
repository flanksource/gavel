package serve

import (
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Offload cache pressure policy", func() {
	const limit = int64(1 << 30)

	It("shortens the interval and retention as usage approaches the configured limit", func() {
		low := offloadPolicy(limit/2, limit)
		near := offloadPolicy(limit*9/10, limit)
		high := offloadPolicy(limit, limit)
		Expect(low).To(Equal(offloadPolicy(limit*2, 0)))
		Expect(near.interval).To(BeNumerically("<", low.interval))
		Expect(near.jobLifetime).To(BeNumerically("<", low.jobLifetime))
		Expect(near.baseLifetime).To(BeNumerically("<", low.baseLifetime))
		Expect(near.underPressure).To(BeFalse())
		Expect(high).To(Equal(offloadGCPolicy{
			interval: 5 * time.Minute, jobLifetime: 24 * time.Hour,
			baseLifetime: 7 * 24 * time.Hour, targetBytes: limit - limit/5, underPressure: true,
		}))
		Expect(offloadPolicy(limit*2, limit)).To(Equal(high))
	})

	It("keeps one checkout and main anchor while making superseded same-day bases eligible under pressure", func() {
		now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
		day := now.Format(time.DateOnly)
		base := remote.BaseRefPrefix
		old := offloadRef{name: base + "checkout/" + day + "/older", sha: "older"}
		newer := offloadRef{name: base + "checkout/" + day + "/newer", sha: "newer"}
		main := offloadRef{name: base + "main/" + day + "/main", sha: "main"}
		refs := []commonsgit.BareRef{{Name: main.name, SHA: main.sha}, {Name: old.name, SHA: old.sha}, {Name: newer.name, SHA: newer.sha}}
		state := offloadGCState{Swept: now}
		pressured := planOffloadRefs(refs, offloadGCState{}, &state, offloadPolicy(limit, limit))
		Expect(pressured.candidates).To(HaveExactElements(offloadRef{name: old.name, sha: old.sha, age: now.Truncate(24 * time.Hour)}))
		Expect(pressured.kept).To(HaveLen(2))
		Expect(planOffloadRefs(refs, offloadGCState{}, &state, offloadPolicy(limit/2, limit)).kept).To(HaveLen(3))
	})
})
