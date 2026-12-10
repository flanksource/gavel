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
	Short:   "Install, update, check and remove remote offload runners",
	Long:    remoteIntro().ANSI(),
	Example: remoteExample,
}

type RemoteAddOptions struct {
	Args         []string `json:"-" args:"true"`
	Port         int      `json:"port" flag:"port" help:"The runner's gavel ssh port" default:"2222"`
	Repo         string   `json:"repo,omitempty" flag:"repo" help:"Runner repository path; default <owner>/<repo> from origin, else the directory name"`
	System       bool     `json:"system,omitempty" flag:"system" help:"Install a root systemd service via sudo instead of a user-level service"`
	Identity     string   `json:"identity,omitempty" flag:"identity" help:"Private key to authorize; default ~/.ssh/id_ed25519, else the first ssh-agent key"`
	CreateKey    bool     `json:"createKey,omitempty" flag:"create-key" help:"When the runner accepts no existing key, create ~/.ssh/id_ed25519 WITHOUT A PASSPHRASE and without asking (for scripts); on a terminal add asks first and ssh-keygen lets you pick a passphrase"`
	Dependencies bool     `json:"dependencies,omitempty" flag:"dependencies" help:"Have the runner upgrade an old git (Debian and Ubuntu: git-core PPA or backports, via sudo apt-get) without asking; on a terminal add asks first"`
	Binary       string   `json:"binary,omitempty" flag:"binary" help:"gavel binary to upload, skipping the build or download"`
	Version      string   `json:"version,omitempty" flag:"version" help:"Release tag to download; default this gavel's version"`
	SSHConfig    string   `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh config file for the bootstrap ssh/scp (ssh -F); default ~/.ssh/config"`
	DryRun       bool     `json:"dryRun,omitempty" flag:"dry-run" help:"Run only the read-only checks and report what would change"`
	Only         string   `json:"only,omitempty" flag:"only" help:"Run only these comma-separated steps: binary, authorize, host-key, install, config"`
	Skip         string   `json:"skip,omitempty" flag:"skip" help:"Skip these comma-separated steps: binary, authorize, host-key, install, config"`
}

type RemoteUpdateOptions struct {
	Args         []string `json:"-" args:"true"`
	SSHPort      int      `json:"sshPort" flag:"ssh-port" help:"The host's bootstrap ssh port" default:"22"`
	SSHConfig    string   `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh config file for the bootstrap ssh/scp (ssh -F); default ~/.ssh/config"`
	System       bool     `json:"system,omitempty" flag:"system" help:"The runner was installed with --system"`
	Dependencies bool     `json:"dependencies,omitempty" flag:"dependencies" help:"Have the runner upgrade an old git (Debian and Ubuntu: git-core PPA or backports, via sudo apt-get) without asking; on a terminal update asks first"`
	Binary       string   `json:"binary,omitempty" flag:"binary" help:"gavel binary to upload, skipping the build or download"`
	Version      string   `json:"version,omitempty" flag:"version" help:"Release tag to download; default this gavel's version"`
	DryRun       bool     `json:"dryRun,omitempty" flag:"dry-run" help:"Run only the read-only checks and report what would change"`
	Only         string   `json:"only,omitempty" flag:"only" help:"Run only these comma-separated steps (default binary, install, config): binary, authorize, host-key, install, config"`
	Skip         string   `json:"skip,omitempty" flag:"skip" help:"Skip these comma-separated steps of binary, install, config"`
}

type RemoteStatusOptions struct {
	Args []string `json:"-" args:"true"`
}

type RemoteRemoveOptions struct {
	Args      []string `json:"-" args:"true"`
	Uninstall bool     `json:"uninstall,omitempty" flag:"uninstall" help:"Also stop and remove the runner's gavel ssh service over ssh"`
	SSHPort   int      `json:"sshPort" flag:"ssh-port" help:"The host's bootstrap ssh port, for --uninstall" default:"22"`
	SSHConfig string   `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh config file for the bootstrap ssh, for --uninstall (ssh -F); default ~/.ssh/config"`
	System    bool     `json:"system,omitempty" flag:"system" help:"The runner was installed with --system"`
	DryRun    bool     `json:"dryRun,omitempty" flag:"dry-run" help:"Print every step without running it"`
}

func init() {
	rootCmd.AddCommand(remoteCmd)
	add := clicky.AddNamedCommandWithContext("add", remoteCmd, RemoteAddOptions{}, runRemoteAdd)
	add.Short, add.Example = "Install gavel on a host and register it as a runner", remoteAddExample
	update := clicky.AddNamedCommandWithContext("update", remoteCmd, RemoteUpdateOptions{}, runRemoteUpdate)
	update.Short, update.Example = "Rebuild or download gavel and converge a runner onto it", remoteUpdateExample
	status := clicky.AddNamedCommandWithContext("status", remoteCmd, RemoteStatusOptions{}, runRemoteStatus)
	status.Short, status.Example = "Handshake with runners and compare their version with this gavel", remoteStatusExample
	doctorCmd := clicky.AddNamedCommandWithContext("doctor", remoteCmd, RemoteDoctorOptions{}, runRemoteDoctor)
	doctorCmd.Short, doctorCmd.Example = "Check that runners can run this checkout's test frameworks and linters", remoteDoctorExample
	rm := clicky.AddNamedCommandWithContext("rm", remoteCmd, RemoteRemoveOptions{}, runRemoteRemove)
	rm.Short, rm.Example = "Remove a runner, optionally uninstalling its service", remoteRemoveExample
	remoteCmd.AddCommand(newRemoteTargetCommand())
	rootCmd.AddCommand(newRemoteTargetRSHCommand(), newRemoteTargetGlobCommand())
	// Colours help on a terminal and strips the styled Long text otherwise; subcommands inherit it.
	clicky.SetColoredHelp(remoteCmd, clicky.DefaultHelpTheme())
}

// homeRunnerStore reads and edits runners in ~/.gavel.yaml, keeping its comments.
type homeRunnerStore struct{}

func (homeRunnerStore) HomeRunner(name string) (verify.RemoteRunner, bool, error) {
	return verify.HomeRunner(name)
}

func (homeRunnerStore) UpsertHomeRunner(name string, runner verify.RemoteRunner) error {
	return verify.UpsertHomeRunner(name, runner)
}

func (homeRunnerStore) RemoveHomeRunner(name string) error {
	return verify.RemoveHomeRunner(name)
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

func runRemoteAdd(ctx context.Context, opts RemoteAddOptions) (any, error) {
	if len(opts.Args) != 2 {
		return nil, fmt.Errorf("usage: gavel remote add <name> <[user@]host[:sshport]>, got %d arguments", len(opts.Args))
	}
	target, err := provision.ParseTarget(opts.Args[1])
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	repo := opts.Repo
	if repo == "" {
		if repo, err = provision.DefaultRepo(ctx, p.Runner, p.WorkDir); err != nil {
			return nil, fmt.Errorf("derive --repo: %w", err)
		}
	}
	return p.Add(ctx, provision.AddOptions{
		Name: opts.Args[0], Target: target, SSHConfig: opts.SSHConfig, Port: opts.Port, Repo: repo, System: opts.System,
		Identity: opts.Identity, CreateKey: opts.CreateKey, Dependencies: opts.Dependencies, DryRun: opts.DryRun,
		Binary: provision.BinaryOptions{Binary: opts.Binary, Version: opts.Version},
		Only:   provision.ParseStepList(opts.Only), Skip: provision.ParseStepList(opts.Skip),
	})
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

func runRemoteUpdate(ctx context.Context, opts RemoteUpdateOptions) (any, error) {
	if len(opts.Args) != 1 {
		return nil, fmt.Errorf("usage: gavel remote update <name>, got %d arguments", len(opts.Args))
	}
	runner, err := configuredRunner(opts.Args[0])
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	return p.Update(ctx, provision.UpdateOptions{
		ManageOptions: provision.ManageOptions{Name: opts.Args[0], Runner: runner, SSHPort: opts.SSHPort, SSHConfig: opts.SSHConfig, System: opts.System, DryRun: opts.DryRun},
		Binary:        provision.BinaryOptions{Binary: opts.Binary, Version: opts.Version},
		Dependencies:  opts.Dependencies,
		Only:          provision.ParseStepList(opts.Only),
		Skip:          provision.ParseStepList(opts.Skip),
	})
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
	name := ""
	if len(opts.Args) == 1 {
		name = opts.Args[0]
	}
	// An untyped nil keeps clicky from rendering an empty table above the error.
	report, err := p.Status(ctx, runners, name)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func runRemoteRemove(ctx context.Context, opts RemoteRemoveOptions) (any, error) {
	if len(opts.Args) != 1 {
		return nil, fmt.Errorf("usage: gavel remote rm <name>, got %d arguments", len(opts.Args))
	}
	runner, err := configuredRunner(opts.Args[0])
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	return p.Remove(ctx, provision.RemoveOptions{
		ManageOptions: provision.ManageOptions{Name: opts.Args[0], Runner: runner, SSHPort: opts.SSHPort, SSHConfig: opts.SSHConfig, System: opts.System, DryRun: opts.DryRun},
		Uninstall:     opts.Uninstall,
	})
}
