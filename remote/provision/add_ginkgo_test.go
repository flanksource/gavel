package provision

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func addOpts(system bool) AddOptions {
	return AddOptions{Name: "builder", Target: Target{User: "me", Host: "builder.lan"}, Port: 2222, System: system}
}

// addedRunner is the runner Add saves for addOpts.
func (f *provisionFixture) addedRunner() verify.RemoteRunner {
	return verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222", Identity: filepath.Join(f.home, ".ssh", "id_ed25519"), KnownHosts: f.knownHosts()}}
}

// runnerState is what a runner and this client already have before Add runs.
type runnerState struct {
	runnerHash          string
	authorized, trusted bool
	configured          bool
	install             service.InstallResult
	wantRestartFlag     bool
	wantStates          map[string]StepState
}

func (f *provisionFixture) arrange(state runnerState) {
	f.runner.replies["sha256sum"] = state.runnerHash
	f.runner.replies["ssh install"] = installJSON(state.install)
	if state.authorized {
		f.runner.replies["ssh authorize"] = authorizeJSON(true, false)
	}
	if state.trusted {
		Expect(ReplaceKnownHost(f.knownHosts(), "builder.lan", 2222, f.hostKey)).To(Succeed())
	}
	if state.configured {
		f.store.home = map[string]verify.RemoteRunner{"builder": f.addedRunner()}
	}
}

func allStates(state StepState, overrides map[string]StepState) map[string]StepState {
	out := map[string]StepState{}
	for _, name := range StepNames {
		out[name] = state
	}
	for name, s := range overrides {
		out[name] = s
	}
	out[StepBuild] = StateChanged // the fixtures cross-build from a checkout whenever the binary step runs
	if out[StepBinary] == StateSkipped {
		out[StepBuild] = StateSkipped
	}
	return out
}

const userBin = "/home/me/.gavel/bin/gavel"

var _ = Describe("Add", func() {
	It("runs every step on a fresh runner, reporting each as changed", func() {
		f := newProvisionFixture(linuxSudoProbe)
		result, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls).To(Equal([][]string{
			{"ssh", "-G", "me@builder.lan"},
			preflightCall,
			sshCall(shellJoin([]string{"sh", "-c", probeScript})),
			{"make", "-C", f.root, "build-cross", "GOOS=linux", "GOARCH=amd64"},
			sshCall(hashCall(userBin)),
			sshCall("mkdir -p /home/me/.gavel/bin"),
			{"scp", "-o", "BatchMode=yes", filepath.Join(f.root, ".bin", "gavel_linux_amd64"), "me@builder.lan:/home/me/.gavel/bin/gavel.new"},
			sshCall("/home/me/.gavel/bin/gavel.new version"),
			sshCall(stagedCheck("", "/home/me", userBin, " --enable-linger") + " --format json"),
			sshCall("mv -f /home/me/.gavel/bin/gavel.new " + userBin),
			sshCall(userBin + " ssh authorize --format json -"),
			sshCall(userBin + " ssh host-key"),
			sshCall(userBin + " ssh install --port 2222 --enable-linger --restart --format json"),
		}))
		Expect(f.runner.stdins[10]).To(Equal(f.pubKey + "\n"))
		Expect(os.ReadFile(f.knownHosts())).To(Equal([]byte("[builder.lan]:2222 " + f.hostKey + "\n")))
		want := f.addedRunner()
		Expect(f.store.upserted).To(Equal(map[string]verify.RemoteRunner{"builder": want}))
		Expect(f.handshaker.runners).To(Equal([]verify.RemoteRunner{want}))
		Expect(result.Info.Version).To(Equal("v1.2.3"))
		Expect(result.ExampleRule).To(Equal("remote: {rules: [{runner: builder, frameworks: [go]}]}"))

		type reported struct{ Step, State, Reason string }
		var got []reported
		for _, step := range result.Steps {
			got = append(got, reported{step.Step, string(step.State), step.Reason})
		}
		Expect(got).To(Equal([]reported{
			{StepBuild, "changed", "built " + filepath.Join(f.root, ".bin", "gavel_linux_amd64") + " for linux/amd64"},
			{StepBinary, "changed", "the runner has no gavel at " + userBin},
			{StepAuthorize, "changed", "authorized " + fingerprint(f.pubKey) + " me@laptop from " + filepath.Join(f.home, ".ssh", "id_ed25519.pub")},
			{StepHostKey, "changed", "trusted [builder.lan]:2222 " + fingerprint(f.hostKey) + " in " + f.knownHosts()},
			{StepInstall, "changed", "wrote /home/me/.config/systemd/user/gavel-ssh.service, started the service"},
			{StepConfig, "changed", "set remote.runners.builder = {url: ssh://me@builder.lan:2222, identity: " + want.SSH.Identity + ", knownHosts: " + want.SSH.KnownHosts + "}"},
		}))
	})

	It("touches nothing on a converged runner: no upload, restart, known_hosts or config write", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.arrange(runnerState{runnerHash: sameHash, authorized: true, trusted: true, configured: true, install: convergedInstall})
		before, err := os.Stat(f.knownHosts())
		Expect(err).NotTo(HaveOccurred())

		result, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls[3:]).To(Equal([][]string{
			{"make", "-C", f.root, "build-cross", "GOOS=linux", "GOARCH=amd64"},
			sshCall(hashCall(userBin)),
			sshCall(userBin + " ssh authorize --format json -"),
			sshCall(userBin + " ssh host-key"),
			sshCall(userBin + " version"),
			sshCall(userBin + " ssh install --port 2222 --enable-linger --format json"),
		}))
		after, err := os.Stat(f.knownHosts())
		Expect(err).NotTo(HaveOccurred())
		Expect(os.SameFile(before, after)).To(BeTrue(), "known_hosts was rewritten")
		Expect(f.store.upserted).To(BeEmpty())
		Expect(states(result.Steps)).To(Equal(allStates(StateUnchanged, nil)))
		Expect(result.Steps[4].Reason).To(Equal("/home/me/.config/systemd/user/gavel-ssh.service is up to date and the service is running"))
	})

	It("keeps a runner's hand-written env and dashboard port when it re-saves the runner, and leaves it alone when converged", func() {
		env := verify.RemoteEnv{Forward: []string{"NPM_TOKEN"}, Set: map[string]string{"CI_FLAG": "1"}}
		f := newProvisionFixture(linuxSudoProbe)
		f.arrange(runnerState{runnerHash: sameHash, authorized: true, trusted: true, configured: true, install: convergedInstall})
		stale := f.addedRunner()
		stale.SSH.Identity, stale.SSH.DashboardPort, stale.Env = "~/.ssh/old", 58817, env
		f.store.home["builder"] = stale

		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		want := f.addedRunner()
		want.Env, want.SSH.DashboardPort = env, 58817
		Expect(f.store.upserted).To(Equal(map[string]verify.RemoteRunner{"builder": want}))

		f.store.home["builder"], f.store.upserted = want, nil
		_, err = f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(f.store.upserted).To(BeEmpty())
	})

	DescribeTable("acts only on the steps whose state differs",
		func(state runnerState) {
			f := newProvisionFixture(linuxSudoProbe)
			f.arrange(state)
			result, err := f.p.Add(ctx(), addOpts(false))
			Expect(err).NotTo(HaveOccurred())

			install := userBin + " ssh install --port 2222 --enable-linger --format json"
			if state.wantRestartFlag {
				install = userBin + " ssh install --port 2222 --enable-linger --restart --format json"
			}
			Expect(f.runner.calls[len(f.runner.calls)-1]).To(Equal(sshCall(install)))
			Expect(states(result.Steps)).To(Equal(state.wantStates))
			Expect(uploaded(f)).To(Equal(state.wantStates[StepBinary] == StateChanged))
			Expect(len(f.store.upserted) == 1).To(Equal(state.wantStates[StepConfig] == StateChanged))
		},
		Entry("only the binary differs: upload it and restart onto it", runnerState{runnerHash: otherHash, authorized: true, trusted: true, configured: true,
			install: service.InstallResult{WasRunning: true, Restarted: true}, wantRestartFlag: true,
			wantStates: allStates(StateUnchanged, map[string]StepState{StepBinary: StateChanged, StepInstall: StateChanged})}),
		Entry("the service file differs: rewrite it and restart", runnerState{runnerHash: sameHash, authorized: true, trusted: true, configured: true,
			install:    service.InstallResult{Wrote: true, WasRunning: true, Restarted: true},
			wantStates: allStates(StateUnchanged, map[string]StepState{StepInstall: StateChanged})}),
		Entry("the service is not running: start it", runnerState{runnerHash: sameHash, authorized: true, trusted: true, configured: true,
			install:    service.InstallResult{Restarted: true},
			wantStates: allStates(StateUnchanged, map[string]StepState{StepInstall: StateChanged})}),
		Entry("the key is already authorized", runnerState{runnerHash: missingHash, authorized: true, install: freshInstall, wantRestartFlag: true,
			wantStates: allStates(StateChanged, map[string]StepState{StepAuthorize: StateUnchanged})}),
		Entry("the host key is already trusted", runnerState{runnerHash: missingHash, trusted: true, install: freshInstall, wantRestartFlag: true,
			wantStates: allStates(StateChanged, map[string]StepState{StepHostKey: StateUnchanged})}),
	)

	It("installs a --system runner with sudo into /usr/local/bin, authorizing and trusting as the service user, with --force and without linger", func() {
		f := newProvisionFixture(linuxSudoProbe)
		_, err := f.p.Add(ctx(), addOpts(true))
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls[8:]).To(Equal([][]string{
			sshCall(stagedCheck("sudo -n ", "/home/me", systemBinary, " --system --force") + " --format json"),
			sshCall("sudo -n install -m 0755 /home/me/.gavel/bin/gavel.new /usr/local/bin/gavel"),
			sshCall("sudo -n /usr/local/bin/gavel ssh authorize --system --format json -"),
			sshCall("sudo -n /usr/local/bin/gavel ssh host-key --system"),
			sshCall("sudo -n /usr/local/bin/gavel ssh install --port 2222 --system --force --restart --format json"),
		}))
	})

	It("makes /usr/local/bin for a --system runner on a Mac, which may have none", func() {
		f := newProvisionFixture("Darwin\narm64\n/Users/me\nyes\nno\nyes\nyes\nyes\nyes\n")
		_, err := f.p.Add(ctx(), addOpts(true))
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls[8:]).To(Equal([][]string{
			sshCall(stagedCheck("sudo -n ", "/Users/me", systemBinary, " --system --force") + " --format json"),
			sshCall("sudo -n mkdir -p /usr/local/bin"),
			sshCall("sudo -n install -m 0755 /Users/me/.gavel/bin/gavel.new /usr/local/bin/gavel"),
			sshCall("sudo -n /usr/local/bin/gavel ssh authorize --system --format json -"),
			sshCall("sudo -n /usr/local/bin/gavel ssh host-key --system"),
			sshCall("sudo -n /usr/local/bin/gavel ssh install --port 2222 --system --force --restart --format json"),
		}))
	})

	It("refuses --system when the runner has no passwordless sudo", func() {
		f := newProvisionFixture("Linux\nx86_64\n/home/me\nyes\nyes\nno\nno\nno\nyes\n")
		_, err := f.p.Add(ctx(), addOpts(true))
		Expect(err).To(MatchError(ContainSubstring("--system needs passwordless sudo")))
		Expect(f.runner.calls).To(HaveLen(3))
	})

	It("bootstraps through an ssh config alias but saves and trusts the host and user ssh -G resolves it to", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.runner.sshG = "user deploy\nhostname builder.internal\nport 2200\n"
		const config = "/scratch/ssh_config"
		_, err := f.p.Add(ctx(), AddOptions{Name: "builder", Target: Target{Host: "builder"}, SSHConfig: config, Port: 2222})
		Expect(err).NotTo(HaveOccurred())

		Expect([][]string{f.runner.calls[0], f.runner.calls[2], f.runner.calls[6][:5]}).To(Equal([][]string{
			{"ssh", "-F", config, "-G", "builder"},
			{"ssh", "-F", config, "-o", "BatchMode=yes", "builder", shellJoin([]string{"sh", "-c", probeScript})},
			{"scp", "-F", config, "-o", "BatchMode=yes"},
		}))
		Expect(f.store.upserted["builder"].URL()).To(Equal("ssh://deploy@builder.internal:2222"))
		Expect(os.ReadFile(f.knownHosts())).To(Equal([]byte("[builder.internal]:2222 " + f.hostKey + "\n")))
	})

	It("keeps each step's state in JSON", func() {
		f := newProvisionFixture(linuxSudoProbe)
		dry := addOpts(false)
		dry.DryRun, dry.Only = true, []string{StepConfig}
		result, err := f.p.Add(ctx(), dry)
		Expect(err).NotTo(HaveOccurred())
		out, err := json.Marshal(result.Steps[:2])
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(MatchJSON(`[{"step": "build", "title": "build gavel for the runner", "state": "skipped", "reason": "not selected"},
			{"step": "binary", "title": "upload gavel to me@builder.lan", "state": "skipped", "reason": "not selected"}]`))
	})
})
