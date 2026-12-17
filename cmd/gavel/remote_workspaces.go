package main

import (
	"context"
	"fmt"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve/workspaceauth"
)

type RemoteWorkspacesOptions struct {
	Args []string `json:"-" args:"true"`
	Repo string   `json:"repo,omitempty" flag:"repo" help:"Only this repository's workspaces (<repo> or <owner>/<repo>); default every repository's"`
}

type RemoteWorkspaceRemoveOptions struct {
	Args []string `json:"-" args:"true"`
	Repo string   `json:"repo,omitempty" flag:"repo" help:"Repository the workspace belongs to (<repo> or <owner>/<repo>); default this checkout's"`
}

func addRemoteWorkspacesCommand(cmd *cobra.Command) {
	list := clicky.AddNamedCommandWithContext("workspaces", cmd, RemoteWorkspacesOptions{}, runRemoteWorkspaces)
	list.Short = "List a runner's workspaces: one per git origin and branch, as gavel remote sync leaves them"
	list.Example = "  gavel remote workspaces builder\n  gavel remote workspaces builder --repo acme/app\n  gavel remote workspaces rm builder feat-x-79b4cc"
	rm := clicky.AddNamedCommandWithContext("rm", list, RemoteWorkspaceRemoveOptions{}, runRemoteWorkspaceRemove)
	rm.Short, rm.Example = "Remove a workspace from a runner", "  gavel remote workspaces rm builder feat-x-79b4cc\n  gavel remote workspaces rm builder main-0d6e40 --repo acme/other"
}

// WorkspaceRow is one workspace in `gavel remote workspaces`.
type WorkspaceRow struct {
	runner.WorkspaceInfo
	// Current marks the workspace this checkout syncs to.
	Current bool `json:"current,omitempty"`
}

// WorkspaceRows renders as a table.
type WorkspaceRows []WorkspaceRow

func (r WorkspaceRows) Pretty() api.Text { return api.Text{}.Add(api.NewTableFrom(r)) }

func (WorkspaceRow) Columns() []api.ColumnDef {
	return []api.ColumnDef{
		clicky.Column("repo").Label("Repository").Build(),
		clicky.Column("name").Label("Workspace").Build(),
		clicky.Column("lastUsed").Label("Last used").Build(),
		clicky.Column("state").Label("State").Build(),
		clicky.Column("path").Label("Path").Build(),
	}
}

func (r WorkspaceRow) Row() map[string]any {
	name := clicky.Text(r.Name, "font-mono")
	if r.Current {
		name = name.Append(" (this checkout)", "text-muted")
	}
	lastUsed := ""
	if !r.LastUsed.IsZero() {
		lastUsed = r.LastUsed.Local().Format(time.DateTime)
	}
	state := clicky.Text("not synced", "text-muted")
	switch {
	case r.Busy:
		state = clicky.Text("busy", "text-yellow-600")
	case r.Synced:
		state = clicky.Text("synced", "text-green-600")
	}
	return map[string]any{"repo": r.Repo, "name": name, "lastUsed": lastUsed, "state": state, "path": clicky.Text(r.Path, "font-mono")}
}

func runRemoteWorkspaces(ctx context.Context, opts RemoteWorkspacesOptions) (any, error) {
	name, err := runnerName(opts.Args, "workspaces")
	if err != nil {
		return nil, err
	}
	if cfg, err := workspaceSSH(name); err != nil {
		return nil, err
	} else if cfg != nil {
		return nil, workspaceSession(ctx, *cfg, workspaceauth.Request{Op: "list", Repo: opts.Repo})
	}
	remote, err := preparedRunner(ctx, "workspaces", name)
	if err != nil {
		return nil, err
	}
	infos, err := remote.Workspaces(ctx, opts.Repo)
	if err != nil {
		return nil, err
	}
	current, err := remote.Key(ctx)
	if err != nil {
		return nil, err
	}
	rows := WorkspaceRows{}
	for _, info := range infos {
		rows = append(rows, WorkspaceRow{WorkspaceInfo: info, Current: runner.WorkspaceKey{Repo: info.Repo, Name: info.Name} == current})
	}
	return rows, nil
}

func runRemoteWorkspaceRemove(ctx context.Context, opts RemoteWorkspaceRemoveOptions) (any, error) {
	if len(opts.Args) != 2 {
		return nil, fmt.Errorf("usage: gavel remote workspaces rm <runner> <workspace> [--repo <repo>], got %d arguments", len(opts.Args))
	}
	if cfg, err := workspaceSSH(opts.Args[0]); err != nil {
		return nil, err
	} else if cfg != nil {
		r := workspaceauth.Request{Op: "remove", Repo: opts.Repo, Name: opts.Args[1]}
		if opts.Repo == "" {
			r, err = workspaceRequest(ctx, *cfg, remoteExecRequest{verb: "remove", workspace: opts.Args[1]})
			if err != nil {
				return nil, err
			}
		}
		return nil, workspaceSession(ctx, *cfg, r)
	}
	remote, err := preparedRunner(ctx, "workspaces", opts.Args[0])
	if err != nil {
		return nil, err
	}
	key := runner.WorkspaceKey{Repo: opts.Repo, Name: opts.Args[1]}
	if key.Repo == "" {
		current, err := remote.Key(ctx)
		if err != nil {
			return nil, err
		}
		key.Repo = current.Repo
	}
	if err := remote.RemoveWorkspace(ctx, key); err != nil {
		return nil, err
	}
	return clicky.Text("Removed workspace ").Append(key.String(), "font-mono").Append(" from ").Append(remote.Name(), "font-bold"), nil
}

// preparedRunner is the named runner started and attached for verb, which
// must work on its kind.
func preparedRunner(ctx context.Context, verb, name string) (*runner.Remote, error) {
	r, err := runnerFor(verb, name, "")
	if err != nil {
		return nil, err
	}
	return r.resolver.Prepare(ctx, name)
}
