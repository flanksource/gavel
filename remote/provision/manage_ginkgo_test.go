package provision

import (
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Update", func() {
	runner := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222/acme/app"}}
	ssh22 := func(command string) []string {
		return []string{"ssh", "-o", "BatchMode=yes", "-p", "22", "me@builder.lan", command}
	}
	newFixture := func(probe string) *provisionFixture {
		f := newProvisionFixture(probe)
		f.store.home = map[string]verify.RemoteRunner{"builder": runner}
		return f
	}
	update := func(f *provisionFixture, binary string) (*UpdateResult, error) {
		return f.p.Update(ctx(), UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22}, Binary: BinaryOptions{Binary: binary}})
	}

	It("probes on the bootstrap ssh port, rebuilds, swaps, reinstalls with --restart and handshakes, skipping authorize and host-key", func() {
		f := newFixture("Darwin\narm64\n/Users/me\nyes\nno\nyes\nno\nyes\nyes\n")
		f.handshaker.sequence = []remote.RunnerInfo{{Version: "v1.2.2", Commit: "aaa1111"}}
		result, err := update(f, "")
		Expect(err).NotTo(HaveOccurred())

		bin := "/Users/me/.gavel/bin/gavel"
		Expect(f.runner.calls).To(Equal([][]string{
			ssh22(shellJoin([]string{"sh", "-c", preflightScript(2222)})),
			ssh22(shellJoin([]string{"sh", "-c", probeScript})),
			{"make", "-C", f.root, "build-cross", "GOOS=darwin", "GOARCH=arm64"},
			ssh22(hashCall(bin)),
			ssh22("mkdir -p /Users/me/.gavel/bin"),
			{"scp", "-o", "BatchMode=yes", "-P", "22", filepath.Join(f.root, ".bin", "gavel_darwin_arm64"), "me@builder.lan:/Users/me/.gavel/bin/gavel.new"},
			ssh22("/Users/me/.gavel/bin/gavel.new version"),
			ssh22(stagedCheck("", "/Users/me", bin, "") + " --strict --format json"),
			ssh22("mv -f /Users/me/.gavel/bin/gavel.new " + bin),
			ssh22(bin + " ssh install --port 2222 --restart --format json"),
		}))
		Expect(f.handshaker.runners).To(Equal([]verify.RemoteRunner{runner, runner}))
		Expect(result.After.OS).To(Equal("linux"))
		Expect(states(result.Steps)).To(Equal(map[string]StepState{StepBuild: StateChanged, StepBinary: StateChanged, StepAuthorize: StateSkipped, StepHostKey: StateSkipped,
			StepInstall: StateChanged, StepConfig: StateUnchanged}))
		Expect(f.store.upserted).To(BeEmpty())
	})

	It("retries the handshake while the restarted service is not listening yet, recording why the before handshake failed", func() {
		f := newFixture(linuxSudoProbe)
		f.handshaker.refusals = 2
		result, err := update(f, "")
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{len(f.handshaker.runners), result.Before, result.BeforeError, result.After.Version}).To(Equal(
			[]any{3, (*remote.RunnerInfo)(nil), "connect builder.lan:2222: connection refused", "v1.2.3"}))
	})

	older := remote.RunnerInfo{Version: "v1.2.2", Commit: "aaa1111", Built: "2026-11-01T10:00:00Z", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}
	newer := remote.RunnerInfo{Version: "v1.2.3", Commit: "bbb2222", Built: "2026-12-01T10:00:00Z", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}
	DescribeTable("compares the binary with the runner's, and the runner's build before and after",
		func(explicitBinary bool, runnerHash string, sequence []remote.RunnerInfo, wantBinary StepState, wantErr string) {
			f := newFixture(linuxSudoProbe)
			f.runner.replies["sha256sum"], f.handshaker.sequence = runnerHash, sequence
			if wantBinary == StateUnchanged {
				f.runner.replies["ssh install"] = installJSON(convergedInstall)
				f.runner.replies["/gavel version"] = versionLine(older.Version, older.Commit, older.Built)
			}
			binary := ""
			if explicitBinary {
				binary = filepath.Join(f.root, "gavel-linux")
				Expect(os.WriteFile(binary, []byte("bin"), 0o755)).To(Succeed())
			}
			result, err := update(f, binary)
			if wantErr != "" {
				Expect(err).To(MatchError(wantErr))
			} else {
				Expect(err).NotTo(HaveOccurred())
			}
			Expect([]any{*result.Before, result.After, states(result.Steps)[StepBinary], uploaded(f)}).To(Equal([]any{sequence[0], sequence[1], wantBinary, wantBinary == StateChanged}))
		},
		Entry("replaced", false, otherHash, []remote.RunnerInfo{older, newer}, StateChanged, ""),
		Entry("replaced, but the runner still reports the old build", false, otherHash, []remote.RunnerInfo{older, older}, StateChanged,
			"handshake with runner builder: runner builder still reports commit aaa1111 built 2026-11-01T10:00:00Z after the update: check that its service restarted and runs /home/me/.gavel/bin/gavel\n"+
				"Undone on me@builder.lan:22: /home/me/.gavel/bin/gavel is the previous gavel again and its service, which this update had started, is stopped again"),
		Entry("a checkout build identical to the runner's binary", false, sameHash, []remote.RunnerInfo{older, older}, StateUnchanged, ""),
		Entry("an explicit --binary identical to the runner's", true, sameHash, []remote.RunnerInfo{older, older}, StateUnchanged, ""),
	)

	It("starts a stopped service on an identical binary without uploading or passing --restart", func() {
		f := newFixture(linuxSudoProbe)
		f.runner.replies["sha256sum"] = sameHash
		f.runner.replies["ssh install"] = installJSON(service.InstallResult{Restarted: true})
		result, err := update(f, "")
		Expect(err).NotTo(HaveOccurred())
		Expect(uploaded(f)).To(BeFalse())
		Expect(f.runner.calls[len(f.runner.calls)-1]).To(Equal(ssh22(userBin + " ssh install --port 2222 --enable-linger --format json")))
		Expect([]any{result.Steps[4].State, result.Steps[4].Reason}).To(Equal([]any{StateChanged, "/home/me/.config/systemd/user/gavel-ssh.service is up to date, started the service"}))
	})

	It("fails on runner sha256 output it cannot read", func() {
		f := newFixture(linuxSudoProbe)
		f.runner.replies["sha256sum"] = "garbage\n"
		_, err := update(f, "")
		Expect(err).To(MatchError(`upload gavel to me@builder.lan:22: unexpected sha256 output from the runner for /home/me/.gavel/bin/gavel: "garbage\n"`))
	})

	It("fails with the refused connection once HandshakeWait passes", func() {
		f := newFixture(linuxSudoProbe)
		f.handshaker.refusals = 1000
		f.p.HandshakeWait = 50 * time.Millisecond
		_, err := update(f, "")
		Expect(err).To(MatchError(syscall.ECONNREFUSED))
		Expect(err).To(MatchError(ContainSubstring("not listening after 50ms")))
	})
})
