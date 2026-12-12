package target

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/utils"
)

// podEnvDir is where a pod exec's env file is written.
const podEnvDir = "/tmp"

// execFunc adapts a function to Execer.
type execFunc func(ctx context.Context, req targetapi.ExecRequest) (int, error)

func (f execFunc) Exec(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	return f(ctx, req)
}

// execWithEnvFile runs req through raw, which takes neither env nor a working
// directory. req's env is first written over stdin to a 0600 file in envDir
// on the target, then the sh that runs argv sources and removes it, so no
// value travels in an exec argv.
func execWithEnvFile(ctx context.Context, raw Execer, req targetapi.ExecRequest, envDir string) (int, error) {
	envFile := ""
	if len(req.Env) > 0 {
		var err error
		if envFile, err = writeRemoteEnv(ctx, raw, req.Env, envDir); err != nil {
			return 0, err
		}
	}
	req.Argv, req.Env, req.Dir = wrapExec(req.Argv, req.Dir, envFile), nil, ""
	code, err := raw.Exec(ctx, req)
	if err != nil && envFile != "" {
		_, cleanupErr := run(ctx, raw, []string{"rm", "-f", "--", envFile}, nil)
		return code, errors.Join(err, cleanupErr)
	}
	return code, err
}

// writeRemoteEnv writes env as sh exports to a new 0600 file in dir on the
// target, refusing to follow an existing file there.
func writeRemoteEnv(ctx context.Context, e Execer, env map[string]string, dir string) (string, error) {
	script, err := envScript(env)
	if err != nil {
		return "", err
	}
	suffix := make([]byte, 12)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("name the env file: %w", err)
	}
	file := path.Join(dir, "gavel-env-"+hex.EncodeToString(suffix))
	if _, err := runScript(ctx, e, "umask 077 && set -C && cat > "+utils.ShellQuote(file), strings.NewReader(script)); err != nil {
		return "", fmt.Errorf("write the env file: %w", err)
	}
	return file, nil
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// envScript is env as sorted sh export lines.
func envScript(env map[string]string) (string, error) {
	var script strings.Builder
	for _, name := range slices.Sorted(maps.Keys(env)) {
		if !envName.MatchString(name) {
			return "", fmt.Errorf("env name %q: must match %s", name, envName)
		}
		script.WriteString("export " + name + "=" + utils.ShellQuote(env[name]) + "\n")
	}
	return script.String(), nil
}

// wrapExec is argv, run through sh when it needs a directory or an env file.
func wrapExec(argv []string, dir, envFile string) []string {
	if dir == "" && envFile == "" {
		return argv
	}
	script := ""
	if envFile != "" {
		script = "__gavel_env=" + utils.ShellQuote(envFile) + `; trap 'rm -f -- "$__gavel_env"' EXIT; . "$__gavel_env" && rm -f -- "$__gavel_env" && `
	}
	if dir != "" {
		script += "cd " + utils.ShellQuote(dir) + " && "
	}
	return []string{"sh", "-c", script + "exec " + utils.ShellJoin(argv)}
}
