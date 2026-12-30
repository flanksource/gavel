// Package runner launches, provisions and syncs the docker and kubernetes
// runners configured under remote.runners, and implements the runnerapi
// contract fixtures run remote steps through.
package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

// Labels every runner container or pod carries.
const (
	LabelRunner = "gavel.dev/runner"
	LabelSpec   = "gavel.dev/spec"
)

// Runner states.
const (
	StateRunning = "running"
	StateStopped = "stopped"
	StateAbsent  = "absent"
)

// Status is a runner's runtime state.
type Status struct {
	Name    string `json:"name"`
	Runtime string `json:"runtime"`
	State   string `json:"state"`
	Ref     string `json:"ref,omitempty"`
	// Spec is the spec-hash label of the running container or pod; Want is
	// the hash of the configured spec.
	Spec string `json:"spec,omitempty"`
	Want string `json:"want,omitempty"`
}

// Stale reports whether the running container or pod was started from a
// different spec than the configured one.
func (s Status) Stale() bool { return s.State != StateAbsent && s.Spec != s.Want }

// StartOptions tunes Start.
type StartOptions struct {
	// Recreate removes an existing container or pod first.
	Recreate bool
}

// Execer runs one command in a runner. Its Dir empty is the runtime's own
// working directory.
type Execer interface {
	Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error)
}

// Driver launches and drives one runner's container or pod.
type Driver interface {
	Execer
	Name() string
	// Ensure starts the runner if absent and reuses it if running; a runner
	// started from another spec is an error.
	Ensure(ctx context.Context) (Status, error)
	Start(ctx context.Context, opts StartOptions) error
	Stop(ctx context.Context) error
	Status(ctx context.Context) (Status, error)
}

// Options are the host-side dependencies of runners.
type Options struct {
	// WorkDir is the local workspace root: syncs start there and the gavel
	// checkout used to cross-build the runner's binary is found from it.
	WorkDir string
	// ConfigDir is the directory where runner configuration was loaded.
	ConfigDir string
	// Executable is the local gavel binary rsync and git run as the remote
	// shell (`<Executable> __remote-rsh <config-dir> <runner>`).
	Executable string
	// KubeClient resolves a kubernetes runner's connection; required for
	// kubernetes runners.
	KubeClient KubeClientFunc
	// Binary chooses the gavel binary pushed to runners; the resolver sets
	// its WorkDir and Task.
	Binary provision.BinaryOptions
	// Workspace names the stable workspace WorkDir syncs to (--workspace);
	// empty derives it from the current branch (ResolveWorkspaceKey).
	Workspace string
	// Reload, when set, re-reads the runner config before each resolution:
	// a runner reconfigured since (gavel remote add --force) is resolved
	// again from its new config rather than its cached resolution.
	Reload func() (verify.RemoteConfig, error)
}

// Open returns the driver for the named runner without touching it.
func Open(ctx context.Context, name string, cfg verify.RemoteRunner, opts Options) (Driver, error) {
	if err := verify.ValidateRunnerName(name); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", name, err)
	}
	spec, err := SpecHash(cfg)
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", name, err)
	}
	switch cfg.Kind() {
	case verify.RunnerProxy:
		return nil, fmt.Errorf("proxy runner %s is managed by the hosted workspace service", name)
	case verify.RunnerHTTPS:
		return nil, fmt.Errorf("remote runner %s is https: it runs gavel test/lint only, not fixture steps", name)
	case verify.RunnerSSH:
		return newSSH(name, *cfg.SSH, opts.Binary.LocalVersion)
	case verify.RunnerDocker:
		return newDocker(name, *cfg.Docker, spec), nil
	}
	return newKubernetes(ctx, name, *cfg.Kubernetes, spec, opts.KubeClient)
}

// SpecHash identifies the runtime part of a runner's config: a running
// container or pod labelled with another hash was started from another spec.
func SpecHash(cfg verify.RemoteRunner) (string, error) {
	kubernetes := cfg.Kubernetes
	if kubernetes != nil {
		effective := *kubernetes
		effective.Resources = kubernetes.EffectiveResources()
		kubernetes = &effective
	}
	data, err := json.Marshal(struct {
		Docker     *verify.DockerRunner     `json:"docker,omitempty"`
		Kubernetes *verify.KubernetesRunner `json:"kubernetes,omitempty"`
	}{cfg.Docker, kubernetes})
	if err != nil {
		return "", fmt.Errorf("hash the runner spec: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:16], nil
}

// ResourceName is the container or pod name of a runner.
func ResourceName(name string) string { return "gavel-runner-" + name }

func staleError(s Status) error {
	return fmt.Errorf("remote runner %s runs spec %s but the config wants %s; run: gavel remote start %s --recreate", s.Name, s.Spec, s.Want, s.Name)
}

// run runs argv in the runner and returns its stdout; a non-zero exit is an
// error carrying its stderr.
func run(ctx context.Context, e Execer, argv []string, stdin io.Reader) (string, error) {
	return runRequest(ctx, e, runnerapi.ExecRequest{Argv: argv, Stdin: stdin})
}

// runRequest is run for a req that also sets an environment or directory.
func runRequest(ctx context.Context, e Execer, req runnerapi.ExecRequest) (string, error) {
	var stdout, stderr bytes.Buffer
	req.Stdout, req.Stderr = &stdout, &stderr
	code, err := e.Exec(ctx, req)
	if err != nil {
		return "", fmt.Errorf("%s: %w", strings.Join(req.Argv, " "), err)
	}
	if code != 0 {
		return "", fmt.Errorf("%s exited %d: %s", strings.Join(req.Argv, " "), code, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// runScript runs a POSIX sh script in the runner.
func runScript(ctx context.Context, e Execer, script string, stdin io.Reader) (string, error) {
	return run(ctx, e, []string{"sh", "-c", script}, stdin)
}
