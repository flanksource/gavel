package provision

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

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
}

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
		if kind := o.Runners[name].Kind(); o.Container == nil && (kind == verify.RunnerDocker || kind == verify.RunnerKubernetes || kind == verify.RunnerSubstrate) {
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
			row = p.statusRow(ctx, name, runner)
		case verify.RunnerHTTPS:
			row = StatusRow{Name: name, URL: runner.URL(), State: StateConfigured}
		default:
			row = opts.Container(ctx, name)
			row.Name = name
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

func (p *Provisioner) statusRow(ctx context.Context, name string, runner verify.RemoteRunner) StatusRow {
	row := StatusRow{Name: name, URL: runner.URL(), DashboardPort: runner.SSH.DashboardPort}
	info, err := p.Handshake(ctx, runner)
	switch {
	case errors.Is(err, remote.ErrNotAuthorized):
		// The ssh server answered but refused every key.
		row.Error, row.Reachable, row.Match = err.Error(), true, MatchNotAuthorized
		row.Hint = fmt.Sprintf("run gavel remote add %s <host> to authorize this client's key", name)
		if runner.SSH.Proxy {
			row.Hint = "check this key's organization access in gavel-proxy"
		}
		return row
	case err != nil:
		row.Error, row.Match = err.Error(), MatchUnreachable
		return row
	}
	row.Reachable, row.Authorized = true, true
	row.Version, row.Commit, row.Built = info.Version, info.Commit, info.Built
	row.Protocol, row.Platform = info.Protocol, info.OS+"/"+info.Arch
	switch {
	case info.Protocol != job.ProtocolVersion:
		row.Match, row.Hint = MatchProtocol, fmt.Sprintf("local protocol %d: %s", job.ProtocolVersion, runner.SSH.UpdateHint(name))
	case info.Version != p.LocalVersion:
		row.Match, row.Hint = MatchVersion, fmt.Sprintf("local %s: %s", p.LocalVersion, runner.SSH.UpdateHint(name))
	default:
		row.Match = MatchOK
	}
	return row
}
