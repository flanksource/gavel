package runner

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

// The docker specs run only when selected (--label-filter docker); once
// selected, a missing docker daemon fails them.
var _ = Describe("docker runners", Label("docker"), Ordered, func() {
	// linuxTestBinary is this package's test binary built for the docker
	// server's platform: it stands in for the runner's gavel (GlobCommand).
	var linuxTestBinary string
	BeforeAll(func() {
		if filter := GinkgoLabelFilter(); filter == "" || !Label("docker").MatchesLabelFilter(filter) {
			Skip("docker runners run with --label-filter docker")
		}
		for _, image := range []string{"rsync", "git"} {
			out, err := exec.Command("docker", "build", "-q", "-t", "gavel-runner-test:"+image, "-f", filepath.Join("testdata", "Dockerfile."+image), "testdata").CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "docker build: %s", out)
		}
		arch, err := exec.Command("docker", "version", "--format", "{{.Server.Arch}}").Output()
		Expect(err).NotTo(HaveOccurred())
		linuxTestBinary = filepath.Join(GinkgoT().TempDir(), "runner.test")
		build := exec.Command("go", "test", "-c", "-o", linuxTestBinary, ".")
		build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+strings.TrimSpace(string(arch)), "CGO_ENABLED=0")
		out, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "build the linux test binary: %s", out)
	})

	DescribeTable("syncs a workspace up, runs in it and brings outputs back", func(image, wantSyncer string) {
		ctx := context.Background()
		name := "gtest-" + image + "-" + randomSuffix()
		cfg := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "gavel-runner-test:" + image}}
		driver, err := Open(ctx, name, cfg, Options{})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = exec.Command("docker", "rm", "-f", ResourceName(name)).Run() })

		status, err := driver.Ensure(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{status.State, status.Spec}).To(Equal([]string{StateRunning, status.Want}))

		repo := GinkgoT().TempDir()
		git(repo, "init", "-q")
		writeFiles(repo, map[string]string{".gitignore": "ignored.txt\nout/\n", "input.txt": "hello"})
		git(repo, "add", "-A")
		git(repo, "commit", "-qm", "init")
		writeFiles(repo, map[string]string{"ignored.txt": "secret", "dirty.txt": "uncommitted"})

		caps, err := Probe(ctx, driver)
		Expect(err).NotTo(HaveOccurred())
		transport := Transport{Runner: name, Exec: driver, RSH: testRSH("docker"), Root: cfg.Root()}
		syncer, err := SelectSyncer(SyncRequest{Mode: verify.SyncAuto, Local: LocalCapabilities(), Remote: caps, IsGitRepo: true, Down: []string{"out/"}, Transport: transport})
		Expect(err).NotTo(HaveOccurred())
		Expect(syncer.Name()).To(Equal(wantSyncer))

		key := WorkspaceKey{Repo: "acme/app", Name: "main-0d6e40"}
		src := path.Join(workspaceDir(cfg.Root(), key), "src")
		snapshot, err := remote.SnapshotCommit(ctx, repo)
		Expect(err).NotTo(HaveOccurred())
		Expect(syncer.Up(ctx, SyncUp{LocalRoot: repo, RemoteRoot: src, Key: key, Snapshot: &snapshot})).To(Succeed())
		var stdout bytes.Buffer
		code, err := driver.Exec(ctx, runnerapi.ExecRequest{Dir: src, Stdout: &stdout, Stderr: GinkgoWriter,
			Argv: []string{"sh", "-c", `test ! -e ignored.txt && cat input.txt dirty.txt && mkdir -p out && echo built > out/x.txt`}})
		Expect([]any{code, err, stdout.String()}).To(Equal([]any{0, nil, "hellouncommitted"}))

		gavel := GavelPath(cfg.Root())
		Expect(streamCopy(ctx, transport, linuxTestBinary, gavel, 0o755)).To(Succeed())
		Expect(syncer.Down(ctx, SyncDown{RemoteRoot: src, LocalRoot: repo, Paths: []string{"out/", "*.txt"}, Gavel: gavel})).To(Succeed())
		Expect(readFiles(repo, "out/x.txt")).To(Equal(map[string]string{"out/x.txt": "built\n"}))

		Expect(driver.Stop(ctx)).To(Succeed())
		status, err = driver.Ensure(ctx)
		Expect([]any{status.State, err}).To(Equal([]any{StateRunning, nil}))

		changed := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "gavel-runner-test:" + image, Network: "bridge"}}
		stale, err := Open(ctx, name, changed, Options{})
		Expect(err).NotTo(HaveOccurred())
		_, err = stale.Ensure(ctx)
		Expect(err).To(MatchError(ContainSubstring("gavel remote start " + name + " --recreate")))
	},
		Entry("rsync on both ends", "rsync", "rsync"),
		Entry("git and tar only", "git", "git"),
	)

	// container is a started git runner with the test binary as its gavel.
	container := func(ctx context.Context) (string, *Remote) {
		GinkgoHelper()
		name := "gtest-session-" + randomSuffix()
		cfg := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "gavel-runner-test:git"}}
		driver, err := Open(ctx, name, cfg, Options{})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = exec.Command("docker", "rm", "-f", ResourceName(name)).Run() })
		Expect(driver.Ensure(ctx)).Error().NotTo(HaveOccurred())
		transport := Transport{Runner: name, Exec: driver, RSH: testRSH("docker"), Root: cfg.Root()}
		gavel := GavelPath(cfg.Root())
		Expect(streamCopy(ctx, transport, linuxTestBinary, gavel, 0o755)).To(Succeed())
		return name, &Remote{cfg: cfg, driver: driver, transport: transport, syncer: gitSyncer{transport}, gavel: gavel,
			keys: knownKeys(WorkspaceKey{Repo: "acme/app", Name: "main-0d6e40"}), up: &sync.Mutex{}}
	}
	session := func(ctx context.Context, name string, r *Remote, local string) *Session {
		GinkgoHelper()
		s, err := OpenSession(ctx, loadResolver{r}, name, SessionOptions{Source: JobSource{Root: local}})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = s.Close(ctx) })
		return s
	}
	test := job.Job{Kind: job.KindTest}

	It("stops the job of a client that is killed, and leases its worktree to the next", func() {
		ctx, local := context.Background(), localRepo()
		name, r := container(ctx)
		Expect(r.Load(ctx)).Error().NotTo(HaveOccurred())
		first := session(ctx, name, r, local)
		killed, kill := context.WithCancel(ctx)
		_, _, err := first.Run(killed, test, RunJobOptions{Stderr: GinkgoWriter, OnUI: func(UI) {
			first.lease.stop()
			kill()
		}})
		Expect(err).To(HaveOccurred())
		Eventually(func() (string, error) { return runScript(ctx, r.driver, "ps -o args", nil) }).WithTimeout(30 * time.Second).
			ShouldNot(Or(ContainSubstring(RunJobCommand), ContainSubstring(" lease ")))
		Expect(session(ctx, name, r, local).workspace.SourceDir()).To(Equal(first.workspace.SourceDir()))
	})

	It("is lost when its container dies with a job on it", func() {
		ctx := context.Background()
		name, r := container(ctx)
		_, _, err := session(ctx, name, r, localRepo()).Run(ctx, test, RunJobOptions{Stderr: GinkgoWriter, OnUI: func(UI) {
			Expect(exec.Command("docker", "kill", ResourceName(name)).Run()).To(Succeed())
		}})
		var loss *router.LostError
		Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
		Expect([]string{loss.Target, loss.Stage}).To(Equal([]string{name, StageRun}))
	})
})

func randomSuffix() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	Expect(err).NotTo(HaveOccurred())
	return hex.EncodeToString(b)
}
