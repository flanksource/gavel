package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/api/icons"
	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/target"
	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

type RemoteTargetNameOptions struct {
	Args []string `json:"-" args:"true"`
}

type RemoteTargetStartOptions struct {
	Args     []string `json:"-" args:"true"`
	Recreate bool     `json:"recreate,omitempty" flag:"recreate" help:"Remove the container or pod first, e.g. after its config changed"`
}

type RemoteTargetSyncOptions struct {
	Args []string `json:"-" args:"true"`
	Down bool     `json:"down,omitempty" flag:"down" help:"Copy the target's sync.down paths back instead of syncing the workspace up"`
}

func newRemoteTargetCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "target", Short: "Start, stop, sync and exec into the docker and kubernetes targets fixture steps run on"}
	list := clicky.AddNamedCommandWithContext("list", cmd, RemoteTargetNameOptions{}, runRemoteTargetList)
	list.Short = "List the configured targets"
	start := clicky.AddNamedCommandWithContext("start", cmd, RemoteTargetStartOptions{}, runRemoteTargetStart)
	start.Short, start.Example = "Start a target's container or pod", "  gavel remote target start linux\n  gavel remote target start linux --recreate"
	stop := clicky.AddNamedCommandWithContext("stop", cmd, RemoteTargetNameOptions{}, runRemoteTargetStop)
	stop.Short = "Stop a target (a container stops, a pod is deleted)"
	status := clicky.AddNamedCommandWithContext("status", cmd, RemoteTargetNameOptions{}, runRemoteTargetStatus)
	status.Short = "Show targets' state, platform and chosen syncer"
	sync := clicky.AddNamedCommandWithContext("sync", cmd, RemoteTargetSyncOptions{}, runRemoteTargetSync)
	sync.Short, sync.Example = "Sync the workspace to a target, or its outputs back", "  gavel remote target sync linux\n  gavel remote target sync linux --down"
	execCmd := &cobra.Command{
		Use: "exec <name> -- <command...>", Short: "Run a command in a target's source directory", Args: cobra.MinimumNArgs(2),
		Example: "  gavel remote target exec linux -- go version\n  gavel remote target exec linux -t -- htop",
		RunE: func(cmd *cobra.Command, args []string) error {
			tty, err := cmd.Flags().GetBool("tty")
			if err != nil {
				return err
			}
			return remoteTargetExec(cmd.Context(), args[0], args[1:], tty)
		},
	}
	execCmd.Flags().BoolP("tty", "t", false, "Run the command on a terminal; stdin and stdout must be one")
	cmd.AddCommand(execCmd)
	cmd.AddCommand(&cobra.Command{
		Use: "shell <name>", Short: "Open an interactive shell on a terminal in a target's source directory", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return remoteTargetExec(cmd.Context(), args[0], []string{"sh", "-c", "if command -v bash >/dev/null; then exec bash -i; fi; exec sh -i"}, true)
		},
	})
	addRemoteTargetConfigCommands(cmd)
	return cmd
}

// newRemoteTargetGlobCommand is the command a target's gavel expands
// sync.down with; it prints only the NUL-terminated matches on stdout.
func newRemoteTargetGlobCommand() *cobra.Command {
	return &cobra.Command{
		Use: target.GlobCommand + " <root> <pattern...>", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return target.RunGlobCommand(args, os.Stdout)
		},
	}
}

// newRemoteTargetRSHCommand is the remote shell rsync (-e) and git (ext::)
// reach a target through. It runs the command with no provisioning, so it
// never writes to stdout itself.
func newRemoteTargetRSHCommand() *cobra.Command {
	return &cobra.Command{
		Use: target.RSHCommand + " <target> <command...>", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			resolver, err := newTargetResolver()
			if err != nil {
				return err
			}
			driver, err := resolver.Open(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			code, err := target.RSH(cmd.Context(), driver, args[1:], os.Stdin, os.Stdout, os.Stderr)
			if err != nil {
				return err
			}
			os.Exit(code)
			return nil
		},
	}
}

// newTargetResolver resolves the targets configured for the working
// directory's workspace: its git root, else the directory itself.
func newTargetResolver() (*target.Resolver, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	root := utils.FindGitRoot(wd)
	if root == "" {
		root = wd
	}
	cfg, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find the gavel executable: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find the home directory: %w", err)
	}
	return target.NewResolver(cfg, target.Options{
		WorkDir: root, Executable: self, KubeClient: kubeClientFor(root),
		Binary: provision.BinaryOptions{LocalVersion: version, CacheDir: filepath.Join(home, ".cache", "gavel", "runner-bin"),
			BaseURL: provision.DefaultReleaseBaseURL, HTTPClient: http.DefaultClient, Runner: provision.ExecRunner{}},
	}), nil
}

// kubeClientFor resolves a kubernetes target's connection:// ref against the
// connection catalog workDir sees; without one it uses the target's context
// of the local kubeconfig, "" for its current context.
func kubeClientFor(workDir string) target.KubeClientFunc {
	return func(ctx context.Context, cfg verify.KubernetesTarget) (target.KubeClient, error) {
		ref := cfg.Connection
		if ref == "" {
			loader := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(),
				&clientcmd.ConfigOverrides{CurrentContext: cfg.Context})
			config, err := loader.ClientConfig()
			if err != nil {
				return target.KubeClient{}, err
			}
			namespace, _, err := loader.Namespace()
			if err != nil {
				return target.KubeClient{}, err
			}
			clientset, err := kubernetes.NewForConfig(config)
			return target.KubeClient{Clientset: clientset, Config: config, Namespace: namespace}, err
		}
		catalog, err := dbconn.Catalog(workDir, dbconn.Options{})
		if err != nil {
			return target.KubeClient{}, err
		}
		dbctx := catalog.Attach(dbcontext.NewContext(ctx))
		clientset, config, err := connection.KubernetesConnection{KubeconfigConnection: connection.KubeconfigConnection{ConnectionName: ref}}.Populate(dbctx, false)
		if err != nil {
			return target.KubeClient{}, err
		}
		namespace, err := connection.KubernetesNamespace(dbctx, ref)
		return target.KubeClient{Clientset: clientset, Config: config, Namespace: namespace}, err
	}
}

func targetName(args []string, command string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("usage: gavel remote target %s <name>, got %d arguments", command, len(args))
	}
	return args[0], nil
}

func runRemoteTargetList(_ context.Context, opts RemoteTargetNameOptions) (any, error) {
	cfg, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	rows := TargetRows{}
	for _, name := range target.NewResolver(cfg, target.Options{}).Names() {
		t := cfg.Targets[name]
		row := TargetRow{Name: name, Root: t.Root(), Sync: t.SyncMode()}
		if t.Docker != nil {
			row.Runtime, row.Image = "docker", t.Docker.Image
		} else if t.Kubernetes != nil {
			row.Runtime, row.Image = "kubernetes", t.Kubernetes.Image
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func runRemoteTargetStart(ctx context.Context, opts RemoteTargetStartOptions) (any, error) {
	name, err := targetName(opts.Args, "start")
	if err != nil {
		return nil, err
	}
	driver, err := openTarget(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := driver.Start(ctx, target.StartOptions{Recreate: opts.Recreate}); err != nil {
		return nil, err
	}
	return targetStatusRow(ctx, name)
}

func runRemoteTargetStop(ctx context.Context, opts RemoteTargetNameOptions) (any, error) {
	name, err := targetName(opts.Args, "stop")
	if err != nil {
		return nil, err
	}
	driver, err := openTarget(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := driver.Stop(ctx); err != nil {
		return nil, err
	}
	return targetStatusRow(ctx, name)
}

func runRemoteTargetStatus(ctx context.Context, opts RemoteTargetNameOptions) (any, error) {
	resolver, err := newTargetResolver()
	if err != nil {
		return nil, err
	}
	names := opts.Args
	if len(names) == 0 {
		names = resolver.Names()
	}
	rows := TargetRows{}
	for _, name := range names {
		row, err := targetStatus(ctx, resolver, name)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func targetStatusRow(ctx context.Context, name string) (TargetRows, error) {
	resolver, err := newTargetResolver()
	if err != nil {
		return nil, err
	}
	row, err := targetStatus(ctx, resolver, name)
	return TargetRows{row}, err
}

// targetStatus reads a target's state; a running one is probed for its
// platform and syncer, a probe or syncer failure shown as its detail.
func targetStatus(ctx context.Context, resolver *target.Resolver, name string) (TargetRow, error) {
	driver, err := resolver.Open(ctx, name)
	if err != nil {
		return TargetRow{}, err
	}
	status, err := driver.Status(ctx)
	if err != nil {
		return TargetRow{}, err
	}
	row := TargetRow{Name: name, Runtime: status.Runtime, State: status.State, Ref: status.Ref}
	if status.Stale() {
		row.Detail = fmt.Sprintf("started from spec %s, config wants %s: run gavel remote target start %s --recreate", status.Spec, status.Want, name)
	}
	if status.State != target.StateRunning {
		return row, nil
	}
	remote, err := resolver.Attach(ctx, driver)
	if err != nil {
		row.Detail = err.Error()
		return row, nil
	}
	row.Platform, row.Sync = remote.Platform().OS+"/"+remote.Platform().Arch, remote.Syncer()
	return row, nil
}

func openTarget(ctx context.Context, name string) (target.Driver, error) {
	resolver, err := newTargetResolver()
	if err != nil {
		return nil, err
	}
	return resolver.Open(ctx, name)
}

func runRemoteTargetSync(ctx context.Context, opts RemoteTargetSyncOptions) (any, error) {
	name, err := targetName(opts.Args, "sync")
	if err != nil {
		return nil, err
	}
	resolver, err := newTargetResolver()
	if err != nil {
		return nil, err
	}
	root := resolver.WorkDir()
	var remote targetapi.Target
	direction := "up"
	if opts.Down {
		// Down expands sync.down with the target's gavel, so it is provisioned.
		if remote, err = resolver.Resolve(ctx, name); err == nil {
			direction, err = "down", remote.SyncDown(ctx, root, nil)
		}
	} else if remote, err = resolver.Prepare(ctx, name); err == nil {
		err = remote.SyncUp(ctx, root, nil)
	}
	if err != nil {
		return nil, err
	}
	return clicky.Text("Synced ").Append(root, "font-mono").Append(" "+direction+" with ").Append(remote.Syncer(), "font-bold").
		Append(" (").Append(name+":"+remote.SourceDir(), "font-mono").Append(")"), nil
}

// remoteTargetExec runs argv in the target's source directory with the
// target's env and stdio, on a remote terminal when tty is set, exiting with
// its code.
func remoteTargetExec(ctx context.Context, name string, argv []string, tty bool) error {
	if tty {
		if err := requireLocalTerminal(); err != nil {
			return fmt.Errorf("remote target %s: a terminal session needs one locally: %w; run `gavel remote target exec %s -- <command>` without -t instead", name, err, name)
		}
	}
	resolver, err := newTargetResolver()
	if err != nil {
		return err
	}
	remote, err := resolver.Prepare(ctx, name)
	if err != nil {
		return err
	}
	code, err := remote.Exec(ctx, targetapi.ExecRequest{Argv: []string{"mkdir", "-p", remote.SourceDir()}, Dir: "/", Stderr: os.Stderr})
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("remote target %s: create %s: mkdir exited %d", name, remote.SourceDir(), code)
	}
	req := targetapi.ExecRequest{Argv: argv, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
	if tty {
		code, err = execOnTerminal(ctx, remote, req)
	} else {
		code, err = remote.Exec(ctx, req)
	}
	if err != nil {
		return err
	}
	if code != 0 {
		os.Exit(code)
	}
	return nil
}

// execOnTerminal runs req on a remote terminal, the local one in raw mode
// until it returns.
func execOnTerminal(ctx context.Context, remote targetapi.Target, req targetapi.ExecRequest) (int, error) {
	sizes, restore, err := openLocalTerminal()
	if err != nil {
		return 0, fmt.Errorf("remote target %s: %w", remote.Name(), err)
	}
	req.TTY, req.Resize = true, sizes
	code, err := remote.Exec(ctx, req)
	return code, errors.Join(err, restore())
}

// TargetRow is one target in list and status output.
type TargetRow struct {
	Name     string `json:"name"`
	Runtime  string `json:"runtime,omitempty"`
	Image    string `json:"image,omitempty"`
	Root     string `json:"workdir,omitempty"`
	State    string `json:"state,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Platform string `json:"platform,omitempty"`
	Sync     string `json:"sync,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// TargetRows renders as a table, then each target's detail.
type TargetRows []TargetRow

func (r TargetRows) Pretty() api.Text {
	text := api.Text{}.Add(api.NewTableFrom(r))
	for _, row := range r {
		if row.Detail != "" {
			text = text.NewLine().Append(row.Name, "font-bold").Append(": ").Append(row.Detail, "text-muted")
		}
	}
	return text
}

func (TargetRow) Columns() []api.ColumnDef {
	return []api.ColumnDef{
		clicky.Column("name").Label("Target").Build(),
		clicky.Column("state").Label("State").Build(),
		clicky.Column("runtime").Label("Runtime").Build(),
		clicky.Column("image").Label("Image").Build(),
		clicky.Column("ref").Label("Container/Pod").Build(),
		clicky.Column("platform").Label("OS/Arch").Build(),
		clicky.Column("sync").Label("Sync").Build(),
		clicky.Column("workdir").Label("Workdir").Build(),
	}
}

func (r TargetRow) Row() map[string]any {
	return map[string]any{"name": clicky.Text(r.Name, "font-bold"), "state": stateMarker(r.State), "runtime": r.Runtime,
		"image": r.Image, "ref": r.Ref, "platform": r.Platform, "sync": r.Sync, "workdir": r.Root}
}

func stateMarker(state string) api.Text {
	switch state {
	case target.StateRunning:
		return api.Text{}.Add(icons.Success).Space().Append(state, "text-green-600")
	case target.StateStopped:
		return api.Text{}.Add(icons.Warning).Space().Append(state, "text-yellow-600")
	case target.StateAbsent:
		return api.Text{}.Append(state, "text-muted")
	}
	return api.Text{}
}
