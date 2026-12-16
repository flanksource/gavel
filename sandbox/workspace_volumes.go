// Substrate workspaces: external CSI volumes, served by gavel-proxy's node plugin, that hold a
// run's checkout and its organization's caches, so an actor starts in a prepared checkout and
// nothing it keeps goes through object storage. Each actor's volumes are registered under its UID
// before it first resumes, which is when Substrate asks serve's CSI controller to create them.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/captain/pkg/substrate"
	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/google/uuid"
)

const (
	// WorkspaceCheckout is where an actor's prepared checkout is, on its workspace volume.
	WorkspaceCheckout = "/workspace/src"
	// WorkspaceRef is the one ref a workspace source bundle carries, at the commit to check out.
	WorkspaceRef = "refs/gavel/workspace"
	// WorkspaceNodeLabel labels each worker pool with the one node its workers run on, which a
	// sticky sandbox is pinned to once its volumes live there.
	WorkspaceNodeLabel = "gavel.dev/node"
	// WorkspaceStorageClass and CacheStorageClass are the StorageClasses of the two volumes, whose
	// provisioner is gavel-proxy's driver, workspace.gavel.dev.
	WorkspaceStorageClass = "gavel-workspace"
	CacheStorageClass     = "gavel-cache"
)

// WorkspaceVolumes are the external volumes an organization's template mounts: the workspace at
// /workspace and the caches at /cache. Btrfs subvolumes don't hold an actor to a capacity, so the
// capacities only tell Substrate what each actor asks for.
var WorkspaceVolumes = []substrate.ExternalVolume{
	{Name: "workspace", MountPath: "/workspace", StorageClass: WorkspaceStorageClass, CapacityBytes: 20 << 30},
	{Name: "cache", MountPath: "/cache", StorageClass: CacheStorageClass, CapacityBytes: 50 << 30},
}

// WorkspacePrepare prepares the checkout on the cache volume before a run: toolchains, frozen
// installs and generated code.
var WorkspacePrepare = []string{"gavel", "runner", "prepare", "--dir", WorkspaceCheckout}

// WorkspaceEnv points a run's Go, pnpm and golangci-lint caches at the cache volume, and lets git
// work in a checkout the node plugin's uid owns, which git otherwise refuses as dubious.
var WorkspaceEnv = map[string]string{
	"GOMODCACHE":            "/cache/go-mod",
	"GOCACHE":               "/cache/go-build",
	"pnpm_config_store_dir": "/cache/pnpm",
	"GOLANGCI_LINT_CACHE":   "/cache/golangci-lint",
	"GIT_CONFIG_COUNT":      "1",
	"GIT_CONFIG_KEY_0":      "safe.directory",
	"GIT_CONFIG_VALUE_0":    WorkspaceCheckout,
}

// WorkspaceSpec is what an actor's workspace volumes serve: org's repository RepoID, from run Run
// at ref Ref, or from Ref alone, with its linked checkouts. Shared marks a sticky sandbox's,
// which runs of any ref share, so its caches never publish back.
type WorkspaceSpec struct {
	Interactive bool            `json:"interactive,omitempty"`
	Org         uuid.UUID       `json:"org"`
	RepoID      uuid.UUID       `json:"repoId"`
	Ref         string          `json:"ref,omitempty"`
	Run         *uuid.UUID      `json:"run,omitempty"`
	Links       []WorkspaceLink `json:"links,omitempty"`
	Shared      bool            `json:"shared,omitempty"`
}

// WorkspaceLink is a linked checkout of Repo at SHA, at Path beside the workspace.
type WorkspaceLink struct {
	Path string `json:"path"`
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

// Validate refuses a spec its volumes couldn't be materialized from.
func (s WorkspaceSpec) Validate() error {
	switch {
	case s.Org == uuid.Nil || s.RepoID == uuid.Nil:
		return fmt.Errorf("a workspace names its organization and repository, got organization %s and repository %s", s.Org, s.RepoID)
	case s.Run == nil && s.Ref == "":
		return fmt.Errorf("a workspace of repository %s names the run or ref it checks out", s.RepoID)
	}
	return nil
}

// WorkspaceRegistry records what an actor's workspace volumes serve, under its UID, before it
// first resumes.
type WorkspaceRegistry interface {
	Register(ctx context.Context, actorUID string, spec WorkspaceSpec) error
}

// WorkspaceBundle writes to w a git bundle of rev in the bare repository gitDir, holding the full
// history of its commit as the one ref WorkspaceRef, and returns the commit. It bundles from a
// throwaway repository borrowing gitDir's objects, so gitDir's refs are never written.
func WorkspaceBundle(ctx context.Context, gitDir, rev string, w io.Writer) (_ string, err error) {
	sha, err := (&commonsgit.Bare{Dir: gitDir}).Resolve(ctx, rev)
	if err != nil {
		return "", err
	}
	scratch, err := os.MkdirTemp("", "gavel-workspace-bundle-")
	if err != nil {
		return "", fmt.Errorf("bundle %s: %w", rev, err)
	}
	defer func() {
		err = errors.Join(err, safefs.SafeRemove(scratch, safefs.RemoveContext{AllowedRoot: os.TempDir()}))
	}()
	if out, err := exec.CommandContext(ctx, "git", "init", "-q", "--bare", scratch).CombinedOutput(); err != nil {
		return "", fmt.Errorf("bundle %s: git init: %w: %s", rev, err, strings.TrimSpace(string(out)))
	}
	objects, err := filepath.Abs(filepath.Join(gitDir, "objects"))
	if err != nil {
		return "", fmt.Errorf("bundle %s: %w", rev, err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "objects", "info", "alternates"), []byte(objects+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("bundle %s: borrow the objects of %s: %w", rev, gitDir, err)
	}
	bare := &commonsgit.Bare{Dir: scratch}
	if err := bare.UpdateRef(ctx, WorkspaceRef, sha); err != nil {
		return "", fmt.Errorf("bundle %s: %w", rev, err)
	}
	if err := bare.WriteBundle(ctx, WorkspaceRef, w); err != nil {
		return "", err
	}
	return sha, nil
}
