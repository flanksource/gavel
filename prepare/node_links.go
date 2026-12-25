package prepare

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/utils"
)

// LinkNodePackages re-creates root's node_modules symlinks into the linked
// checkouts beside it, which a frozen-lockfile install replaces with the
// published packages. Each linked package's own dependencies are installed
// first, through s, so it resolves from its checkout. A link whose package
// directory has no node_modules yet is left for the call after that install.
// Call it after every Ensure: an install of the linking package undoes it.
func LinkNodePackages(ctx context.Context, s *Session, root string, links []linkeddeps.NodeLink) error {
	for _, link := range links {
		if err := linkNodePackage(ctx, s, root, link); err != nil {
			return fmt.Errorf("node link %s: %w", link, err)
		}
	}
	return nil
}

func linkNodePackage(ctx context.Context, s *Session, root string, link linkeddeps.NodeLink) error {
	modules := filepath.Join(root, filepath.FromSlash(link.Dir), "node_modules")
	if _, err := os.Stat(modules); errors.Is(err, fs.ErrNotExist) {
		logger.V(1).Infof("node link %s: %s is not installed yet", link, modules)
		return nil
	}
	target := filepath.Join(root, filepath.FromSlash(link.Target))
	if _, err := os.Stat(filepath.Join(target, "package.json")); err != nil {
		return fmt.Errorf("linked package: %w", err)
	}
	linkedRoot := utils.FindGitRoot(target)
	if linkedRoot == "" {
		return fmt.Errorf("linked package %s is not in a git work tree", target)
	}
	if _, err := s.Ensure(ctx, Target{Category: "link", Name: ToolchainNode, WorkDir: target, Root: linkedRoot}); err != nil {
		return fmt.Errorf("install the linked package's dependencies: %w", err)
	}
	path := filepath.Join(modules, filepath.FromSlash(link.Package))
	relative, err := filepath.Rel(filepath.Dir(path), target)
	if err != nil {
		return err
	}
	if current, err := os.Readlink(path); err == nil && current == relative {
		return nil
	}
	if _, err := os.Lstat(path); err == nil {
		if err := safefs.SafeRemove(path, safefs.RemoveContext{AllowedRoot: modules}); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.Symlink(relative, path)
}
