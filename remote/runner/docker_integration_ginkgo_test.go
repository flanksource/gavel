package runner

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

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
		for _, image := range []string{"rsync", "git", "golang"} {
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
		Expect(syncer.Up(ctx, SyncUp{LocalRoot: repo, RemoteRoot: src, Key: key})).To(Succeed())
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

	DescribeTable("builds a job against the linked checkouts' working trees, unless sync.links is off", func(links, absolute bool, wantCode int) {
		ctx := context.Background()
		name := "gtest-links-" + randomSuffix()
		cfg := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "gavel-runner-test:golang"}, Sync: verify.RemoteRunnerSync{Links: &links}}
		driver, err := Open(ctx, name, cfg, Options{})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = exec.Command("docker", "rm", "-f", ResourceName(name)).Run() })
		_, err = driver.Ensure(ctx)
		Expect(err).NotTo(HaveOccurred())
		caps, err := Probe(ctx, driver)
		Expect(err).NotTo(HaveOccurred())
		transport := Transport{Runner: name, Exec: driver, RSH: testRSH("docker"), Root: cfg.Root()}
		r := &Remote{cfg: cfg, driver: driver, transport: transport, syncer: gitSyncer{transport}, caps: caps,
			keys: knownKeys(WorkspaceKey{Repo: "acme/widgets", Name: "main-0d6e40"}), up: &sync.Mutex{}}

		ws, err := r.Job(ctx, goLinkedCheckouts(absolute), nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(ws.Release, ctx)
		code, err := ws.Runner.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"go", "test", "./..."}, Env: map[string]string{"GOTOOLCHAIN": "local"},
			Stdout: GinkgoWriter, Stderr: GinkgoWriter})
		Expect([]any{code != 0, err}).To(Equal([]any{wantCode != 0, nil}))
	},
		Entry("with the dirty sibling beside src", true, false, 0),
		Entry("with go.work naming the sibling by its absolute local path", true, true, 0),
		Entry("with sync.links false, the sibling is missing", false, false, 1),
	)
})

// goLinkedCheckouts is a committed Go module "widgets" whose ignored go.work
// uses its sibling module "lib" (by its absolute, unresolved temp path when
// absolute is set), and a test asserting lib's uncommitted edit.
func goLinkedCheckouts(absolute bool) string {
	GinkgoHelper()
	parent := GinkgoT().TempDir()
	local, lib := filepath.Join(parent, "widgets"), filepath.Join(parent, "lib")
	writeFiles(lib, map[string]string{"go.mod": "module example.com/lib\n\ngo 1.22\n", "lib.go": "package lib\n\nconst Version = \"committed\"\n"})
	git(lib, "init", "-q", "-b", "main")
	git(lib, "add", "-A")
	git(lib, "commit", "-qm", "init")
	writeFiles(lib, map[string]string{"lib.go": "package lib\n\nconst Version = \"dirty\"\n"})
	writeFiles(local, map[string]string{
		".gitignore": "go.work*\n",
		"go.mod":     "module example.com/widgets\n\ngo 1.22\n\nrequire example.com/lib v0.0.0\n",
		"widgets_test.go": "package widgets\n\nimport (\n\t\"testing\"\n\n\t\"example.com/lib\"\n)\n\n" +
			"func TestLinkedVersion(t *testing.T) {\n\tif lib.Version != \"dirty\" {\n\t\tt.Fatalf(\"lib.Version = %q\", lib.Version)\n\t}\n}\n",
	})
	git(local, "init", "-q", "-b", "main")
	git(local, "add", "-A")
	git(local, "commit", "-qm", "init")
	use := "../lib"
	if absolute {
		use = lib
	}
	writeFiles(local, map[string]string{"go.work": "go 1.22\n\nuse (\n\t.\n\t" + use + "\n)\n"})
	return local
}

func randomSuffix() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	Expect(err).NotTo(HaveOccurred())
	return hex.EncodeToString(b)
}
