package provision

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// remoteCommands are the commands that ran on the runner, without the ssh argv around them.
func remoteCommands(calls [][]string) []string {
	var commands []string
	for _, call := range calls {
		if call[0] == "ssh" {
			commands = append(commands, call[len(call)-1])
		}
	}
	return commands
}

var _ = Describe("replacing the runner's gavel", func() {
	const (
		staged = "/home/me/.gavel/bin/gavel.new"
		cp     = "sudo -n cp -p /usr/local/bin/gavel /usr/local/bin/gavel.previous"
		swap   = "sudo -n install -m 0755 " + staged + " /usr/local/bin/gavel"
		back   = "sudo -n mv -f /usr/local/bin/gavel.previous /usr/local/bin/gavel"
		start  = "sudo -n /usr/local/bin/gavel ssh install --port 2222 --system --force --restart --format json"
	)
	old := remote.RunnerInfo{Version: "v1.2.2", Commit: "aaa1111", Built: "2026-11-01T10:00:00Z", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}
	next := remote.RunnerInfo{Version: "v1.2.3", Commit: "bbb2222", Built: "2026-12-01T10:00:00Z", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}
	var f *provisionFixture
	var opts UpdateOptions
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		runner := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222"}}
		f.store.home = map[string]verify.RemoteRunner{"builder": runner}
		f.runner.replies["sha256sum"] = otherHash
		f.runner.replies["ssh install"] = installJSON(service.InstallResult{WasRunning: true, Restarted: true})
		f.handshaker.sequence = []remote.RunnerInfo{old, next}
		opts = UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22, System: true}}
	})
	afterCheck := func() []string {
		GinkgoHelper()
		commands := remoteCommands(f.runner.calls)
		i := slices.IndexFunc(commands, func(c string) bool { return strings.Contains(c, "gavel.new ssh install") })
		Expect(i).NotTo(Equal(-1), "the uploaded gavel checks its install first: %v", commands)
		return commands[i+1:]
	}

	It("checks the install with the uploaded gavel first, then keeps the replaced one", func() {
		_, err := f.p.Update(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(remoteCommands(f.runner.calls)).To(ContainElement(stagedCheck("sudo -n ", "/home/me", systemBinary, " --system --force") + " --strict --format json"))
		Expect(afterCheck()).To(Equal([]string{cp, swap, start}))
	})

	It("leaves the installed gavel untouched when the port belongs to another service", func() {
		f.runner.errs = map[string]error{"gavel.new ssh install": errors.New("port 2222 is already in use by another process")}
		_, err := f.p.Update(ctx(), opts)
		Expect(err).To(MatchError(ContainSubstring("/usr/local/bin/gavel was not replaced, its service would not install: port 2222 is already in use")))
		Expect(afterCheck()).To(BeEmpty())
	})

	It("checks what an uploaded gavel older than --strict can check", func() {
		f.runner.errs = map[string]error{"--strict": errors.New("exit status 1: unknown flag: --strict")}
		_, err := f.p.Update(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(remoteCommands(f.runner.calls)).To(ContainElement(stagedCheck("sudo -n ", "/home/me", systemBinary, " --system --force") + " --format json"))
	})

	It("puts the previous gavel back and restarts it when the new service does not answer", func() {
		f.handshaker.sequence, f.handshaker.err = []remote.RunnerInfo{old}, errors.New("ssh: handshake failed: EOF")
		f.runner.onRun = func(name string, args []string) {
			if name == "make" {
				f.writeBuild("linux", "amd64")
			}
			if args[len(args)-1] == back {
				f.handshaker.err, f.handshaker.info = nil, old
			}
		}
		result, err := f.p.Update(ctx(), opts)
		Expect(err).To(MatchError("handshake with runner builder: ssh: handshake failed: EOF\n" +
			"Undone on me@builder.lan:22: /usr/local/bin/gavel is the previous gavel again and its service restarted"))
		Expect(afterCheck()).To(Equal([]string{cp, swap, start, back, start}))
		Expect(result.Steps[len(result.Steps)-1].Step).To(Equal(stepRestore))
	})

	It("puts the previous gavel back when the install fails, even once the update is cancelled", func() {
		cancelled, cancel := context.WithCancel(context.Background())
		failed := false
		f.runner.onRun = func(name string, args []string) {
			switch {
			case name == "make":
				f.writeBuild("linux", "amd64")
			case args[len(args)-1] == start && !failed:
				failed = true
				f.runner.errs = map[string]error{"/gavel ssh install": errors.New("systemctl: unit failed")}
				cancel()
			case args[len(args)-1] == back:
				f.runner.errs = nil
			}
		}
		_, err := f.p.Update(cancelled, opts)
		Expect(err).To(MatchError(ContainSubstring("Undone on me@builder.lan:22")))
		Expect(afterCheck()).To(Equal([]string{cp, swap, start, back, start}))
	})

	It("does not start a service that was not running before", func() {
		f.runner.replies["ssh install"] = installJSON(service.InstallResult{Restarted: true})
		f.runner.errs = map[string]error{"/gavel ssh install": errors.New("systemctl: unit failed")}
		_, err := f.p.Update(ctx(), opts)
		Expect(err).To(MatchError(HaveSuffix("is the previous gavel again and its service was left as it was")))
		Expect(afterCheck()).To(Equal([]string{cp, swap, start, back}))
	})

	Describe("a service that was stopped before and the install started", func() {
		const stop = "sudo -n systemctl stop gavel-ssh.service"
		BeforeEach(func() {
			f.runner.replies["ssh install"] = installJSON(service.InstallResult{Restarted: true})
			f.handshaker.sequence, f.handshaker.err = nil, errors.New("ssh: handshake failed: EOF")
		})

		It("is stopped again when a later step fails", func() {
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(HaveSuffix("Undone on me@builder.lan:22: /usr/local/bin/gavel is the previous gavel again and its service, which this update had started, is stopped again")))
			Expect(afterCheck()).To(Equal([]string{cp, swap, start, back, stop}))
		})

		It("is named when it cannot be stopped", func() {
			f.runner.errs = map[string]error{stop: errors.New("connection lost")}
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(HaveSuffix("connection lost\nOn me@builder.lan:22, /usr/local/bin/gavel is the previous gavel again, but its service, which was stopped before, still runs the new one. Stop it there with:\n  " + stop)))
		})
	})

	DescribeTable("says what is where when restoring fails",
		func(failing, want string) {
			f.runner.errs = map[string]error{failing: errors.New("connection lost"), "/gavel ssh install": errors.New("unit failed")}
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(And(HavePrefix("install the gavel ssh service on port 2222: "), HaveSuffix("restore the previous gavel: "+want))))
		},
		Entry("before the previous gavel is back", back, "connection lost\nOn me@builder.lan:22, /usr/local/bin/gavel is the new gavel and /usr/local/bin/gavel.previous is the previous one. "+
			"Restore it there with:\n  "+back+"\n  "+strings.TrimSuffix(start, " --format json")),
		Entry("before its service restarted", start, "connection lost\nOn me@builder.lan:22, /usr/local/bin/gavel is the previous gavel again, but its service did not restart. "+
			"Restart it there with:\n  "+strings.TrimSuffix(start, " --format json")),
	)

	It("does not undo --only binary, which leaves the service on the previous gavel", func() {
		opts.Only = []string{StepBinary}
		f.handshaker.sequence = []remote.RunnerInfo{old, old}
		result, err := f.p.Update(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(remoteCommands(f.runner.calls)[4:]).To(Equal([]string{staged + " version", cp, swap}))
		Expect(result.Steps[1].Reason).To(HaveSuffix("Its service runs the previous one until the install step restarts it"))
	})

	DescribeTable("restarts a service that still runs another build than the installed gavel",
		func(running remote.RunnerInfo, installed string, restarts bool) {
			f.runner.replies["sha256sum"], f.runner.replies["/gavel version"] = sameHash, installed
			f.handshaker.sequence = []remote.RunnerInfo{running, next}
			result, err := f.p.Update(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(uploaded(f)).To(BeFalse())
			Expect(strings.Contains(installCall(f.runner.calls), "--restart")).To(Equal(restarts))
			Expect(strings.Contains(result.Steps[4].Reason, "because it still ran "+running.Version)).To(Equal(restarts))
		},
		Entry("replaced earlier without a restart", old, versionLine(next.Version, next.Commit, next.Built), true),
		Entry("another build of the same version", remote.RunnerInfo{Version: next.Version, Commit: next.Commit, Built: "2026-11-30T10:00:00Z"},
			versionLine(next.Version, next.Commit, next.Built), true),
		Entry("the installed build", next, versionLine(next.Version, next.Commit, next.Built), false),
	)

	It("refuses a runner that does not accept this client's key, which it could not check afterwards", func() {
		f.handshaker.sequence, f.handshaker.err = nil, fmt.Errorf("ssh builder.lan: %w", remote.ErrNotAuthorized)
		_, err := f.p.Update(ctx(), opts)
		Expect(err).To(And(MatchError(remote.ErrNotAuthorized), MatchError(ContainSubstring("gavel remote update builder --only authorize"))))
		Expect(uploaded(f)).To(BeFalse())
	})
})

var _ = Describe("Update --dry-run", func() {
	var f *provisionFixture
	var opts UpdateOptions
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		runner := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222"}}
		f.store.home = map[string]verify.RemoteRunner{"builder": runner}
		f.runner.replies["sha256sum"] = otherHash
		opts = UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22, DryRun: true}}
	})

	It("checks the install with the gavel already there, changing nothing", func() {
		f.runner.replies["ssh install"] = installJSON(service.InstallResult{WasRunning: true, Restarted: true})
		result, err := f.p.Update(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())
		commands := remoteCommands(f.runner.calls)
		Expect(commands[len(commands)-1]).To(Equal(userBin + " ssh install --port 2222 --enable-linger --restart --check --strict --format json"))
		Expect(f.runner.calls).NotTo(ContainElement(Satisfy(mutating)))
		Expect(result.Steps[4].Reason).To(Equal("/home/me/.config/systemd/user/gavel-ssh.service is up to date, restart the service (checked with the gavel installed now)"))
	})

	DescribeTable("names the service that owns the port",
		func(preflight, want string) {
			f.runner.replies["systemctl show "+systemUnit] = preflight
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(want))
			Expect(f.runner.calls).To(HaveLen(1))
		},
		Entry("another program's", "portOwner=nginx.service\n", "port 2222 on me@builder.lan:22 is used by nginx.service, so gavel's ssh service cannot listen on it: "+
			"stop nginx.service there, or add the runner on another port with gavel remote add --port"),
		Entry("gavel's own system service", systemServiceActive2222+"portOwner=gavel-ssh.service\n",
			"port 2222 on me@builder.lan:22 is served by the system gavel-ssh.service: rerun with --system"),
	)
})
