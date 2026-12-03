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
	"github.com/flanksource/gavel/verify"
)

// Match is how a runner compares with this gavel.
const (
	MatchOK            = "match"
	MatchVersion       = "version-mismatch"
	MatchProtocol      = "protocol-mismatch"
	MatchNotAuthorized = "not-authorized"
	MatchUnreachable   = "unreachable"
)

// StatusRow is one runner's handshake result.
type StatusRow struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Reachable  bool   `json:"reachable"`
	Authorized bool   `json:"authorized"`
	Version    string `json:"version,omitempty"`
	Commit     string `json:"commit,omitempty"`
	Built      string `json:"built,omitempty"`
	Protocol   int    `json:"protocol,omitempty"`
	Platform   string `json:"platform,omitempty"`
	Match      string `json:"match"`
	Hint       string `json:"hint,omitempty"`
	Error      string `json:"error,omitempty"`
}

// StatusReport is what `gavel remote status` reports, one row per runner.
type StatusReport []StatusRow

// Status handshakes with each runner (or only name) and compares it with the local version.
func (p *Provisioner) Status(ctx context.Context, runners map[string]verify.RemoteRunner, name string) (StatusReport, error) {
	if p.Handshake == nil {
		return nil, errors.New("provisioner: Handshake is required")
	}
	if len(runners) == 0 {
		return nil, errors.New("no remote runners are configured: add one with gavel remote add <name> <[user@]host[:sshport]>")
	}
	names := slices.Sorted(maps.Keys(runners))
	if name != "" {
		if _, ok := runners[name]; !ok {
			return nil, fmt.Errorf("no remote runner named %q (configured: %s)", name, strings.Join(names, ", "))
		}
		names = []string{name}
	}
	group := clicky.StartGroup[StatusRow]("remote status", clickytask.WithGroupContext(ctx))
	handles := make([]clickytask.TypedTask[StatusRow], len(names))
	for i, runnerName := range names {
		handles[i] = group.Add("runner "+runnerName, p.statusTask(runnerName, runners[runnerName]), noRetry)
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

// statusTask handshakes with one runner, naming its task by the match, e.g.
// "builder ✓ match"; anything but a match finishes as a warning.
func (p *Provisioner) statusTask(name string, runner verify.RemoteRunner) func(flanksourceContext.Context, *clickytask.Task) (StatusRow, error) {
	return func(ctx flanksourceContext.Context, t *clickytask.Task) (StatusRow, error) {
		row := p.statusRow(ctx, name, runner)
		marker, detail := "✗", row.Error
		switch row.Match {
		case MatchOK:
			marker, detail = "✓", "gavel "+row.Version
		case MatchVersion:
			marker, detail = "⚠", "gavel "+row.Version
		case MatchProtocol:
			detail = fmt.Sprintf("gavel %s, protocol %d", row.Version, row.Protocol)
		}
		t.SetName(name + " " + marker + " " + row.Match)
		t.SetDescription(detail)
		if row.Match != MatchOK {
			t.SetStatus(clickytask.StatusWarning)
		}
		return row, nil
	}
}

func (p *Provisioner) statusRow(ctx context.Context, name string, runner verify.RemoteRunner) StatusRow {
	row := StatusRow{Name: name, URL: runner.URL}
	info, err := p.Handshake(ctx, runner)
	switch {
	case errors.Is(err, remote.ErrNotAuthorized):
		// The ssh server answered but refused every key.
		row.Error, row.Reachable, row.Match = err.Error(), true, MatchNotAuthorized
		row.Hint = fmt.Sprintf("run gavel remote add %s <host> to authorize this client's key", name)
		return row
	case err != nil:
		row.Error, row.Match = err.Error(), MatchUnreachable
		return row
	}
	row.Reachable, row.Authorized = true, true
	row.Version, row.Commit, row.Built = info.Version, info.Commit, info.Built
	row.Protocol, row.Platform = info.Protocol, info.OS+"/"+info.Arch
	switch {
	case info.Protocol != remote.ProtocolVersion:
		row.Match, row.Hint = MatchProtocol, fmt.Sprintf("local protocol %d: run gavel remote update %s", remote.ProtocolVersion, name)
	case info.Version != p.LocalVersion:
		row.Match, row.Hint = MatchVersion, fmt.Sprintf("local %s: run gavel remote update %s", p.LocalVersion, name)
	default:
		row.Match = MatchOK
	}
	return row
}
