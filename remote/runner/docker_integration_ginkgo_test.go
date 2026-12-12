package target

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

// The docker specs run only when selected (--label-filter docker); once
// selected, a missing docker daemon fails them.
var _ = Describe("docker targets", Label("docker"), Ordered, func() {
	// linuxTestBinary is this package's test binary built for the docker
	// server's platform: it stands in for the target's gavel (GlobCommand).
	var linuxTestBinary string
	BeforeAll(func() {
		if filter := GinkgoLabelFilter(); filter == "" || !Label("docker").MatchesLabelFilter(filter) {
			Skip("docker targets run with --label-filter docker")
		}
		for _, image := range []string{"rsync", "git"} {
			out, err := exec.Command("docker", "build", "-q", "-t", "gavel-target-test:"+image, "-f", filepath.Join("testdata", "Dockerfile."+image), "testdata").CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "docker build: %s", out)
		}
		arch, err := exec.Command("docker", "version", "--format", "{{.Server.Arch}}").Output()
		Expect(err).NotTo(HaveOccurred())
		linuxTestBinary = filepath.Join(GinkgoT().TempDir(), "target.test")
		build := exec.Command("go", "test", "-c", "-o", linuxTestBinary, ".")
		build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+strings.TrimSpace(string(arch)), "CGO_ENABLED=0")
		out, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "build the linux test binary: %s", out)
	})

	DescribeTable("syncs a workspace up, runs in it and brings outputs back", func(image, wantSyncer string) {
		ctx := context.Background()
		name := "gtest-" + image + "-" + randomSuffix()
		cfg := verify.RemoteTarget{Docker: &verify.DockerTarget{Image: "gavel-target-test:" + image}}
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
		transport := Transport{Target: name, Exec: driver, RSH: testRSH("docker"), Root: cfg.Root()}
		syncer, err := SelectSyncer(SyncRequest{Mode: verify.SyncAuto, Local: LocalCapabilities(), Remote: caps, IsGitRepo: true, Down: []string{"out/"}, Transport: transport})
		Expect(err).NotTo(HaveOccurred())
		Expect(syncer.Name()).To(Equal(wantSyncer))

		Expect(syncer.Up(ctx, SyncUp{LocalRoot: repo, RemoteRoot: cfg.SourceDir()})).To(Succeed())
		var stdout bytes.Buffer
		code, err := driver.Exec(ctx, targetapi.ExecRequest{Dir: cfg.SourceDir(), Stdout: &stdout, Stderr: GinkgoWriter,
			Argv: []string{"sh", "-c", `test ! -e ignored.txt && cat input.txt dirty.txt && mkdir -p out && echo built > out/x.txt`}})
		Expect([]any{code, err, stdout.String()}).To(Equal([]any{0, nil, "hellouncommitted"}))

		gavel := GavelPath(cfg.Root())
		Expect(streamCopy(ctx, transport, linuxTestBinary, gavel, 0o755)).To(Succeed())
		Expect(syncer.Down(ctx, SyncDown{RemoteRoot: cfg.SourceDir(), LocalRoot: repo, Paths: []string{"out/", "*.txt"}, Gavel: gavel})).To(Succeed())
		Expect(readFiles(repo, "out/x.txt")).To(Equal(map[string]string{"out/x.txt": "built\n"}))

		Expect(driver.Stop(ctx)).To(Succeed())
		status, err = driver.Ensure(ctx)
		Expect([]any{status.State, err}).To(Equal([]any{StateRunning, nil}))

		changed := verify.RemoteTarget{Docker: &verify.DockerTarget{Image: "gavel-target-test:" + image, Network: "bridge"}}
		stale, err := Open(ctx, name, changed, Options{})
		Expect(err).NotTo(HaveOccurred())
		_, err = stale.Ensure(ctx)
		Expect(err).To(MatchError(ContainSubstring("gavel remote target start " + name + " --recreate")))
	},
		Entry("rsync on both ends", "rsync", "rsync"),
		Entry("git and tar only", "git", "git"),
	)
})

func randomSuffix() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	Expect(err).NotTo(HaveOccurred())
	return hex.EncodeToString(b)
}
