// Package target launches, provisions and syncs the long-lived docker
// containers and kubernetes pods configured under remote.targets, and
// implements the targetapi contract fixtures run remote steps through.
package target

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
	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

// Labels every target container or pod carries.
const (
	LabelTarget = "gavel.dev/target"
	LabelSpec   = "gavel.dev/spec"
)

// Target states.
const (
	StateRunning = "running"
	StateStopped = "stopped"
	StateAbsent  = "absent"
)

// Status is a target's runtime state.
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

// Execer runs one command in a target. Its Dir empty is the runtime's own
// working directory.
type Execer interface {
	Exec(ctx context.Context, req targetapi.ExecRequest) (int, error)
}

// Driver launches and drives one target's container or pod.
type Driver interface {
	Execer
	Name() string
	// Ensure starts the target if absent and reuses it if running; a target
	// started from another spec is an error.
	Ensure(ctx context.Context) (Status, error)
	Start(ctx context.Context, opts StartOptions) error
	Stop(ctx context.Context) error
	Status(ctx context.Context) (Status, error)
}

// Options are the host-side dependencies of targets.
type Options struct {
	// WorkDir is the local workspace root: syncs start there and the gavel
	// checkout used to cross-build the target's binary is found from it.
	WorkDir string
	// Executable is the local gavel binary rsync and git run as the remote
	// shell (`<Executable> __target-rsh <target>`).
	Executable string
	// KubeClient resolves a kubernetes target's connection; required for
	// kubernetes targets.
	KubeClient KubeClientFunc
	// Binary chooses the gavel binary pushed to targets; the resolver sets
	// its WorkDir and Task.
	Binary provision.BinaryOptions
}

// Open returns the driver for the named target without touching it.
func Open(ctx context.Context, name string, cfg verify.RemoteTarget, opts Options) (Driver, error) {
	if err := verify.ValidateTargetName(name); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("remote target %s: %w", name, err)
	}
	spec, err := SpecHash(cfg)
	if err != nil {
		return nil, fmt.Errorf("remote target %s: %w", name, err)
	}
	if cfg.Docker != nil {
		return newDocker(name, *cfg.Docker, spec), nil
	}
	return newKubernetes(ctx, name, *cfg.Kubernetes, spec, opts.KubeClient)
}

// SpecHash identifies the runtime part of a target's config: a running
// container or pod labelled with another hash was started from another spec.
func SpecHash(cfg verify.RemoteTarget) (string, error) {
	data, err := json.Marshal(struct {
		Docker     *verify.DockerTarget     `json:"docker,omitempty"`
		Kubernetes *verify.KubernetesTarget `json:"kubernetes,omitempty"`
	}{cfg.Docker, cfg.Kubernetes})
	if err != nil {
		return "", fmt.Errorf("hash the target spec: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:16], nil
}

// ResourceName is the container or pod name of a target.
func ResourceName(name string) string { return "gavel-target-" + name }

func staleError(s Status) error {
	return fmt.Errorf("remote target %s runs spec %s but the config wants %s; run: gavel remote target start %s --recreate", s.Name, s.Spec, s.Want, s.Name)
}

// run runs argv in the target and returns its stdout; a non-zero exit is an
// error carrying its stderr.
func run(ctx context.Context, e Execer, argv []string, stdin io.Reader) (string, error) {
	var stdout, stderr bytes.Buffer
	code, err := e.Exec(ctx, targetapi.ExecRequest{Argv: argv, Stdin: stdin, Stdout: &stdout, Stderr: &stderr})
	if err != nil {
		return "", fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
	}
	if code != 0 {
		return "", fmt.Errorf("%s exited %d: %s", strings.Join(argv, " "), code, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// runScript runs a POSIX sh script in the target.
func runScript(ctx context.Context, e Execer, script string, stdin io.Reader) (string, error) {
	return run(ctx, e, []string{"sh", "-c", script}, stdin)
}
