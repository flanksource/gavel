package provision

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// ubuntuPreflight is an Ubuntu 22.04 runner with its stock git and no system gavel service.
const ubuntuPreflight = "git=git version 2.34.1\nid=ubuntu\nid_like=debian\ncodename=jammy\nsudo=yes\nActiveState=inactive\n"

const upgradeQuestion = "Upgrade git on me@builder.lan from ppa:git-core/ppa with sudo apt-get? [Y/n]"

var _ = Describe("Add on a runner whose git is older than gavel needs", func() {
	var f *provisionFixture
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		f.runner.replies["systemctl show "+systemUnit] = ubuntuPreflight
	})

	It("passes --dependencies to the install when the user accepts the upgrade", func() {
		prompter := &fakePrompter{answer: true}
		f.p.Prompter = prompter
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompter.questions).To(Equal([]string{upgradeQuestion}))
		Expect(f.stderr.String()).To(ContainSubstring("me@builder.lan: git 2.34 is older than 2.42"))
		Expect(installCall(f.runner.calls)).To(Equal(userBin + " ssh install --port 2222 --enable-linger --restart --dependencies --format json"))
	})

	It("leaves git alone when the user declines", func() {
		f.p.Prompter = &fakePrompter{answer: false}
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(installCall(f.runner.calls)).NotTo(ContainSubstring(dependenciesFlag))
	})

	It("only warns without a terminal, naming --dependencies", func() {
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(f.stderr.String()).To(ContainSubstring("rerun with --dependencies to install a newer git from ppa:git-core/ppa"))
		Expect(installCall(f.runner.calls)).NotTo(ContainSubstring(dependenciesFlag))
	})

	It("upgrades without asking with --dependencies", func() {
		prompter := &fakePrompter{}
		f.p.Prompter = prompter
		opts := addOpts(false)
		opts.Dependencies = true
		_, err := f.p.Add(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(prompter.questions).To(BeEmpty())
		Expect(installCall(f.runner.calls)).To(ContainSubstring(dependenciesFlag))
	})

	DescribeTable("refuses --dependencies it cannot carry out, before changing anything",
		func(preflight, want string) {
			f.runner.replies["systemctl show "+systemUnit] = preflight
			opts := addOpts(false)
			opts.Dependencies = true
			_, err := f.p.Add(ctx(), opts)
			Expect(err).To(MatchError(ContainSubstring(want)))
			Expect(f.runner.calls).To(HaveLen(2))
		},
		Entry("without passwordless sudo, printing the commands to run",
			"git=git version 2.34.1\nid=ubuntu\nsudo=no\n", "run there:\n  sudo apt-get update"),
		Entry("outside the Debian family",
			"git=git version 2.34.1\nid=fedora\nsudo=yes\n", `upgrades git only on Debian and Ubuntu runners, and this one is "fedora"`),
	)

	It("does not ask when git is recent enough", func() {
		f.runner.replies["systemctl show "+systemUnit] = "git=git version 2.47.0\nid=ubuntu\nsudo=yes\n"
		prompter := &fakePrompter{}
		f.p.Prompter = prompter
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompter.questions).To(BeEmpty())
		Expect(f.stderr.String()).To(BeEmpty())
	})
})
