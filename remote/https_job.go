package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

const HTTPSJobFile = "gavel-job.json"
const MaxHTTPSJobSize = 16 << 20

// HTTPSJobCommit makes the source commit the parent of a metadata-only commit.
func HTTPSJobCommit(ctx context.Context, gitRoot string, job Job) (string, error) {
	data, err := json.Marshal(job)
	if err != nil {
		return "", err
	}
	if len(data) > MaxHTTPSJobSize {
		return "", fmt.Errorf("HTTPS job exceeds %d bytes", MaxHTTPSJobSize)
	}
	blob, err := writeJobObject(ctx, gitRoot, bytes.NewReader(data), "hash-object", "-w", "--stdin")
	if err != nil {
		return "", err
	}
	tree, err := writeJobObject(ctx, gitRoot, strings.NewReader("100644 blob "+blob+"\t"+HTTPSJobFile+"\n"), "mktree")
	if err != nil {
		return "", err
	}
	return snapshotGit(ctx, gitRoot, snapshotIdentity, "commit-tree", tree, "-p", job.SHA, "-m", "gavel HTTPS job")
}

func writeJobObject(ctx context.Context, dir string, input io.Reader, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir, cmd.Stdin = dir, input
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}
