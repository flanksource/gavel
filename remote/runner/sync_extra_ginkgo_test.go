package runner

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("extra sync paths", func() {
	It("provisions development Gavel from the executable's checkout", func() {
		project, source := GinkgoT().TempDir(), GinkgoT().TempDir()
		git(source, "init", "-q")
		writeFiles(source, map[string]string{"go.mod": "module github.com/flanksource/gavel\n", ".bin/gavel": ""})
		r := &Resolver{opts: Options{WorkDir: project, Executable: filepath.Join(source, ".bin/gavel"),
			Binary: provision.BinaryOptions{LocalVersion: "dev"}}}
		options, err := r.binaryOptions()
		Expect(err).NotTo(HaveOccurred())
		Expect(options.WorkDir).To(Equal(source))
	})

	DescribeTable("transfers only the selected ignored files and download paths",
		func(mode string) {
			local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
			writeFiles(local, map[string]string{
				".gitignore":           ".tmp/\n",
				".tmp/in/selected.xml": "<selected/>",
				".tmp/archive.xml":     "<local-only/>",
			})
			git(local, "init", "-q")
			git(local, "add", ".gitignore")
			git(local, "commit", "-qm", "init")
			trans := Transport{Runner: "box", Exec: localExec{}, Root: remote, RSH: testRSH("local")}
			r := &Remote{transport: trans, sourceDir: filepath.Join(remote, "src"), gavel: os.Args[0], up: &sync.Mutex{}}
			r.cfg.Sync.Down = []string{".tmp/default.xml"}
			switch mode {
			case verify.SyncGit:
				r.syncer = gitSyncer{trans}
			case verify.SyncRsync:
				r.syncer = rsyncSyncer{trans}
			}
			ctx := context.Background()
			Expect(r.SyncUp(ctx, local, []string{".tmp/in"})).To(Succeed())
			Expect(readFiles(r.SourceDir(), ".tmp/in/selected.xml", ".tmp/archive.xml")).To(Equal(map[string]string{
				".tmp/in/selected.xml": "<selected/>",
			}))
			writeFiles(r.SourceDir(), map[string]string{".tmp/default.xml": "<default/>", ".tmp/out/result.xml": "<result/>"})
			Expect(r.SyncDown(ctx, local, []string{".tmp/out/*.xml"})).To(Succeed())
			Expect(readFiles(local, ".tmp/out/result.xml", ".tmp/default.xml")).To(Equal(map[string]string{
				".tmp/out/result.xml": "<result/>",
			}))
		},
		Entry("rsync", verify.SyncRsync),
		Entry("git", verify.SyncGit),
	)

	It("requires explicit upload paths to exist inside the workspace", func() {
		root := GinkgoT().TempDir()
		Expect(validateExtraUpload(root, []string{"missing"})).To(MatchError(ContainSubstring("sync.up \"missing\"")))
		Expect(validateExtraUpload(root, []string{"../outside"})).To(MatchError(ContainSubstring("inside the workspace")))
	})
})
