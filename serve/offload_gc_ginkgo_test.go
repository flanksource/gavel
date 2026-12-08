package serve

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Offload repository maintenance", func() {
	It("publishes state in the opened directory after it moves", func() {
		parent := GinkgoT().TempDir()
		repo := filepath.Join(parent, "runner.git")
		Expect(os.Mkdir(repo, 0o700)).To(Succeed())
		root, err := os.OpenRoot(repo)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(root.Close)
		moved := filepath.Join(parent, "moved.git")
		Expect(os.Rename(repo, moved)).To(Succeed())

		state := offloadGCState{Swept: time.Now().UTC().Truncate(time.Second), Pressure: true}
		Expect(writeOffloadGCState(root, state)).To(Succeed())
		data, err := os.ReadFile(filepath.Join(moved, offloadGCStateFile))
		Expect(err).NotTo(HaveOccurred())
		var stored offloadGCState
		Expect(json.Unmarshal(data, &stored)).To(Succeed())
		Expect(stored).To(Equal(state))
	})

	It("preserves active transfers, expires abandoned refs and keeps the newest bases", func() {
		repo, main := committedRepo("package main\n")
		Expect(os.WriteFile(filepath.Join(repo, "local.go"), []byte("package main\n"), 0o600)).To(Succeed())
		ctx := GinkgoT().Context()
		snapshot, err := remote.SnapshotCommit(ctx, repo)
		Expect(err).NotTo(HaveOccurred())
		gitDir := strings.TrimSpace(gitIn(repo, "rev-parse", "--absolute-git-dir"))
		now := time.Now().UTC()
		old := now.Add(-offloadBaseLifetime - 72*time.Hour)
		Expect(retainOffloadBase(ctx, gitDir, snapshot.SHA, &snapshot.Base, old)).To(Succeed())
		Expect(retainOffloadBase(ctx, gitDir, snapshot.SHA, &snapshot.Base, now)).To(Succeed())
		sshRef := remote.OffloadRefPrefix + "abandoned"
		httpRef := remote.HTTPSRunRefPrefix + "0123456789abcdef01234567"
		freshRef := remote.OffloadRefPrefix + "fresh"
		for _, ref := range []string{sshRef, httpRef, "refs/heads/keep"} {
			gitIn(repo, "update-ref", ref, snapshot.SHA)
		}
		envPath := offloadEnvPath(gitDir, sshRef)
		Expect(os.MkdirAll(filepath.Dir(envPath), 0o700)).To(Succeed())
		Expect(os.WriteFile(envPath, []byte("{}"), 0o600)).To(Succeed())
		Expect(collectOffloadRefs(ctx, gitDir, old, 0)).To(Succeed())
		gitIn(repo, "update-ref", freshRef, snapshot.SHA)

		active, err := leaseOffloadRepo(ctx, gitDir, false, 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(releaseOffloadRepo, active)
		push, err := leaseOffloadRepo(ctx, gitDir, true, 0)
		Expect(err).NotTo(HaveOccurred())
		Expect(push.Unlock()).To(Succeed())
		Expect(strings.TrimSpace(gitIn(repo, "rev-parse", sshRef))).To(Equal(snapshot.SHA))
		Expect(active.Unlock()).To(Succeed())

		Expect(collectOffloadRefs(ctx, gitDir, now, 0)).To(Succeed())
		refs := strings.Fields(gitIn(repo, "for-each-ref", "--format=%(refname)", "refs/gavel", "refs/heads/keep"))
		Expect(refs).To(ConsistOf("refs/heads/keep", freshRef,
			remote.BaseRefPrefix+"checkout/"+now.Format(time.DateOnly)+"/"+main,
			remote.BaseRefPrefix+"main/"+now.Format(time.DateOnly)+"/"+main))
		Expect(envPath).NotTo(BeAnExistingFile())
		var state offloadGCState
		data, err := os.ReadFile(filepath.Join(gitDir, offloadGCStateFile))
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(data, &state)).To(Succeed())
		Expect(state.Ephemeral).To(Equal(map[string]offloadRefFirstSeen{freshRef: {SHA: snapshot.SHA, At: now}}))
	})

	It("evicts the oldest shared history down to the low watermark while retaining the newer base", func() {
		const blobSize = 256 << 10
		const limit = 384 << 10
		repo, main := committedRepo("package main\n")
		gitDir := strings.TrimSpace(gitIn(repo, "rev-parse", "--absolute-git-dir"))
		ctx := GinkgoT().Context()
		now := time.Now().UTC().Add(2 * time.Hour)
		base := func(name string, day time.Time, seed uint64) string {
			gitIn(repo, "checkout", "--quiet", "--detach", main)
			data := make([]byte, blobSize)
			random := rand.NewPCG(seed, 0)
			for i := range data {
				data[i] = byte(random.Uint64())
			}
			Expect(os.WriteFile(filepath.Join(repo, "large.bin"), data, 0o600)).To(Succeed())
			gitIn(repo, "add", "large.bin")
			gitIn(repo, "commit", "--quiet", "-m", name)
			sha := strings.TrimSpace(gitIn(repo, "rev-parse", "HEAD"))
			Expect(retainOffloadBase(ctx, gitDir, sha, &remote.SourceBase{SHA: sha}, day)).To(Succeed())
			return remote.BaseRefPrefix + "checkout/" + day.Format(time.DateOnly) + "/" + sha
		}
		oldest := base("oldest cache", now.Add(-72*time.Hour), 1)
		oldestSHA := strings.TrimSpace(gitIn(repo, "rev-parse", oldest))
		duplicate := remote.BaseRefPrefix + "checkout/" + now.Add(-48*time.Hour).Format(time.DateOnly) + "/" + oldestSHA
		gitIn(repo, "update-ref", duplicate, oldestSHA)
		newer := base("newer cache", now.Add(-24*time.Hour), 2)
		gitIn(repo, "checkout", "--quiet", "main")
		Expect(retainOffloadBase(ctx, gitDir, main, &remote.SourceBase{SHA: main, Main: main}, now)).To(Succeed())
		fresh := remote.OffloadRefPrefix + "just-received"
		gitIn(repo, "update-ref", fresh, main)
		bare := &commonsgit.Bare{Dir: filepath.Join(GinkgoT().TempDir(), "runner.git")}
		gitIn(repo, "clone", "--quiet", "--mirror", "--no-hardlinks", repo, bare.Dir)
		repo, gitDir = bare.Dir, bare.Dir
		root, err := os.OpenRoot(gitDir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(root.Close)
		Expect(writeOffloadGCState(root, offloadGCState{Swept: now.Add(-time.Minute)})).To(Succeed())

		before, err := bare.ObjectBytes(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(before).To(BeNumerically(">", limit))
		Expect(collectOffloadRefs(ctx, gitDir, now, limit)).To(Succeed())
		refs := strings.Fields(gitIn(repo, "for-each-ref", "--format=%(refname)"))
		Expect(refs).To(ConsistOf("refs/heads/main", fresh, newer,
			remote.BaseRefPrefix+"checkout/"+now.Format(time.DateOnly)+"/"+main,
			remote.BaseRefPrefix+"main/"+now.Format(time.DateOnly)+"/"+main))
		remaining, err := bare.ObjectBytes(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(remaining).To(BeNumerically("<=", limit-limit/5))
	})

	It("keeps cache refs that cannot free bytes when pinned history alone exceeds the target", func() {
		repo, main := committedRepo("package main\n")
		gitDir := strings.TrimSpace(gitIn(repo, "rev-parse", "--absolute-git-dir"))
		plan := offloadRefPlan{candidates: []offloadRef{{name: "cached-main", sha: main}}}
		victims, err := offloadPressureRefs(GinkgoT().Context(), &commonsgit.Bare{Dir: gitDir}, plan, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(victims).To(BeEmpty())
	})
})
