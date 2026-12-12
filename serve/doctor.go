package serve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/gliderlabs/ssh"
)

// HandleDoctor serves a `gavel-doctor <repo>` session: it reads a
// remote.DoctorJob from stdin, runs `gavel doctor` on the pushed commit and
// answers with the report as one remote.EventDoctor on stdout. The child's
// log goes to the session's stderr. It returns the session's exit code, which
// is the child's: non-zero while the report has problems.
func HandleDoctor(sess ssh.Session, repoPath string, opts Options) int {
	events := json.NewEncoder(sess)
	var req remote.DoctorJob
	if err := json.NewDecoder(sess).Decode(&req); err != nil {
		return runFailed(events, fmt.Errorf("read doctor job: %w", err))
	}
	if req.Protocol != job.ProtocolVersion {
		return runFailed(events, remote.ProtocolMismatch("<name>", runnerInfo(opts), "", req.Protocol))
	}
	if err := req.Validate(); err != nil {
		return runFailed(events, err)
	}
	bareRepo := filepath.Join(opts.RepoDir, repoPath+".git")
	lease, err := leaseOffloadRepo(sess.Context(), bareRepo, false, 0)
	if err != nil {
		return runFailed(events, err)
	}
	defer releaseOffloadRepo(lease)
	if err := verifyOffloadRef(bareRepo, req.Ref, req.SHA); err != nil {
		return runFailed(events, err)
	}
	defer deleteOffloadRef(sess.Stderr(), bareRepo, req.Ref)
	if err := retainOffloadBase(sess.Context(), bareRepo, req.SHA, req.Base, time.Now()); err != nil {
		return runFailed(events, err)
	}
	tmp, err := os.MkdirTemp("", "gavel-run-*")
	if err != nil {
		return runFailed(events, fmt.Errorf("create doctor directory: %w", err))
	}
	defer removeRunDir(sess.Stderr(), tmp)
	src := filepath.Join(tmp, "src")
	if err := checkoutJob(bareRepo, src, req.Ref, req.SHA); err != nil {
		return runFailed(events, err)
	}
	var report bytes.Buffer
	code, err := opts.RunCommand(sess.Context(), job.CommandSpec{
		Dir: src, Args: doctorArgs(opts, req, src), Env: doctorEnv(req.Env), Stdout: &report, Stderr: sess.Stderr(),
	})
	if err != nil {
		return runFailed(events, err)
	}
	if !json.Valid(report.Bytes()) {
		return runFailed(events, fmt.Errorf("gavel doctor exited %d without a JSON report: %q", code, report.String()))
	}
	if err := events.Encode(job.Event{Event: remote.EventDoctor, Report: bytes.TrimSpace(report.Bytes())}); err != nil {
		logger.Infof("%s: send report: %v", remote.DoctorCommand, err)
		return max(code, 1)
	}
	return code
}

// doctorEnv is the doctor's environment: the runner's own, then the job's,
// without the server's slot lease (independentJobEnv).
func doctorEnv(env map[string]string) []string {
	out := os.Environ()
	for _, name := range slices.Sorted(maps.Keys(env)) {
		out = append(out, name+"="+env[name])
	}
	return independentJobEnv(out)
}

// doctorArgs is the `gavel doctor` argv for a job, its report as JSON on
// stdout. Every value uses the --flag=value form so none can be read as a
// separate flag.
func doctorArgs(opts Options, req remote.DoctorJob, src string) []string {
	args := []string{opts.GavelPath, "doctor", "--work-dir", src, "--format", "json", "--no-color"}
	if req.Fix {
		args = append(args, "--fix")
	}
	for _, framework := range req.Frameworks {
		args = append(args, "--framework="+framework)
	}
	for _, linter := range req.Linters {
		args = append(args, "--linters="+linter)
	}
	return args
}
