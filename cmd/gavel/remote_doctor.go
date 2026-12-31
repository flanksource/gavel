package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/doctor"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
)

type RemoteDoctorOptions struct {
	Args       []string `json:"-" args:"true"`
	Fix        bool     `json:"fix,omitempty" flag:"fix" help:"ssh: on the runner, run the --prepare steps (deps use, node installs, playwright browsers, go generate) and install on-demand linters, then check again"`
	Frameworks []string `json:"frameworks,omitempty" flag:"framework" help:"ssh: only check these frameworks; default every one detected in the checkout"`
	Linters    []string `json:"linters,omitempty" flag:"linters" help:"ssh: only check these linters; default every one detected in the checkout"`
}

const remoteDoctorExample = `  gavel remote doctor            check every runner against this checkout
  gavel remote doctor builder    check one runner
  gavel remote doctor builder --fix
  gavel remote doctor linux      probe a container runner's platform, tools and syncer
  gavel remote doctor --linters=eslint,golangci-lint`

// RemoteDoctorReport is the doctor report of each ssh or https runner and
// the probe of each docker or kubernetes runner.
type RemoteDoctorReport struct {
	Runners  doctor.RunnerReports `json:"runners,omitempty"`
	Probes   []RunnerProbe        `json:"probes,omitempty"`
	Builders []RunnerBuilder      `json:"builders,omitempty"`
}

// RunnerBuilder is an ssh runner that is a gavel-proxy builder.
type RunnerBuilder struct {
	Runner     string `json:"runner"`
	Kubernetes bool   `json:"kubernetes,omitempty"`
	API        string `json:"api,omitempty"`
	// Hint is the command that saves what the builder says and the config lacks.
	Hint string `json:"hint,omitempty"`
}

func (b RunnerBuilder) Pretty() api.Text {
	text := clicky.Text("Runner "+b.Runner, "font-bold").Append(" is a gavel-proxy builder")
	if b.Kubernetes {
		text = text.Append(" on Kubernetes")
	}
	if b.API != "" {
		text = text.Append(", API " + b.API)
	}
	if b.Hint != "" {
		text = text.NewLine().Append("  "+b.Hint, "text-yellow-600")
	}
	return text
}

// runnerBuilder is the builder behind an ssh runner, nil for a plain runner. info is nil when it does not answer,
// which its doctor report says.
func runnerBuilder(name string, runner verify.RemoteRunner, info *remote.RunnerInfo) (*RunnerBuilder, error) {
	var proxy *remote.ProxyInfo
	if info != nil {
		proxy = info.Proxy
	}
	if runner.SSH == nil || proxy == nil && !runner.SSH.Proxy {
		return nil, nil
	}
	hint, err := provision.SaveBuilderHint(name, runner, proxy)
	if err != nil {
		return nil, err
	}
	return &RunnerBuilder{Runner: name, Kubernetes: proxy != nil && proxy.Kubernetes, API: runner.SSH.API, Hint: hint}, nil
}

// RunnerProbe is what a docker or kubernetes runner offers a sync.
type RunnerProbe struct {
	Runner   string `json:"runner"`
	Kind     string `json:"kind"`
	Platform string `json:"platform,omitempty"`
	Rsync    bool   `json:"rsync"`
	Git      bool   `json:"git"`
	Tar      bool   `json:"tar"`
	Sync     string `json:"sync,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Err names the runners that failed or whose report has problems, or is nil.
func (r RemoteDoctorReport) Err() error {
	var errs []error
	if len(r.Runners) > 0 {
		errs = append(errs, r.Runners.Err())
	}
	for _, probe := range r.Probes {
		if probe.Error != "" {
			errs = append(errs, fmt.Errorf("%s: %s", probe.Runner, probe.Error))
		}
	}
	return errors.Join(errs...)
}

// Pretty renders the doctor reports, then each probe.
func (r RemoteDoctorReport) Pretty() api.Text {
	text := r.Runners.Pretty()
	for i, probe := range r.Probes {
		if i > 0 || len(r.Runners) > 0 {
			text = text.NewLine().NewLine()
		}
		text = text.Append("Runner "+probe.Runner, "font-bold").Space().Append(probe.Kind, "text-muted").NewLine()
		if probe.Error != "" {
			text = text.Append("  ✗ "+probe.Error, "text-red-600")
			continue
		}
		text = text.Append("  platform "+probe.Platform+", rsync "+yesNo(probe.Rsync)+", git "+yesNo(probe.Git)+", tar "+yesNo(probe.Tar)).
			NewLine().Append("  syncs with ").Append(probe.Sync, "font-bold")
	}
	for _, builder := range r.Builders {
		text = text.NewLine().NewLine().Add(builder.Pretty())
	}
	return text
}

func yesNo(b bool) string { return map[bool]string{false: "no", true: "yes"}[b] }

// runRemoteDoctor runs `gavel doctor` on each ssh runner (or only the named
// one) against a pushed snapshot of this checkout, one runner at a time so
// each runner's log stays together on stderr, and probes each docker or
// kubernetes runner for its platform, sync tools and syncer.
func runRemoteDoctor(ctx context.Context, opts RemoteDoctorOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("usage: gavel remote doctor [name], got %d arguments", len(opts.Args))
	}
	config, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	if len(config.Runners) == 0 {
		return nil, fmt.Errorf("no remote runners are configured: add one with gavel remote add <name>")
	}
	names := slices.Sorted(maps.Keys(config.Runners))
	if len(opts.Args) == 1 {
		if _, err := configuredRunner(opts.Args[0]); err != nil {
			return nil, err
		}
		names = opts.Args
	}
	var report RemoteDoctorReport
	var pushed []string
	for _, name := range names {
		if kind := config.Runners[name].Kind(); kind == verify.RunnerDocker || kind == verify.RunnerKubernetes {
			probe, err := probeRunner(ctx, name, kind)
			if err != nil {
				return nil, err
			}
			report.Probes = append(report.Probes, probe)
		} else {
			pushed = append(pushed, name)
		}
	}
	switch {
	case len(pushed) > 0:
		if report.Runners, err = doctorRunners(ctx, config, pushed, opts); err != nil {
			return nil, err
		}
		if report.Builders, err = doctorBuilders(ctx, config, pushed); err != nil {
			return nil, err
		}
	case opts.Fix || len(opts.Frameworks) > 0 || len(opts.Linters) > 0:
		return nil, errors.New("--fix, --framework and --linters apply to ssh runners; a docker or kubernetes runner is only probed")
	}
	return report, report.Err()
}

// doctorRunners pushes a snapshot of this checkout to each named runner and
// runs `gavel doctor` on it there.
func doctorRunners(ctx context.Context, config verify.RemoteConfig, names []string, opts RemoteDoctorOptions) (doctor.RunnerReports, error) {
	wd, err := processWorkingDir()
	if err != nil {
		return nil, err
	}
	gitRoot := repomap.FindGitRoot(wd)
	if gitRoot == "" {
		return nil, fmt.Errorf("gavel remote doctor on an ssh runner runs in a git checkout; %s is not in one", wd)
	}
	snapshot, err := remote.SnapshotCommit(ctx, gitRoot)
	if err != nil {
		return nil, err
	}
	reports := make(doctor.RunnerReports, len(names))
	for i, name := range names {
		reports[i] = remoteDoctor(ctx, name, config, gitRoot, remote.DoctorJob{SHA: snapshot.SHA, Base: &snapshot.Base, Fix: opts.Fix, Frameworks: opts.Frameworks, Linters: opts.Linters})
	}
	return reports, nil
}

// doctorBuilders asks the ssh runners which of them are gavel-proxy builders.
func doctorBuilders(ctx context.Context, config verify.RemoteConfig, names []string) ([]RunnerBuilder, error) {
	var builders []RunnerBuilder
	for _, name := range names {
		runner := config.Runners[name]
		if runner.SSH == nil {
			continue
		}
		var answered *remote.RunnerInfo
		// The doctor report of a runner that does not answer already has the error.
		if info, err := remote.Handshake(ctx, runner); err == nil {
			answered = &info
		}
		builder, err := runnerBuilder(name, runner, answered)
		if err != nil {
			return nil, err
		}
		if builder != nil {
			builders = append(builders, *builder)
		}
	}
	return builders, nil
}

// probeRunner probes a running docker or kubernetes runner and chooses its
// syncer; a runner that is not running, or a failed probe, is the probe's error.
func probeRunner(ctx context.Context, name, kind string) (RunnerProbe, error) {
	out := RunnerProbe{Runner: name, Kind: kind}
	fmt.Fprintf(os.Stderr, "===== remote doctor: %s =====\n", name)
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return out, err
	}
	driver, err := resolver.Open(ctx, name)
	if err != nil {
		return out, err
	}
	status, err := driver.Status(ctx)
	if err != nil {
		out.Error = err.Error()
		return out, nil
	}
	if status.State != runner.StateRunning {
		out.Error = fmt.Sprintf("%s is %s: start it with gavel remote start %s", status.Ref, status.State, name)
		return out, nil
	}
	caps, err := runner.Probe(ctx, driver)
	if err != nil {
		out.Error = err.Error()
		return out, nil
	}
	out.Platform, out.Rsync, out.Git, out.Tar = caps.Platform.OS+"/"+caps.Platform.Arch, caps.HasRsync, caps.HasGit, caps.HasTar
	attached, err := resolver.Attach(ctx, driver)
	if err != nil {
		out.Error = err.Error()
		return out, nil
	}
	out.Sync = attached.Syncer()
	return out, nil
}

func remoteDoctor(ctx context.Context, name string, config verify.RemoteConfig, gitRoot string, job remote.DoctorJob) doctor.RunnerReport {
	cfg := config.Runners[name]
	out := doctor.RunnerReport{Runner: name, URL: cfg.URL()}
	fmt.Fprintf(os.Stderr, "===== remote doctor: %s =====\n", name)
	env, err := config.ResolveEnv("remote runner "+name, cfg.Env, os.LookupEnv, os.Environ())
	if err != nil {
		out.Error = err.Error()
		return out
	}
	job.Env = env
	if cfg.SSH != nil {
		origin, err := runner.OriginRunner(ctx, *cfg.SSH, gitRoot)
		if err != nil {
			out.Error = err.Error()
			return out
		}
		cfg.SSH = &origin
	}
	raw, _, err := remote.Doctor(ctx, remote.DoctorOptions{
		Runner: cfg, Name: name, ClientVersion: version, GitRoot: gitRoot, Job: job, Stderr: os.Stderr,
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
