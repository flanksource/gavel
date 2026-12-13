package linters

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/verify"
)

// Remote checkouts move between jobs. Keep their absolute paths out of Go build IDs.
func (o RunOptions) defaultTrimpath(ctx context.Context) error {
	// Go also reads flags persisted by go env -w when GOFLAGS is empty.
	var stdout, stderr strings.Builder
	cmd := processruntime.NewCommand(ctx, processruntime.Options{Env: o.Runtime.Env}, "go", "env", "GOFLAGS")
	cmd.Dir, cmd.Stdout, cmd.Stderr = o.WorkDir, &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go env GOFLAGS: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	flags := strings.TrimSpace(stdout.String())
	for flag := range strings.FieldsSeq(flags) {
		name, _, _ := strings.Cut(strings.Trim(flag, "'\""), "=")
		if name == "-trimpath" || name == "--trimpath" {
			return nil
		}
	}
	o.Runtime.Env["GOFLAGS"] = strings.TrimSpace("-trimpath " + flags)
	return nil
}

func (o RunOptions) resolveRuntime(name string) (RunOptions, error) {
	if o.runtimeResolved {
		return o, nil
	}
	workDir := o.WorkDir
	if workDir == "" {
		workDir = "."
	}
	if o.ConfigDir != "" {
		executionDir, err := filepath.Abs(workDir)
		if err != nil {
			return o, err
		}
		invocationDir, err := filepath.Abs(o.ConfigDir)
		if err != nil {
			return o, err
		}
		workDir = verify.RuntimeConfigDirectory(executionDir, invocationDir)
	}
	config, err := verify.LoadGavelConfig(workDir)
	if err != nil {
		return o, err
	}
	caller := o.Runtime
	if o.Timeout > 0 {
		value := o.Timeout.String()
		caller.Timeout = &value
	}
	runtime, args, err := config.RuntimeFor("lint", name, caller)
	if err != nil {
		return o, err
	}
	o.Runtime = runtime
	if runtime.Timeout != nil && *runtime.Timeout != "" {
		o.Timeout, err = time.ParseDuration(*runtime.Timeout)
		if err != nil {
			return o, err
		}
	}
	o.ExtraArgs = append(args, o.ExtraArgs...)
	o.runtimeResolved = true
	return o, nil
}

func (o RunOptions) CommandContext(ctx context.Context, name, binary string, args ...string) *processruntime.Command {
	resolved, err := o.resolveRuntime(name)
	if err != nil {
		return &processruntime.Command{ConfigError: fmt.Errorf("%s runtime: %w", name, err)}
	}
	if !o.runtimeResolved {
		args = append(args, resolved.ExtraArgs[:len(resolved.ExtraArgs)-len(o.ExtraArgs)]...)
	}
	if o.Executable != "" {
		binary = o.Executable
	}
	if resolved.TrimGoPaths {
		if err := resolved.defaultTrimpath(ctx); err != nil {
			return &processruntime.Command{ConfigError: err}
		}
	}
	command := processruntime.NewCommand(ctx, resolved.Runtime, binary, args...)
	command.Dir = o.WorkDir
	return command
}
