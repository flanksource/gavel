package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/utils"
)

// rsyncSyncer mirrors the workspace with rsync, reaching the runner through
// `gavel __remote-rsh`. It carries untracked and dirty files without a commit
// and is incremental.
type rsyncSyncer struct{ t Transport }

func (rsyncSyncer) Name() string { return "rsync" }

// rsyncUpArgs mirror up.LocalRoot into up.RemoteRoot, deleting remote files
// the workspace no longer has. .gitignore'd files neither go up nor get
// deleted, and the .git directory stays local; up.Links.Include go up
// despite .gitignore.
func rsyncUpArgs(t Transport, up SyncUp) []string {
	args := []string{"-az", "--delete"}
	for _, include := range up.Links.Include {
		args = append(args, "--include=/"+include)
	}
	args = append(args, "--filter=:- .gitignore", "--exclude=/.git")
	for _, exclude := range up.Exclude {
		args = append(args, "--exclude="+exclude)
	}
	return append(args, "-e", utils.ShellJoin(t.RSH),
		strings.TrimSuffix(up.LocalRoot, "/")+"/", t.Runner+":"+strings.TrimSuffix(up.RemoteRoot, "/")+"/")
}

// rsyncDownArgs copy the source-relative paths listed on stdin back, keeping
// their relative paths and recursing into directories, without deleting
// local files.
func rsyncDownArgs(t Transport, down SyncDown) []string {
	return []string{"-az", "-r", "--files-from=-", "-e", utils.ShellJoin(t.RSH),
		t.Runner + ":" + strings.TrimSuffix(down.RemoteRoot, "/") + "/",
		strings.TrimSuffix(down.LocalRoot, string(filepath.Separator)) + string(filepath.Separator)}
}

// Up mirrors up.LocalRoot into up.RemoteRoot and each linked checkout to its
// path beside it, with the same .gitignore filtering, then writes each
// manifest's rewrite (linkeddeps.Links.Rewrite) over the mirrored copy.
func (s rsyncSyncer) Up(ctx context.Context, up SyncUp) error {
	if err := s.mirror(ctx, up); err != nil {
		return err
	}
	if err := s.writeRewrites(ctx, up.RemoteRoot, up.Links.Rewrite); err != nil || len(up.Links.Repos) == 0 {
		return err
	}
	for _, repo := range up.Links.Repos {
		linked := SyncUp{LocalRoot: repo.Root, RemoteRoot: path.Join(up.RemoteRoot, repo.Rel), Key: up.Key}
		if err := s.mirror(ctx, linked); err != nil {
			return fmt.Errorf("linked checkout %s: %w", repo.Rel, err)
		}
		if err := s.writeRewrites(ctx, linked.RemoteRoot, repo.Rewrite); err != nil {
			return fmt.Errorf("linked checkout %s: %w", repo.Rel, err)
		}
	}
	if _, err := runScript(ctx, s.t.Exec, mainAliasScript(path.Dir(up.RemoteRoot), filepath.Base(up.LocalRoot)), nil); err != nil {
		return fmt.Errorf("remote runner %s: link the main checkout beside its linked checkouts: %w", s.t.Runner, err)
	}
	return nil
}

// writeRewrites copies each rewritten manifest to its path under remoteRoot.
func (s rsyncSyncer) writeRewrites(ctx context.Context, remoteRoot string, rewrites map[string][]byte) error {
	for _, rel := range slices.Sorted(maps.Keys(rewrites)) {
		if err := s.writeRewrite(ctx, path.Join(remoteRoot, rel), rewrites[rel]); err != nil {
			return fmt.Errorf("rewrite %s: %w", rel, err)
		}
	}
	return nil
}

func (s rsyncSyncer) writeRewrite(ctx context.Context, remotePath string, content []byte) error {
	file, err := os.CreateTemp("", "gavel-rewrite-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if _, err := file.Write(content); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Close(); err != nil {
		return err
	}
	return s.CopyFile(ctx, file.Name(), remotePath, 0o644)
}

func (s rsyncSyncer) mirror(ctx context.Context, up SyncUp) error {
	if _, err := runScript(ctx, s.t.Exec, "mkdir -p "+utils.ShellQuote(up.RemoteRoot), nil); err != nil {
		return fmt.Errorf("remote runner %s: %w", s.t.Runner, err)
	}
	return s.rsync(ctx, up.LocalRoot, rsyncUpArgs(s.t, up), nil)
}

// Down brings back what down.Paths match on the runner: a step that wrote
// none of them has nothing to bring back.
func (s rsyncSyncer) Down(ctx context.Context, down SyncDown) error {
	paths, err := downList(ctx, s.t, down)
	if err != nil || len(paths) == 0 {
		return err
	}
	return s.rsync(ctx, down.LocalRoot, rsyncDownArgs(s.t, down), pathList(paths))
}

func (s rsyncSyncer) RemoveAll(ctx context.Context, remote string) error {
	return shellRemoveAll(ctx, s.t, remote)
}

func (s rsyncSyncer) CopyFile(ctx context.Context, local, remote string, mode os.FileMode) (copyErr error) {
	if !path.IsAbs(remote) {
		return fmt.Errorf("remote runner %s: copy to %q: want an absolute path", s.t.Runner, remote)
	}
	output, err := run(ctx, s.t.Exec, []string{"mktemp", "-d", "/tmp/gavel-rsync.XXXXXXXX"}, nil)
	if err != nil {
		return err
	}
	staging := strings.TrimSuffix(output, "\n")
	if path.Dir(staging) != "/tmp" || !strings.HasPrefix(path.Base(staging), "gavel-rsync.") {
		return fmt.Errorf("remote runner %s: unexpected rsync staging directory %q", s.t.Runner, staging)
	}
	defer func() {
		copyErr = errors.Join(copyErr, s.RemoveAll(context.WithoutCancel(ctx), staging))
	}()

	staged := path.Join(staging, "file")
	args := []string{"-z", "-e", utils.ShellJoin(s.t.RSH), "--", "./" + filepath.Base(local), s.t.Runner + ":" + staged}
	if err := s.rsync(ctx, filepath.Dir(local), args, nil); err != nil {
		return err
	}
	parent := path.Dir(remote)
	script := fmt.Sprintf(`mkdir -p -- %s && dest=$(mktemp %s) &&
trap 'rm -f -- "$dest"' EXIT &&
cp -- %s "$dest" && chmod %04o "$dest" && mv -f -- "$dest" %s`,
		utils.ShellQuote(parent), utils.ShellQuote(path.Join(parent, ".gavel-copy.XXXXXXXX")),
		utils.ShellQuote(staged), mode.Perm(), utils.ShellQuote(remote))
	_, err = runScript(ctx, s.t.Exec, script, nil)
	return err
}

func (s rsyncSyncer) rsync(ctx context.Context, dir string, args []string, stdin io.Reader) error {
	cmd := exec.CommandContext(ctx, "rsync", args...)
	cmd.Dir, cmd.Stdin = dir, stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("remote runner %s: rsync %s: %w: %s", s.t.Runner, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
