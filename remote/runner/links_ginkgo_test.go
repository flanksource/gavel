package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// linkedCheckouts is a committed checkout "widgets" whose ignored go.work
// uses its sibling checkout "lib", which carries an uncommitted edit.
func linkedCheckouts() (local, lib string) {
	GinkgoHelper()
	local = gitCheckout("main", "")
	lib = filepath.Join(filepath.Dir(local), "lib")
	Expect(os.Mkdir(lib, 0o755)).To(Succeed())
	git(lib, "init", "-q", "-b", "main")
	writeFiles(lib, map[string]string{"go.mod": "module example.com/lib\n", "lib.go": "package lib\n\nconst Version = \"committed\"\n"})
	git(lib, "add", "-A")
	git(lib, "commit", "-qm", "init")
	writeFiles(lib, map[string]string{"lib.go": "package lib\n\nconst Version = \"dirty\"\n"})
	writeFiles(local, map[string]string{".gitignore": "go.work*\n", "go.work": "go 1.22\n\nuse (\n\t.\n\t../lib\n)\n"})
	git(local, "add", ".gitignore")
	git(local, "commit", "-qm", "ignore go.work")
	return local, lib
}

var _ = Describe("linked checkouts on a container runner", func() {
	ctx := context.Background()
	dirty := map[string]string{"lib.go": "package lib\n\nconst Version = \"dirty\"\n"}

	It("checks each linked checkout's working tree out beside the job's src, with go.work, and frees it on release", func() {
		root, local := GinkgoT().TempDir(), ""
		local, _ = linkedCheckouts()
		ws, err := containerGitRemote(root).Job(ctx, local, nil)
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(ws.Runner.SourceDir())

		Expect(readFiles(filepath.Join(dir, "lib"), "lib.go")).To(Equal(dirty))
		Expect(filepath.Join(ws.Runner.SourceDir(), "go.work")).To(BeAnExistingFile())
		Expect(os.Readlink(filepath.Join(dir, "widgets"))).To(Equal("src"), "the main checkout's own name resolves the siblings' ../widgets refs")
		libBare := filepath.Join(root, "repos", "lib.git")
		Expect(gitOut(libBare, "for-each-ref", "refs/gavel/")).To(BeEmpty(), "the link's offload ref is dropped")

		Expect(ws.Release(ctx)).To(Succeed())
		Expect(dir).NotTo(BeADirectory())
		Expect(strings.Count(gitOut(libBare, "worktree", "list"), "\n")).To(Equal(1), "the link's worktree record is pruned")
	})

	It("re-syncs a stable workspace when only a linked checkout changed", func() {
		root, local := GinkgoT().TempDir(), ""
		local, lib := linkedCheckouts()
		r, err := containerGitRemote(root).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		linked := filepath.Join(filepath.Dir(r.SourceDir()), "lib")
		Expect(readFiles(linked, "lib.go")).To(Equal(dirty))

		writeFiles(lib, map[string]string{"lib.go": "package lib // v2\n"})
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(readFiles(linked, "lib.go")).To(Equal(map[string]string{"lib.go": "package lib // v2\n"}))
	})

	It("syncs the repository alone when sync.links is false", func() {
		root, local := GinkgoT().TempDir(), ""
		local, _ = linkedCheckouts()
		r := containerGitRemote(root)
		off := false
		r.cfg.Sync.Links = &off
		ws, err := r.Job(ctx, local, nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(ws.Release, ctx)
		Expect([]bool{fileExists(filepath.Join(filepath.Dir(ws.Runner.SourceDir()), "lib")), fileExists(filepath.Join(ws.Runner.SourceDir(), "go.work"))}).
			To(Equal([]bool{false, false}))
	})

	It("leaves go.work and the siblings only it uses behind when the jobs run with GOWORK=off", func() {
		root, local := GinkgoT().TempDir(), ""
		local, _ = linkedCheckouts()
		writeFiles(local, map[string]string{"go.work": "go 1.22\n\nuse (\n\t.\n\t../lib\n\t../gone\n)\n"})
		r := containerGitRemote(root)
		r.env = map[string]string{"GOWORK": "off"}
		ws, err := r.Job(ctx, local, nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(ws.Release, ctx)
		Expect([]bool{fileExists(filepath.Join(filepath.Dir(ws.Runner.SourceDir()), "lib")), fileExists(filepath.Join(ws.Runner.SourceDir(), "go.work"))}).
			To(Equal([]bool{false, false}))
	})

	It("fails naming the off switch when a link cannot be synced", func() {
		local := gitCheckout("main", "")
		writeFiles(local, map[string]string{"go.work": "go 1.22\n\nuse ../gone\n"})
		_, err := containerGitRemote(GinkgoT().TempDir()).Job(ctx, local, nil)
		Expect(err).To(MatchError(And(HavePrefix("remote runner linux: linked checkouts: "), ContainSubstring(`go.work use "../gone"`),
			HaveSuffix("; set sync.links: false on the runner to build against released versions"))))
	})

	It("prunes the linked repositories' records of the job workspaces it sweeps", func() {
		root, local := GinkgoT().TempDir(), ""
		local, _ = linkedCheckouts()
		r := containerGitRemote(root)
		old, err := r.Job(ctx, local, nil)
		Expect(err).NotTo(HaveOccurred())
		abandoned := filepath.Dir(old.Runner.SourceDir())
		Expect(os.Chtimes(abandoned, time.Now().Add(-49*time.Hour), time.Now().Add(-49*time.Hour))).To(Succeed())

		current, err := r.Job(ctx, local, nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(current.Release, ctx)
		worktrees := gitOut(filepath.Join(root, "repos", "lib.git"), "worktree", "list")
		Expect([]bool{strings.Contains(worktrees, abandoned), strings.Contains(worktrees, filepath.Dir(current.Runner.SourceDir()))}).
			To(Equal([]bool{false, true}))
	})
})

func fileExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// workspaceExec answers `gavel __workspace` as an ssh runner's server would,
// recording each argv.
type workspaceExec struct{ argv *[][]string }

func (e workspaceExec) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	*e.argv = append(*e.argv, req.Argv)
	_, err := fmt.Fprint(req.Stdout, "job1\t/srv/jobs/acme/app/job1/src\n")
	return 0, err
}

var _ = Describe("linked checkouts on an ssh runner", func() {
	It("names each pushed link to the server's job workspace", func() {
		var argv [][]string
		sha := strings.Repeat("ab", 20)
		_, _, err := sshJobWorkspace(context.Background(), workspaceExec{&argv}, "builder", WorkspaceRequest{
			Key: WorkspaceKey{Repo: "acme/app", Name: "main"}, Job: true, Ref: "refs/gavel/offload/x",
			Links: []LinkedSnapshot{{Link: job.Link{Path: "../lib", Repo: "acme/lib", SHA: sha}, Ref: "refs/gavel/offload/y"}},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(argv).To(Equal([][]string{{sshGavel, "__workspace", "job", "acme/app", "refs/gavel/offload/x", "--link", "../lib=acme/lib@" + sha}}))
	})
})

var _ = Describe("https push options", func() {
	It("adds every option to push.pushOption after the GIT_CONFIG entries already set", func() {
		out, err := appendPushOptions([]string{"GIT_CONFIG_COUNT=1"}, []string{"gavel.link=../lib=acme/lib@x", "gavel.env={}"})
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(Equal([]string{"GIT_CONFIG_COUNT=1",
			"GIT_CONFIG_KEY_1=push.pushOption", "GIT_CONFIG_VALUE_1=gavel.link=../lib=acme/lib@x",
			"GIT_CONFIG_KEY_2=push.pushOption", "GIT_CONFIG_VALUE_2=gavel.env={}",
			"GIT_CONFIG_COUNT=3"}))
	})
})
