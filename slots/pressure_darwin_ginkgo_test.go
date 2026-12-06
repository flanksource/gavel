//go:build darwin

package slots

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Adaptive slots macOS probes", func() {
	It("reads swap activity counters without using virtual-memory page-in and page-out counts", func() {
		in, out, err := parseDarwinSwap("Pageins: 92.\nPageouts: 809.\nSwapins: 13.\nSwapouts: 21.\n")
		Expect(err).NotTo(HaveOccurred())
		Expect([]uint64{in, out}).To(Equal([]uint64{13, 21}))
		_, _, err = parseDarwinSwap("Swapins: 13.\n")
		Expect(err).To(MatchError(ContainSubstring("Swapouts")))
	})
})
