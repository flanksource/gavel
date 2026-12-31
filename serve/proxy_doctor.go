package serve

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/flanksource/gavel/builder/workspace"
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
	id, src, err := s.proxy.acquireJob(sess, workspace.Request{Fingerprint: fingerprint, Repo: repo, Ref: req.Ref, SHA: req.SHA, Base: (*workspace.Base)(req.Base)})
	if err != nil {
		return runFailed(events, err)
	}
	defer func() {
		if err := s.proxy.releaseJob(sess, workspace.Request{Fingerprint: fingerprint, Repo: repo, ID: id}); err != nil {
			fmt.Fprintln(sess.Stderr(), err)
		}
	}()

	var report bytes.Buffer
	code, err := s.proxy.call(sess.Context(), workspace.Request{
		Op: "doctor", Fingerprint: fingerprint, Dir: src, Argv: doctorArgs(Options{GavelPath: "gavel"}, req, src), Env: req.Env,
	}, workspace.Streams{Stdout: &report, Stderr: sess.Stderr()})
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
