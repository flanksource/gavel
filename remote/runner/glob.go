package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/flanksource/gavel/verify"
)

// GlobCommand is the hidden gavel command a runner runs to expand its
// sync.down entries: `gavel __remote-glob <root> <pattern>...` prints the
// matched root-relative paths, each NUL-terminated.
const GlobCommand = "__remote-glob"

// RunGlobCommand is GlobCommand: args are the root and the patterns.
func RunGlobCommand(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: gavel %s <root> [pattern...]", GlobCommand)
	}
	paths, err := GlobDown(args[0], args[1:])
	if err != nil {
		return err
	}
	for _, p := range paths {
		if _, err := io.WriteString(stdout, p+"\x00"); err != nil {
			return err
		}
	}
	return nil
}

// GlobDown expands sync.down patterns relative to root: a plain path stays
// when it exists, a doublestar glob becomes its matches. The result is
// sorted, without duplicates and without any path inside another listed one,
// since bringing a directory back brings its contents.
func GlobDown(root string, patterns []string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("sync.down root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("sync.down root %s is not a directory", root)
	}
	var matched []string
	for _, pattern := range patterns {
		if err := verify.ValidateDownPattern(pattern); err != nil {
			return nil, err
		}
		found, err := globOne(root, path.Clean(pattern), strings.ContainsAny(pattern, `*?[{\`))
		if err != nil {
			return nil, fmt.Errorf("sync.down %q: %w", pattern, err)
		}
		matched = append(matched, found...)
	}
	return outermost(matched), nil
}

func globOne(root, pattern string, glob bool) ([]string, error) {
	if glob {
		return doublestar.Glob(os.DirFS(root), pattern)
	}
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(pattern)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []string{pattern}, nil
}

// outermost sorts paths and drops duplicates and paths below another one.
func outermost(paths []string) []string {
	slices.SortFunc(paths, func(a, b string) int { return len(a) - len(b) })
	kept := map[string]bool{}
	var out []string
	for _, p := range paths {
		if !kept[p] && !underKept(p, kept) {
			kept[p], out = true, append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func underKept(p string, kept map[string]bool) bool {
	if kept["."] {
		return true
	}
	for dir := path.Dir(p); dir != "." && dir != "/"; dir = path.Dir(dir) {
		if kept[dir] {
			return true
		}
	}
	return false
}

// downList expands down.Paths on the runner with its gavel binary.
func downList(ctx context.Context, t Transport, down SyncDown) ([]string, error) {
	if len(down.Paths) == 0 {
		return nil, nil
	}
	if down.Gavel == "" {
		return nil, fmt.Errorf("remote runner %s: sync down needs gavel on the runner to expand sync.down; resolve the runner first", t.Runner)
	}
	out, err := run(ctx, t.Exec, append([]string{down.Gavel, GlobCommand, down.RemoteRoot}, down.Paths...), nil)
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: expand sync.down: %w", t.Runner, err)
	}
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if strings.ContainsAny(p, "\r\n") {
			return nil, fmt.Errorf("remote runner %s: sync.down matched %q, whose name holds a newline", t.Runner, p)
		}
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// pathList is paths as a newline-separated list, for rsync --files-from and
// tar -T.
func pathList(paths []string) io.Reader {
	return strings.NewReader(strings.Join(paths, "\n") + "\n")
}
