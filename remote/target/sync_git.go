package target

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/utils"
)

// gitSyncer pushes a snapshot commit of the working tree to a bare
// repository on the target and checks it out there; outputs come back as a
// tar stream, since git cannot carry them.
type gitSyncer struct{ t Transport }

func (gitSyncer) Name() string { return "git" }

func (s gitSyncer) repo() string { return path.Join(s.t.Root, "repo.git") }

// extArg escapes one argv element of a git ext:: command: '%' and ' ' are
// its metacharacters.
func extArg(arg string) string {
	return strings.NewReplacer("%", "%%", " ", "% ").Replace(arg)
}

// gitPushArgs push sha to ref in the target's bare repository over ext::,
// with the rsh running git-receive-pack (%S) in the target.
func gitPushArgs(t Transport, localRoot, repo, sha, ref string) []string {
	ext := make([]string, 0, len(t.RSH)+3)
	for _, arg := range t.RSH {
		ext = append(ext, extArg(arg))
	}
	ext = append(ext, extArg(t.Target), "%S", extArg(utils.ShellQuote(repo)))
	return []string{"-C", localRoot, "-c", "protocol.ext.allow=always", "push", "-q", "--force",
		"ext::" + strings.Join(ext, " "), sha + ":" + ref}
}

// gitInitScript creates the bare repository the first push needs.
func gitInitScript(repo string) string {
	r := utils.ShellQuote(repo)
	return "test -d " + r + " || git init -q --bare " + r
}

// gitCheckoutScript checks sha out from ref into src, removing untracked
// files but keeping ignored ones (as rsync's .gitignore filter does), then
// drops the ref.
func gitCheckoutScript(repo, src, sha, ref string) string {
	r, s, q := utils.ShellQuote(repo), utils.ShellQuote(src), utils.ShellQuote(ref)
	return strings.Join([]string{
		"set -e",
		"if [ ! -d " + s + "/.git ]; then mkdir -p " + s + " && git -C " + s + " init -q; fi",
		"git -C " + s + " fetch -q " + r + " " + q,
		"git -C " + s + " checkout -q --detach -f " + utils.ShellQuote(sha),
		"git -C " + s + " clean -fdq",
		"git -C " + r + " update-ref -d " + q,
	}, "\n")
}

func (s gitSyncer) Up(ctx context.Context, up SyncUp) error {
	snapshot, err := remote.SnapshotCommit(ctx, up.LocalRoot)
	if err != nil {
		return fmt.Errorf("remote target %s: %w", s.t.Target, err)
	}
	ref := remote.OffloadRefPrefix + snapshot.SHA
	if _, err := runScript(ctx, s.t.Exec, gitInitScript(s.repo()), nil); err != nil {
		return fmt.Errorf("remote target %s: init %s: %w", s.t.Target, s.repo(), err)
	}
	cmd := exec.CommandContext(ctx, "git", gitPushArgs(s.t, up.LocalRoot, s.repo(), snapshot.SHA, ref)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("remote target %s: git push %s: %w: %s", s.t.Target, snapshot.SHA, err, strings.TrimSpace(stderr.String()))
	}
	if _, err := runScript(ctx, s.t.Exec, gitCheckoutScript(s.repo(), up.RemoteRoot, snapshot.SHA, ref), nil); err != nil {
		return fmt.Errorf("remote target %s: check out %s: %w", s.t.Target, snapshot.SHA, err)
	}
	return nil
}

func (s gitSyncer) Down(ctx context.Context, down SyncDown) error {
	return tarDown(ctx, s.t, down)
}

func (s gitSyncer) CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error {
	return streamCopy(ctx, s.t, local, remote, mode)
}
