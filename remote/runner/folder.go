package runner

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
)

type folderRunner struct{ *Remote }

// Folder isolates folder snapshots from the checkout used by ordinary steps.
func (t *Remote) Folder(ctx context.Context, identity string) (runnerapi.Runner, error) {
	if _, ok := t.syncer.(snapshotPusher); !ok {
		return nil, fmt.Errorf("runner %s: folder sync requires the git syncer, got %s", t.Name(), t.Syncer())
	}
	key := WorkspaceKey{Repo: fmt.Sprintf("folder-%x", sha256.Sum256([]byte(identity))), Name: t.key.Name}
	bound, _, err := t.Workspace(ctx, WorkspaceRequest{Key: key})
	if err != nil {
		return nil, err
	}
	return &folderRunner{bound}, nil
}

func (t *folderRunner) SyncUp(ctx context.Context, dir string, extra []string) (err error) {
	if err := validateExtraUpload(dir, extra); err != nil {
		return err
	}
	bare, err := os.MkdirTemp("", "gavel-folder-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, safefs.SafeRemove(bare, safefs.RemoveContext{AllowedRoot: filepath.Dir(bare)}))
	}()
	snapshot, err := remote.FolderSnapshot(ctx, dir, bare)
	if err != nil {
		return err
	}
	up := SyncUp{LocalRoot: bare, RemoteRoot: t.SourceDir(), Key: t.key, Snapshot: &snapshot}
	if err := t.syncer.Up(ctx, up); err != nil {
		return err
	}
	if len(extra) > 0 {
		return t.uploadExtra(ctx, dir, extra)
	}
	return nil
}
