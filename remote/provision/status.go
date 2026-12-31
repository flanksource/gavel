package provision

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

// Match is how an ssh runner compares with this gavel.
const (
	MatchOK            = "match"
	MatchVersion       = "version-mismatch"
	MatchProtocol      = "protocol-mismatch"
	MatchNotAuthorized = "not-authorized"
	MatchUnreachable   = "unreachable"
)

// States of the runners that have no handshake: a docker or kubernetes
// runner's container or pod, an https runner's configured, and a runner
// whose state could not be read.
const (
	StateRunning    = "running"
	StateStopped    = "stopped"
	StateAbsent     = "absent"
	StateConfigured = "configured"
	StateError      = "error"
)

// StatusRow is one runner's status: an ssh runner's handshake result, a
// docker or kubernetes runner's container or pod state, platform and syncer,
// or an https runner's url.
type StatusRow struct {
	DashboardPort uint16 `json:"dashboardPort,omitempty"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	URL           string `json:"url,omitempty"`
	Reachable     bool   `json:"reachable"`
	Authorized    bool   `json:"authorized"`
	Version       string `json:"version,omitempty"`
	Commit        string `json:"commit,omitempty"`
	Built         string `json:"built,omitempty"`
	Protocol      int    `json:"protocol,omitempty"`
	Platform      string `json:"platform,omitempty"`
	// Match is set for ssh runners, State for the other kinds.
	Match string `json:"match,omitempty"`
	State string `json:"state,omitempty"`
	// Ref is a docker or kubernetes runner's container or pod.
	Ref   string `json:"ref,omitempty"`
	Sync  string `json:"sync,omitempty"`
	Hint  string `json:"hint,omitempty"`
	Error string `json:"error,omitempty"`
	// Proxy is a gavel-proxy builder, Kubernetes one that a cluster runs, and API its saved API address.
	Proxy      bool   `json:"proxy,omitempty"`
	Kubernetes bool   `json:"kubernetes,omitempty"`
	API        string `json:"api,omitempty"`
	// Slots and Jobs are a builder's (StatusOptions.Builder), SlotsError why they are missing.
	Slots      *BuilderSlots `json:"slots,omitempty"`
	Jobs       []BuilderJob  `json:"jobs,omitempty"`
	SlotsError string        `json:"slotsError,omitempty"`
}

// BuilderSlots counts the jobs a builder runs at once for the caller's organization.
type BuilderSlots struct {
	Used   int `json:"used"`
	Limit  int `json:"limit"`
	Queued int `json:"queued"`
}

// BuilderJob is a job of the caller's on a builder that has not ended.
type BuilderJob struct {
	ID      string    `json:"id"`
	State   string    `json:"state"`
	Command string    `json:"command,omitempty"`
	Created time.Time `json:"created"`
}

// BuilderStatus reads a gavel-proxy builder's slots and the caller's jobs on it.
type BuilderStatus func(ctx context.Context, name string) (BuilderSlots, []BuilderJob, error)

// StatusReport is what `gavel remote status` reports, one row per runner.
type StatusReport []StatusRow

// ContainerStatus reads a docker or kubernetes runner's row; a failure to
// read it is the row's Error with State StateError, not an error.
type ContainerStatus func(ctx context.Context, name string) StatusRow

// StatusOptions selects the runners Status reports on.
type StatusOptions struct {
	Runners map[string]verify.RemoteRunner
	// Name limits the report to one runner; empty reports every one.
	Name string
	// Container reads docker and kubernetes runners; required when any is
	// reported.
	Container ContainerStatus
	// Builder reads gavel-proxy builders; nil leaves out their slots and jobs.
	Builder BuilderStatus
}

// Status reports on each runner (or only opts.Name), one task per runner
// run concurrently: ssh runners handshake and compare with the local version.
func (p *Provisioner) Status(ctx context.Context, opts StatusOptions) (StatusReport, error) {
	names, err := opts.names()
	if err != nil {
		return nil, err
	}
	group := clicky.StartGroup[StatusRow]("remote status", clickytask.WithGroupContext(ctx))
	handles := make([]clickytask.TypedTask[StatusRow], len(names))
	for i, name := range names {
		handles[i] = group.Add("runner "+name, p.statusTask(name, opts), noRetry)
	}
	rows := make(StatusReport, len(names))
	for i, handle := range handles {
		row, err := handle.GetResult()
		if err == nil && handle.Status() == clickytask.StatusCancelled {
			err = errors.Join(errors.New("cancelled"), context.Cause(ctx))
		}
		if err != nil {
			return nil, fmt.Errorf("status of runner %s: %w", names[i], err)
		}
		rows[i] = row
	}
	return rows, nil
}

func (o StatusOptions) names() ([]string, error) {
	if len(o.Runners) == 0 {
		return nil, errors.New("no remote runners are configured: add one with gavel remote add <name> <[user@]host[:sshport]> or gavel remote add <name> --runtime docker")
	}
	names := slices.Sorted(maps.Keys(o.Runners))
	if o.Name != "" {
		if _, ok := o.Runners[o.Name]; !ok {
			return nil, fmt.Errorf("no remote runner named %q (configured: %s)", o.Name, strings.Join(names, ", "))
		}
		names = []string{o.Name}
	}
	for _, name := range names {
		if kind := o.Runners[name].Kind(); o.Container == nil && (kind == verify.RunnerDocker || kind == verify.RunnerKubernetes) {
			return nil, fmt.Errorf("provisioner: StatusOptions.Container is required for %s runner %s", kind, name)
		}
	}
	return names, nil
}

// statusTask reads one runner's row, naming its task by the match or state,
// e.g. "builder ✓ match"; anything but a match or a running container
// finishes as a warning.
func (p *Provisioner) statusTask(name string, opts StatusOptions) func(flanksourceContext.Context, *clickytask.Task) (StatusRow, error) {
	return func(ctx flanksourceContext.Context, t *clickytask.Task) (StatusRow, error) {
		runner := opts.Runners[name]
		var row StatusRow
		switch runner.Kind() {
		case verify.RunnerSSH:
			if p.Handshake == nil {
				return StatusRow{}, errors.New("provisioner: Handshake is required")
			}
			var err error
			if row, err = p.statusRow(ctx, name, runner); err != nil {
				return StatusRow{}, err
			}
			row.readBuilder(ctx, opts.Builder)
		case verify.RunnerHTTPS:
			row = StatusRow{Name: name, URL: runner.URL(), State: StateConfigured}
		default:
			row = opts.Container(ctx, name)
			row.Name = name
			if runner.Proxy != nil {
				row.DashboardPort = runner.Proxy.DashboardPort
			}
		}
		row.Kind = runner.Kind()
		marker, label, detail := row.summary()
		t.SetName(name + " " + marker + " " + label)
		t.SetDescription(detail)
		if row.Match != MatchOK && row.State != StateRunning && row.State != StateConfigured {
			t.SetStatus(clickytask.StatusWarning)
		}
		return row, nil
	}
}

// readBuilder asks a builder that can be logged in to. One with an API is
// asked over that, whatever its ssh listener answered.
func (r *StatusRow) readBuilder(ctx context.Context, read BuilderStatus) {
	if read == nil || !r.Proxy || !r.Authorized && r.API == "" {
		return
	}
	slots, jobs, err := read(ctx, r.Name)
	if err != nil {
		r.SlotsError = err.Error()
		return
	}
	r.Slots, r.Jobs = &slots, jobs
}

// summary is the row's marker, match or state, and a one-line detail.
func (r StatusRow) summary() (marker, label, detail string) {
	switch {
	case r.Match == MatchOK:
		return "✓", r.Match, "gavel " + r.Version
	case r.Match == MatchVersion:
		return "⚠", r.Match, "gavel " + r.Version
	case r.Match == MatchProtocol:
		return "✗", r.Match, fmt.Sprintf("gavel %s, protocol %d", r.Version, r.Protocol)
	case r.Match != "":
		return "✗", r.Match, r.Error
	case r.State == StateRunning:
		return "✓", r.State, r.Platform
	case r.State == StateConfigured:
		return "✓", r.State, r.URL
	case r.State == StateError:
		return "✗", r.State, r.Error
	}
	return "⚠", r.State, r.Hint
}

func (p *Provisioner) statusRow(ctx context.Context, name string, runner verify.RemoteRunner) (StatusRow, error) {
	row := StatusRow{Name: name, URL: runner.URL(), DashboardPort: runner.SSH.DashboardPort, Proxy: runner.SSH.Proxy, API: runner.SSH.API}
	info, err := p.Handshake(ctx, runner)
	switch {
	case errors.Is(err, remote.ErrNotAuthorized):
		// The ssh server answered but refused every key.
		row.Error, row.Reachable, row.Match = err.Error(), true, MatchNotAuthorized
		row.Hint = fmt.Sprintf("run gavel remote add %s <host> to authorize this client's key", name)
		return row, nil
	case err != nil:
		row.Error, row.Match = err.Error(), MatchUnreachable
		return row, nil
	}
	if info.Proxy != nil {
		row.Proxy, row.Kubernetes = true, info.Proxy.Kubernetes
	}
	update := info.UpdateAdvice(name)
	row.Reachable, row.Authorized = true, true
	row.Version, row.Commit, row.Built = info.Version, info.Commit, info.Built
	row.Protocol, row.Platform = info.Protocol, info.OS+"/"+info.Arch
	switch {
	case info.Protocol != job.ProtocolVersion:
		row.Match, row.Hint = MatchProtocol, fmt.Sprintf("local protocol %d: %s", job.ProtocolVersion, update)
	case info.Version != p.LocalVersion:
		row.Match, row.Hint = MatchVersion, fmt.Sprintf("local %s: %s", p.LocalVersion, update)
	default:
		row.Match = MatchOK
	}
	save, err := SaveBuilderHint(name, runner, info.Proxy)
	if err != nil {
		return StatusRow{}, err
	}
	if row.Hint != "" && save != "" {
		save = ". " + strings.ToUpper(save[:1]) + save[1:]
	}
	row.Hint += save
	return row, nil
}
