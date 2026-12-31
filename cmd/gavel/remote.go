package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var remoteCmd = &cobra.Command{
	Use:     "remote",
	Short:   "Add, check, start and remove the remote runners tests, lints and fixture steps run on",
	Long:    remoteIntro().ANSI(),
	Example: remoteExample,
}

type RemoteUpdateOptions struct {
	Args         []string `json:"-" args:"true"`
	SSHPort      int      `json:"sshPort" flag:"ssh-port" help:"ssh: the host's bootstrap ssh port" default:"22"`
	SSHConfig    string   `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh: config file for the bootstrap ssh/scp (ssh -F); default ~/.ssh/config"`
	System       bool     `json:"system,omitempty" flag:"system" help:"ssh: the runner was installed with --system"`
	Dependencies bool     `json:"dependencies,omitempty" flag:"dependencies" help:"ssh: have the runner upgrade an old git (Debian and Ubuntu: git-core PPA or backports, via sudo apt-get) without asking; on a terminal update asks first"`
	Binary       string   `json:"binary,omitempty" flag:"binary" help:"ssh: gavel binary to upload, skipping the build or download"`
	Version      string   `json:"version,omitempty" flag:"version" help:"ssh: release tag to download; default this gavel's version"`
	DryRun       bool     `json:"dryRun,omitempty" flag:"dry-run" help:"ssh: run only the read-only checks and report what would change"`
	Only         string   `json:"only,omitempty" flag:"only" help:"ssh: run only these comma-separated steps (default binary, install, config): binary, authorize, host-key, install, config"`
	Skip         string   `json:"skip,omitempty" flag:"skip" help:"ssh: skip these comma-separated steps of binary, install, config"`
}

type RemoteStatusOptions struct {
	Args []string `json:"-" args:"true"`
}

type RemoteRemoveOptions struct {
	Args      []string `json:"-" args:"true"`
	Uninstall bool     `json:"uninstall,omitempty" flag:"uninstall" help:"ssh: also stop and remove the runner's gavel ssh service over ssh"`
	SSHPort   int      `json:"sshPort" flag:"ssh-port" help:"ssh: the host's bootstrap ssh port, for --uninstall" default:"22"`
	SSHConfig string   `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh: config file for the bootstrap ssh, for --uninstall (ssh -F); default ~/.ssh/config"`
	System    bool     `json:"system,omitempty" flag:"system" help:"ssh: the runner was installed with --system"`
	DryRun    bool     `json:"dryRun,omitempty" flag:"dry-run" help:"ssh: print every step without running it"`
	Project   bool     `json:"project,omitempty" flag:"project" help:"Remove it from the repository's .gavel.yaml instead of ~/.gavel.yaml (not for ssh runners)"`
}

func init() {
	rootCmd.AddCommand(remoteCmd)
	add := clicky.AddNamedCommandWithContext("add", remoteCmd, RemoteAddOptions{}, runRemoteAdd)
	add.Aliases, add.Short, add.Example = []string{"create"}, "Add a runner: install gavel on a host over ssh, or configure a container, pod or https endpoint", remoteAddExample
	edit := clicky.AddNamedCommandWithContext("edit", remoteCmd, RemoteEditOptions{}, runRemoteEdit)
	edit.Short, edit.Example = "Change a runner's configuration, starting from its current one", remoteEditExample
	list := clicky.AddNamedCommandWithContext("list", remoteCmd, RemoteStatusOptions{}, runRemoteList)
	list.Short = "List the configured runners without contacting them"
	update := clicky.AddNamedCommandWithContext("update", remoteCmd, RemoteUpdateOptions{}, runRemoteUpdate)
	update.Short, update.Example = "Converge a runner onto this gavel: rebuild and upload over ssh, or recreate a container or pod", remoteUpdateExample
	status := clicky.AddNamedCommandWithContext("status", remoteCmd, RemoteStatusOptions{}, runRemoteStatus)
	status.Short, status.Example = "Show every runner's state: ssh handshake, a builder's job slots and your jobs, container or pod state, https config", remoteStatusExample
	doctorCmd := clicky.AddNamedCommandWithContext("doctor", remoteCmd, RemoteDoctorOptions{}, runRemoteDoctor)
	doctorCmd.Short, doctorCmd.Example = "Check that runners can run this checkout's test frameworks and linters, or probe a container's tools", remoteDoctorExample
	rm := clicky.AddNamedCommandWithContext("rm", remoteCmd, RemoteRemoveOptions{}, runRemoteRemove)
	rm.Short, rm.Example = "Remove a runner from the config, optionally uninstalling an ssh runner's service", remoteRemoveExample
	addRemoteLifecycleCommands(remoteCmd)
	addRemoteAttachCommand(remoteCmd)
	rootCmd.AddCommand(newRemoteRSHCommand(), newRemoteGlobCommand())
	// Colours help on a terminal and strips the styled Long text otherwise; subcommands inherit it.
	clicky.SetColoredHelp(remoteCmd, clicky.DefaultHelpTheme())
}

// homeRunnerStore reads and edits runners in ~/.gavel.yaml, keeping its comments.
type homeRunnerStore struct{}

func (homeRunnerStore) HomeRunner(name string) (verify.RemoteRunner, bool, error) {
	path, err := verify.HomeConfigPath()
	if err != nil {
		return verify.RemoteRunner{}, false, err
	}
	return verify.ReadRunner(path, name)
}

func (homeRunnerStore) UpsertHomeRunner(name string, runner verify.RemoteRunner) error {
	path, err := verify.HomeConfigPath()
	if err != nil {
		return err
	}
	return verify.UpsertRunner(path, name, runner)
}

func (homeRunnerStore) RemoveHomeRunner(name string) error {
	path, err := verify.HomeConfigPath()
	if err != nil {
		return err
	}
	return verify.RemoveRunner(path, name)
}

func newProvisioner() (*provision.Provisioner, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find the home directory: %w", err)
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	p := &provision.Provisioner{
		Runner: provision.ExecRunner{}, Store: homeRunnerStore{}, Handshake: remote.Handshake, HandshakeWait: 30 * time.Second,
		LocalHome: home, LocalVersion: version, WorkDir: wd,
		BaseURL: provision.DefaultReleaseBaseURL, HTTPClient: http.DefaultClient, Stderr: os.Stderr,
	}
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) {
		p.Prompter = provision.TerminalPrompter{In: os.Stdin, Out: os.Stderr}
	}
	return p, nil
}

// configuredRunner looks name up in the merged gavel config for the cwd.
func configuredRunner(name string) (verify.RemoteRunner, error) {
	runners, err := configuredRunners()
	if err != nil {
		return verify.RemoteRunner{}, err
	}
	runner, ok := runners[name]
	if !ok {
		names := make([]string, 0, len(runners))
		for configured := range runners {
			names = append(names, configured)
		}
		slices.Sort(names)
		return verify.RemoteRunner{}, fmt.Errorf("no remote runner named %q (configured: %s)", name, strings.Join(names, ", "))
	}
	return runner, nil
}

func configuredRunners() (map[string]verify.RemoteRunner, error) {
	cfg, err := configuredRemote()
	return cfg.Runners, err
}

// configuredRemote is the remote section of the working directory's resolved config.
func configuredRemote() (verify.RemoteConfig, error) {
	wd, err := os.Getwd()
	if err != nil {
		return verify.RemoteConfig{}, err
	}
	cfg, err := verify.LoadGavelConfig(wd)
	if err != nil {
		return verify.RemoteConfig{}, err
	}
	return cfg.Remote, nil
}

// runnerName is the single <name> argument of verb.
func runnerName(args []string, verb string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("usage: gavel remote %s <name>, got %d arguments", verb, len(args))
	}
	return args[0], nil
}

func runRemoteUpdate(ctx context.Context, opts RemoteUpdateOptions) (any, error) {
	name, err := runnerName(opts.Args, "update")
	if err != nil {
		return nil, err
	}
	runner, err := configuredRunner(name)
	if err != nil {
		return nil, err
	}
	if err := checkVerbKind("update", name, runner.Kind()); err != nil {
		return nil, err
	}
	if runner.Kind() != verify.RunnerSSH {
		if err := sshOnlyFlags(name, runner.Kind(), opts.sshFlags()); err != nil {
			return nil, err
		}
		return recreateRunner(ctx, name)
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	return p.Update(ctx, provision.UpdateOptions{
		ManageOptions: provision.ManageOptions{Name: name, Runner: runner, SSHPort: opts.SSHPort, SSHConfig: opts.SSHConfig, System: opts.System, DryRun: opts.DryRun},
		Binary:        provision.BinaryOptions{Binary: opts.Binary, Version: opts.Version},
		Dependencies:  opts.Dependencies,
		Only:          provision.ParseStepList(opts.Only),
		Skip:          provision.ParseStepList(opts.Skip),
	})
}

func (o RemoteUpdateOptions) sshFlags() map[string]bool {
	return map[string]bool{"ssh-port": o.SSHPort != 22, "ssh-config": o.SSHConfig != "", "system": o.System, "dependencies": o.Dependencies,
		"binary": o.Binary != "", "version": o.Version != "", "dry-run": o.DryRun, "only": o.Only != "", "skip": o.Skip != ""}
}

// sshOnlyFlags refuses the ssh-only flags set for a runner of another kind.
func sshOnlyFlags(name, kind string, set map[string]bool) error {
	var flags []string
	for flag, isSet := range set {
		if isSet {
			flags = append(flags, "--"+flag)
		}
	}
	if len(flags) == 0 {
		return nil
	}
	slices.Sort(flags)
	return fmt.Errorf("remote runner %s is %s: %s: only for ssh runners", name, kind, strings.Join(flags, ", "))
}

func runRemoteStatus(ctx context.Context, opts RemoteStatusOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("usage: gavel remote status [name], got %d arguments", len(opts.Args))
	}
	runners, err := configuredRunners()
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return nil, err
	}
	status := provision.StatusOptions{Runners: runners, Container: containerStatus(resolver), Builder: builderStatus(resolver)}
	if len(opts.Args) == 1 {
		status.Name = opts.Args[0]
	}
	// An untyped nil keeps clicky from rendering an empty table above the error.
	report, err := p.Status(ctx, status)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func runRemoteRemove(ctx context.Context, opts RemoteRemoveOptions) (any, error) {
	name, err := runnerName(opts.Args, "rm")
	if err != nil {
		return nil, err
	}
	path, err := runnerConfigPath(opts.Project)
	if err != nil {
		return nil, err
	}
	runner, found, err := verify.ReadRunner(path, name)
	switch {
	case err != nil:
		return nil, err
	case !found:
		return nil, fmt.Errorf("no remote runner %s in %s (a runner in the repository's .gavel.yaml needs --project)", name, path)
	case runner.Kind() == verify.RunnerSSH && opts.Project:
		return nil, fmt.Errorf("remote runner %s is ssh: gavel remote rm removes ssh runners from ~/.gavel.yaml only; delete it from %s by hand", name, path)
	case runner.Kind() != verify.RunnerSSH:
		if err := sshOnlyFlags(name, runner.Kind(), map[string]bool{"uninstall": opts.Uninstall, "ssh-port": opts.SSHPort != 22,
			"ssh-config": opts.SSHConfig != "", "system": opts.System, "dry-run": opts.DryRun}); err != nil {
			return nil, err
		}
		if err := verify.RemoveRunner(path, name); err != nil {
			return nil, err
		}
		return clicky.Text("Removed remote runner ").Append(name, "font-bold").Append(" from ").Append(path, "font-mono"), nil
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	return p.Remove(ctx, provision.RemoveOptions{
		ManageOptions: provision.ManageOptions{Name: name, Runner: runner, SSHPort: opts.SSHPort, SSHConfig: opts.SSHConfig, System: opts.System, DryRun: opts.DryRun},
		Uninstall:     opts.Uninstall,
	})
}
