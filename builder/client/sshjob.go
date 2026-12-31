package client

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
)

const (
	// dialReady is the byte `gavel __dial` writes once it is connected.
	dialReady = 0x06
	// maxEnded is how many jobs over SSH can still be followed after their end.
	maxEnded = 32
)

var (
	errCanceled = errors.New("canceled by its owner")
	errReleased = errors.New("the workspace was released")
	errUnnamed  = errors.New("the builder did not name the job")
	errUnready  = errors.New("the builder's gavel did not say that it is connected")
)

// sshJob is a job that lives as long as the session it runs in.
type sshJob struct {
	client      *sshClient
	workspace   string
	inWorkspace bool
	cancel      context.CancelCauseFunc
	input       *workspace.Input
	log         *jobLog
	// opened closes when the job has its ID, and done when it has ended.
	opened, done chan struct{}
	// life ends the connections to its web servers.
	life context.Context
	// err is why the job never had an ID. It is set before done closes.
	err error

	mu         sync.Mutex
	info       Job
	transports map[int]*http.Transport
}

func (c *sshClient) StartJob(ctx context.Context, req CreateJob) (Job, error) {
	req, err := req.ready()
	if err != nil {
		return Job{}, err
	}
	if len(req.Argv) == 0 || req.InWorkspace && req.Queue {
		return Job{}, invalid("want a command, and queue only without inWorkspace")
	}
	run, job, dir, err := c.admit(req)
	if err != nil {
		return Job{}, err
	}
	go job.run(run, workspace.Request{Op: "exec", Dir: dir, Repo: req.Repo, Argv: req.Argv, Env: req.Env,
		Fork: !req.InWorkspace, NoWait: !req.InWorkspace && !req.Queue})
	select {
	case <-job.opened:
		return job.state(), nil
	case <-job.done:
		return Job{}, job.err
	case <-ctx.Done():
		// Nobody would learn the job's ID.
		job.cancel(errCanceled)
		return Job{}, ctx.Err()
	}
}

// admit checks what the API checks before it asks the broker.
func (c *sshClient) admit(req CreateJob) (context.Context, *sshJob, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	in, ok := c.workspaces[req.Workspace]
	if !ok || in.Repo != req.Repo {
		return nil, nil, "", gone(fmt.Sprintf("workspace %.80q is gone, or another connection made it", req.Workspace))
	}
	for _, other := range c.all() {
		if other.workspace == in.ID && (other.inWorkspace || req.InWorkspace) && !other.ended() {
			return nil, nil, "", Failure{Code: CodeConflict, Message: fmt.Sprintf("a command in workspace %s itself runs alone, and another one has not ended yet", in.ID)}
		}
	}
	ctx, cancel := context.WithCancelCause(c.life)
	job := &sshJob{client: c, workspace: in.ID, inWorkspace: req.InWorkspace, cancel: cancel, input: workspace.NewInput(req.Stdin, nil), log: newJobLog(logLimit),
		opened: make(chan struct{}), done: make(chan struct{}), life: ctx,
		info: Job{Repo: in.Repo, Workspace: in.ID, SHA: in.SHA, Command: req.CommandLine(), Description: req.Describe(), State: StateQueued, Created: time.Now().UTC()}}
	c.unnamed[job] = struct{}{}
	return ctx, job, in.Dir, nil
}

// all needs c.mu.
func (c *sshClient) all() []*sshJob {
	var jobs []*sshJob
	for _, job := range c.jobs {
		jobs = append(jobs, job)
	}
	for job := range c.unnamed {
		jobs = append(jobs, job)
	}
	return jobs
}

func (c *sshClient) of(match func(*sshJob) bool) []*sshJob {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.DeleteFunc(c.all(), func(job *sshJob) bool { return !match(job) })
}

func (c *sshClient) job(id string) (*sshJob, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if job := c.jobs[id]; job != nil {
		return job, nil
	}
	return nil, gone(fmt.Sprintf("job %.80q is unknown: over SSH only the connection that started a job knows it", id))
}

// Jobs lists those of this connection, which are all that can still run over SSH.
func (c *sshClient) Jobs(_ context.Context, repo string) ([]Job, error) {
	jobs := []Job{}
	for _, job := range c.of(func(job *sshJob) bool { return job.named() }) {
		if state := job.state(); state.Repo == repo {
			jobs = append(jobs, state)
		}
	}
	slices.SortFunc(jobs, func(a, b Job) int { return cmp.Or(a.Created.Compare(b.Created), strings.Compare(a.ID, b.ID)) })
	return jobs, nil
}

// Follow reads what the connection already received. It cannot outlive that connection, and neither can the job.
func (c *sshClient) Follow(ctx context.Context, id string, after int64, emit func(Event) error) (Job, error) {
	job, err := c.job(id)
	if err != nil {
		return Job{}, err
	}
	f := &follower{after: after, emit: emit}
	for {
		events, more, ended, err := job.log.after(f.after)
		for _, event := range events {
			if err := f.deliver(event); err != nil {
				return Job{}, err
			}
			if f.final != nil {
				return *f.final, nil
			}
		}
		if len(events) > 0 {
			continue
		}
		if err != nil {
			return Job{}, err
		}
		if ended {
			// The caller already has the last event.
			return job.state(), nil
		}
		select {
		case <-ctx.Done():
			return Job{}, ctx.Err()
		case <-more:
		}
	}
}

func (c *sshClient) Shutdown(_ context.Context, id string, last []byte) error {
	job, err := c.job(id)
	if err != nil {
		return err
	}
	line, err := lastLine(last)
	if err != nil {
		return err
	}
	if !job.input.Finish(line) && !job.ended() {
		return Failure{Code: CodeConflict, Message: fmt.Sprintf("the input of job %s has already ended", id)}
	}
	return nil
}

func (c *sshClient) Cancel(ctx context.Context, id string) error {
	job, err := c.job(id)
	if err != nil {
		return err
	}
	job.cancel(errCanceled)
	return job.wait(ctx)
}

func (j *sshJob) state() Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.info
}

func (j *sshJob) named() bool {
	select {
	case <-j.opened:
		return true
	default:
		return false
	}
}

func (j *sshJob) ended() bool {
	select {
	case <-j.done:
		return true
	default:
		return false
	}
}

func (j *sshJob) wait(ctx context.Context) error {
	select {
	case <-j.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (j *sshJob) run(ctx context.Context, req workspace.Request) {
	stdout := &lineWriter{emit: func(line []byte) { j.log.append(EventStdout, line) }}
	stderr := &lineWriter{emit: func(line []byte) { j.log.append(EventStderr, line) }}
	first := StateQueued
	if req.NoWait {
		// The broker refuses it without a slot, and only then names it.
		first = StatePreparing
	}
	code, err := j.client.do(ctx, req, workspace.Streams{Stdin: j.input, Stdout: stdout, Stderr: stderr,
		OnJob: func(id string) { j.register(id, first) }, OnState: j.advance, OnQueue: j.queued})
	stdout.flush()
	stderr.flush()
	j.finish(context.Cause(ctx), code, err)
}

// register gives the job its ID, and with it a place among those of the connection.
func (j *sshJob) register(id, state string) {
	if j.named() {
		j.cancel(Failure{Code: CodeInternal, Message: fmt.Sprintf("the builder named job %.80q again", j.info.ID)})
		return
	}
	j.mu.Lock()
	j.info.ID, j.info.State = id, state
	j.mu.Unlock()
	j.record(EventState)
	j.client.mu.Lock()
	delete(j.client.unnamed, j)
	j.client.jobs[id] = j
	j.client.mu.Unlock()
	close(j.opened)
}

func (j *sshJob) record(event string) {
	data, err := json.Marshal(j.state())
	if err != nil {
		panic(fmt.Sprintf("encode the state of a job: %v", err))
	}
	j.log.append(event, data)
}

// queued notes the job's place in line.
func (j *sshJob) queued(place workspace.Queue) {
	if place.Over {
		return // its next state says so
	}
	j.mu.Lock()
	j.info.Queue = &place
	j.mu.Unlock()
	j.record(EventState)
}

// advance moves the job on to a workspace.Frame's State.
func (j *sshJob) advance(state string) {
	j.mu.Lock()
	previous, now := j.info.State, time.Now().UTC()
	switch state {
	case workspace.StatePreparing:
		j.info.State = StatePreparing
	case workspace.StateRunning:
		j.info.State, j.info.Started = StateRunning, &now
	default:
		j.cancel(Failure{Code: CodeInternal, Message: fmt.Sprintf("the builder reported an unknown state %.80q of job %s", state, j.info.ID)})
	}
	j.info.Queue = nil
	changed := j.info.State != previous
	j.mu.Unlock()
	if changed {
		j.record(EventState)
	}
}

func (j *sshJob) finish(cause error, code int, err error) {
	j.input.Discard()
	j.cancel(nil)
	defer close(j.done)
	if errors.Is(err, context.Canceled) {
		err = cause
	}
	if !j.named() {
		j.err = cmp.Or(err, errUnnamed)
		j.client.mu.Lock()
		delete(j.client.unnamed, j)
		j.client.mu.Unlock()
		return
	}
	now := time.Now().UTC()
	j.mu.Lock()
	j.info.Finished, j.info.Queue = &now, nil
	j.info.State, j.info.Reason, j.info.ExitCode = outcome(cause, code, err)
	if j.info.State == StateFailed && j.info.ExitCode == nil {
		j.info.FailureCode = CodeOf(err)
	}
	interrupted := j.info.State == StateInterrupted
	for _, transport := range j.transports {
		transport.CloseIdleConnections()
	}
	j.mu.Unlock()
	if interrupted {
		j.log.end(fmt.Errorf("%w: job %s ended with its SSH connection, and only a job over the builder's API can be followed again", ErrUnreachable, j.info.ID))
		return
	}
	j.record(EventDone)
	j.log.end(nil)
	j.client.forget()
}

// forget drops the oldest jobs that have ended, whose output would otherwise fill the memory of a long run.
func (c *sshClient) forget() {
	ended := c.of(func(job *sshJob) bool { return job.named() && job.state().Done() })
	if len(ended) <= maxEnded {
		return
	}
	oldest := slices.MinFunc(ended, func(a, b *sshJob) int { return a.state().Finished.Compare(*b.state().Finished) })
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.jobs, oldest.state().ID)
}

// outcome is a job's final state, in the words of the API.
func outcome(cause error, code int, err error) (state, reason string, exit *int) {
	switch {
	case errors.Is(cause, errCanceled):
		return StateCanceled, "Canceled by its owner", nil
	case errors.Is(cause, errReleased):
		return StateStopped, "Stopped, because " + cause.Error(), nil
	case err == nil && code == 0:
		return StateSuccess, "", &code
	case err == nil:
		return StateFailed, fmt.Sprintf("Exited with status %d", code), &code
	case errors.Is(err, workspace.ErrTimeout):
		return StateTimedOut, "Stopped at the time limit of a job", nil
	case errors.Is(err, workspace.ErrGone):
		return StateStopped, "Stopped, because the workspace is gone", nil
	case errors.Is(err, ErrUnreachable):
		return StateInterrupted, "Interrupted, because the SSH connection was lost", nil
	}
	return StateFailed, "Refused or stopped: " + err.Error(), nil
}

// dialer reaches a port of the builder's loopback interface from the running job.
func (j *sshJob) dialer(port int) (*http.Transport, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.info.State != StateRunning {
		return nil, Failure{Code: CodeConflict, Message: fmt.Sprintf("job %s is %s, so it has no web server", j.info.ID, j.info.State)}
	}
	if j.transports[port] == nil {
		if j.transports == nil {
			j.transports = map[int]*http.Transport{}
		}
		id := j.info.ID
		if j.inWorkspace {
			id = j.workspace
		}
		req := workspace.Request{Op: "exec", Repo: j.info.Repo, ID: id, Argv: []string{"gavel", "__dial", loopback(port)}}
		j.transports[port] = &http.Transport{MaxConnsPerHost: 16, MaxIdleConnsPerHost: 4, IdleConnTimeout: time.Minute, DisableCompression: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { return j.dial(ctx, req) }}
	}
	return j.transports[port], nil
}

func loopback(port int) string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) }

// dial runs req, a `gavel __dial`, until the connection closes or the job ends. ctx only bounds the opening.
func (j *sshJob) dial(ctx context.Context, req workspace.Request) (net.Conn, error) {
	local, remote := net.Pipe()
	life, stop := context.WithCancel(j.life)
	stderr := &cappedBuffer{}
	exited := make(chan error, 1)
	go func() {
		defer stop()
		code, err := j.client.do(life, req, workspace.Streams{Stdin: remote, Stdout: remote, Stderr: stderr})
		if err == nil && code != 0 {
			err = fmt.Errorf("status %d: %s", code, stderr)
		}
		exited <- errors.Join(err, remote.Close())
	}()
	abandon := context.AfterFunc(ctx, stop)
	defer abandon()
	timeout := time.AfterFunc(2*dialTimeout, stop)
	defer timeout.Stop()
	ready := make([]byte, 1)
	if _, err := io.ReadFull(local, ready); err != nil || ready[0] != dialReady {
		stop()
		return nil, errors.Join(j.unreachable(req.Argv[2], cmp.Or(<-exited, err, errUnready)), local.Close())
	}
	return dialedConn{local, stop}, nil
}

// unreachable is why nothing answered. The broker denies access to a port that is not the job's.
func (j *sshJob) unreachable(address string, err error) error {
	if errors.Is(err, ErrUnreachable) || errors.Is(err, workspace.ErrGone) || errors.Is(err, workspace.ErrInvalid) {
		return err
	}
	return Failure{Code: CodeUnreachable, Message: fmt.Sprintf("job %s does not answer on %s: %v", j.state().ID, address, err)}
}

type dialedConn struct {
	net.Conn
	stop context.CancelFunc
}

func (c dialedConn) Close() error {
	defer c.stop()
	return c.Conn.Close()
}
