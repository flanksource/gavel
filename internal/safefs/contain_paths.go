package safefs

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ContainedPath joins the local path name under root and fails unless the
// result lies strictly inside root.
func ContainedPath(root, name string) (string, error) {
	if root == "" || !filepath.IsLocal(name) {
		return "", fmt.Errorf("path %q is not a local path under %q", name, root)
	}
	base := filepath.Clean(root)
	target := filepath.Join(base, name)
	if !strings.HasPrefix(target, strings.TrimSuffix(base, string(filepath.Separator))+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes %q", name, root)
	}
	return target, nil
}

// AbsolutePath returns path absolute and clean, refusing any path that still
// holds "..", including a name such as "a..b".
func AbsolutePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", path, err)
	}
	if strings.Contains(abs, "..") {
		return "", fmt.Errorf("path %q contains \"..\"", abs)
	}
	return abs, nil
}
