package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"

	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// RemoteTargetConfigOptions are the flags of `remote target add` and `edit`:
// every form field, so both run without a terminal.
type RemoteTargetConfigOptions struct {
	Args        []string `json:"-" args:"true"`
	Runtime     string   `json:"runtime,omitempty" flag:"runtime" help:"docker, podman or kubernetes"`
	Image       string   `json:"image,omitempty" flag:"image" help:"Container image; its entrypoint is replaced with sleep infinity"`
	Network     string   `json:"network,omitempty" flag:"network" help:"docker/podman: network the container joins"`
	Volume      []string `json:"volume,omitempty" flag:"volume" help:"docker/podman: volume mount, as docker run -v takes it"`
	Context     string   `json:"context,omitempty" flag:"context" help:"kubernetes: context of the local kubeconfig; default its current context"`
	Connection  string   `json:"connection,omitempty" flag:"connection" help:"kubernetes: connection:// ref to a kubernetes connection, instead of a kubeconfig context"`
	Namespace   string   `json:"namespace,omitempty" flag:"namespace" help:"kubernetes: pod namespace; default the context's namespace"`
	Workdir     string   `json:"workdir,omitempty" flag:"workdir" help:"Absolute remote root; the workspace syncs to <workdir>/src (default /workspace)"`
	SyncMode    string   `json:"syncMode,omitempty" flag:"sync-mode" help:"auto, git or rsync (default auto)"`
	SyncDown    []string `json:"syncDown,omitempty" flag:"sync-down" help:"Path or doublestar glob pulled back after each step (default .gavel/)"`
	SyncExclude []string `json:"syncExclude,omitempty" flag:"sync-exclude" help:"Extra rsync exclude"`
	EnvForward  []string `json:"envForward,omitempty" flag:"env-forward" help:"Client variable, or NAME_* prefix, forwarded to the target"`
	EnvSet      []string `json:"envSet,omitempty" flag:"env-set" help:"NAME=value set on the target"`
	Project     bool     `json:"project,omitempty" flag:"project" help:"Write the repository's .gavel.yaml instead of ~/.gavel.yaml"`
	Yes         bool     `json:"yes,omitempty" flag:"yes" help:"Never prompt: take every value from flags and fail on a missing one"`
	Force       bool     `json:"force,omitempty" flag:"force" help:"add: replace a target of the same name"`
	Start       bool     `json:"start,omitempty" flag:"start" help:"Start, probe and provision the target after writing it"`
}

// RemoteTargetRemoveOptions are the flags of `remote target rm`.
type RemoteTargetRemoveOptions struct {
	Args    []string `json:"-" args:"true"`
	Project bool     `json:"project,omitempty" flag:"project" help:"Remove it from the repository's .gavel.yaml instead of ~/.gavel.yaml"`
}

func addRemoteTargetConfigCommands(cmd *cobra.Command) {
	add := clicky.AddNamedCommandWithContext("add", cmd, RemoteTargetConfigOptions{}, func(ctx context.Context, opts RemoteTargetConfigOptions) (any, error) {
		return configureTarget(ctx, opts, false)
	})
	add.Aliases, add.Short = []string{"create"}, "Configure a new target, interactively on a terminal"
	add.Example = "  gavel remote target add\n  gavel remote target add linux --runtime docker --image golang:1.24 --yes --start\n" +
		"  gavel remote target add pods --runtime kubernetes --context kind-dev --namespace ci --image golang:1.24 --project --yes"
	edit := clicky.AddNamedCommandWithContext("edit", cmd, RemoteTargetConfigOptions{}, func(ctx context.Context, opts RemoteTargetConfigOptions) (any, error) {
		return configureTarget(ctx, opts, true)
	})
	edit.Short, edit.Example = "Change a target, starting from its configuration", "  gavel remote target edit linux\n  gavel remote target edit linux --image golang:1.25 --yes"
	rm := clicky.AddNamedCommandWithContext("rm", cmd, RemoteTargetRemoveOptions{}, runRemoteTargetRemove)
	rm.Short, rm.Example = "Remove a target from the config; its container or pod is left as is", "  gavel remote target stop linux\n  gavel remote target rm linux"
}

func runRemoteTargetRemove(_ context.Context, opts RemoteTargetRemoveOptions) (any, error) {
	name, err := targetName(opts.Args, "rm")
	if err != nil {
		return nil, err
	}
	path, err := targetConfigPath(opts.Project)
	if err != nil {
		return nil, err
	}
	if err := verify.RemoveTarget(path, name); err != nil {
		return nil, err
	}
	return clicky.Text("Removed remote target ").Append(name, "font-bold").Append(" from ").Append(path, "font-mono"), nil
}

// targetConfig is the target an add or edit writes, and where.
type targetConfig struct {
	path, name        string
	edit, interactive bool
	// base is the target the form applies to: the existing one when editing.
	base verify.RemoteTarget
}

func configureTarget(ctx context.Context, opts RemoteTargetConfigOptions, edit bool) (any, error) {
	if edit && opts.Force {
		return nil, errors.New("--force is for add; edit always changes the existing target")
	}
	flags, err := opts.form()
	if err != nil {
		return nil, err
	}
	c, err := loadTargetConfig(opts, edit)
	if err != nil {
		return nil, err
	}
	form := verify.NewTargetForm(c.base).Merge(flags)
	if c.interactive {
		if form, err = promptTarget(ctx, &c, opts.Force, form); err != nil {
			return nil, err
		}
	} else if missing := form.Missing(); len(missing) > 0 {
		return nil, fmt.Errorf("remote target %s: set --%s (without a terminal or with --yes nothing is asked)", c.name, strings.Join(missing, " and --"))
	}
	t, err := form.Target(c.base)
	if err != nil {
		return nil, fmt.Errorf("remote target %s: %w", c.name, err)
	}
	if c.interactive {
		if err := confirmTargetWrite(ctx, c, t); err != nil {
			return nil, err
		}
	}
	if err := verify.UpsertTarget(c.path, c.name, t); err != nil {
		return nil, err
	}
	written := clicky.Text("Wrote remote target ").Append(c.name, "font-bold").Append(" to ").Append(c.path, "font-mono")
	if !opts.Start {
		return written, nil
	}
	return startWrittenTarget(ctx, c.name, t, written)
}

// loadTargetConfig resolves the config file and the named target; without a
// name (add on a terminal) the form asks for one.
func loadTargetConfig(opts RemoteTargetConfigOptions, edit bool) (targetConfig, error) {
	command := map[bool]string{false: "add", true: "edit"}[edit]
	c := targetConfig{edit: edit, interactive: !opts.Yes && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))}
	switch {
	case len(opts.Args) == 1:
		c.name = opts.Args[0]
	case len(opts.Args) > 1 || edit || !c.interactive:
		return c, fmt.Errorf("usage: gavel remote target %s <name>, got %d arguments", command, len(opts.Args))
	}
	var err error
	if c.path, err = targetConfigPath(opts.Project); err != nil {
		return c, err
	}
	if c.name == "" {
		return c, nil
	}
	return c, c.readExisting(opts.Force)
}

// readExisting loads the named target: add refuses one already there unless
// force replaces it (from scratch), edit needs it.
func (c *targetConfig) readExisting(force bool) error {
	if err := verify.ValidateTargetName(c.name); err != nil {
		return err
	}
	existing, found, err := verify.ReadTarget(c.path, c.name)
	switch {
	case err != nil:
		return err
	case c.edit && !found:
		return fmt.Errorf("no remote target %s in %s (a target in the repository's .gavel.yaml needs --project)", c.name, c.path)
	case !c.edit && found && !force:
		return fmt.Errorf("remote target %s is already in %s: change it with `gavel remote target edit %s`, or add --force to replace it", c.name, c.path, c.name)
	case c.edit:
		c.base = existing
	}
	return nil
}

// targetConfigPath is ~/.gavel.yaml, or with project the .gavel.yaml at the
// working directory's git root (else the directory itself).
func targetConfigPath(project bool) (string, error) {
	if !project {
		return verify.HomeConfigPath()
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := utils.FindGitRoot(wd)
	if root == "" {
		root = wd
	}
	return filepath.Join(root, verify.GavelConfigFileName), nil
}

// form is the flags as form values; an unset flag leaves its field empty.
func (o RemoteTargetConfigOptions) form() (verify.TargetForm, error) {
	if o.Context != "" && o.Connection != "" {
		return verify.TargetForm{}, errors.New("set one of --context and --connection")
	}
	if o.Connection != "" && !strings.HasPrefix(o.Connection, "connection://") {
		return verify.TargetForm{}, fmt.Errorf("--connection %q: want a connection:// ref", o.Connection)
	}
	if strings.HasPrefix(o.Context, "connection://") {
		return verify.TargetForm{}, fmt.Errorf("--context %q is a connection ref: pass it as --connection", o.Context)
	}
	set, err := parseEnvSet(o.EnvSet)
	if err != nil {
		return verify.TargetForm{}, err
	}
	return verify.TargetForm{Runtime: o.Runtime, Image: o.Image, Network: o.Network, Volumes: o.Volume, Cluster: o.Context + o.Connection,
		Namespace: o.Namespace, WorkDir: o.Workdir, SyncMode: o.SyncMode, SyncDown: o.SyncDown, SyncExclude: o.SyncExclude,
		EnvForward: o.EnvForward, EnvSet: set}, nil
}

func parseEnvSet(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	set := map[string]string{}
	for _, pair := range pairs {
		name, value, ok := strings.Cut(pair, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("--env-set %q: want NAME=value", pair)
		}
		set[name] = value
	}
	return set, nil
}

// startWrittenTarget starts, probes and provisions the target just written,
// refusing when another config layer overrides it.
func startWrittenTarget(ctx context.Context, name string, written verify.RemoteTarget, wrote api.Text) (any, error) {
	cfg, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	want, err := yaml.Marshal(written)
	if err != nil {
		return nil, err
	}
	got, err := yaml.Marshal(cfg.Targets[name])
	if err != nil {
		return nil, err
	}
	if string(want) != string(got) {
		return nil, fmt.Errorf("remote target %s: another .gavel.yaml layer overrides the one written, so --start would start that one; check gavel remote target list", name)
	}
	resolver, err := newTargetResolver()
	if err != nil {
		return nil, err
	}
	remote, err := resolver.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	platform := remote.Platform().OS + "/" + remote.Platform().Arch
	return wrote.NewLine().Append("Started ").Append(name, "font-bold").Append(": ").Append(platform, "font-mono").
		Append(", syncing with ").Append(remote.Syncer(), "font-bold"), nil
}
