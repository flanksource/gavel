package serve

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("linked checkouts", func() {
	const repo, libRepo = "acme/app", "acme/lib"
	var w workspaces
	var client, lib string

	bare := func(r string) string { return filepath.Join(w.repoDir, r+".git") }
	headOf := func(dir string) string { return strings.TrimSpace(gitIn(dir, "rev-parse", "HEAD")) }
	// store pushes lib's HEAD as a store push would: an offload ref ending in its short sha.
	store := func() (sha string) {
		sha = headOf(lib)
		gitIn(lib, "push", "--quiet", bare(libRepo), "HEAD:"+remote.OffloadRefPrefix+"0123456789ab-"+sha[:12])
		return sha
	}
	storeRefs := func() string { return gitIn(bare(libRepo), "for-each-ref", remote.OffloadRefPrefix) }
	pushMain := func(id string) string {
		ref := remote.OffloadRefPrefix + id
		gitIn(client, "push", "--quiet", bare(repo), "HEAD:"+ref)
		return ref
	}
	command := func(args ...string) (string, error) {
		GinkgoT().Setenv(RepoDirEnv, w.repoDir)
		GinkgoT().Setenv(WorkRootEnv, w.workRoot)
		var out bytes.Buffer
		err := RunWorkspaceCommand(context.Background(), args, &out)
		return strings.TrimSpace(out.String()), err
	}
	link := func(sha string) string { return job.Link{Path: "../lib", Repo: libRepo, SHA: sha}.String() }

	BeforeEach(func() {
		w = workspaces{repoDir: resolvedTempDir(), workRoot: resolvedTempDir(), wait: 100 * time.Millisecond}
		Expect(ensureBareRepo(w.repoDir, repo+".git")).To(Succeed())
		Expect(ensureBareRepo(w.repoDir, libRepo+".git")).To(Succeed())
		client, _ = committedRepo("package main\n")
		lib, _ = committedRepo("package lib\n")
	})

	It("checks a stored link out beside a job's src, deletes its store ref, and release prunes its worktree", func() {
		libSHA := store()
		out, err := command("job", repo, pushMain("run-1"), "--link", link(libSHA))
		Expect(err).NotTo(HaveOccurred())
		_, src, _ := strings.Cut(out, "\t")
		dir := filepath.Dir(src)

		Expect(headOf(filepath.Join(dir, "lib"))).To(Equal(libSHA))
		Expect(storeRefs()).To(BeEmpty(), "the store ref is consumed")
		Expect(os.Readlink(filepath.Join(dir, "app"))).To(Equal("src"), "a sibling's ../app resolves to the source")
		Expect(gitIn(bare(libRepo), "worktree", "list", "--porcelain")).To(ContainSubstring(filepath.Join(dir, "lib")))

		Expect(command("release", repo, filepath.Base(dir))).To(BeEmpty())

		Expect(dir).NotTo(BeADirectory())
		Expect(strings.Count(gitIn(bare(libRepo), "worktree", "list", "--porcelain"), "worktree ")).To(Equal(1), "only the bare repo is left")
	})

	It("updates a stable workspace's link in place on the next sync, dropping untracked files", func() {
		src, err := command("sync", repo, "main", pushMain("run-1"), "--link", link(store()))
		Expect(err).NotTo(HaveOccurred())
		libDir := filepath.Join(filepath.Dir(src), "lib")
		Expect(os.WriteFile(filepath.Join(libDir, "stray.txt"), nil, 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(lib, "lib.go"), []byte("package lib // v2\n"), 0o644)).To(Succeed())
		gitIn(lib, "add", ".")
		gitIn(lib, "commit", "--quiet", "-m", "v2")

		Expect(command("sync", repo, "main", pushMain("run-2"), "--link", link(store()))).To(Equal(src))

		Expect(os.ReadFile(filepath.Join(libDir, "lib.go"))).To(Equal([]byte("package lib // v2\n")))
		Expect(filepath.Join(libDir, "stray.txt")).NotTo(BeAnExistingFile())
		Expect(storeRefs()).To(BeEmpty())
	})

	DescribeTable("refuses a link it cannot check out, leaving no job behind",
		func(arg func(sha string) string, reason string) {
			sha := store()
			_, err := command("job", repo, pushMain("run-1"), "--link", arg(sha))
			Expect(err).To(MatchError(ContainSubstring(reason)))
			jobs, _ := os.ReadDir(filepath.Join(w.workRoot, jobsDir, filepath.FromSlash(repo)))
			Expect(jobs).To(BeEmpty())
		},
		Entry("a path above the job", func(sha string) string { return "../../lib=" + libRepo + "@" + sha }, "must be a clean ../<dir> path"),
		Entry("the job's own source", func(sha string) string { return "../src=" + libRepo + "@" + sha }, "overlaps"),
		Entry("a commit never stored", func(string) string { return link(strings.Repeat("b", 40)) }, "is not stored in"),
		Entry("a repository never pushed", func(sha string) string { return "../lib=acme/none@" + sha }, "push to it first"),
	)

	It("checks a push's links out beside its src from the server's repositories and consumes the refs once released", func() {
		libSHA := store()
		root := resolvedTempDir()
		release, err := checkoutPushLinks(context.Background(), HookRequest{RepoDir: w.repoDir, GitDir: bare(repo), Env: os.Environ(), Out: GinkgoWriter},
			root, []job.Link{{Path: "../lib", Repo: libRepo, SHA: libSHA}})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(filepath.Join(root, "lib", "main.go"))).To(Equal([]byte("package lib\n")))
		Expect(storeRefs()).NotTo(BeEmpty(), "kept while the run borrows its objects")
		release()
		Expect(storeRefs()).To(BeEmpty())
	})
})

var _ = Describe("store pushes", func() {
	zero, sha := strings.Repeat("0", 40), strings.Repeat("a", 40)
	run := func(updates string) (int, string) {
		var out bytes.Buffer
		code, err := RunHook(context.Background(), HookRequest{Phase: HookPreReceive, GitDir: filepath.Join(GinkgoT().TempDir(), "missing.git"),
			Updates: strings.NewReader(updates), Env: []string{"GIT_PUSH_OPTION_COUNT=1", "GIT_PUSH_OPTION_0=" + remote.PushOptionStore + "=true"},
			Out: &out, GavelPath: "false"})
		Expect(err).NotTo(HaveOccurred())
		return code, out.String()
	}

	It("keeps offload refs and runs nothing", func() {
		code, out := run(zero + " " + sha + " " + remote.OffloadRefPrefix + "0123456789ab-" + sha[:12] + "\n")
		Expect(code).To(BeZero(), out)
	})

	DescribeTable("refuses any other ref",
		func(ref string) {
			code, out := run(zero + " " + sha + " " + ref + "\n")
			Expect(code).To(Equal(1))
			Expect(out).To(ContainSubstring("gavel.store=true may only update " + remote.OffloadRefPrefix))
		},
		Entry("a branch", "refs/heads/main"),
		Entry("an HTTPS run ref", remote.HTTPSRunRefPrefix+strings.Repeat("a", 24)),
	)
})

var _ = Describe("httpsOffloadOptions", func() {
	sha := strings.Repeat("c", 40)
	It("reads the env option and repeated links", func() {
		encoded, links, err := httpsOffloadOptions([]string{remote.EnvPushOption + "abc",
			remote.PushOptionLink + "=../lib=acme/lib@" + sha, remote.PushOptionLink + "=../ui=ui@" + sha})
		Expect(err).NotTo(HaveOccurred())
		Expect(encoded).To(Equal("abc"))
		Expect(links).To(Equal([]job.Link{{Path: "../lib", Repo: "acme/lib", SHA: sha}, {Path: "../ui", Repo: "ui", SHA: sha}}))
	})

	DescribeTable("refuses",
		func(option, reason string) {
			_, _, err := httpsOffloadOptions([]string{option})
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("a malformed link", remote.PushOptionLink+"=../lib", "want <path>=<repo>@<sha>"),
		Entry("a link outside the job", remote.PushOptionLink+"=/etc=acme/lib@"+sha, "must be a clean ../<dir> path"),
		Entry("any other option", remote.PushOptionKind+"=test", "unexpected HTTPS offload push option"),
	)

	It("refuses one path linked twice", func() {
		l := remote.PushOptionLink + "=../lib=acme/lib@" + sha
		_, _, err := httpsOffloadOptions([]string{l, l})
		Expect(err).To(MatchError(ContainSubstring("more than once")))
	})
})
