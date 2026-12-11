package target

import (
	"archive/tar"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

func writeFiles(root string, files map[string]string) {
	GinkgoHelper()
	for name, content := range files {
		path := filepath.Join(root, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
}

func readFiles(root string, names ...string) map[string]string {
	GinkgoHelper()
	out := map[string]string{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err == nil {
			out[name] = string(data)
		}
	}
	return out
}

func git(dir string, args ...string) {
	GinkgoHelper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
}

var _ = Describe("streams over Exec", func() {
	var remoteRoot, localRoot string
	var transport Transport
	BeforeEach(func() {
		remoteRoot, localRoot = GinkgoT().TempDir(), GinkgoT().TempDir()
		transport = Transport{Target: "linux", Exec: localExec{}, Root: remoteRoot}
	})

	It("brings the existing down paths and glob matches back as a tar stream", func() {
		src := filepath.Join(remoteRoot, "src")
		writeFiles(src, map[string]string{".gavel/result.json": `{"ok":true}`, "out/bin/tool": "binary", "out/notes.txt": "n", "other.txt": "stays remote",
			"reports/a/junit.xml": "<a/>", "reports/b/junit.xml": "<b/>", "reports/b/log.txt": "stays remote"})
		Expect(os.Symlink("notes.txt", filepath.Join(src, "out", "latest"))).To(Succeed())

		Expect(tarDown(context.Background(), transport, SyncDown{RemoteRoot: src, LocalRoot: localRoot, Gavel: os.Args[0],
			Paths: []string{".gavel/", "out", "missing/", "reports/**/*.xml"}})).To(Succeed())

		Expect(readFiles(localRoot, ".gavel/result.json", "out/bin/tool", "out/latest", "other.txt", "reports/a/junit.xml", "reports/b/junit.xml", "reports/b/log.txt")).
			To(Equal(map[string]string{
				".gavel/result.json": `{"ok":true}`, "out/bin/tool": "binary", "out/latest": "n", "reports/a/junit.xml": "<a/>", "reports/b/junit.xml": "<b/>",
			}))
	})

	It("brings nothing back when no down path exists", func() {
		Expect(tarDown(context.Background(), transport, SyncDown{RemoteRoot: remoteRoot, LocalRoot: localRoot, Gavel: os.Args[0], Paths: []string{".gavel/", "*.xml"}})).To(Succeed())
		Expect(os.ReadDir(localRoot)).To(BeEmpty())
	})

	It("brings down paths and glob matches back with rsync through the rsh", func() {
		src := filepath.Join(remoteRoot, "src")
		writeFiles(src, map[string]string{".gavel/result.json": "r", "reports/a/junit.xml": "<a/>", "reports/a/log.txt": "stays remote", "top.xml": "<t/>"})
		writeFiles(localRoot, map[string]string{"kept.txt": "local only"})
		transport.RSH = testRSH("local")

		Expect(rsyncSyncer{transport}.Down(context.Background(), SyncDown{RemoteRoot: src, LocalRoot: localRoot, Gavel: os.Args[0],
			Paths: []string{".gavel/", "**/*.xml"}})).To(Succeed())

		Expect(readFiles(localRoot, ".gavel/result.json", "reports/a/junit.xml", "reports/a/log.txt", "top.xml", "kept.txt")).To(Equal(map[string]string{
			".gavel/result.json": "r", "reports/a/junit.xml": "<a/>", "top.xml": "<t/>", "kept.txt": "local only",
		}))
	})

	It("fails to bring anything back without gavel on the target", func() {
		Expect(tarDown(context.Background(), transport, SyncDown{RemoteRoot: remoteRoot, LocalRoot: localRoot, Paths: []string{".gavel/"}})).
			To(MatchError(ContainSubstring("sync down needs gavel on the target")))
	})

	It("copies a file to an absolute remote path with its mode", func() {
		writeFiles(localRoot, map[string]string{"gavel": "#!/bin/sh\necho gavel\n"})
		remote := filepath.Join(remoteRoot, ".gavel", "bin", "gavel")

		Expect(streamCopy(context.Background(), transport, filepath.Join(localRoot, "gavel"), remote, 0o755)).To(Succeed())

		info, err := os.Stat(remote)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{readFiles(remoteRoot, ".gavel/bin/gavel")[".gavel/bin/gavel"], info.Mode().Perm()}).
			To(Equal([]any{"#!/bin/sh\necho gavel\n", os.FileMode(0o755)}))
	})

	It("uploads an individual file through rsync and preserves its requested mode", func() {
		writeFiles(localRoot, map[string]string{"a program": "bytes"})
		transport.RSH = testRSH("local")
		transport.Exec = execFunc(func(ctx context.Context, req targetapi.ExecRequest) (int, error) {
			Expect(req.Stdin).To(BeNil())
			return localExec{}.Exec(ctx, req)
		})
		remote := filepath.Join(remoteRoot, "program files", "my program")
		Expect(rsyncSyncer{transport}.CopyFile(context.Background(), filepath.Join(localRoot, "a program"), remote, 0o755)).To(Succeed())
		info, err := os.Stat(remote)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o755)))
		Expect(os.ReadFile(remote)).To(Equal([]byte("bytes")))
	})

	It("overlays a selected directory and rejects paths outside the workspace", func() {
		writeFiles(localRoot, map[string]string{"ignored/one": "input"})
		remote := &Remote{cfg: verify.RemoteTarget{WorkDir: remoteRoot}, transport: transport, syncer: gitSyncer{transport}}
		Expect(remote.uploadExtra(context.Background(), localRoot, []string{"ignored"})).To(Succeed())
		Expect(os.ReadFile(filepath.Join(remote.SourceDir(), "ignored", "one"))).To(Equal([]byte("input")))
		Expect(remote.uploadExtra(context.Background(), localRoot, []string{"../outside"})).To(MatchError(ContainSubstring("inside the workspace")))
	})

	DescribeTable("refuses a tar entry that leaves the workspace", func(header tar.Header) {
		var archive bytes.Buffer
		writer := tar.NewWriter(&archive)
		Expect(writer.WriteHeader(&header)).To(Succeed())
		Expect(writer.Close()).To(Succeed())
		Expect(extractTar(&archive, localRoot)).To(MatchError(ContainSubstring("leaves the workspace")))
	},
		Entry("a parent path", tar.Header{Name: "../evil", Typeflag: tar.TypeReg, Mode: 0o644}),
		Entry("a symlink out", tar.Header{Name: "out/link", Typeflag: tar.TypeSymlink, Linkname: "../../etc"}),
		Entry("an absolute symlink", tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}),
	)

	It("syncs the working tree up with git through the rsh", func() {
		repo := GinkgoT().TempDir()
		git(repo, "init", "-q")
		writeFiles(repo, map[string]string{".gitignore": "ignored.txt\n", "committed.txt": "v1", "gone.txt": "x"})
		git(repo, "add", "-A")
		git(repo, "commit", "-qm", "init")
		writeFiles(repo, map[string]string{"committed.txt": "v2 dirty", "untracked.txt": "new", "ignored.txt": "secret"})
		Expect(os.Remove(filepath.Join(repo, "gone.txt"))).To(Succeed())
		transport.RSH = testRSH("local")
		src := filepath.Join(remoteRoot, "src")
		writeFiles(src, map[string]string{"stale.txt": "left from an earlier sync"})

		Expect(gitSyncer{transport}.Up(context.Background(), SyncUp{LocalRoot: repo, RemoteRoot: src})).To(Succeed())

		Expect(readFiles(src, "committed.txt", "untracked.txt", "ignored.txt", "gone.txt", "stale.txt")).To(Equal(map[string]string{
			"committed.txt": "v2 dirty", "untracked.txt": "new",
		}))
	})
})
