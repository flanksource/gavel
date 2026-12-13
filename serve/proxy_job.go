package serve

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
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
