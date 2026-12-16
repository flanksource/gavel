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

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/internal/safefs"
)

// WorkspaceRef names the source bundle's single ref.
const WorkspaceRef = "refs/gavel/workspace"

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
