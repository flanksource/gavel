// Measures the disk each sticky sandbox holds: what df reports used on its environment's root
// filesystem, while no run uses it.
package sandbox

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/commons/logger"
)

// diskUsedCommand prints the bytes used on the guest's root filesystem, in df's POSIX format, which
// GNU's and busybox's df both print. On gVisor the root filesystem is an overlay over the image, so
// it reports only what the environment wrote since it was created, 0 at first; /tmp is a tmpfs,
// which counts as memory. A runtime whose root filesystem holds the image would count the image too.
var diskUsedCommand = []string{"df", "-B1", "-P", "/"}

// diskUsedTimeout bounds measuring an environment's disk, which runs one df.
const diskUsedTimeout = time.Minute

// measureStorage records the disk sandbox's environment holds, what df reports used. A failed
// measurement keeps the last one, and is logged.
func (s *StickySandboxes) measureStorage(ctx context.Context, sandbox StickySandbox) {
	used, err := s.diskUsed(ctx, sandbox.Environment)
	if err != nil {
		if ctx.Err() == nil {
			logger.Warnf("measure the disk sticky sandbox %s (%s) of organization %s holds: %v", sandbox.Name, sandbox.ID, sandbox.OrgID, err)
		}
		return
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandboxes SET storage_bytes = ?, storage_measured_at = now() WHERE id = ?`,
		used, sandbox.ID).Error; err != nil {
		logger.Warnf("record the disk sticky sandbox %s (%s) holds: %v", sandbox.Name, sandbox.ID, err)
	}
}

// diskUsed is the bytes df reports used on environment's root filesystem.
func (s *StickySandboxes) diskUsed(ctx context.Context, environment string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, diskUsedTimeout)
	defer cancel()
	env, err := s.Client.Open(ctx, substrate.Environment{ID: environment})
	if err != nil {
		return 0, err
	}
	command := strings.Join(diskUsedCommand, " ")
	proc, err := env.Start(ctx, substrate.Process{Command: diskUsedCommand, Timeout: diskUsedTimeout})
	if err != nil {
		return 0, fmt.Errorf("run %s: %w", command, err)
	}
	output, err := io.ReadAll(proc.Output(ctx))
	if err != nil {
		return 0, fmt.Errorf("read what %s printed: %w", command, err)
	}
	code, err := proc.Wait(ctx)
	if err != nil {
		return 0, fmt.Errorf("wait for %s: %w", command, err)
	}
	printed := strings.TrimSpace(string(output))
	if code != 0 {
		return 0, fmt.Errorf("%s exited %d: %s", command, code, printed)
	}
	lines := strings.Split(printed, "\n")
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 3 {
		return 0, fmt.Errorf("%s printed %q, which ends in no filesystem line with its bytes used", command, printed)
	}
	used, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s printed %q, whose bytes used %q aren't a number", command, printed, fields[2])
	}
	return used, nil
}
