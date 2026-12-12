package remote

import (
	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("HTTPS push run announcements", func() {
	It("reads the authenticated run URL from Git's sideband", func() {
		want := PushRun{ID: "run-id", Kind: job.KindTest, URL: "https://builder.example/_gavel/runs/run-id/?token=example"}
		line, err := want.Line()
		Expect(err).NotTo(HaveOccurred())
		got, ok, err := ParsePushRun("remote: " + line)
		Expect(err).NotTo(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(got).To(Equal(want))
	})
})
