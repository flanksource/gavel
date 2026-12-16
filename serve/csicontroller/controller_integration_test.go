package csicontroller

import (
	"context"
	"net"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

var _ = Describe("The workspace CSI controller over gRPC", Ordered, func() {
	var (
		f          fixture
		controller csi.ControllerClient
		identity   csi.IdentityClient
		actor      uuid.UUID
	)
	const capacity = 20 << 30

	BeforeAll(func() {
		f = newFixture("gavel_csi_controller")
		listener := bufconn.Listen(1 << 20)
		server := NewServer(&Controller{Registry: Registry{DB: f.db}, Signer: f.signer(), Version: "test"})
		go func() { _ = server.Serve(listener) }()
		DeferCleanup(server.Stop)
		conn, err := grpc.NewClient("passthrough:///bufconn", grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(conn.Close)
		controller, identity = csi.NewControllerClient(conn), csi.NewIdentityClient(conn)
		actor = uuid.New()
		Expect(Registry{DB: f.db}.Register(context.Background(), actor.String(),
			sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo, Ref: "main"})).To(Succeed())
	})

	create := func(ctx context.Context, uid uuid.UUID, volume, profile string) (*csi.CreateVolumeResponse, error) {
		return controller.CreateVolume(ctx, &csi.CreateVolumeRequest{
			Name: "substrate-" + uid.String() + "-" + volume, CapacityRange: &csi.CapacityRange{RequiredBytes: capacity},
			Parameters: map[string]string{ProfileParameter: profile},
		})
	}

	It("names the driver and advertises creating, deleting and publishing volumes", func(ctx SpecContext) {
		info, err := identity.GetPluginInfo(ctx, &csi.GetPluginInfoRequest{})
		Expect(err).NotTo(HaveOccurred())
		Expect(info.GetName()).To(Equal(DriverName))
		capabilities, err := controller.ControllerGetCapabilities(ctx, &csi.ControllerGetCapabilitiesRequest{})
		Expect(err).NotTo(HaveOccurred())
		var rpcs []csi.ControllerServiceCapability_RPC_Type
		for _, capability := range capabilities.GetCapabilities() {
			rpcs = append(rpcs, capability.GetRpc().GetType())
		}
		Expect(rpcs).To(ConsistOf(csi.ControllerServiceCapability_RPC_CREATE_DELETE_VOLUME, csi.ControllerServiceCapability_RPC_PUBLISH_UNPUBLISH_VOLUME))
	})

	It("creates a registered actor's volume with a grant for that actor, and the same volume again", func(ctx SpecContext) {
		first, err := create(ctx, actor, "cache", proxygrant.ProfileCache)
		Expect(err).NotTo(HaveOccurred())
		again, err := create(ctx, actor, "cache", proxygrant.ProfileCache)
		Expect(err).NotTo(HaveOccurred())

		wantID := "gvw-" + actor.String() + "-cache"
		Expect([]string{first.GetVolume().GetVolumeId(), again.GetVolume().GetVolumeId()}).To(Equal([]string{wantID, wantID}))
		Expect(first.GetVolume().GetCapacityBytes()).To(BeEquivalentTo(capacity))
		grant, err := f.verify(again.GetVolume().GetVolumeContext()[GrantKey])
		Expect(err).NotTo(HaveOccurred())
		Expect(grant).To(Equal(proxygrant.WorkspaceGrant{
			Org: f.org.String(), Repo: testRepo, Ref: "main", Profile: proxygrant.ProfileCache,
			Publish: []string{"go-mod", "go-build", "pnpm", "golangci-lint"}, Actor: &proxygrant.WorkspaceActor{UID: actor.String()},
		}), "the default branch's cache publishes back")
	})

	It("gives a run's workspace a grant whose run token only downloads the run's source", func(ctx SpecContext) {
		runActor, run := uuid.New(), uuid.New()
		Expect(Registry{DB: f.db}.Register(ctx, runActor.String(),
			sandbox.WorkspaceSpec{Org: f.org, RepoID: f.repo, Ref: "feature", Run: &run})).To(Succeed())
		created, err := create(ctx, runActor, "workspace", proxygrant.ProfileWorkspace)
		Expect(err).NotTo(HaveOccurred())
		grant, err := f.verify(created.GetVolume().GetVolumeContext()[GrantKey])
		Expect(err).NotTo(HaveOccurred())
		Expect(grant.Run).To(Equal(run.String()))
		token, err := sandbox.VerifyRunToken(sandbox.VerifyRunTokenOptions{Key: testTokenKey, Token: grant.RunToken, Now: time.Now()})
		Expect(err).NotTo(HaveOccurred())
		Expect(token).To(Equal(sandbox.RunToken{Run: run, Org: f.org, Scope: sandbox.SourceScope}))
	})

	It("refuses a volume of an actor no workspace is registered for, naming it", func(ctx SpecContext) {
		stranger := uuid.New()
		_, err := create(ctx, stranger, "workspace", proxygrant.ProfileWorkspace)
		Expect(status.Code(err)).To(Equal(codes.FailedPrecondition))
		Expect(status.Convert(err).Message()).To(ContainSubstring("no workspace is registered for actor " + stranger.String()))
	})

	It("publishes a volume to the node its data is on again, and refuses another node, naming both", func(ctx SpecContext) {
		created, err := create(ctx, actor, "workspace", proxygrant.ProfileWorkspace)
		Expect(err).NotTo(HaveOccurred())
		id := created.GetVolume().GetVolumeId()
		for range 2 {
			_, err := controller.ControllerPublishVolume(ctx, &csi.ControllerPublishVolumeRequest{VolumeId: id, NodeId: "node-a"})
			Expect(err).NotTo(HaveOccurred())
		}
		_, err = controller.ControllerUnpublishVolume(ctx, &csi.ControllerUnpublishVolumeRequest{VolumeId: id, NodeId: "node-a"})
		Expect(err).NotTo(HaveOccurred())

		_, err = controller.ControllerPublishVolume(ctx, &csi.ControllerPublishVolumeRequest{VolumeId: id, NodeId: "node-b"})
		Expect(status.Code(err)).To(Equal(codes.FailedPrecondition))
		Expect(status.Convert(err).Message()).To(And(ContainSubstring("to node node-b"), ContainSubstring("its data is on node node-a")))
	})

	It("deletes a volume once and again, after which its node may drop it", func(ctx SpecContext) {
		id := "gvw-" + actor.String() + "-workspace"
		for range 2 {
			_, err := controller.DeleteVolume(ctx, &csi.DeleteVolumeRequest{VolumeId: id})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(Registry{DB: f.db}.Deleted(ctx, "node-a", []string{id})).To(Equal([]string{id}))
		_, err := controller.ControllerPublishVolume(ctx, &csi.ControllerPublishVolumeRequest{VolumeId: id, NodeId: "node-a"})
		Expect(status.Code(err)).To(Equal(codes.NotFound), "a deleted volume isn't published again")
	})
})
