package remote

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("https push environment option", func() {
	env := map[string]string{"NPM_TOKEN": "line one\nline two", "AWS_REGION": "eu-west-1"}

	It("encodes it as one compact single-line JSON push option with sorted names", func() {
		option, names, err := EncodeEnv(env)
		Expect(err).NotTo(HaveOccurred())
		Expect(option).To(Equal(`gavel.env={"AWS_REGION":"eu-west-1","NPM_TOKEN":"line one\nline two"}`))
		Expect(option).NotTo(ContainSubstring("\n"))
		Expect(names).To(Equal([]string{"AWS_REGION", "NPM_TOKEN"}))
	})

	It("round-trips through DecodeEnv as KEY=VALUE pairs", func() {
		option, names, err := EncodeEnv(env)
		Expect(err).NotTo(HaveOccurred())
		Expect(DecodeEnv([]byte(strings.TrimPrefix(option, EnvPushOption)), names)).
			To(Equal([]string{"AWS_REGION=eu-west-1", "NPM_TOKEN=line one\nline two"}))
	})

	It("refuses a reserved name", func() {
		_, _, err := EncodeEnv(map[string]string{"PATH": "/tmp"})
		Expect(err).To(MatchError(ContainSubstring(`"PATH" is reserved`)))
	})
})
