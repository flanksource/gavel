package gobuild

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	clickyExec "github.com/flanksource/clicky/exec"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/targetapi"
)

// Config is a `go` step's config.
type Config struct {
	Build    string            `json:"build"`
	Output   string            `json:"output"`
	Tags     []string          `json:"tags,omitempty"`
	Ldflags  string            `json:"ldflags,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
	Trimpath bool              `json:"trimpath,omitempty"`
}

// Validate fails a config that names no package, or no output inside the
// work dir.
func (c Config) Validate() error {
	switch {
	case c.Build == "":
		return fmt.Errorf("go step: build is required (the package to build)")
	case c.Output == "":
		return fmt.Errorf("go step: output is required (where the binary lands)")
	case filepath.IsAbs(c.Output) || !filepath.IsLocal(c.Output):
		return fmt.Errorf("go step: output %q must be a relative path inside the work dir", c.Output)
	}
	return nil
}

// Build is one go build: go run in Dir with Args over the step's environment
// and Env, writing the binary for Platform to Output.
type Build struct {
	Dir      string
	Args     []string
	Env      map[string]string
	Output   string
	Platform targetapi.Platform
}

// planBuild is cfg's build from the module root of workDir: for the host into
// workDir, or, with a target, cross-compiled for its platform (cgo off unless
// cfg.Env sets it) into workDir/.gavel/targets/<name>/bin.
func planBuild(cfg Config, root, workDir string, target targetapi.Target) (Build, error) {
	pkg, err := packageArg(cfg.Build, root, workDir)
	if err != nil {
		return Build{}, err
	}
	build := Build{Dir: root, Env: map[string]string{}, Output: filepath.Join(workDir, cfg.Output),
		Platform: targetapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}}
	if target != nil {
		build.Platform = target.Platform()
		build.Output = filepath.Join(workDir, ".gavel", "targets", target.Name(), "bin", cfg.Output)
		build.Env = map[string]string{"GOOS": build.Platform.OS, "GOARCH": build.Platform.Arch, "CGO_ENABLED": "0"}
	}
	maps.Copy(build.Env, cfg.Env)
	if goos, ok := build.Env["GOOS"]; ok {
		build.Platform.OS = goos
	}
	if goarch, ok := build.Env["GOARCH"]; ok {
		build.Platform.Arch = goarch
	}
	build.Args = []string{"build", "-o", build.Output}
	if len(cfg.Tags) > 0 {
		build.Args = append(build.Args, "-tags", strings.Join(cfg.Tags, ","))
	}
	if cfg.Ldflags != "" {
		build.Args = append(build.Args, "-ldflags", cfg.Ldflags)
	}
	if cfg.Trimpath {
		build.Args = append(build.Args, "-trimpath")
	}
	build.Args = append(build.Args, pkg)
	return build, nil
}

// packageArg is build as go sees it from root: a ./relative package is
// relative to workDir, an import path stays as it is.
func packageArg(build, root, workDir string) (string, error) {
	if !strings.HasPrefix(build, ".") {
		return build, nil
	}
	rel, err := filepath.Rel(root, filepath.Join(workDir, build))
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("go step: package %s is outside the module at %s", build, root)
	}
	return "./" + filepath.ToSlash(rel), nil
}

// moduleRoot is the nearest directory from dir up holding a go.mod.
func moduleRoot(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("go step: resolve work dir %s: %w", dir, err)
	}
	for current := abs; ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current, nil
		}
		if filepath.Dir(current) == current {
			return "", fmt.Errorf("go step: no go.mod in %s or any directory above it", abs)
		}
	}
}

// run runs the build, streaming go's output into the step's evidence.
func (b Build) run(ctx context.Context, step *fixtures.StepContext) error {
	step.SetCommand("go "+strings.Join(b.Args, " "), b.Dir)
	env := step.ChildEnv()
	maps.Copy(env, b.Env)
	result := clickyExec.NewExec("go", b.Args...).WithCwd(b.Dir).WithExactEnv(env).
		Stream(step.Stdout(), step.Stderr()).WithContext(ctx).Run().Result()
	if result.Error != nil {
		return fmt.Errorf("go step: go %s: %w", strings.Join(b.Args, " "), result.Error)
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("go step: go %s exited %d", strings.Join(b.Args, " "), result.ExitCode)
	}
	return nil
}

func fileSHA256(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", fmt.Errorf("go step: open built binary: %w", err)
	}
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return "", fmt.Errorf("go step: hash %s: %w", file, err)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
