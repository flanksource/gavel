package provision

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SelectSteps", func() {
	defaults := []string{StepBinary, StepInstall, StepConfig}
	DescribeTable("selects the defaults, --only's steps, or the defaults minus --skip's",
		func(only, skip []string, want map[string]bool) {
			Expect(SelectSteps(defaults, only, skip)).To(Equal(want))
		},
		Entry("defaults", nil, nil, map[string]bool{StepBinary: true, StepInstall: true, StepConfig: true}),
		Entry("--only may pick a step outside the defaults", []string{StepAuthorize, StepConfig}, nil, map[string]bool{StepAuthorize: true, StepConfig: true}),
		Entry("--skip", nil, []string{StepInstall}, map[string]bool{StepBinary: true, StepConfig: true}),
	)
	DescribeTable("rejects unknown names and --only with --skip",
		func(only, skip []string, want string) {
			_, err := SelectSteps(defaults, only, skip)
			Expect(err).To(MatchError(want))
		},
		Entry("unknown --only", []string{"bogus"}, nil, `unknown step "bogus": want one of binary, authorize, host-key, install, config`),
		Entry("unknown --skip", nil, []string{"probe"}, `unknown step "probe": want one of binary, authorize, host-key, install, config`),
		Entry("both", []string{StepBinary}, []string{StepConfig}, "--only and --skip cannot be combined"),
	)
})

var _ = Describe("Add with --only and --skip", func() {
	It("fails fast when a selected step needs the runner's gavel and the binary step is not selected", func() {
		f := newProvisionFixture(linuxSudoProbe)
		opts := addOpts(false)
		opts.Only = []string{StepInstall}
		_, err := f.p.Add(ctx(), opts)
		Expect(err).To(MatchError(ContainSubstring("runner has no gavel at /home/me/.gavel/bin/gavel; include the binary step")))
		Expect(f.runner.calls[1:]).To(Equal([][]string{preflightCall, sshCall(shellJoin([]string{"sh", "-c", probeScript})), sshCall(hashCall(userBin))}))
	})

	It("--only config probes and saves the runner without touching it", func() {
		f := newProvisionFixture(linuxSudoProbe)
		opts := addOpts(false)
		opts.Only = []string{StepConfig}
		result, err := f.p.Add(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(f.runner.calls[1:]).To(Equal([][]string{preflightCall, sshCall(shellJoin([]string{"sh", "-c", probeScript}))}))
		Expect(states(result.Steps)).To(Equal(allStates(StateSkipped, map[string]StepState{StepConfig: StateChanged})))
		Expect(f.store.upserted).To(HaveKey("builder"))
		Expect(f.handshaker.runners).To(HaveLen(1))
	})

	It("--skip runs the other steps against the gavel already on the runner", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.arrange(runnerState{runnerHash: sameHash, install: convergedInstall})
		opts := addOpts(false)
		opts.Skip = []string{StepBinary, StepInstall}
		result, err := f.p.Add(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(f.runner.calls[3:]).To(Equal([][]string{
			sshCall(hashCall(userBin)),
			sshCall(userBin + " ssh authorize --format json -"),
			sshCall(userBin + " ssh host-key"),
		}))
		Expect(states(result.Steps)).To(Equal(allStates(StateChanged, map[string]StepState{StepBinary: StateSkipped, StepInstall: StateSkipped})))
	})

	It("rejects an unknown step before running anything", func() {
		f := newProvisionFixture(linuxSudoProbe)
		opts := addOpts(false)
		opts.Skip = []string{"bogus"}
		_, err := f.p.Add(ctx(), opts)
		Expect(err).To(MatchError(ContainSubstring(`unknown step "bogus"`)))
		Expect(f.runner.calls).To(BeEmpty())
	})
})

// mutating is a call a dry run must never make: an upload, a move, an
// install, or an authorize or install without --check.
func mutating(call []string) bool {
	command := strings.Join(call, " ")
	switch {
	case call[0] == "scp", call[0] == "make", strings.Contains(command, "mv -f"), strings.Contains(command, "sudo -n install"):
		return true
	case strings.Contains(command, "ssh authorize"), strings.Contains(command, "ssh install"):
		return !strings.Contains(command, "--check")
	}
	return false
}

var _ = Describe("Add --dry-run", func() {
	dryOpts := func() AddOptions {
		opts := addOpts(false)
		opts.DryRun = true
		return opts
	}

	It("checks a converged runner read-only and reports every step unchanged", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.writeBuild("linux", "amd64")
		f.arrange(runnerState{runnerHash: sameHash, trusted: true, configured: true})
		f.runner.replies["ssh authorize --check --format json"] = authorizeJSON(true, false)
		f.runner.replies["ssh host-key --check"] = f.hostKey + "\n"
		f.runner.replies["ssh install --port 2222 --enable-linger --check"] = installJSON(convergedInstall)

		result, err := f.p.Add(ctx(), dryOpts())
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls).To(Equal([][]string{
			{"ssh", "-G", "me@builder.lan"},
			preflightCall,
			sshCall(shellJoin([]string{"sh", "-c", probeScript})),
			sshCall(hashCall(userBin)),
			sshCall(userBin + " ssh authorize --check --format json -"),
			sshCall(userBin + " ssh host-key --check"),
			sshCall(userBin + " version"),
			sshCall(userBin + " ssh install --port 2222 --enable-linger --check --format json"),
		}))
		Expect(states(result.Steps)).To(Equal(allStates(StateUnchanged, nil)))
		Expect(f.runner.calls).NotTo(ContainElement(Satisfy(mutating)))
		Expect(f.store.upserted).To(BeEmpty())
		Expect(f.handshaker.runners).To(HaveLen(1), "asks the saved runner which build it runs")
		Expect(result.Info).To(BeNil())
	})

	It("falls back to the static plan for the checks a runner without gavel cannot answer, saying so", func() {
		f := newProvisionFixture(linuxSudoProbe)
		result, err := f.p.Add(ctx(), dryOpts())
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls).NotTo(ContainElement(Satisfy(mutating)))
		Expect(f.runner.calls).To(HaveLen(4))
		Expect(f.knownHosts()).NotTo(BeAnExistingFile())
		Expect(f.store.upserted).To(BeEmpty())
		ssh := "ssh -o BatchMode=yes me@builder.lan "
		notChecked := " (not checked: the runner has no gavel at " + userBin + " yet)"
		Expect(result.Steps).To(Equal([]StepResult{
			{Step: StepBuild, Title: "build gavel for the runner", State: StateChanged,
				Reason:   "build " + filepath.Join(f.root, ".bin", "gavel_linux_amd64") + " for linux/amd64",
				Commands: []string{"make -C " + f.root + " build-cross GOOS=linux GOARCH=amd64"}},
			{Step: StepBinary, Title: "upload gavel to me@builder.lan", State: StateChanged, Reason: "the runner has no gavel at " + userBin, Commands: []string{
				ssh + "mkdir -p /home/me/.gavel/bin",
				"scp -o BatchMode=yes " + filepath.Join(f.root, ".bin", "gavel_linux_amd64") + " me@builder.lan:/home/me/.gavel/bin/gavel.new",
				ssh + "/home/me/.gavel/bin/gavel.new version",
				ssh + stagedCheck("", "/home/me", userBin, " --enable-linger") + " --format json",
				ssh + "mv -f /home/me/.gavel/bin/gavel.new " + userBin,
			}},
			{Step: StepAuthorize, Title: "authorize the client key", State: StateChanged,
				Reason:   "authorize " + fingerprint(f.pubKey) + " me@laptop from " + filepath.Join(f.home, ".ssh", "id_ed25519.pub") + notChecked,
				Commands: []string{ssh + userBin + " ssh authorize --format json -"}},
			{Step: StepHostKey, Title: "trust the runner host key", State: StateChanged, Reason: "trust [builder.lan]:2222's host key in " + f.knownHosts() + notChecked},
			{Step: StepInstall, Title: "install the gavel ssh service on port 2222", State: StateChanged, Reason: "install and start the service" + notChecked,
				Commands: []string{ssh + userBin + " ssh install --port 2222 --enable-linger --restart --format json"}},
			{Step: StepConfig, Title: "save runner builder to ~/.gavel.yaml", State: StateChanged, Reason: "set remote.runners.builder = {url: ssh://me@builder.lan:2222, identity: " +
				filepath.Join(f.home, ".ssh", "id_ed25519") + ", knownHosts: " + f.knownHosts() + "}"},
		}))
	})

	It("plans every runner step statically when the runner is unreachable, naming why", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.runner.errs = map[string]error{"uname": errors.New("ssh: connect to host builder.lan port 22: Connection refused")}
		result, err := f.p.Add(ctx(), dryOpts())
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls).To(HaveLen(3))
		for _, step := range result.Steps[2:5] {
			Expect(step.Reason).To(HaveSuffix("(not checked: the runner is unreachable: probe me@builder.lan: ssh: connect to host builder.lan port 22: Connection refused)"))
		}
		Expect(result.Steps[0].Commands[0]).To(Equal("make -C " + f.root + " build-cross 'GOOS=<os>' 'GOARCH=<arch>'"))
	})

	It("fails without a client key before any ssh call, as a real run would", func() {
		f := newProvisionFixture(linuxSudoProbe)
		Expect(os.Remove(filepath.Join(f.home, ".ssh", "id_ed25519.pub"))).To(Succeed())
		_, err := f.p.Add(ctx(), dryOpts())
		Expect(err).To(MatchError(ErrNoClientKey))
		Expect(f.runner.calls).To(Equal([][]string{{"ssh-add", "-L"}}))
	})
})
