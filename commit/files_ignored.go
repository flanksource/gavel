package commit

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/commons-db/git"
)

var ErrIgnoredPathsCancelled = errors.New("commit cancelled: ignored file arguments were not approved")

func explicitIgnoredPaths(ctx context.Context, workDir string, files []string) (map[string]struct{}, error) {
	var args []string
	var paths []git.VisibilityPath
	for _, file := range files {
		// Git pathspecs without a literal filesystem entry, or naming the repo
		// itself or a path outside it, are handled by git add.
		info, err := os.Lstat(filepath.Join(workDir, file))
		if os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("inspect file argument %q: %w", file, err)
		}
		cleaned := path.Clean(filepath.ToSlash(file))
		if cleaned == "." || !fs.ValidPath(cleaned) {
			continue
		}
		args = append(args, file)
		paths = append(paths, git.VisibilityPath{Path: cleaned, Directory: info.IsDir()})
	}
	visibility, err := git.CheckVisibility(ctx, git.VisibilityOptions{Directory: workDir, Paths: paths, IgnoreIndex: true})
	if err != nil {
		return nil, fmt.Errorf("check ignored file arguments: %w", err)
	}
	ignored := make(map[string]struct{})
	for i, file := range args {
		if !visibility[i].Visible {
			ignored[file] = struct{}{}
		}
	}
	return ignored, nil
}

func approveIgnoredPaths(ctx context.Context, workDir string, ignored map[string]struct{}) error {
	paths := make([]string, 0, len(ignored))
	for file := range ignored {
		paths = append(paths, file)
	}
	tracked, err := trackedFiles(workDir, paths)
	if err != nil {
		return err
	}
	var pending []string
	for _, file := range paths {
		if _, ok := tracked[file]; !ok {
			pending = append(pending, file)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	sort.Strings(pending)
	if !stdinIsTerminal() && !prompt.HasInteractiveSink() {
		return fmt.Errorf("ignored file arguments require approval: %q; use git add -f -- <paths>, then gavel commit --stage staged", pending)
	}
	choice, ok := promptSelectIndex(ctx, "These paths are ignored by Git:\n"+strings.Join(pending, "\n"), []string{
		"Force-add and continue", "Cancel commit",
	})
	if !ok || choice != 0 {
		return ErrIgnoredPathsCancelled
	}
	return nil
}
