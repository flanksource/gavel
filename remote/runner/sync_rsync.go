package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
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
// deleted, and the .git directory stays local.
func rsyncUpArgs(t Transport, up SyncUp) []string {
	args := []string{"-az", "--delete", "--filter=:- .gitignore", "--exclude=/.git"}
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

func (s rsyncSyncer) Up(ctx context.Context, up SyncUp) error {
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
