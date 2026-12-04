package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"

	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
)

// DoctorOptions is one `gavel doctor` run on a named runner.
type DoctorOptions struct {
	Runner        verify.RemoteRunner
	Name          string // runner name, for messages
	ClientVersion string
	GitRoot       string
	// Job's SHA is set by the caller; an empty Ref gets a fresh offload ref.
	// Job.EnvNames is derived from Env.
	Job DoctorJob
	// Env is RunOptions.Env.
	Env map[string]string
	// Stderr receives the remote doctor's log, and its prepare output under Fix.
	Stderr  io.Writer
	OnPhase func(phase Phase)
}

// Doctor handshakes with the runner, pushes the job's commit and runs
// `gavel doctor` on it through `gavel-doctor`, returning the report JSON and
// the doctor's exit code, which is non-zero while the report has problems.
func Doctor(ctx context.Context, opts DoctorOptions) (json.RawMessage, int, error) {
	run := RunOptions{Runner: opts.Runner, Name: opts.Name, ClientVersion: opts.ClientVersion, GitRoot: opts.GitRoot,
		Job: Job{SHA: opts.Job.SHA, Ref: opts.Job.Ref}, Env: opts.Env, Stderr: opts.Stderr, OnPhase: opts.OnPhase}
	if run.Stderr == nil || run.ClientVersion == "" {
		return nil, 0, fmt.Errorf("runner %s: DoctorOptions.Stderr and ClientVersion are required", opts.Name)
	}
	endpoint, err := parseEndpoint(opts.Runner)
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	if run.Job.Ref == "" {
		id, err := randomHex(12)
		if err != nil {
			return nil, 0, err
		}
		run.Job.Ref = OffloadRefPrefix + id
	}
	opts.Job.Ref, opts.Job.Protocol = run.Job.Ref, ProtocolVersion
	if opts.Job.EnvNames, err = envNames(opts.Env); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	if err := opts.Job.Validate(); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	run.phase(PhaseConnect, net.JoinHostPort(endpoint.host, strconv.Itoa(endpoint.port)))
	client, err := dial(ctx, opts.Runner, endpoint)
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { client.Close() })
	defer stop()
	if err := checkRunner(client, run); err != nil {
		return nil, 0, err
	}
	run.phase(PhasePush, "")
	if err := pushOffloadRef(ctx, run); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	run.phase(PhaseRunning, "")
	report, exitCode, err := doctorSession(client, endpoint, opts)
	if err != nil {
		return nil, exitCode, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	return report, exitCode, nil
}

// doctorSession runs `gavel-doctor <repo>`, sends the job and reads its one event.
func doctorSession(client *ssh.Client, endpoint runnerEndpoint, opts DoctorOptions) (json.RawMessage, int, error) {
	session, err := client.NewSession()
	if err != nil {
		return nil, 0, fmt.Errorf("open session: %w", err)
	}
	defer session.Close()
	stdin, err := session.StdinPipe()
	if err != nil {
		return nil, 0, err
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, 0, err
	}
	session.Stderr = opts.Stderr
	if err := session.Start(DoctorCommand + " " + endpoint.repo); err != nil {
		return nil, 0, fmt.Errorf("start %s: %w", DoctorCommand, err)
	}
	// A runner that refuses the session closes stdin early; its reason is on
	// stderr and its exit code below, so a send error only adds detail.
	sendErr := errors.Join(json.NewEncoder(stdin).Encode(opts.Job), stdin.Close())
	report, eventsErr := readDoctorEvents(stdout)
	exitCode, waitErr := exitStatus(session.Wait())
	switch {
	case eventsErr != nil:
		return nil, exitCode, eventsErr
	case waitErr != nil:
		return nil, exitCode, waitErr
	case report == nil:
		return nil, exitCode, fmt.Errorf("%s exited %d without a report (send job: %v); a runner older than this client needs: gavel remote update %s",
			DoctorCommand, exitCode, sendErr, opts.Name)
	}
	return report, exitCode, nil
}

// readDoctorEvents decodes the events until stdout closes: the report, or the runner's error.
func readDoctorEvents(stdout io.Reader) (json.RawMessage, error) {
	decoder := json.NewDecoder(stdout)
	var report json.RawMessage
	for {
		var event Event
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			return report, nil
		} else if err != nil {
			return nil, fmt.Errorf("read %s events: %w", DoctorCommand, err)
		}
		switch event.Event {
		case EventDoctor:
			report = event.Report
		case EventError:
			return nil, errors.New(event.Error)
		default:
			return nil, fmt.Errorf("unknown %s event %q", DoctorCommand, event.Event)
		}
	}
}
