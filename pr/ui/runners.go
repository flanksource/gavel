package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/flanksource/clicky/sse"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote/provision"
)

// runnersReport is the JSON shape returned by /api/runners and pushed over
// /api/runners/stream.
type runnersReport struct {
	CheckedAt time.Time   `json:"checkedAt"`
	Runners   []runnerRow `json:"runners"`
	Error     string      `json:"error,omitempty"`
}

type runnerRow struct {
	Name          string                      `json:"name"`
	Kind          string                      `json:"kind"`
	URL           string                      `json:"url,omitempty"`
	Platform      string                      `json:"platform,omitempty"`
	Health        string                      `json:"health"`
	Summary       string                      `json:"summary"`
	Hint          string                      `json:"hint,omitempty"`
	Error         string                      `json:"error,omitempty"`
	Version       string                      `json:"version,omitempty"`
	Commit        string                      `json:"commit,omitempty"`
	Built         string                      `json:"built,omitempty"`
	Protocol      int                         `json:"protocol,omitempty"`
	Proxy         bool                        `json:"proxy,omitempty"`
	API           string                      `json:"api,omitempty"`
	DashboardURL  string                      `json:"dashboardUrl,omitempty"`
	DashboardHint string                      `json:"dashboardHint,omitempty"`
	Slots         *provision.BuilderSlots     `json:"slots,omitempty"`
	SlotsError    string                      `json:"slotsError,omitempty"`
	Jobs          []runnerJob                 `json:"jobs,omitempty"`
	Resources     *provision.BuilderResources `json:"resources,omitempty"`
}

type runnerJob struct {
	ID          string              `json:"id"`
	State       string              `json:"state"`
	Description string              `json:"description"`
	Repo        string              `json:"repo,omitempty"`
	Created     time.Time           `json:"created"`
	Started     *time.Time          `json:"started,omitempty"`
	Queue       *provision.JobQueue `json:"queue,omitempty"`
	Usage       *client.Usage       `json:"usage,omitempty"`
	AI          []client.AIUsage    `json:"ai,omitempty"`
	TraceURL    string              `json:"traceUrl,omitempty"`
}

// SetRunnerMonitor serves the status of this host's remote runners. Only a local
// dashboard has any.
func (s *Server) SetRunnerMonitor(monitor *provision.Monitor) { s.runnerMonitor = monitor }

func newRunnersReport(report provision.MonitorReport) runnersReport {
	out := runnersReport{CheckedAt: report.CheckedAt.UTC(), Runners: []runnerRow{}}
	if report.Err != nil {
		out.Error = workspace.Redact(report.Err.Error())
	}
	for _, row := range report.Rows {
		out.Runners = append(out.Runners, newRunnerRow(row))
	}
	return out
}

func newRunnerRow(row provision.StatusRow) runnerRow {
	health := row.Health()
	out := runnerRow{Name: row.Name, Kind: row.Kind, URL: withoutPassword(row.URL), Platform: row.Platform, Health: health.Level, Summary: health.Summary,
		Hint: row.Hint, Error: workspace.Redact(row.Error), Version: row.Version, Commit: row.Commit, Built: row.Built, Protocol: row.Protocol,
		Proxy: row.Proxy, API: withoutPassword(row.API), DashboardURL: string(row.Dashboard), DashboardHint: row.DashboardHint(), Slots: row.Slots, SlotsError: workspace.Redact(row.SlotsError), Resources: row.Resources}
	for _, job := range row.Jobs {
		out.Jobs = append(out.Jobs, runnerJob{ID: job.ID, State: job.State, Description: workspace.Redact(job.Description), Repo: job.Repo,
			Created: job.Created, Started: job.Started, Queue: job.Queue,
			Usage: job.Usage, AI: job.AI, TraceURL: string(job.TraceURL)})
	}
	return out
}

func withoutPassword(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return workspace.Redact(raw)
	}
	if _, secret := parsed.User.Password(); !secret {
		return raw
	}
	parsed.User = url.User(parsed.User.Username())
	return parsed.String()
}

// runners is the monitor, or nil once the request is refused.
func (s *Server) runners(w http.ResponseWriter) *provision.Monitor {
	if s.runnerMonitor == nil {
		writeJSONError(w, http.StatusServiceUnavailable, errors.New("this dashboard does not check remote runners: open the one of gavel serve"))
	}
	return s.runnerMonitor
}

// handleRunners answers once every runner has been checked.
func (s *Server) handleRunners(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	monitor := s.runners(w)
	if monitor == nil {
		return
	}
	report, err := monitor.Checked(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusServiceUnavailable, err)
		return
	}
	json.NewEncoder(w).Encode(newRunnersReport(report)) //nolint:errcheck
}

// handleRunnersStream has the runners checked while the client listens, and
// sends each answer as it arrives.
func (s *Server) handleRunnersStream(w http.ResponseWriter, r *http.Request) {
	monitor := s.runners(w)
	if monitor == nil {
		return
	}
	wake, leave := monitor.Watch()
	defer leave()
	err := sse.ServeSnapshot(w, r, sse.SnapshotOptions{
		Interval: runnersPing,
		Wake:     wake,
		Load:     func(ctx context.Context) (any, error) { return loadRunnersReport(ctx, monitor) },
	})
	if err != nil {
		logger.Warnf("runners stream: %v", err)
	}
}

func loadRunnersReport(ctx context.Context, monitor *provision.Monitor) (any, error) {
	report, err := monitor.Configured(ctx)
	if err != nil {
		return nil, err
	}
	return newRunnersReport(report), nil
}

// runnersPing keeps an idle stream alive. Changes wake it.
const runnersPing = 10 * time.Second
