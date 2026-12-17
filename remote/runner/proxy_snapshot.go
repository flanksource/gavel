package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/sandbox"
)

func writeSnapshot(ctx context.Context, dir, sha string, w io.Writer) error {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return fmt.Errorf("resolve snapshot repository: %w", err)
	}
	_, err = sandbox.WorkspaceBundle(ctx, strings.TrimSpace(string(out)), sha, w)
	return err
}

// The root is new for every run, including runs that reuse a sticky actor.
func checkoutSnapshot(root, sha string, r io.Reader) error {
	if err := os.Mkdir(root, 0700); err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Join(root, "private"), 0700); err != nil {
		return err
	}
	bundle := filepath.Join(root, "source.bundle")
	f, err := os.OpenFile(bundle, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, (1<<30)+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if n > 1<<30 {
		return errors.New("workspace snapshot exceeds 1 GiB")
	}
	src := filepath.Join(root, "src")
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("workspace snapshot %s: %w: %s", args[0], err, out)
		}
		return strings.TrimSpace(string(out)), nil
	}
	if _, err = git("init", "-q", src); err != nil {
		return err
	}
	if _, err = git("-C", src, "fetch", "-q", "--no-tags", bundle, sandbox.WorkspaceRef); err != nil {
		return err
	}
	got, err := git("-C", src, "rev-parse", "FETCH_HEAD^{commit}")
	if err != nil {
		return err
	}
	if got != sha {
		return errors.New("workspace snapshot differs from signed commit")
	}
	if _, err = git("-C", src, "checkout", "-q", "--detach", got); err != nil {
		return err
	}
	return os.Remove(bundle)
}
