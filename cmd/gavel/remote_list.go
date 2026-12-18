package main

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"

	"github.com/flanksource/gavel/verify"
)

// RunnerRow is one configured runner in `gavel remote list`.
type RunnerRow struct {
	DashboardPort uint16 `json:"dashboardPort,omitempty"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	// Where is an ssh or https runner's url, a container or pod runner's image.
	Where   string `json:"where"`
	WorkDir string `json:"workdir,omitempty"`
	Sync    string `json:"sync,omitempty"`
}

// RunnerRows renders as a table.
type RunnerRows []RunnerRow

func (r RunnerRows) Pretty() api.Text { return api.Text{}.Add(api.NewTableFrom(r)) }

func (RunnerRow) Columns() []api.ColumnDef {
	return []api.ColumnDef{
		clicky.Column("name").Label("Runner").Build(),
		clicky.Column("kind").Label("Kind").Build(),
		clicky.Column("where").Label("URL/Image").Build(),
		clicky.Column("dashboardPort").Label("Dashboard port").Build(),
		clicky.Column("workdir").Label("Workdir").Build(),
		clicky.Column("sync").Label("Sync").Build(),
	}
}

func (r RunnerRow) Row() map[string]any {
	port := ""
	if r.DashboardPort != 0 {
		port = fmt.Sprint(r.DashboardPort)
	}
	return map[string]any{"name": clicky.Text(r.Name, "font-bold"), "kind": r.Kind, "where": r.Where, "workdir": r.WorkDir, "sync": r.Sync, "dashboardPort": port}
}

func runRemoteList(_ context.Context, opts RemoteStatusOptions) (any, error) {
	if len(opts.Args) > 0 {
		return nil, fmt.Errorf("usage: gavel remote list, got %d arguments", len(opts.Args))
	}
	runners, err := configuredRunners()
	if err != nil {
		return nil, err
	}
	return runnerRows(runners), nil
}

// runnerRows lists runners sorted by name: the work dir only where the
// runner has one, the sync mode on every runner that syncs a workspace.
func runnerRows(runners map[string]verify.RemoteRunner) RunnerRows {
	rows := RunnerRows{}
	for _, name := range slices.Sorted(maps.Keys(runners)) {
		r := runners[name]
		row := RunnerRow{Name: name, Kind: r.Kind(), Where: r.URL()}
		switch {
		case r.Docker != nil:
			row.Where, row.WorkDir, row.Sync = r.Docker.Image, r.Root(), r.SyncMode()
		case r.Kubernetes != nil:
			row.Where, row.WorkDir, row.Sync = r.Kubernetes.Image, r.Root(), r.SyncMode()
		case r.Substrate != nil:
			row.Where, row.WorkDir, row.Sync = r.Substrate.Backend, r.Root(), r.SyncMode()
		case r.SSH != nil:
			row.DashboardPort = r.SSH.DashboardPort
			row.Sync = verify.SyncGit
		}
		rows = append(rows, row)
	}
	return rows
}
