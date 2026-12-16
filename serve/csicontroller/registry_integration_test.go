package csicontroller

import (
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The workspace registry in the hosted database", Ordered, func() {
	var f fixture
	var registry Registry
	BeforeAll(func() {
		f = newFixture("gavel_csi_registry")
		registry = Registry{DB: f.db}
	})

	It("registers an actor's workspace once, refusing another under the same UID", func(ctx SpecContext) {
		uid, run := uuid.New(), uuid.New()
		spec := sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo, Ref: "feature", Run: &run, Shared: true,
			Links: []sandbox.WorkspaceLink{{Path: "../lib", Repo: "acme/lib", SHA: "0123456789abcdef0123456789abcdef01234567"}}}
		Expect(registry.Register(ctx, uid.String(), spec)).To(Succeed())
		Expect(registry.Register(ctx, uid.String(), spec)).To(Succeed(), "registering it again is a no-op")

		other := spec
		other.Ref = "main"
		Expect(registry.Register(ctx, uid.String(), other)).To(MatchError(ContainSubstring("already has another workspace registered")))
		Expect(registry.Actor(ctx, uid)).To(Equal(Registration{WorkspaceSpec: spec, ActorUID: uid, Repo: testRepo, DefaultBranch: "main"}))
	})

	It("refuses a workspace that names no source, and an actor UID that isn't one", func(ctx SpecContext) {
		Expect(registry.Register(ctx, uuid.NewString(), sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo})).
			To(MatchError(ContainSubstring("names the run or ref it checks out")))
		Expect(registry.Register(ctx, "actor-1", sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo, Ref: "main"})).
			To(MatchError(ContainSubstring(`its UID isn't a UUID`)))
	})

	It("lets a node drop volumes deleted, never created, or placed on another node, and keep its live ones", func(ctx SpecContext) {
		uid := uuid.New()
		Expect(registry.Register(ctx, uid.String(), sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo, Ref: "main"})).To(Succeed())
		volume := func(name string) Volume {
			return Volume{ID: "gvw-" + uid.String() + "-" + name, ActorUID: uid, Name: name, Profile: "workspace"}
		}
		live, unplaced, elsewhere, deleted, unknown := volume("live"), volume("unplaced"), volume("elsewhere"), volume("deleted"), volume("unknown")
		for _, v := range []Volume{live, unplaced, elsewhere, deleted} {
			Expect(registry.CreateVolume(ctx, v)).To(Succeed())
		}
		Expect(registry.Publish(ctx, live.ID, "node-a")).To(Succeed())
		Expect(registry.Publish(ctx, elsewhere.ID, "node-b")).To(Succeed())
		Expect(registry.Publish(ctx, deleted.ID, "node-a")).To(Succeed())
		Expect(registry.DeleteVolume(ctx, deleted.ID)).To(Succeed())

		Expect(registry.Deleted(ctx, "node-a", []string{live.ID, unplaced.ID, elsewhere.ID, deleted.ID, unknown.ID})).
			To(Equal([]string{elsewhere.ID, deleted.ID, unknown.ID}))
		Expect(registry.CreateVolume(ctx, deleted)).To(MatchError(ErrVolumeDeleted), "a deleted volume isn't created again")
	})
})
