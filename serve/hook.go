package serve

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
)

// writeHooks writes a bare repository's pre-receive and post-receive hooks:
// shims that exec `gavel ssh hook <phase>` (RunHook), which reads the push's
// gavel.* options and the server's push config, else the pushed repository's
// own .gavel.yaml.
func writeHooks(bareRepo string, shim HookShim) error {
	hooksDir := filepath.Join(bareRepo, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return err
	}
	for _, phase := range []string{HookPreReceive, HookPostReceive} {
		path := filepath.Join(hooksDir, phase)
		logger.V(2).Infof("Writing %s hook to %s", phase, path)
		if err := os.WriteFile(path, []byte(renderHookShim(shim, phase)), 0o755); err != nil {
			return fmt.Errorf("write %s hook: %w", phase, err)
		}
	}
	return nil
}

func renderHookShim(shim HookShim, phase string) string {
	command := fmt.Sprintf("exec %s ssh hook %s", shellQuote(shim.GavelPath), phase)
	if shim.PushConfig != "" {
		command += " --push-config " + shellQuote(shim.PushConfig)
	}
	return "#!/bin/sh\n" + command + "\n"
}
