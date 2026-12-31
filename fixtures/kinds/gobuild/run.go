package gobuild

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	clickyExec "github.com/flanksource/clicky/exec"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/runnerapi"
)

type runConfig struct {
	Run      string   `json:"run"`
	CWD      string   `json:"cwd,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Ldflags  string   `json:"ldflags,omitempty"`
	Trimpath bool     `json:"trimpath,omitempty"`
}

func (Kind) PrepareExecutable(ctx context.Context, step *fixtures.StepContext, runner runnerapi.Runner) (string, func(context.Context) error, error) {
	cfg, err := resolveRun(step)
	if err != nil {
		return "", nil, err
	}
	staging, err := os.MkdirTemp(step.TmpDir, "go-")
	if err != nil {
		return "", nil, fmt.Errorf("go step: stage executable: %w", err)
	}
	binary := filepath.Join(staging, "program")
	if err := cfg.stage(ctx, step, runner, binary); err != nil {
		return "", nil, err
	}
	if runner == nil {
		return binary, nil, nil
	}
	dir := path.Join(runner.SourceDir(), ".gavel", "go", filepath.Base(staging))
	cleanup := func(ctx context.Context) error {
		return runner.RemoveAll(ctx, dir)
	}
	target := path.Join(dir, "program")
	step.ReportPhase("Uploading executable")
	if err := runner.CopyFile(ctx, binary, target, 0o755); err != nil {
		return "", cleanup, fmt.Errorf("go step: transfer executable to %s: %w", runner.Name(), err)
	}
	return target, cleanup, nil
}

func resolveRun(step *fixtures.StepContext) (runConfig, error) {
	cfg := runConfig{CWD: step.WorkDir}
	data, err := step.RenderConfig("args", "env", "script")
	if err != nil {
		return cfg, fmt.Errorf("go step: render run configuration: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("go step: read run configuration: %w", err)
	}
	if cfg.Run == "" || strings.HasPrefix(cfg.Run, "-") {
		return cfg, fmt.Errorf("go step: run must name a Go package")
	}
	cfg.CWD, err = step.Expand(cfg.CWD)
	if err != nil {
		return cfg, fmt.Errorf("go step: cwd: %w", err)
	}
	if cfg.CWD == "" {
		return cfg, fmt.Errorf("go step: cwd resolved to an empty path")
	}
	if !filepath.IsAbs(cfg.CWD) {
		cfg.CWD = filepath.Join(step.WorkDir, cfg.CWD)
	}
	return cfg, nil
}

func (cfg runConfig) stage(ctx context.Context, step *fixtures.StepContext, runner runnerapi.Runner, binary string) error {
	// The Go tool calls cp with its temporary executable and the argument
	// after the package. The fixture worker supplies the program arguments.
	args := []string{"run", "-v", "-exec", "cp"}
	if len(cfg.Tags) > 0 {
		args = append(args, "-tags", strings.Join(cfg.Tags, ","))
	}
	if cfg.Ldflags != "" {
		args = append(args, "-ldflags", cfg.Ldflags)
	}
	if cfg.Trimpath {
		args = append(args, "-trimpath")
	}
	args = append(args, cfg.Run, binary)
	env := step.ChildEnv()
	if runner != nil {
		platform := runner.Platform()
		if platform.OS == "" || platform.Arch == "" {
			return fmt.Errorf("go step: runner %s has no target OS or architecture", runner.Name())
		}
		env["GOOS"], env["GOARCH"], env["CGO_ENABLED"] = platform.OS, platform.Arch, "0"
		step.ReportPhase("Building Go executable (" + platform.OS + "/" + platform.Arch + ")")
	}
	step.SetCommand("go "+strings.Join(args, " "), cfg.CWD)
	result := clickyExec.NewExec("go", args...).WithCwd(cfg.CWD).WithExactEnv(env).
		Stream(step.Stdout(), step.Stderr()).WithContext(ctx).WithProcessGroup().Run().Result()
	if result.Error != nil {
		return fmt.Errorf("go run %s: %w", cfg.Run, result.Error)
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("go run %s exited %d", cfg.Run, result.ExitCode)
	}
	return nil
}
