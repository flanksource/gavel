package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

type RemoteStartOptions struct {
	Args     []string `json:"-" args:"true"`
	Recreate bool     `json:"recreate,omitempty" flag:"recreate" help:"Remove the container or pod first, e.g. after its config changed"`
}

type RemoteSyncOptions struct {
	Args      []string `json:"-" args:"true"`
	Down      bool     `json:"down,omitempty" flag:"down" help:"Copy the runner's sync.down paths back instead of syncing the workspace up"`
	Workspace string   `json:"workspace,omitempty" flag:"workspace" help:"Workspace on the runner to sync; default one per git origin and branch"`
}

// workspaceFlagHelp is the --workspace help of exec and shell.
const workspaceFlagHelp = "Workspace on the runner to run in; default one per git origin and branch, as gavel remote sync left it"

// remoteVerbKinds are the runner kinds each lifecycle verb works on; any
// other kind fails naming it. ssh runners reach start, stop, sync and exec
// through their driver, which refuses what a gavel ssh service cannot do.
var remoteVerbKinds = map[string][]string{
	"start":      {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
	"stop":       {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
	"update":     {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
	"sync":       {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
	"exec":       {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
	"shell":      {verify.RunnerDocker, verify.RunnerKubernetes},
	"workspaces": {verify.RunnerSSH, verify.RunnerDocker, verify.RunnerKubernetes, verify.RunnerSubstrate},
}

// remoteKindNotes say why a kind lacks a verb.
var remoteKindNotes = map[string]string{
	verify.RunnerSSH:       "ssh runners run gavel subcommands only",
	verify.RunnerSubstrate: "substrate does not provide a terminal",
	verify.RunnerHTTPS:     "an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in",
}

// checkVerbKind fails unless verb works on a runner of kind.
func checkVerbKind(verb, name, kind string) error {
	allowed, ok := remoteVerbKinds[verb]
	if !ok {
		panic(fmt.Sprintf("gavel remote: no runner kinds declared for verb %q", verb))
	}
	if slices.Contains(allowed, kind) {
		return nil
	}
	return fmt.Errorf("gavel remote %s: runner %s is %s: %s works on %s runners (%s)",
		verb, name, kind, verb, strings.Join(allowed, ", "), remoteKindNotes[kind])
}

func addRemoteLifecycleCommands(cmd *cobra.Command) {
	start := clicky.AddNamedCommandWithContext("start", cmd, RemoteStartOptions{}, runRemoteStart)
	start.Short, start.Example = "Start a docker or kubernetes runner's container or pod", "  gavel remote start linux\n  gavel remote start linux --recreate"
	stop := clicky.AddNamedCommandWithContext("stop", cmd, RemoteStatusOptions{}, runRemoteStop)
	stop.Short = "Stop a docker or kubernetes runner (a container stops, a pod is deleted, killing its detached fixture runs)"
	sync := clicky.AddNamedCommandWithContext("sync", cmd, RemoteSyncOptions{}, runRemoteSync)
	sync.Short = "Sync the workspace to its workspace on a runner, or its outputs back"
	sync.Example = "  gavel remote sync linux\n  gavel remote sync linux --down\n  gavel remote sync linux --workspace scratch"
	execCmd := &cobra.Command{
		Use: "exec <name> -- <command...>", Short: "Run a command in the synced workspace on a runner (on ssh runners: gavel subcommands only)", Args: cobra.MinimumNArgs(2),
		Example: "  gavel remote exec linux -- go version\n  gavel remote exec linux -t -- htop\n  gavel remote exec builder -- gavel __remote-glob . go.mod",
		RunE: func(cmd *cobra.Command, args []string) error {
			tty, err := cmd.Flags().GetBool("tty")
			if err != nil {
				return err
			}
			return remoteExec(cmd.Context(), remoteExecRequest{verb: "exec", name: args[0], argv: args[1:], tty: tty, workspace: flagString(cmd, "workspace")})
		},
	}
	execCmd.Flags().BoolP("tty", "t", false, "Run the command on a terminal; stdin and stdout must be one")
	execCmd.Flags().String("workspace", "", workspaceFlagHelp)
	cmd.AddCommand(execCmd)
	shell := &cobra.Command{
		Use: "shell <name>", Short: "Open an interactive shell on a terminal in the synced workspace on a hosted SSH, docker or kubernetes runner", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return remoteExec(cmd.Context(), remoteExecRequest{verb: "shell", ref: flagString(cmd, "ref"), name: args[0], tty: true, workspace: flagString(cmd, "workspace"),
				argv: []string{"sh", "-c", "if command -v bash >/dev/null; then exec bash -i; fi; exec sh -i"}})
		},
	}
	shell.Flags().String("ref", "", "Seed ref for a new hosted SSH workspace")
	shell.Flags().String("workspace", "", workspaceFlagHelp)
	cmd.AddCommand(shell)
	addRemoteWorkspacesCommand(cmd)
}

// flagString is a string flag cobra defined, so reading it cannot fail.
func flagString(cmd *cobra.Command, name string) string {
	value, err := cmd.Flags().GetString(name)
	if err != nil {
		panic(fmt.Sprintf("gavel remote %s: flag --%s: %v", cmd.Name(), name, err))
	}
	return value
}

// verbRunner is a configured runner a verb works on, with the resolver that
// opens it.
type verbRunner struct {
	resolver   *runner.Resolver
	name, kind string
}

// runnerFor checks that verb works on the named runner's kind; the resolver
// binds workspace when set, else the current branch's.
func runnerFor(verb, name, workspace string) (verbRunner, error) {
	cfg, err := configuredRunner(name)
	if err != nil {
		return verbRunner{}, err
	}
	if err := checkVerbKind(verb, name, cfg.Kind()); err != nil {
		return verbRunner{}, err
	}
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return verbRunner{}, err
	}
	return verbRunner{resolver: resolver.WithWorkspace(workspace), name: name, kind: cfg.Kind()}, nil
}

// statusReport is the runner's status as a one-row report.
func (r verbRunner) statusReport(ctx context.Context) provision.StatusReport {
	row := containerStatus(r.resolver)(ctx, r.name)
	row.Name, row.Kind = r.name, r.kind
	return provision.StatusReport{row}
}

func runRemoteStart(ctx context.Context, opts RemoteStartOptions) (any, error) {
	return runLifecycle(ctx, "start", opts.Args, func(driver runner.Driver) error {
		return driver.Start(ctx, runner.StartOptions{Recreate: opts.Recreate})
	})
}

func runRemoteStop(ctx context.Context, opts RemoteStatusOptions) (any, error) {
	return runLifecycle(ctx, "stop", opts.Args, func(driver runner.Driver) error { return driver.Stop(ctx) })
}

// runLifecycle runs change on the named runner's driver, then reports its status.
func runLifecycle(ctx context.Context, verb string, args []string, change func(runner.Driver) error) (any, error) {
	name, err := runnerName(args, verb)
	if err != nil {
		return nil, err
	}
	r, err := runnerFor(verb, name, "")
	if err != nil {
		return nil, err
	}
	driver, err := r.resolver.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := change(driver); err != nil {
		return nil, err
	}
	return r.statusReport(ctx), nil
}

// recreateRunner is update of a docker or kubernetes runner: its container
// or pod is recreated from the current config and gavel provisioned on it.
func recreateRunner(ctx context.Context, name string) (any, error) {
	r, err := runnerFor("update", name, "")
	if err != nil {
		return nil, err
	}
	driver, err := r.resolver.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := driver.Start(ctx, runner.StartOptions{Recreate: true}); err != nil {
		return nil, err
	}
	if _, err := r.resolver.Resolve(ctx, name); err != nil {
		return nil, err
	}
	return r.statusReport(ctx), nil
}

// containerStatus reads a docker or kubernetes runner's state; a running one
// is probed for its platform and syncer. A failure is the row's error.
func containerStatus(resolver *runner.Resolver) provision.ContainerStatus {
	return func(ctx context.Context, name string) provision.StatusRow {
		driver, err := resolver.Open(ctx, name)
		if err != nil {
			return provision.StatusRow{State: provision.StateError, Error: err.Error()}
		}
		status, err := driver.Status(ctx)
		if err != nil {
			return provision.StatusRow{State: provision.StateError, Error: err.Error()}
		}
		row := provision.StatusRow{State: status.State, Ref: status.Ref}
		if status.Stale() {
			row.Hint = fmt.Sprintf("started from spec %s, config wants %s: run gavel remote start %s --recreate", status.Spec, status.Want, name)
		}
		if status.State != runner.StateRunning {
			return row
		}
		remote, err := resolver.Attach(ctx, driver)
		if err != nil {
			row.Error = err.Error()
			return row
		}
		row.Platform, row.Sync = remote.Platform().OS+"/"+remote.Platform().Arch, remote.Syncer()
		return row
	}
}

func runRemoteSync(ctx context.Context, opts RemoteSyncOptions) (any, error) {
	name, err := runnerName(opts.Args, "sync")
	if err != nil {
		return nil, err
	}
	r, err := runnerFor("sync", name, opts.Workspace)
	if err != nil {
		return nil, err
	}
	root := r.resolver.WorkDir()
	remote, err := stableWorkspace(ctx, r.resolver, name, opts.Down)
	if err != nil {
		return nil, err
	}
	direction := "up"
	if opts.Down {
		direction, err = "down", remote.SyncDown(ctx, root, nil)
	} else {
		err = remote.SyncUp(ctx, root, nil)
	}
	if err != nil {
		return nil, err
	}
	return clicky.Text("Synced ").Append(root, "font-mono").Append(" "+direction+" with ").Append(remote.Syncer(), "font-bold").
		Append(" (").Append(name+":"+remote.SourceDir(), "font-mono").Append(")"), nil
}

// stableWorkspace is the named runner bound to the work dir's stable
// workspace, which outlives the command. Provisioned resolves gavel on the
// runner first (sync down expands sync.down with it); otherwise the runner is
// only started.
func stableWorkspace(ctx context.Context, resolver *runner.Resolver, name string, provisioned bool) (runnerapi.Runner, error) {
	if provisioned {
		return resolver.Resolve(ctx, name)
	}
	prepared, err := resolver.Prepare(ctx, name)
	if err != nil {
		return nil, err
	}
	return prepared.Stable(ctx)
}

// remoteExecRequest is one gavel remote exec or shell.
type remoteExecRequest struct {
	verb, name, workspace, ref string
	argv                       []string
	tty                        bool
}

// remoteExec runs argv in the runner's stable workspace with the runner's
// env and stdio, on a remote terminal when tty is set, exiting with its code.
func remoteExec(ctx context.Context, req remoteExecRequest) error {
	if req.tty {
		if err := requireLocalTerminal(); err != nil {
			return fmt.Errorf("remote runner %s: a terminal session needs one locally: %w; run `gavel remote exec %s -- <command>` without -t instead", req.name, err, req.name)
		}
	}
	if cfg, err := workspaceSSH(req.name); err != nil {
		return err
	} else if cfg != nil {
		return workspaceExec(ctx, *cfg, req)
	}
	if req.ref != "" {
		return errors.New("--ref requires a hosted workspace SSH runner")
	}
	r, err := runnerFor(req.verb, req.name, req.workspace)
	if err != nil {
		return err
	}
	remote, err := stableWorkspace(ctx, r.resolver, req.name, false)
	if err != nil {
		return err
	}
	code, err := execInWorkspace(ctx, r.kind, remote, req.argv, req.tty)
	if err != nil {
		return err
	}
	if code != 0 {
		os.Exit(code)
	}
	return nil
}

// execInWorkspace runs argv with the local stdio in the runner's workspace.
func execInWorkspace(ctx context.Context, kind string, remote runnerapi.Runner, argv []string, tty bool) (int, error) {
	// An ssh runner's source directory is server-managed.
	if kind != verify.RunnerSSH {
		if err := ensureSourceDir(ctx, remote.Name(), remote); err != nil {
			return 0, err
		}
	}
	req := runnerapi.ExecRequest{Argv: argv, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
	if tty {
		return execOnTerminal(ctx, remote, req)
	}
	return remote.Exec(ctx, req)
}

// ensureSourceDir creates a container runner's source directory, which a
// command runs in before the first sync.
func ensureSourceDir(ctx context.Context, name string, remote runnerapi.Runner) error {
	code, err := remote.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"mkdir", "-p", remote.SourceDir()}, Dir: "/", Stderr: os.Stderr})
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("remote runner %s: create %s: mkdir exited %d", name, remote.SourceDir(), code)
	}
	return nil
}

// execOnTerminal runs req on a remote terminal, the local one in raw mode
// until it returns.
func execOnTerminal(ctx context.Context, remote runnerapi.Runner, req runnerapi.ExecRequest) (int, error) {
	sizes, restore, err := openLocalTerminal()
	if err != nil {
		return 0, fmt.Errorf("remote runner %s: %w", remote.Name(), err)
	}
	req.TTY, req.Resize = true, sizes
	code, err := remote.Exec(ctx, req)
	return code, errors.Join(err, restore())
}
