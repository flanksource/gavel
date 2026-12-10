package target

import (
	"context"
	"fmt"
	"path"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/targetapi"
)

// GavelPath is where a target's gavel binary lives under its work dir.
func GavelPath(root string) string { return path.Join(root, ".gavel", "bin", "gavel") }

// ProvisionBinary makes the target's gavel the binary provision.Obtain
// returns for its platform: it uploads it when the sha256 differs, then runs
// `gavel version` there. opts.Task must be set.
func ProvisionBinary(ctx context.Context, t Transport, platform targetapi.Platform, opts provision.BinaryOptions) (string, error) {
	binary, err := provision.Obtain(ctx, provision.Platform{OS: platform.OS, Arch: platform.Arch}, opts)
	if err != nil {
		return "", fmt.Errorf("remote target %s: %w", t.Target, err)
	}
	local, err := provision.FileSHA256(binary.Path)
	if err != nil {
		return "", fmt.Errorf("remote target %s: %w", t.Target, err)
	}
	remotePath := GavelPath(t.Root)
	out, err := runScript(ctx, t.Exec, provision.RunnerHashScript(remotePath), nil)
	if err != nil {
		return "", fmt.Errorf("remote target %s: hash %s: %w", t.Target, remotePath, err)
	}
	installed, err := provision.ParseRunnerHash(remotePath, out)
	if err != nil {
		return "", fmt.Errorf("remote target %s: %w", t.Target, err)
	}
	if installed != local {
		opts.Task.SetDescription("copy gavel to " + t.Target)
		if err := streamCopy(ctx, t, binary.Path, remotePath, 0o755); err != nil {
			return "", err
		}
	}
	if _, err := run(ctx, t.Exec, []string{remotePath, "version"}, nil); err != nil {
		return "", fmt.Errorf("remote target %s: the uploaded gavel does not run: %w", t.Target, err)
	}
	return remotePath, nil
}
