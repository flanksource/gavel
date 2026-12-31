package provision

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const systemServiceActive2222 = "ExecStart={ path=/usr/local/bin/gavel ; argv[]=/usr/local/bin/gavel ssh serve --host 0.0.0.0 --port 2222 --host-key /var/lib/gavel/ssh_host_key ; ignore_errors=no ; pid=0 }\nActiveState=active\n"

// preflightCall is the read-only preflight add and update run before their steps.
var preflightCall = sshCall(shellJoin([]string{"sh", "-c", preflightScript(2222)}))

var _ = DescribeTable("SystemServicePort",
	func(out string, want int) {
		Expect(SystemServicePort(out)).To(Equal(want))
	},
	Entry("an active unit with --port N", systemServiceActive2222, 2222),
	Entry("an active unit with --port=N", "ActiveState=active\nExecStart={ argv[]=/usr/local/bin/gavel ssh serve --port=2300 ; }\n", 2300),
	Entry("an active unit without --port serves gavel ssh serve's default", "ActiveState=active\nExecStart={ argv[]=/usr/local/bin/gavel ssh serve ; }\n", defaultServePort),
	Entry("a Mac's LaunchDaemon, as PlistBuddy prints its arguments", "ActiveState=active\nExecStart=Array {     /bin/zsh     -l     -i     -c     exec \"$@\"     gavel-system     /usr/local/bin/gavel     ssh     serve     --host     0.0.0.0     --port     2222 } \n", 2222),
	Entry("an inactive or missing unit", "ActiveState=inactive\nExecStart=\n", 0),
	Entry("a host without systemd prints nothing", "", 0),
)

var _ = Describe("SystemServicePort with an unparsable --port", func() {
	It("fails naming the value", func() {
		_, err := SystemServicePort("ActiveState=active\nExecStart={ argv[]=gavel ssh serve --port abc ; }\n")
		Expect(err).To(MatchError(ContainSubstring(`--port "abc"`)))
	})
})

func installCall(calls [][]string) string {
	i := slices.IndexFunc(calls, func(call []string) bool { return strings.Contains(call[len(call)-1], "/gavel ssh install") })
	Expect(i).NotTo(Equal(-1), "no ssh install call in %v", calls)
	return calls[i][len(calls[i])-1]
}

var _ = Describe("Add when the system gavel-ssh.service already serves the port", func() {
	var f *provisionFixture
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		f.runner.replies["systemctl show "+systemUnit] = systemServiceActive2222
	})

	It("fails before changing anything without a terminal, naming --system and --port", func() {
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).To(MatchError(And(ContainSubstring("port 2222 on me@builder.lan is served by the system gavel-ssh.service"), ContainSubstring("--system"), ContainSubstring("--port <free port>"))))
		Expect(f.runner.calls).To(Equal([][]string{
			{"ssh", "-G", "me@builder.lan"},
			preflightCall,
		}))
	})

	It("converges the system service when the user picks it", func() {
		prompter := &fakePrompter{replies: []string{""}}
		f.p.Prompter = prompter
		result, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompter.questions).To(Equal([]string{portConflictQuestion}))
		Expect(f.stderr.String()).To(ContainSubstring("Port 2222 on me@builder.lan is already served by the system gavel-ssh.service"))
		Expect(installCall(f.runner.calls)).To(Equal("sudo -n " + systemBinary + " ssh install --port 2222 --system --force --restart --format json"))
		Expect(result.Runner.URL()).To(Equal("ssh://me@builder.lan:2222"))
	})

	It("installs the user-level service on the port the user enters", func() {
		f.p.Prompter = &fakePrompter{replies: []string{"2223"}}
		result, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(installCall(f.runner.calls)).To(Equal(userBin + " ssh install --port 2223 --enable-linger --restart --format json"))
		Expect(result.Runner.URL()).To(Equal("ssh://me@builder.lan:2223"))
	})

	DescribeTable("refuses an abort or an unusable answer",
		func(answer, want string) {
			f.p.Prompter = &fakePrompter{replies: []string{answer}}
			_, err := f.p.Add(ctx(), addOpts(false))
			Expect(err).To(MatchError(ContainSubstring(want)))
			Expect(f.runner.calls).To(HaveLen(2))
		},
		Entry("abort", "a", "is served by the system gavel-ssh.service"),
		Entry("the conflicting port", "2222", `answer "2222": want s, a, or a port other than 2222`),
		Entry("not a port", "x", `answer "x"`),
	)

	It("does not ask when the system service serves another port", func() {
		f.runner.replies["systemctl show "+systemUnit] = strings.ReplaceAll(systemServiceActive2222, "2222", "2300")
		prompter := &fakePrompter{}
		f.p.Prompter = prompter
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompter.questions).To(BeEmpty())
	})

	It("takes the system service as the target, not a conflict, with --system", func() {
		_, err := f.p.Add(ctx(), addOpts(true))
		Expect(err).NotTo(HaveOccurred())
		Expect(installCall(f.runner.calls)).To(HavePrefix("sudo -n " + systemBinary + " ssh install --port 2222 --system"))
	})
})
