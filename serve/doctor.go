package serve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/gliderlabs/ssh"
)

// HandleDoctor serves a `gavel-doctor <repo>` session: it reads a
// remote.DoctorJob from stdin, runs `gavel doctor` on the pushed commit and
// answers with the report as one remote.EventDoctor on stdout. The child's
// log goes to the session's stderr. It returns the session's exit code, which
// is the child's: non-zero while the report has problems.
func HandleDoctor(sess ssh.Session, repoPath string, opts Options) int {
	events := json.NewEncoder(sess)
	var job remote.DoctorJob
	if err := json.NewDecoder(sess).Decode(&job); err != nil {
		return runFailed(events, fmt.Errorf("read doctor job: %w", err))
	}
	if job.Protocol != remote.ProtocolVersion {
		return runFailed(events, remote.ProtocolMismatch("<name>", runnerInfo(opts), "", job.Protocol))
	}
	if err := job.Validate(); err != nil {
		return runFailed(events, err)
	}
	bareRepo := filepath.Join(opts.RepoDir, repoPath+".git")
	lease, err := leaseOffloadRepo(sess.Context(), bareRepo, false, 0)
	if err != nil {
		return runFailed(events, err)
	}
	defer releaseOffloadRepo(lease)
	defer deleteOffloadEnv(sess.Stderr(), bareRepo, job.Ref)
	if err := verifyOffloadRef(bareRepo, job.Ref, job.SHA); err != nil {
		return runFailed(events, err)
	}
	defer deleteOffloadRef(sess.Stderr(), bareRepo, job.Ref)
	if err := retainOffloadBase(sess.Context(), bareRepo, job.SHA, job.Base, time.Now()); err != nil {
		return runFailed(events, err)
	}
	env, err := readOffloadEnv(bareRepo, job.Ref, job.EnvNames)
	if err != nil {
		return runFailed(events, err)
	}
	tmp, err := os.MkdirTemp("", "gavel-run-*")
	if err != nil {
		return runFailed(events, fmt.Errorf("create doctor directory: %w", err))
	}
	defer removeRunDir(sess.Stderr(), tmp)
	src := filepath.Join(tmp, "src")
	if err := checkoutJob(bareRepo, src, job.Ref, job.SHA); err != nil {
		return runFailed(events, err)
	}
	var report bytes.Buffer
	code, err := opts.RunCommand(sess.Context(), RunCommandSpec{
		Dir: src, Args: doctorArgs(opts, job, src), Env: childEnv(env), Stdout: &report, Stderr: sess.Stderr(),
	})
	if err != nil {
		return runFailed(events, err)
	}
	if !json.Valid(report.Bytes()) {
		return runFailed(events, fmt.Errorf("gavel doctor exited %d without a JSON report: %q", code, report.String()))
	}
	if err := events.Encode(remote.Event{Event: remote.EventDoctor, Report: bytes.TrimSpace(report.Bytes())}); err != nil {
		logger.Infof("%s: send report: %v", remote.DoctorCommand, err)
		return max(code, 1)
	}
	return code
}

// doctorArgs is the `gavel doctor` argv for a job, its report as JSON on
// stdout. Every value uses the --flag=value form so none can be read as a
// separate flag.
func doctorArgs(opts Options, job remote.DoctorJob, src string) []string {
	args := []string{opts.GavelPath, "doctor", "--work-dir", src, "--format", "json", "--no-color"}
	if job.Fix {
		args = append(args, "--fix")
	}
	for _, framework := range job.Frameworks {
		args = append(args, "--framework="+framework)
	}
	for _, linter := range job.Linters {
		args = append(args, "--linters="+linter)
	}
	return args
}
