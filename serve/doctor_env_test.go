package serve

import (
	"github.com/flanksource/gavel/slots"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = It("removes the server slot lease from independent remote doctor jobs", func() {
	GinkgoT().Setenv(slots.HeldEnv, "1")
	GinkgoT().Setenv(slots.CountEnv, "2")
	GinkgoT().Setenv("DOCTOR_PARENT", "yes")
	env := doctorEnv(map[string]string{"DOCTOR_REQUEST": "yes"})
	Expect(env).To(ContainElements("DOCTOR_PARENT=yes", "DOCTOR_REQUEST=yes"))
	Expect(env).NotTo(ContainElement(Or(HavePrefix(slots.HeldEnv+"="), HavePrefix(slots.CountEnv+"="))))
})
