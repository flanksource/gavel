package remote

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"slices"

	"github.com/flanksource/gavel/utils"
)

// FolderSnapshot builds a parentless commit in an isolated bare repository.
// The source checkout's index, object database and refs stay untouched.
func FolderSnapshot(ctx context.Context, folder, bare string) (WorkingTreeSnapshot, error) {
	if _, err := snapshotGit(ctx, bare, nil, "init", "--bare", "-q"); err != nil {
		return WorkingTreeSnapshot{}, err
	}
	if utils.FindGitRoot(folder) == "" {
		if _, err := snapshotGit(ctx, folder, nil, "--git-dir="+bare, "--work-tree="+folder, "add", "-A", "--", "."); err != nil {
			return WorkingTreeSnapshot{}, err
		}
	} else if err := indexFolder(ctx, folder, bare); err != nil {
		return WorkingTreeSnapshot{}, err
	}
	tree, err := snapshotGit(ctx, bare, nil, "write-tree")
	if err != nil {
		return WorkingTreeSnapshot{}, err
	}
	identity := append(slices.Clone(snapshotIdentity), "GIT_AUTHOR_DATE=@0 +0000", "GIT_COMMITTER_DATE=@0 +0000")
	sha, err := snapshotGit(ctx, bare, identity, "commit-tree", tree, "-m", "gavel folder snapshot")
	if err != nil {
		return WorkingTreeSnapshot{}, err
	}
	return WorkingTreeSnapshot{SHA: sha}, nil
}

// Ask the enclosing checkout for paths so ancestor ignore rules still apply.
func indexFolder(ctx context.Context, folder, bare string) error {
	list := exec.CommandContext(ctx, "git", "-C", folder, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".")
	paths, err := list.Output()
	if err != nil {
		return fmt.Errorf("list files in %s: %w", folder, err)
	}
	add := exec.CommandContext(ctx, "git", "--git-dir="+bare, "--work-tree="+folder, "update-index", "--add", "--remove", "-z", "--stdin")
	add.Dir = folder
	add.Stdin = bytes.NewReader(paths)
	if out, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("index folder %s: %w: %s", folder, err, out)
	}
	return nil
}
