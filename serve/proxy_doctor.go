package serve

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/gliderlabs/ssh"
)

func (s *Server) proxyDoctor(sess ssh.Session, fingerprint, repo string) int {
	events := json.NewEncoder(sess)
	var req remote.DoctorJob
	if err := readProxyHeader(bufio.NewReaderSize(sess, proxyHeaderSize), &req); err != nil {
		return runFailed(events, err)
	}
	if req.Protocol != job.ProtocolVersion {
		return runFailed(events, remote.ProtocolMismatch("<name>", runnerInfo(s.opts), "", req.Protocol))
	}
	if err := req.Validate(); err != nil {
		return runFailed(events, err)
	}
	var acquired bytes.Buffer
	code, err := s.proxy.call(sess.Context(), proxyRequest{
		Op: "job", Fingerprint: fingerprint, Repo: repo, Ref: req.Ref, SHA: req.SHA, Base: req.Base,
	}, proxyStreams{stdout: &acquired, stderr: sess.Stderr()})
	if err != nil {
		return runFailed(events, err)
	}
	if code != 0 {
		return runFailed(events, fmt.Errorf("proxy doctor workspace request exited %d", code))
	}
	id, src, ok := strings.Cut(strings.TrimSpace(acquired.String()), "\t")
	location, err := proxyLocationFor(src)
	if !ok || err != nil || location.kind != jobsDir || location.repo != repo || location.id != id || location.root != src {
		return runFailed(events, fmt.Errorf("invalid proxy doctor job workspace %q", acquired.String()))
	}
	defer s.releaseProxyDoctor(sess, proxyRequest{Op: "release", Fingerprint: fingerprint, Repo: repo, ID: id})

	var report bytes.Buffer
	code, err = s.proxy.call(sess.Context(), proxyRequest{
		Op: "doctor", Fingerprint: fingerprint, Dir: src, Argv: doctorArgs(Options{GavelPath: "gavel"}, req, src), Env: req.Env,
	}, proxyStreams{stdout: &report, stderr: sess.Stderr()})
	if err != nil {
		return runFailed(events, err)
	}
	if !json.Valid(report.Bytes()) {
		return runFailed(events, fmt.Errorf("proxy doctor exited %d without a JSON report", code))
	}
	if err := events.Encode(job.Event{Event: remote.EventDoctor, Report: bytes.TrimSpace(report.Bytes())}); err != nil {
		return max(1, code)
	}
	return code
}

func (s *Server) releaseProxyDoctor(sess ssh.Session, req proxyRequest) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(sess.Context()), time.Minute)
	defer cancel()
	code, err := s.proxy.call(ctx, req, proxyStreams{stdout: io.Discard, stderr: sess.Stderr()})
	if err != nil {
		fmt.Fprintf(sess.Stderr(), "release proxy doctor workspace: %v\n", err)
	} else if code != 0 {
		fmt.Fprintf(sess.Stderr(), "release proxy doctor workspace: exited %d\n", code)
	}
}
