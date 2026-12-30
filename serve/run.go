package serve

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/slots"
)

// runFailed reports err as the session's error event and returns exit code 1.
func runFailed(events *json.Encoder, err error) int {
	logger.Infof("gavel session failed: %v", err)
	if encodeErr := events.Encode(job.Event{Event: job.EventError, Error: err.Error()}); encodeErr != nil {
		logger.Infof("gavel session: send error event: %v", encodeErr)
	}
	return 1
}

func removeRunDir(stderr io.Writer, dir string) {
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
		logger.Infof("gavel session: remove %s: %v", dir, err)
		fmt.Fprintf(stderr, "failed to remove %s: %v\n", dir, err)
		return
	}
	logger.Infof("gavel session: removed %s", dir)
}

// independentJobEnv drops the slot lease a runner may have inherited, so a
// job's gavel takes its own slots rather than running as a nested gavel.
func independentJobEnv(env []string) []string {
	return slices.DeleteFunc(env, func(entry string) bool {
		return strings.HasPrefix(entry, slots.HeldEnv+"=") || strings.HasPrefix(entry, slots.CountEnv+"=")
	})
}
