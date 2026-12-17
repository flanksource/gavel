package provision

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// taskLine is one task of a group as the renderer shows it.
type taskLine struct{ Name, Status string }

// groupTasks are the tasks of the last group named name, in the order they were added.
func groupTasks(name string) []taskLine {
	var lines []taskLine
	for _, snap := range clickytask.SnapshotAll(name) {
		if snap.Type == "group" {
			lines = nil
			continue
		}
		lines = append(lines, taskLine{snap.Name, snap.Status})
	}
	return lines
}

// groupTask is the snapshot of the task named name in the last group named group.
func groupTask(group, name string) clickytask.TaskSnapshot {
	var found clickytask.TaskSnapshot
	for _, snap := range clickytask.SnapshotAll(group) {
		if snap.Type == "task" && snap.Name == name {
			found = snap
		}
	}
	return found
}

func logMessages(snap clickytask.TaskSnapshot) []string {
	var messages []string
	for _, entry := range snap.Logs {
		messages = append(messages, entry.Message)
	}
	return messages
}

const (
	success   = string(clickytask.StatusSuccess)
	skipped   = string(clickytask.StatusSKIP)
	failed    = string(clickytask.StatusFailed)
	cancelled = string(clickytask.StatusCancelled)
	warning   = string(clickytask.StatusWarning)
	addGroup  = "remote add builder (me@builder.lan)"
)

var _ = Describe("step tasks", func() {
	DescribeTable("shows an operation as one group whose step tasks run in order and are named by their outcome",
		func(arrange func(*provisionFixture, *AddOptions), want []taskLine) {
			f := newProvisionFixture(linuxSudoProbe)
			opts := addOpts(false)
			arrange(f, &opts)
			_, err := f.p.Add(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(groupTasks(addGroup)).To(Equal(want))
		},
		Entry("a fresh runner: every step changed", func(*provisionFixture, *AddOptions) {}, []taskLine{
			{"probe me@builder.lan", success},
			{"build ↻ changed", success},
			{"binary ↻ changed", success},
			{"authorize ↻ changed", success},
			{"host-key ↻ changed", success},
			{"install ↻ changed", success},
			{"config ↻ changed", success},
			{"handshake with runner builder", success},
		}),
		Entry("a converged runner: every step unchanged", func(f *provisionFixture, _ *AddOptions) {
			f.arrange(runnerState{runnerHash: sameHash, authorized: true, trusted: true, configured: true, install: convergedInstall})
		}, []taskLine{
			{"probe me@builder.lan", success},
			{"build ↻ changed", success},
			{"binary ✓ unchanged", success},
			{"authorize ✓ unchanged", success},
			{"host-key ✓ unchanged", success},
			{"install ✓ unchanged", success},
			{"config ✓ unchanged", success},
			{"handshake with runner builder", success},
		}),
		Entry("a dry run of --only config: unselected steps skipped, the change only planned", func(_ *provisionFixture, opts *AddOptions) {
			opts.DryRun, opts.Only = true, []string{StepConfig}
		}, []taskLine{
			{"probe me@builder.lan", success},
			{"build – skipped", skipped},
			{"binary – skipped", skipped},
			{"authorize – skipped", skipped},
			{"host-key – skipped", skipped},
			{"install – skipped", skipped},
			{"config ↻ would change", success},
			{"handshake with runner builder", skipped},
		}),
	)

	It("logs each command a step runs on its task and describes the step's outcome", func() {
		f := newProvisionFixture(linuxSudoProbe)
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(logMessages(groupTask(addGroup, "build ↻ changed"))).To(ContainElement("$ make -C " + f.root + " build-cross GOOS=linux GOARCH=amd64"))
		Expect(groupTask(addGroup, "build ↻ changed").Description).To(Equal("built " + filepath.Join(f.root, ".bin", "gavel_linux_amd64") + " for linux/amd64"))
		Expect(logMessages(groupTask(addGroup, "binary ↻ changed"))).To(ContainElements(
			"$ ssh -o BatchMode=yes me@builder.lan mkdir -p /home/me/.gavel/bin",
		))
		Expect(groupTask(addGroup, "install ↻ changed").Description).To(Equal("wrote /home/me/.config/systemd/user/gavel-ssh.service, started the service"))
	})

	It("fails the step that failed and cancels the steps after it without running them", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.runner.errs = map[string]error{"ssh install": errors.New("systemctl: unit failed")}
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).To(MatchError(ContainSubstring("install the gavel ssh service on port 2222: systemctl: unit failed")))
		Expect(groupTasks(addGroup)[5:]).To(Equal([]taskLine{
			{"install the gavel ssh service on port 2222", failed},
			{"save runner builder to ~/.gavel.yaml", cancelled},
			{"handshake with runner builder", cancelled},
		}))
		Expect(f.store.upserted).To(BeEmpty())
		Expect(f.handshaker.runners).To(BeEmpty())
	})

	It("shows the handshake attempts while the restarted service is not listening", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.handshaker.refusals = 2
		var described []string
		f.handshaker.onCall = func() {
			described = append(described, groupTask(addGroup, "handshake with runner builder").Description)
		}
		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())
		Expect(described).To(HaveLen(3))
		Expect(described[0]).To(BeEmpty())
		Expect(described[1]).To(MatchRegexp(`^waiting for runner service \(attempt 1, [0-9.]+s left\)$`))
		Expect(described[2]).To(MatchRegexp(`^waiting for runner service \(attempt 2, [0-9.]+s left\)$`))
	})
})

var _ = Describe("Status tasks", func() {
	It("handshakes with every runner concurrently, one task per runner named by its match", func() {
		const delay = 300 * time.Millisecond
		f := newProvisionFixture(linuxSudoProbe)
		f.handshaker.delay = delay
		f.handshaker.byHost = map[string]remote.RunnerInfo{"mac.lan": {Version: "v1.2.2", Protocol: job.ProtocolVersion, OS: "darwin", Arch: "arm64"}}
		runners := map[string]verify.RemoteRunner{"builder": {SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222/acme/app"}}, "mac": {SSH: &verify.SSHRunner{URL: "ssh://me@mac.lan:2222/acme/app"}}}

		started := time.Now()
		rows, err := f.p.Status(ctx(), StatusOptions{Runners: runners})
		Expect(err).NotTo(HaveOccurred())
		Expect(time.Since(started)).To(BeNumerically("<", 2*delay))
		Expect([]string{rows[0].Match, rows[1].Match}).To(Equal([]string{MatchOK, MatchVersion}))
		Expect(groupTasks("remote status")).To(Equal([]taskLine{
			{"builder ✓ match", success},
			{"mac ⚠ version-mismatch", warning},
		}))
	})

	It("reports every runner kind in one table: ssh handshakes, https from config, containers through Container", func() {
		const httpsURL = "https://ci.example/gavel"
		f := newProvisionFixture(linuxSudoProbe)
		runners := map[string]verify.RemoteRunner{
			"builder": {SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2222/acme/app"}},
			"hosted":  {HTTPS: &verify.HTTPSRunner{URL: httpsURL}},
			"linux":   {Docker: &verify.DockerRunner{Image: "golang:1.24"}},
			"pods":    {Kubernetes: &verify.KubernetesRunner{Image: "golang:1.24"}},
		}
		container := map[string]StatusRow{
			"linux": {State: StateRunning, Ref: "gavel-runner-linux", Platform: "linux/arm64", Sync: "rsync"},
			"pods":  {State: StateError, Error: "context kind-dev not found"},
		}
		rows, err := f.p.Status(ctx(), StatusOptions{Runners: runners, Container: func(_ context.Context, name string) StatusRow { return container[name] }})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(Equal(StatusReport{
			{Name: "builder", Kind: verify.RunnerSSH, URL: "ssh://me@builder.lan:2222/acme/app", Reachable: true, Authorized: true,
				Version: "v1.2.3", Protocol: job.ProtocolVersion, Platform: "linux/amd64", Match: MatchOK},
			{Name: "hosted", Kind: verify.RunnerHTTPS, URL: httpsURL, State: StateConfigured},
			{Name: "linux", Kind: verify.RunnerDocker, State: StateRunning, Ref: "gavel-runner-linux", Platform: "linux/arm64", Sync: "rsync"},
			{Name: "pods", Kind: verify.RunnerKubernetes, State: StateError, Error: "context kind-dev not found"},
		}))
		Expect(groupTasks("remote status")).To(Equal([]taskLine{
			{"builder ✓ match", success}, {"hosted ✓ configured", success}, {"linux ✓ running", success}, {"pods ✗ error", warning},
		}))
	})

	It("refuses a container runner without a Container reader instead of leaving its row empty", func() {
		_, err := newProvisionFixture(linuxSudoProbe).p.Status(ctx(), StatusOptions{Runners: map[string]verify.RemoteRunner{
			"linux": {Docker: &verify.DockerRunner{Image: "golang:1.24"}}}})
		Expect(err).To(MatchError("provisioner: StatusOptions.Container is required for docker runner linux"))
	})
})

var _ = Describe("ExecRunner", func() {
	It("streams cross-build output by channel and preserves error diagnostics", func() {
		var stdout, stderr strings.Builder
		ctx := runnerapi.WithToolOutput(context.Background(), func(isErr bool, p []byte) {
			if isErr {
				stderr.Write(p)
			} else {
				stdout.Write(p)
			}
		})
		root := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(root, "Makefile"), []byte("build-cross:\n\t@echo building\n\t@echo diagnostic >&2\n\t@false\n"), 0600)).To(Succeed())
		_, err := buildCheckout(ctx, root, linuxArm64, BinaryOptions{Runner: ExecRunner{}, Task: &clickytask.Task{}})
		Expect(err).To(MatchError(ContainSubstring("diagnostic")))
		Expect(stdout.String()).To(ContainSubstring("building"))
		Expect(stderr.String()).To(ContainSubstring("diagnostic"))
	})

	It("streams each output line as it is written and still returns the whole stdout", func() {
		var mu sync.Mutex
		var lines []string
		out, err := ExecRunner{}.Run(context.Background(), Command{
			Name: "sh", Args: []string{"-c", "printf 'first\\nsecond\\n'; echo warning >&2; printf third"},
			OnLine: func(line string) {
				mu.Lock()
				defer mu.Unlock()
				lines = append(lines, line)
			},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(string(out)).To(Equal("first\nsecond\nthird"))
		var stdout []string
		for _, line := range lines {
			if !strings.HasPrefix(line, "warning") {
				stdout = append(stdout, line)
			}
		}
		Expect(stdout).To(Equal([]string{"first", "second", "third"}))
		Expect(lines).To(ContainElement("warning"))
	})
})
