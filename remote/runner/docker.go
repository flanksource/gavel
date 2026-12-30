package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

// dockerDriver runs a runner as a docker or podman container whose
// entrypoint is replaced with `sleep infinity`, so any image works.
type dockerDriver struct {
	name, binary, spec string
	cfg                verify.DockerRunner
}

func newDocker(name string, cfg verify.DockerRunner, spec string) *dockerDriver {
	binary := cfg.Binary
	if binary == "" {
		binary = "docker"
	}
	return &dockerDriver{name: name, binary: binary, spec: spec, cfg: cfg}
}

// dockerRunArgs are the `run` arguments that start the runner's container.
func dockerRunArgs(name string, cfg verify.DockerRunner, spec string) []string {
	args := []string{"run", "-d", "--name", ResourceName(name),
		"--label", LabelRunner + "=" + name, "--label", LabelSpec + "=" + spec}
	if cfg.Network != "" {
		args = append(args, "--network", cfg.Network)
	}
	for _, volume := range cfg.Volumes {
		args = append(args, "-v", volume)
	}
	return append(args, "--entrypoint", "sleep", cfg.Image, "infinity")
}

// dockerExecArgs are the `exec` arguments that run req in container, its env
// read from envFile ("" for none) so no value appears in the argv.
func dockerExecArgs(container string, req runnerapi.ExecRequest, envFile string) []string {
	args := []string{"exec", "-i"}
	if req.TTY {
		args = append(args, "-t")
	}
	if req.Dir != "" {
		args = append(args, "-w", req.Dir)
	}
	if envFile != "" {
		args = append(args, "--env-file", envFile)
	}
	return append(append(args, container), req.Argv...)
}

// writeEnvFile writes env as a 0600 docker --env-file and returns its path
// and its removal; no env writes nothing. --env-file takes one NAME=value per
// line, so a value holding a newline is refused.
func writeEnvFile(env map[string]string) (string, func(), error) {
	if len(env) == 0 {
		return "", func() {}, nil
	}
	var content strings.Builder
	for _, pair := range sortedEnv(env) {
		if strings.ContainsAny(pair, "\r\n") {
			name, _, _ := strings.Cut(pair, "=")
			return "", nil, fmt.Errorf("env %s holds a newline, which docker --env-file cannot carry", name)
		}
		content.WriteString(pair + "\n")
	}
	file, err := os.CreateTemp("", "gavel-runner-env-*")
	if err != nil {
		return "", nil, fmt.Errorf("create the docker env file: %w", err)
	}
	remove := func() { _ = os.Remove(file.Name()) }
	if _, err := file.WriteString(content.String()); err != nil {
		_ = file.Close()
		remove()
		return "", nil, fmt.Errorf("write %s: %w", file.Name(), err)
	}
	if err := file.Close(); err != nil {
		remove()
		return "", nil, fmt.Errorf("close %s: %w", file.Name(), err)
	}
	return file.Name(), remove, nil
}

func (d *dockerDriver) Name() string { return d.name }

func (d *dockerDriver) Status(ctx context.Context) (Status, error) {
	status := Status{Name: d.name, Runtime: d.binary, State: StateAbsent, Want: d.spec}
	ids, err := d.cli(ctx, "ps", "-a", "-q", "--filter", "label="+LabelRunner+"="+d.name)
	if err != nil || strings.TrimSpace(ids) == "" {
		return status, err
	}
	out, err := d.cli(ctx, "inspect", "--type", "container", "--format",
		`{{.State.Status}}|{{index .Config.Labels "`+LabelSpec+`"}}`, ResourceName(d.name))
	if err != nil {
		return status, err
	}
	state, spec, _ := strings.Cut(strings.TrimSpace(out), "|")
	status.Ref, status.Spec, status.State = ResourceName(d.name), spec, StateStopped
	if state == "running" {
		status.State = StateRunning
	}
	return status, nil
}

func (d *dockerDriver) Ensure(ctx context.Context) (Status, error) {
	if err := d.Start(ctx, StartOptions{}); err != nil {
		return Status{}, err
	}
	return d.Status(ctx)
}

func (d *dockerDriver) Start(ctx context.Context, opts StartOptions) error {
	status, err := d.Status(ctx)
	if err != nil {
		return err
	}
	if status.State != StateAbsent && opts.Recreate {
		if _, err := d.cli(ctx, "rm", "-f", ResourceName(d.name)); err != nil {
			return err
		}
		status.State = StateAbsent
	}
	switch {
	case status.State == StateAbsent:
		_, err = d.cli(ctx, dockerRunArgs(d.name, d.cfg, d.spec)...)
	case status.Stale():
		return staleError(status)
	case status.State == StateStopped:
		_, err = d.cli(ctx, "start", ResourceName(d.name))
	}
	return err
}

func (d *dockerDriver) Stop(ctx context.Context) error {
	status, err := d.Status(ctx)
	if err != nil || status.State != StateRunning {
		return err
	}
	_, err = d.cli(ctx, "stop", "-t", "1", ResourceName(d.name))
	return err
}

func (d *dockerDriver) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if len(req.Argv) == 0 {
		return 0, fmt.Errorf("remote runner %s: exec needs a command", d.name)
	}
	envFile, removeEnvFile, err := writeEnvFile(req.Env)
	if err != nil {
		return 0, fmt.Errorf("remote runner %s: %w", d.name, err)
	}
	defer removeEnvFile()
	cmd := exec.CommandContext(ctx, d.binary, dockerExecArgs(ResourceName(d.name), req, envFile)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = req.Stdin, req.Stdout, req.Stderr
	// A stdin that never reaches EOF (the worker's answer stream) must not
	// hold Wait open after the remote command exits.
	cmd.WaitDelay = 5 * time.Second
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && ctx.Err() == nil {
		return exitErr.ExitCode(), nil
	}
	if err != nil {
		return 0, d.unreachable(fmt.Errorf("remote runner %s: %s exec: %w", d.name, d.binary, err))
	}
	return 0, nil
}

// cli runs the container binary and returns its stdout; a failure carries
// its stderr.
func (d *dockerDriver) cli(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, d.binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", d.unreachable(fmt.Errorf("remote runner %s: %s %s: %w: %s", d.name, d.binary, args[0], err, strings.TrimSpace(stderr.String())))
	}
	return stdout.String(), nil
}

// unreachable marks a failure of the container binary gone, unless this
// machine has no such binary.
func (d *dockerDriver) unreachable(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return err
	}
	return gone(err)
}

// sortedEnv renders env as sorted NAME=value pairs.
func sortedEnv(env map[string]string) []string {
	pairs := make([]string, 0, len(env))
	for name, value := range env {
		pairs = append(pairs, name+"="+value)
	}
	slices.Sort(pairs)
	return pairs
}
