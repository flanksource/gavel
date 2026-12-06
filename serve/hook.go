package serve

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
)

// writeHooks writes a bare repository's pre-receive and post-receive hooks:
// shims that exec `gavel ssh hook <phase>` (RunHook), which reads the pushed
// repository's own .gavel.yaml and the push's gavel.* options.
func writeHooks(bareRepo, gavelPath string) error {
	hooksDir := filepath.Join(bareRepo, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return err
	}
	for _, phase := range []string{HookPreReceive, HookPostReceive} {
		path := filepath.Join(hooksDir, phase)
		logger.V(2).Infof("Writing %s hook to %s", phase, path)
		if err := os.WriteFile(path, []byte(renderHookShim(gavelPath, phase)), 0o755); err != nil {
			return fmt.Errorf("write %s hook: %w", phase, err)
		}
	}
	return nil
}

func renderHookShim(gavelPath, phase string) string {
	return fmt.Sprintf("#!/bin/sh\nexec %s ssh hook %s\n", shellQuote(gavelPath), phase)
}
