package runner

import (
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the log of a workspace that is being made", func() {
	It("says what the builder does, without secrets, empty lines or the notice of a wait", func() {
		var details []string
		phases := &builderPhases{patience: time.Hour, report: func(phase remote.Phase) {
			Expect(phase.Name).To(Equal(remote.PhasePrepare))
			details = append(details, phase.Detail)
		}}
		defer phases.end()
		for _, line := range []string{"  Downloading image layer 3 of 9: 120 of 812 MB\r", "", " ", queueNotice + " (2 of 2 taken)",
			"npm login --password hunter2hunter2", strings.Repeat("é", 200)} {
			phases.progress(line)
		}
		Expect(details).To(HaveLen(3))
		Expect(details[0]).To(Equal("Downloading image layer 3 of 9: 120 of 812 MB"))
		Expect(details[1]).To(And(HavePrefix("npm login --password "), Not(ContainSubstring("hunter2"))))
		Expect(details[2]).To(Equal(strings.Repeat("é", maxPhaseDetail) + "…"))
	})
})
