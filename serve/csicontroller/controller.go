package csicontroller

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// DriverName is gavel-proxy's CSI driver, whose controller this is.
	DriverName = "workspace.gavel.dev"
	// GrantKey is the volume context key holding a volume's workspace grant.
	GrantKey = "grant"
	// ProfileParameter is the StorageClass parameter naming a volume's profile.
	ProfileParameter = "profile"
)

// Substrate names a volume substrate-<actor UID>-<volume name>; the controller's ID for it is
// gvw-<actor UID>-<volume name>, which gavel-proxy's node plugin reads the actor UID back from.
var (
	substrateVolumeName = regexp.MustCompile(`^substrate-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})-([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)$`)
	volumeID            = regexp.MustCompile(`^gvw-[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}-[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
)

// Controller is the CSI Controller and Identity services Substrate calls for each actor's
// workspace and cache volumes.
type Controller struct {
	csi.UnimplementedControllerServer
	csi.UnimplementedIdentityServer
	Registry Registry
	Signer   Signer
	// Version is the vendor version GetPluginInfo reports.
	Version string
}

// CreateVolume answers Substrate's create of an actor's volume, named after the actor's UID, with a
// volume whose context holds the grant its node plugin materializes it from. Creating it again
// returns it again, with a fresh grant. An actor no workspace was registered for is refused.
func (c *Controller) CreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) (*csi.CreateVolumeResponse, error) {
	match := substrateVolumeName.FindStringSubmatch(req.GetName())
	if match == nil {
		return nil, status.Errorf(codes.InvalidArgument, "volume name %q is not substrate-<actor UID>-<volume>", req.GetName())
	}
	profile := req.GetParameters()[ProfileParameter]
	if profile != proxygrant.ProfileWorkspace && profile != proxygrant.ProfileCache {
		return nil, status.Errorf(codes.InvalidArgument, "volume %s: StorageClass parameter %s=%q must be %s or %s",
			req.GetName(), ProfileParameter, profile, proxygrant.ProfileWorkspace, proxygrant.ProfileCache)
	}
	uid := uuid.MustParse(match[1])
	reg, err := c.Registry.Actor(ctx, uid)
	if errors.Is(err, ErrUnknownActor) {
		return nil, status.Errorf(codes.FailedPrecondition, "volume %s: no workspace is registered for actor %s; gavel registers it before the actor first resumes", req.GetName(), uid)
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	volume := Volume{ID: "gvw-" + match[1] + "-" + match[2], ActorUID: uid, Name: match[2], Profile: profile}
	if err := c.Registry.CreateVolume(ctx, volume); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	grant, err := c.Signer.Sign(reg, profile)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "volume %s: %v", volume.ID, err)
	}
	attrs := map[string]string{GrantKey: grant}
	if reg.Interactive && profile == proxygrant.ProfileWorkspace {
		attrs["interactive"] = "true"
	}
	return &csi.CreateVolumeResponse{Volume: &csi.Volume{
		VolumeId: volume.ID, CapacityBytes: req.GetCapacityRange().GetRequiredBytes(), VolumeContext: attrs,
	}}, nil
}

// ControllerPublishVolume records the node a volume is published to. Its data lives on the node of
// its first publish, so a publish to any other node is refused.
func (c *Controller) ControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) (*csi.ControllerPublishVolumeResponse, error) {
	if err := checkVolume(req.GetVolumeId()); err != nil {
		return nil, err
	}
	if req.GetNodeId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "publish volume %s: node_id is required", req.GetVolumeId())
	}
	err := c.Registry.Publish(ctx, req.GetVolumeId(), req.GetNodeId())
	switch {
	case errors.Is(err, ErrPublishedElsewhere):
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, ErrVolumeNotFound), errors.Is(err, ErrVolumeDeleted):
		return nil, status.Error(codes.NotFound, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &csi.ControllerPublishVolumeResponse{}, nil
}

// ControllerUnpublishVolume keeps the volume's node: a suspend unpublishes it, and its next resume
// must find its data there.
func (c *Controller) ControllerUnpublishVolume(_ context.Context, req *csi.ControllerUnpublishVolumeRequest) (*csi.ControllerUnpublishVolumeResponse, error) {
	if err := checkVolume(req.GetVolumeId()); err != nil {
		return nil, err
	}
	return &csi.ControllerUnpublishVolumeResponse{}, nil
}

// DeleteVolume records the volume deleted, which tells its node plugin's reaper to drop its data.
func (c *Controller) DeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) (*csi.DeleteVolumeResponse, error) {
	if err := checkVolume(req.GetVolumeId()); err != nil {
		return nil, err
	}
	if err := c.Registry.DeleteVolume(ctx, req.GetVolumeId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &csi.DeleteVolumeResponse{}, nil
}

// ControllerGetCapabilities advertises creating and deleting volumes, and publishing them, so
// Substrate tells the controller each node a volume is published to.
func (c *Controller) ControllerGetCapabilities(context.Context, *csi.ControllerGetCapabilitiesRequest) (*csi.ControllerGetCapabilitiesResponse, error) {
	var capabilities []*csi.ControllerServiceCapability
	for _, capability := range []csi.ControllerServiceCapability_RPC_Type{
		csi.ControllerServiceCapability_RPC_CREATE_DELETE_VOLUME, csi.ControllerServiceCapability_RPC_PUBLISH_UNPUBLISH_VOLUME,
	} {
		capabilities = append(capabilities, &csi.ControllerServiceCapability{Type: &csi.ControllerServiceCapability_Rpc{
			Rpc: &csi.ControllerServiceCapability_RPC{Type: capability},
		}})
	}
	return &csi.ControllerGetCapabilitiesResponse{Capabilities: capabilities}, nil
}

// GetPluginInfo names the driver.
func (c *Controller) GetPluginInfo(context.Context, *csi.GetPluginInfoRequest) (*csi.GetPluginInfoResponse, error) {
	return &csi.GetPluginInfoResponse{Name: DriverName, VendorVersion: c.Version}, nil
}

// GetPluginCapabilities advertises the controller service.
func (c *Controller) GetPluginCapabilities(context.Context, *csi.GetPluginCapabilitiesRequest) (*csi.GetPluginCapabilitiesResponse, error) {
	return &csi.GetPluginCapabilitiesResponse{Capabilities: []*csi.PluginCapability{{Type: &csi.PluginCapability_Service_{
		Service: &csi.PluginCapability_Service{Type: csi.PluginCapability_Service_CONTROLLER_SERVICE},
	}}}}, nil
}

// Probe is ready whenever the controller serves.
func (c *Controller) Probe(context.Context, *csi.ProbeRequest) (*csi.ProbeResponse, error) {
	return &csi.ProbeResponse{}, nil
}

func checkVolume(id string) error {
	if !volumeID.MatchString(id) {
		return status.Errorf(codes.InvalidArgument, "volume id %q is not gvw-<actor UID>-<volume>", id)
	}
	return nil
}

// NewServer is a gRPC server of controller's Controller and Identity services, logging each call
// it refuses.
func NewServer(controller *Controller) *grpc.Server {
	server := grpc.NewServer(grpc.UnaryInterceptor(logRefused))
	csi.RegisterIdentityServer(server, controller)
	csi.RegisterControllerServer(server, controller)
	return server
}

// Serve serves controller on listener until ctx ends.
func Serve(ctx context.Context, listener net.Listener, controller *Controller) error {
	server := NewServer(controller)
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()
	if err := server.Serve(listener); err != nil {
		return fmt.Errorf("serve the workspace CSI controller on %s: %w", listener.Addr(), err)
	}
	return nil
}

func logRefused(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	if err != nil {
		logger.Warnf("workspace CSI controller %s: %v", strings.TrimPrefix(info.FullMethod, "/csi.v1."), err)
	}
	return resp, err
}
