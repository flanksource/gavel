package runner

import (
	"bytes"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"os"
	"path/filepath"
)

var _ = It("closes a hosted run scope without provisioning unused runners", func(ctx SpecContext) {
	r := NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"hosted": {Proxy: &verify.ProxyRunner{}}}}, Options{})
	scoped, closeRun := r.ForExecution()
	Expect(scoped.Has("hosted")).To(BeTrue())
	Expect(closeRun()).To(Succeed())
	_, err := scoped.Resolve(ctx, "hosted")
	Expect(err).To(MatchError(ContainSubstring("execution closed")))
})
var _ = It("seeds a hosted run with a pinned snapshot including uncommitted files and rejects a different SHA", func(ctx SpecContext) {
	dir := localRepo()
	snapshot, err := remote.SnapshotCommit(ctx, remote.SnapshotOptions{GitRoot: dir})
	Expect(err).NotTo(HaveOccurred())
	var buf bytes.Buffer
	Expect(writeSnapshot(ctx, dir, snapshot.SHA, &buf)).To(Succeed())
	root := filepath.Join(GinkgoT().TempDir(), "run")
	Expect(checkoutSnapshot(root, snapshot.SHA, bytes.NewReader(buf.Bytes()))).To(Succeed())
	Expect(os.ReadFile(filepath.Join(root, "src", "notes.txt"))).To(Equal([]byte("draft\n")))
	Expect(checkoutSnapshot(root, snapshot.SHA, bytes.NewReader(buf.Bytes()))).To(HaveOccurred())
	Expect(checkoutSnapshot(root+"-other", "0000000000000000000000000000000000000000", &buf)).To(HaveOccurred())
})

var _ = It("rejects a hosted run before dialing when private input would travel in the snapshot", func(ctx SpecContext) {
	dir := localRepo()
	cfg := verify.RemoteRunner{Proxy: &verify.ProxyRunner{SSHRunner: verify.SSHRunner{URL: "ssh://ws@localhost:2222/acme/app"}}}
	parent := NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"hosted": cfg}}, Options{WorkDir: dir})
	s, closeRun := parent.ForExecution()
	DeferCleanup(closeRun)
	_, err := s.(*executionResolver).ResolveAt(ctx, "hosted", runnerapi.WorkspaceInput{Root: dir, Private: dir})
	Expect(err).To(MatchError(ContainSubstring("sync.private")))
})

var _ = It("rejects an upload that reaches the private directory through a symlinked parent", func(ctx SpecContext) {
	dir := localRepo()
	private := filepath.Join(dir, "secrets")
	Expect(os.Mkdir(private, 0700)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(private, "example.txt"), []byte("private"), 0600)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("secrets\n"), 0600)).To(Succeed())
	Expect(os.Symlink("secrets", filepath.Join(dir, "alias"))).To(Succeed())
	Expect(os.Mkdir(filepath.Join(dir, "assets"), 0700)).To(Succeed())
	Expect(validateWorkspaceInput(ctx, runnerapi.WorkspaceInput{Root: dir, Private: private, Up: []string{"alias/example.txt"}})).To(MatchError(ContainSubstring("sync.private overlaps sync.up")))
	Expect(validateWorkspaceInput(ctx, runnerapi.WorkspaceInput{Root: dir, Private: private, Up: []string{"assets"}})).To(Succeed())
})

var _ = It("checks private siblings and oversized nested uploads before opening a hosted run", func(ctx SpecContext) {
	dir := localRepo()
	app := filepath.Join(dir, "app")
	Expect(os.MkdirAll(filepath.Join(app, "assets"), 0700)).To(Succeed())
	private := filepath.Join(dir, "secrets")
	Expect(os.Mkdir(private, 0700)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(private, "example.txt"), []byte("private"), 0600)).To(Succeed())
	Expect(validateWorkspaceInput(ctx, runnerapi.WorkspaceInput{Root: app, Private: private})).To(MatchError(ContainSubstring("sync.private")))
	file := filepath.Join(app, "assets", "large.bin")
	Expect(os.WriteFile(file, nil, 0600)).To(Succeed())
	Expect(os.Truncate(file, (1<<30)+1)).To(Succeed())
	Expect(validateWorkspaceInput(ctx, runnerapi.WorkspaceInput{Root: app, Up: []string{"assets"}})).To(MatchError(ContainSubstring("large.bin")))
})
