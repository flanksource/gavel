package serve

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
)

// offloadEnvDir holds, inside a bare repository, the environment each offload
// push carried: <id>.env.json, written by the post-receive hook.
const offloadEnvDir = "gavel-offload"

func offloadEnvPath(bareRepo, ref string) string {
	return filepath.Join(bareRepo, offloadEnvDir, strings.TrimPrefix(ref, remote.OffloadRefPrefix)+".env.json")
}

// readOffloadEnv is the KEY=VALUE environment the offload push of ref carried.
// It must hold exactly the job's names: a job that lists none needs no stored
// environment, and one that lists some fails without it.
func readOffloadEnv(bareRepo, ref string, names []string) ([]string, error) {
	data, err := os.ReadFile(offloadEnvPath(bareRepo, ref))
	switch {
	case errors.Is(err, fs.ErrNotExist) && len(names) == 0:
		return nil, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("job lists env %v but the push of %s carried no %s option (does the runner's git support push options?)",
			names, ref, strings.TrimSuffix(remote.EnvPushOption, "="))
	case err != nil:
		return nil, fmt.Errorf("read job env: %w", err)
	}
	return remote.DecodeEnv(data, names)
}

func deleteOffloadEnv(stderr io.Writer, bareRepo, ref string) {
	if err := os.Remove(offloadEnvPath(bareRepo, ref)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		logger.Infof("gavel-run: delete %s env: %v", ref, err)
		fmt.Fprintf(stderr, "failed to delete %s env: %v\n", ref, err)
	}
}
