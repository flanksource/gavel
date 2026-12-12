package prepare

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func playwrightInstalled(ctx context.Context, step Step, env []string) (bool, error) {
	var log bytes.Buffer
	argv := append(slices.Clone(step.argv), "--dry-run")
	argv[0] = executable(argv[0], env)
	if err := runCommand(ctx, step.dir, argv, env, &log); err != nil {
		return false, fmt.Errorf("inspect Playwright browser revisions: %w: %s", err, strings.TrimSpace(log.String()))
	}
	return installedBrowserLocations(log.String())
}

func installedBrowserLocations(output string) (bool, error) {
	count := 0
	for line := range strings.Lines(output) {
		dir, ok := strings.CutPrefix(strings.TrimSpace(line), "Install location:")
		if !ok {
			continue
		}
		dir = strings.TrimSpace(dir)
		if !filepath.IsAbs(dir) {
			return false, nil
		}
		info, err := os.Stat(filepath.Join(dir, "INSTALLATION_COMPLETE"))
		if os.IsNotExist(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !info.Mode().IsRegular() {
			return false, nil
		}
		count++
	}
	return count > 0, nil
}
