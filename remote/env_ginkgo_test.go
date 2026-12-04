package remote

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("job environment", func() {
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

	It("refuses a job listing a reserved name", func() {
		job := Job{Kind: KindTest, SHA: strings.Repeat("a", 40), Ref: OffloadRefPrefix + "run-1", EnvNames: []string{"GIT_DIR"}}
		Expect(job.Validate()).To(MatchError(ContainSubstring(`job envNames: env name "GIT_DIR" is reserved`)))
	})

	DescribeTable("pushEnv passes the option as git config, never as an argument",
		func(environ []string, wantTail []string) {
			got, err := pushEnv(environ, "ssh -o StrictHostKeyChecking=yes", env)
			Expect(err).NotTo(HaveOccurred())
			Expect(got[len(got)-len(wantTail):]).To(Equal(wantTail))
		},
		Entry("with no git config in the environment", []string{"HOME=/home/me"}, []string{
			"GIT_SSH_COMMAND=ssh -o StrictHostKeyChecking=yes",
			"GIT_CONFIG_KEY_0=push.pushOption",
			`GIT_CONFIG_VALUE_0=gavel.env={"AWS_REGION":"eu-west-1","NPM_TOKEN":"line one\nline two"}`,
			"GIT_CONFIG_COUNT=1",
		}),
		Entry("after the git config the environment already has", []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.x", "GIT_CONFIG_VALUE_0=y"}, []string{
			"GIT_CONFIG_KEY_1=push.pushOption",
			`GIT_CONFIG_VALUE_1=gavel.env={"AWS_REGION":"eu-west-1","NPM_TOKEN":"line one\nline two"}`,
			"GIT_CONFIG_COUNT=2",
		}),
	)

	It("adds no push option without an environment", func() {
		Expect(pushEnv([]string{"HOME=/home/me"}, "ssh", nil)).To(Equal([]string{"HOME=/home/me", "GIT_SSH_COMMAND=ssh"}))
	})

	It("fails on a malformed GIT_CONFIG_COUNT", func() {
		_, err := pushEnv([]string{"GIT_CONFIG_COUNT=x"}, "ssh", env)
		Expect(err).To(MatchError(ContainSubstring(`GIT_CONFIG_COUNT "x"`)))
	})
})
