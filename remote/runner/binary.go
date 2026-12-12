package runner

import (
	"context"
	"fmt"
	"path"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// GavelPath is where a runner's gavel binary lives under its work dir.
func GavelPath(root string) string { return path.Join(root, ".gavel", "bin", "gavel") }

// ProvisionBinary makes the runner's gavel the binary provision.Obtain
// returns for its platform: it uploads it when the sha256 differs, then runs
// `gavel version` there. opts.Task must be set.
func ProvisionBinary(ctx context.Context, t Transport, platform runnerapi.Platform, opts provision.BinaryOptions) (string, error) {
	binary, err := provision.Obtain(ctx, provision.Platform{OS: platform.OS, Arch: platform.Arch}, opts)
	if err != nil {
		return "", fmt.Errorf("remote runner %s: %w", t.Runner, err)
	}
	local, err := provision.FileSHA256(binary.Path)
	if err != nil {
		return "", fmt.Errorf("remote runner %s: %w", t.Runner, err)
	}
	remotePath := GavelPath(t.Root)
	installed, err := provision.RunnerSHA256(ctx, t.Exec, remotePath)
	if err != nil {
		return "", fmt.Errorf("remote runner %s: hash %s: %w", t.Runner, remotePath, err)
	}
	if installed != local {
		opts.Task.SetDescription("copy gavel to " + t.Runner)
		if err := streamCopy(ctx, t, binary.Path, remotePath, 0o755); err != nil {
			return "", err
		}
	}
	if _, err := run(ctx, t.Exec, []string{remotePath, "version"}, nil); err != nil {
		return "", fmt.Errorf("remote runner %s: the uploaded gavel does not run: %w", t.Runner, err)
	}
	return remotePath, nil
}
