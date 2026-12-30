package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/remote/job"
	"github.com/gliderlabs/ssh"
)

type proxyJobKey struct {
	fingerprint, repo, id string
}

type proxyJobResult struct {
	mu      sync.Mutex
	success bool
	expires time.Time
}

// acquireJob asks gavel-proxy for a job workspace and returns its id and src.
func (p *runnerProxy) acquireJob(sess ssh.Session, req proxyRequest) (id, src string, err error) {
	req.Op = "job"
	var acquired bytes.Buffer
	code, err := p.call(sess.Context(), req, proxyStreams{stdout: &acquired, stderr: sess.Stderr()})
	if err != nil {
		return "", "", err
	}
	if code != 0 {
		return "", "", fmt.Errorf("proxy job workspace request exited %d", code)
	}
	id, src, ok := strings.Cut(strings.TrimSpace(acquired.String()), "\t")
	location, err := proxyLocationFor(src)
	if !ok || err != nil || location.kind != jobsDir || location.repo != req.Repo || location.id != id || location.root != src {
		return "", "", fmt.Errorf("invalid proxy job workspace %q", acquired.String())
	}
	return id, src, nil
}

// releaseJob releases a job workspace, which its client may already have left.
func (p *runnerProxy) releaseJob(sess ssh.Session, req proxyRequest) error {
	req.Op = "release"
	ctx, cancel := context.WithTimeout(context.WithoutCancel(sess.Context()), time.Minute)
	defer cancel()
	code, err := p.call(ctx, req, proxyStreams{stdout: io.Discard, stderr: sess.Stderr()})
	if err == nil && code != 0 {
		err = fmt.Errorf("exited %d", code)
	}
	if err != nil {
		return fmt.Errorf("release proxy job workspace %s: %w", req.ID, err)
	}
	return nil
}

// handleLease serves the lease verb with a job workspace, released when the
// client closes its stdin or goes away: gavel-proxy manages its own
// workspaces and has no lease operation.
func (p *runnerProxy) handleLease(sess ssh.Session, req proxyRequest, in io.Reader) int {
	id, src, err := p.acquireJob(sess, req)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	_, printErr := fmt.Fprintln(sess, src)
	if printErr == nil {
		// A dropped connection ends this too; either way the lease is over.
		_, _ = io.Copy(io.Discard, in)
	}
	err = p.releaseJob(sess, proxyRequest{Fingerprint: req.Fingerprint, Repo: req.Repo, ID: id,
		Success: p.releasedJobSucceeded(proxyJobKey{fingerprint: req.Fingerprint, repo: req.Repo, id: id})})
	if err = errors.Join(printErr, err); err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	return 0
}

func (p *runnerProxy) handleJobExec(sess ssh.Session, req proxyRequest, in io.Reader, key proxyJobKey) {
	p.jobs.Delete(key)
	if !slices.Equal(req.Argv, []string{"gavel", "__run-job", "--stdio"}) {
		_ = sess.Exit(p.sessionCall(sess, req, in))
		return
	}
	now := time.Now()
	p.jobs.Range(func(key, value any) bool {
		if now.After(value.(*proxyJobResult).expires) {
			p.jobs.CompareAndDelete(key, value)
		}
		return true
	})
	result := &proxyJobResult{expires: now.Add(workspaceJobLifetime)}
	p.jobs.Store(key, result)
	var input proxyJobInput
	code := p.sessionCall(sess, req, io.TeeReader(in, &input))
	if code != 0 || !input.shutdown.Load() {
		p.jobs.CompareAndDelete(key, result)
		_ = sess.Exit(code)
		return
	}
	// Hold the outcome while the SSH exit status is sent: the client's release
	// may arrive on a different SSH connection as soon as it sees the exit.
	result.mu.Lock()
	defer result.mu.Unlock()
	result.success = sess.Exit(code) == nil
}

func (p *runnerProxy) releasedJobSucceeded(key proxyJobKey) bool {
	value, ok := p.jobs.LoadAndDelete(key)
	if !ok {
		return false
	}
	result := value.(*proxyJobResult)
	result.mu.Lock()
	defer result.mu.Unlock()
	return result.success && time.Now().Before(result.expires)
}

// proxyJobInput observes the client's explicit result acknowledgment without
// buffering the job payload. EOF can end __run-job without that acknowledgment.
type proxyJobInput struct {
	jobLine     bool
	readingDone bool
	commandLine []byte
	shutdown    atomic.Bool
}

func (s *proxyJobInput) Write(data []byte) (int, error) {
	n := len(data)
	if s.readingDone {
		return n, nil
	}
	if !s.jobLine {
		end := bytes.IndexByte(data, '\n')
		if end < 0 {
			return n, nil
		}
		s.jobLine = true
		data = data[end+1:]
	}
	line, _, terminated := bytes.Cut(data, []byte{'\n'})
	if len(s.commandLine)+len(line) > 256 {
		s.readingDone = true
		return n, nil
	}
	s.commandLine = append(s.commandLine, line...)
	if terminated {
		s.readingDone = true
		var cmd job.Command
		s.shutdown.Store(json.Unmarshal(s.commandLine, &cmd) == nil && cmd.Cmd == job.CmdShutdown)
	}
	return n, nil
}
