package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/flanksource/gavel/doctor"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
)

type RemoteDoctorOptions struct {
	Args       []string `json:"-" args:"true"`
	Fix        bool     `json:"fix,omitempty" flag:"fix" help:"On the runner, run the --prepare steps (deps use, node installs, playwright browsers, go generate) and install on-demand linters, then check again"`
	Frameworks []string `json:"frameworks,omitempty" flag:"framework" help:"Only check these frameworks; default every one detected in the checkout"`
	Linters    []string `json:"linters,omitempty" flag:"linters" help:"Only check these linters; default every one detected in the checkout"`
}

const remoteDoctorExample = `  gavel remote doctor            check every runner against this checkout
  gavel remote doctor builder    check one runner
  gavel remote doctor builder --fix
  gavel remote doctor --linters=eslint,golangci-lint`

// runRemoteDoctor pushes a snapshot of this checkout to each runner (or only
// the named one) and runs `gavel doctor` on it there, one runner at a time so
// each runner's log stays together on stderr.
func runRemoteDoctor(ctx context.Context, opts RemoteDoctorOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("usage: gavel remote doctor [name], got %d arguments", len(opts.Args))
	}
	config, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	runners := config.Runners
	if len(runners) == 0 {
		return nil, fmt.Errorf("no remote runners are configured: add one with gavel remote add <name> <[user@]host[:sshport]>")
	}
	names := slices.Sorted(maps.Keys(runners))
	if len(opts.Args) == 1 {
		if _, err := configuredRunner(opts.Args[0]); err != nil {
			return nil, err
		}
		names = opts.Args
	}
	wd, err := getWorkingDir()
	if err != nil {
		return nil, err
	}
	gitRoot := repomap.FindGitRoot(wd)
	if gitRoot == "" {
		return nil, fmt.Errorf("gavel remote doctor runs in a git checkout; %s is not in one", wd)
	}
	snapshot, err := remote.SnapshotCommit(ctx, gitRoot)
	if err != nil {
		return nil, err
	}
	reports := make(doctor.RunnerReports, len(names))
	for i, name := range names {
		reports[i] = remoteDoctor(ctx, name, config, gitRoot, remote.DoctorJob{SHA: snapshot.SHA, Base: &snapshot.Base, Fix: opts.Fix, Frameworks: opts.Frameworks, Linters: opts.Linters})
	}
	return reports, reports.Err()
}

func remoteDoctor(ctx context.Context, name string, config verify.RemoteConfig, gitRoot string, job remote.DoctorJob) doctor.RunnerReport {
	runner := config.Runners[name]
	out := doctor.RunnerReport{Runner: name, URL: runner.URL}
	fmt.Fprintf(os.Stderr, "===== remote doctor: %s =====\n", name)
	env, err := config.ResolveEnv("remote runner "+name, runner.Env, os.LookupEnv, os.Environ())
	if err != nil {
		out.Error = err.Error()
		return out
	}
	raw, _, err := remote.Doctor(ctx, remote.DoctorOptions{
		Runner: runner, Name: name, ClientVersion: version, GitRoot: gitRoot, Job: job, Env: env, Stderr: os.Stderr,
	})
	if err != nil {
		out.Error = err.Error()
		return out
	}
	var report doctor.Report
	if err := json.Unmarshal(raw, &report); err != nil {
		out.Error = fmt.Sprintf("decode the runner's report: %v", err)
		return out
	}
	out.Report = &report
	return out
}
