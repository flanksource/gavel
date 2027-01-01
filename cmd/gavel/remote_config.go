package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// defaultGavelSSHPort is the port a new ssh runner's gavel ssh service listens on.
const defaultGavelSSHPort = 2222

// RemoteAddOptions are the flags of `remote add` (and, as RemoteEditOptions,
// `remote edit`): every form field, so both run without a terminal. Each flag
// applies to the runtimes its help names; one set for another is an error.
type RemoteAddOptions struct {
	Args    []string `json:"-" args:"true"`
	Runtime string   `json:"runtime,omitempty" flag:"runtime" help:"ssh, docker, podman, kubernetes, substrate, proxy or https; default ssh when a host is given"`
	// ssh: provisioning a new runner.
	DashboardPort *int   `json:"dashboardPort,omitempty" flag:"dashboard-port" help:"Private dashboard port served on the SSH runner host"`
	Port          int    `json:"port,omitempty" flag:"port" help:"ssh: the runner's gavel ssh port (default 2222)"`
	System        bool   `json:"system,omitempty" flag:"system" help:"ssh: install a service that starts at boot, via sudo, instead of a user-level service: a systemd unit, or a macOS LaunchDaemon"`
	Identity      string `json:"identity,omitempty" flag:"identity" help:"ssh: private key to authorize; default ~/.ssh/id_ed25519, else the first ssh-agent key"`
	CreateKey     bool   `json:"createKey,omitempty" flag:"create-key" help:"ssh: when the runner accepts no existing key, create ~/.ssh/id_ed25519 WITHOUT A PASSPHRASE and without asking (for scripts); on a terminal add asks first and ssh-keygen lets you pick a passphrase"`
	Dependencies  bool   `json:"dependencies,omitempty" flag:"dependencies" help:"ssh: have the runner upgrade an old git (Debian and Ubuntu: git-core PPA or backports, via sudo apt-get) without asking; on a terminal add asks first"`
	Binary        string `json:"binary,omitempty" flag:"binary" help:"ssh: gavel binary to upload, skipping the build or download"`
	Version       string `json:"version,omitempty" flag:"version" help:"ssh: release tag to download; default this gavel's version"`
	SSHConfig     string `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh: config file for the bootstrap ssh/scp (ssh -F); default ~/.ssh/config"`
	DryRun        bool   `json:"dryRun,omitempty" flag:"dry-run" help:"ssh: run only the read-only checks and report what would change"`
	Only          string `json:"only,omitempty" flag:"only" help:"ssh: run only these comma-separated steps: binary, authorize, host-key, install, config"`
	Skip          string `json:"skip,omitempty" flag:"skip" help:"ssh: skip these comma-separated steps: binary, authorize, host-key, install, config"`
	// https, and editing an ssh runner.
	Workspace string `json:"workspace,omitempty" flag:"workspace" help:"Proxy workspace to retain across executions; omitted for disposable runs"`
	URL       string `json:"url,omitempty" flag:"url" help:"https: the endpoint's https:// url; edit of an ssh runner: its ssh:// url"`
	Backend   string `json:"backend,omitempty" flag:"backend" help:"substrate: backend under sandbox.backends in captain's config"`
	// docker, podman and kubernetes.
	Image                   string   `json:"image,omitempty" flag:"image" help:"docker/kubernetes: container image; its entrypoint is replaced with sleep infinity"`
	Network                 string   `json:"network,omitempty" flag:"network" help:"docker/podman: network the container joins"`
	Volume                  []string `json:"volume,omitempty" flag:"volume" help:"docker/podman: volume mount, as docker run -v takes it"`
	Context                 string   `json:"context,omitempty" flag:"context" help:"kubernetes: context of the local kubeconfig; default its current context"`
	Connection              string   `json:"connection,omitempty" flag:"connection" help:"kubernetes: connection:// ref to a kubernetes connection, instead of a kubeconfig context"`
	Namespace               string   `json:"namespace,omitempty" flag:"namespace" help:"kubernetes: pod namespace; default the context's namespace"`
	Workdir                 string   `json:"workdir,omitempty" flag:"workdir" help:"docker/kubernetes/substrate: absolute remote root; the workspace syncs to <workdir>/src (default /workspace)"`
	SyncMode                string   `json:"syncMode,omitempty" flag:"sync-mode" help:"docker/kubernetes/substrate: auto, git or rsync (default auto)"`
	SyncDown                []string `json:"syncDown,omitempty" flag:"sync-down" help:"docker/kubernetes/substrate, edit of ssh: path or doublestar glob pulled back after each step (default .gavel/)"`
	SyncExclude             []string `json:"syncExclude,omitempty" flag:"sync-exclude" help:"docker/kubernetes/substrate: extra rsync exclude"`
	EnvForward              []string `json:"envForward,omitempty" flag:"env-forward" help:"Client variable, or NAME_* prefix, forwarded to the runner (not on ssh add: edit it afterwards)"`
	EnvSet                  []string `json:"envSet,omitempty" flag:"env-set" help:"NAME=value set on the runner (not on ssh add: edit it afterwards)"`
	CPURequest              string   `json:"cpuRequest,omitempty" flag:"cpu-request" help:"kubernetes: cpu request (default 100m)"`
	CPULimit                string   `json:"cpuLimit,omitempty" flag:"cpu-limit" help:"kubernetes: cpu limit (default 2)"`
	MemoryRequest           string   `json:"memoryRequest,omitempty" flag:"memory-request" help:"kubernetes: memory request (default 128Mi)"`
	MemoryLimit             string   `json:"memoryLimit,omitempty" flag:"memory-limit" help:"kubernetes: memory limit (default 8Gi)"`
	EphemeralStorageRequest string   `json:"ephemeralStorageRequest,omitempty" flag:"ephemeral-storage-request" help:"kubernetes: ephemeral storage request (default unset: kubernetes uses the limit)"`
	EphemeralStorageLimit   string   `json:"ephemeralStorageLimit,omitempty" flag:"ephemeral-storage-limit" help:"kubernetes: ephemeral storage limit (default 20Gi)"`
	Tool                    []string `json:"tool,omitempty" flag:"tool" help:"kubernetes: name=image#/path/in/image copied into the pod by an init container (the image needs cp) and put on PATH as <name>; repeatable, replaces the runner's tools"`
	Start                   bool     `json:"start,omitempty" flag:"start" help:"docker/kubernetes/substrate: start, probe and provision the runner after writing it"`
	// Every runtime but a new ssh runner, which is always written to ~/.gavel.yaml.
	Project bool `json:"project,omitempty" flag:"project" help:"Write the repository's .gavel.yaml instead of ~/.gavel.yaml (not for ssh runners)"`
	Yes     bool `json:"yes,omitempty" flag:"yes" help:"Never prompt: take every value from flags and fail on a missing one"`
	Force   bool `json:"force,omitempty" flag:"force" help:"add: replace a runner of the same name (an ssh runner is repaired by adding it again)"`
}

// RemoteEditOptions are the flags of `remote edit`.
type RemoteEditOptions RemoteAddOptions

func runRemoteAdd(ctx context.Context, opts RemoteAddOptions) (any, error) {
	if len(opts.Args) == 2 {
		if opts.Runtime != "" && opts.Runtime != verify.RuntimeSSH {
			return nil, fmt.Errorf("usage: gavel remote add <name> --runtime %s: a host argument is only for ssh runners", opts.Runtime)
		}
		form := verify.RunnerForm{Runtime: verify.RuntimeSSH, Host: opts.Args[1], Port: opts.Port, Identity: opts.Identity, System: opts.System}
		if err := opts.checkFlags(form.Runtime, false); err != nil {
			return nil, err
		}
		c := runnerConfig{name: opts.Args[0]}
		var err error
		if c.path, err = verify.HomeConfigPath(); err != nil {
			return nil, err
		}
		if err := c.checkAddable(form.Runtime, opts.Force); err != nil {
			return nil, err
		}
		return addSSHRunner(ctx, c.name, form, opts)
	}
	return configureRunner(ctx, opts, false)
}

func runRemoteEdit(ctx context.Context, opts RemoteEditOptions) (any, error) {
	return configureRunner(ctx, RemoteAddOptions(opts), true)
}

// addSSHRunner provisions gavel on form.Host and registers it as name.
func addSSHRunner(ctx context.Context, name string, form verify.RunnerForm, opts RemoteAddOptions) (any, error) {
	target, err := provision.ParseTarget(form.Host)
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	port := form.Port
	if port == 0 {
		port = defaultGavelSSHPort
	}
	return p.Add(ctx, provision.AddOptions{
		Name: name, Target: target, SSHConfig: opts.SSHConfig, Port: port, System: form.System,
		Identity: form.Identity, CreateKey: opts.CreateKey, Dependencies: opts.Dependencies, DryRun: opts.DryRun,
		Binary: provision.BinaryOptions{Binary: opts.Binary, Version: opts.Version},
		Only:   provision.ParseStepList(opts.Only), Skip: provision.ParseStepList(opts.Skip),
	})
}

// runnerConfig is the runner an add or edit writes, and where.
type runnerConfig struct {
	path, name        string
	edit, interactive bool
	// base is the runner the form applies to: the existing one when editing.
	base verify.RemoteRunner
}

func configureRunner(ctx context.Context, opts RemoteAddOptions, edit bool) (any, error) {
	if edit && opts.Force {
		return nil, errors.New("--force is for add; edit always changes the existing runner")
	}
	flags, err := opts.form()
	if err != nil {
		return nil, err
	}
	c, err := loadRunnerConfig(opts, edit)
	if err != nil {
		return nil, err
	}
	form := verify.NewRunnerForm(c.base).Merge(flags)
	if c.interactive {
		if form, err = promptRunner(ctx, &c, form); err != nil {
			return nil, err
		}
	} else if missing := form.Missing(); slices.Equal(missing, []string{"host"}) {
		return nil, fmt.Errorf("usage: gavel remote add %s <[user@]host[:sshport]>: an ssh runner needs the host to install gavel on", c.name)
	} else if len(missing) > 0 {
		return nil, fmt.Errorf("remote runner %s: set --%s (without a terminal or with --yes nothing is asked)", c.name, strings.Join(missing, " and --"))
	}
	if err := opts.checkFlags(form.Runtime, edit); err != nil {
		return nil, err
	}
	if err := c.checkAddable(form.Runtime, opts.Force); err != nil {
		return nil, err
	}
	if form.Runtime == verify.RuntimeSSH && !edit {
		return addSSHRunner(ctx, c.name, form, opts)
	}
	return writeRunner(ctx, c, form, opts.Start)
}

// writeRunner writes the runner form describes, and with start starts it.
func writeRunner(ctx context.Context, c runnerConfig, form verify.RunnerForm, start bool) (any, error) {
	r, err := form.Runner(c.base)
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", c.name, err)
	}
	if c.interactive {
		if err := confirmRunnerWrite(ctx, c, r); err != nil {
			return nil, err
		}
	}
	if err := verify.UpsertRunner(c.path, c.name, r); err != nil {
		return nil, err
	}
	written := clicky.Text("Wrote remote runner ").Append(c.name, "font-bold").Append(" to ").Append(c.path, "font-mono")
	if !start || r.Proxy != nil {
		return written, nil
	}
	return startWrittenRunner(ctx, c.name, r, written)
}

// loadRunnerConfig resolves the config file and, for edit, the named runner;
// without a name (add on a terminal) the form asks for one.
func loadRunnerConfig(opts RemoteAddOptions, edit bool) (runnerConfig, error) {
	command := map[bool]string{false: "add", true: "edit"}[edit]
	c := runnerConfig{edit: edit, interactive: !opts.Yes && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))}
	switch {
	case len(opts.Args) == 1:
		c.name = opts.Args[0]
	case len(opts.Args) > 1 || edit || !c.interactive:
		return c, fmt.Errorf("usage: gavel remote %s <name>, got %d arguments", command, len(opts.Args))
	}
	var err error
	if c.path, err = runnerConfigPath(opts.Project); err != nil {
		return c, err
	}
	if c.name == "" || !edit {
		return c, nil
	}
	return c, c.readExisting()
}

// readExisting loads the runner edit changes.
func (c *runnerConfig) readExisting() error {
	if err := verify.ValidateRunnerName(c.name); err != nil {
		return err
	}
	existing, found, err := verify.ReadRunner(c.path, c.name)
	switch {
	case err != nil:
		return err
	case !found:
		return fmt.Errorf("no remote runner %s in %s (a runner in the repository's .gavel.yaml needs --project)", c.name, c.path)
	}
	c.base = existing
	return nil
}

// checkAddable refuses to add over an existing runner unless force replaces
// it; adding an ssh runner again repairs it, so only another kind is refused.
func (c runnerConfig) checkAddable(runtime string, force bool) error {
	if c.edit {
		return nil
	}
	if err := verify.ValidateRunnerName(c.name); err != nil {
		return err
	}
	existing, found, err := verify.ReadRunner(c.path, c.name)
	switch {
	case err != nil:
		return err
	case !found || force || (runtime == verify.RuntimeSSH && existing.Kind() == verify.RunnerSSH):
		return nil
	}
	return fmt.Errorf("remote runner %s is already in %s: change it with `gavel remote edit %s`, or add --force to replace it", c.name, c.path, c.name)
}

// runnerConfigPath is ~/.gavel.yaml, or with project the .gavel.yaml at the
// working directory's git root (else the directory itself).
func runnerConfigPath(project bool) (string, error) {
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
func (o RemoteAddOptions) form() (verify.RunnerForm, error) {
	var dashboardPort uint16
	if o.DashboardPort != nil {
		if *o.DashboardPort < 1 || *o.DashboardPort > 65535 {
			return verify.RunnerForm{}, fmt.Errorf("--dashboard-port %d: want a port from 1 to 65535", *o.DashboardPort)
		}
		dashboardPort = uint16(*o.DashboardPort)
	}
	if o.Context != "" && o.Connection != "" {
		return verify.RunnerForm{}, errors.New("set one of --context and --connection")
	}
	if o.Connection != "" && !strings.HasPrefix(o.Connection, "connection://") {
		return verify.RunnerForm{}, fmt.Errorf("--connection %q: want a connection:// ref", o.Connection)
	}
	if strings.HasPrefix(o.Context, "connection://") {
		return verify.RunnerForm{}, fmt.Errorf("--context %q is a connection ref: pass it as --connection", o.Context)
	}
	set, err := parseEnvSet(o.EnvSet)
	if err != nil {
		return verify.RunnerForm{}, err
	}
	for _, tool := range o.Tool {
		if _, err := verify.ParseKubernetesTool(tool); err != nil {
			return verify.RunnerForm{}, fmt.Errorf("--tool: %w", err)
		}
	}
	return verify.RunnerForm{Tools: o.Tool, DashboardPort: dashboardPort, Workspace: o.Workspace, Runtime: o.Runtime, Backend: o.Backend, Port: o.Port, System: o.System, URL: o.URL, Identity: o.Identity,
		Image: o.Image, Network: o.Network, Volumes: o.Volume, Cluster: o.Context + o.Connection,
		Namespace: o.Namespace, WorkDir: o.Workdir, SyncMode: o.SyncMode, SyncDown: o.SyncDown, SyncExclude: o.SyncExclude,
		EnvForward: o.EnvForward, EnvSet: set, CPURequest: o.CPURequest, CPULimit: o.CPULimit, MemoryRequest: o.MemoryRequest,
		MemoryLimit: o.MemoryLimit, EphemeralStorageRequest: o.EphemeralStorageRequest, EphemeralStorageLimit: o.EphemeralStorageLimit}, nil
}

// Scopes a flag applies to: the runtimes, with a new ssh runner apart from
// an existing one being edited.
const (
	scopeSSHAdd  = "new ssh"
	scopeSSHEdit = "existing ssh"
)

var (
	scopeContainers = []string{verify.RuntimeDocker, verify.RuntimePodman, verify.RuntimeKubernetes}
	scopeWorkspace  = append([]string{verify.RuntimeSubstrate}, scopeContainers...)
	scopeDocker     = []string{verify.RuntimeDocker, verify.RuntimePodman}
	scopeKubernetes = []string{verify.RuntimeKubernetes}
	scopeConfigured = append([]string{scopeSSHEdit, verify.RuntimeHTTPS, verify.RuntimeProxy}, scopeWorkspace...)
)

// flagScope is whether a flag is set and the scopes it applies to.
type flagScope struct {
	flag   string
	set    bool
	scopes []string
}

func (o RemoteAddOptions) flagScopes() []flagScope {
	sshAdd := []string{scopeSSHAdd}
	return []flagScope{
		{"port", o.Port != 0, sshAdd}, {"system", o.System, sshAdd}, {"create-key", o.CreateKey, sshAdd},
		{"dependencies", o.Dependencies, sshAdd}, {"binary", o.Binary != "", sshAdd}, {"version", o.Version != "", sshAdd},
		{"ssh-config", o.SSHConfig != "", sshAdd}, {"dry-run", o.DryRun, sshAdd}, {"only", o.Only != "", sshAdd}, {"skip", o.Skip != "", sshAdd},
		{"dashboard-port", o.DashboardPort != nil, []string{scopeSSHEdit, verify.RuntimeProxy}},
		{"identity", o.Identity != "", []string{scopeSSHAdd, scopeSSHEdit, verify.RuntimeProxy}},
		{"workspace", o.Workspace != "", []string{verify.RuntimeProxy}},
		{"url", o.URL != "", []string{scopeSSHEdit, verify.RuntimeHTTPS, verify.RuntimeProxy}},
		{"backend", o.Backend != "", []string{verify.RuntimeSubstrate}},
		{"image", o.Image != "", scopeContainers}, {"workdir", o.Workdir != "", scopeWorkspace}, {"sync-mode", o.SyncMode != "", scopeWorkspace},
		{"sync-exclude", len(o.SyncExclude) > 0, scopeWorkspace}, {"start", o.Start, scopeWorkspace},
		{"network", o.Network != "", scopeDocker}, {"volume", len(o.Volume) > 0, scopeDocker},
		{"context", o.Context != "", scopeKubernetes}, {"connection", o.Connection != "", scopeKubernetes}, {"namespace", o.Namespace != "", scopeKubernetes},
		{"cpu-request", o.CPURequest != "", scopeKubernetes}, {"cpu-limit", o.CPULimit != "", scopeKubernetes},
		{"memory-request", o.MemoryRequest != "", scopeKubernetes}, {"memory-limit", o.MemoryLimit != "", scopeKubernetes},
		{"ephemeral-storage-request", o.EphemeralStorageRequest != "", scopeKubernetes}, {"ephemeral-storage-limit", o.EphemeralStorageLimit != "", scopeKubernetes},
		{"tool", len(o.Tool) > 0, scopeKubernetes},
		{"sync-down", len(o.SyncDown) > 0, append([]string{scopeSSHEdit, verify.RuntimeProxy}, scopeWorkspace...)},
		{"env-forward", len(o.EnvForward) > 0, scopeConfigured}, {"env-set", len(o.EnvSet) > 0, scopeConfigured},
		{"project", o.Project, scopeConfigured},
	}
}

// checkFlags refuses the flags set that do not apply to runtime.
func (o RemoteAddOptions) checkFlags(runtime string, edit bool) error {
	scope := runtime
	if runtime == verify.RuntimeSSH {
		scope = map[bool]string{false: scopeSSHAdd, true: scopeSSHEdit}[edit]
	}
	var refused []string
	for _, use := range o.flagScopes() {
		if use.set && !slices.Contains(use.scopes, scope) {
			refused = append(refused, "--"+use.flag)
		}
	}
	if len(refused) == 0 {
		return nil
	}
	return fmt.Errorf("%s: not for %s runners", strings.Join(refused, ", "), scope)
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

// startWrittenRunner starts, probes and provisions the runner just written,
// refusing when another config layer overrides it.
func startWrittenRunner(ctx context.Context, name string, written verify.RemoteRunner, wrote api.Text) (result any, err error) {
	cfg, err := configuredRemote()
	if err != nil {
		return nil, err
	}
	want, err := yaml.Marshal(written)
	if err != nil {
		return nil, err
	}
	got, err := yaml.Marshal(cfg.Runners[name])
	if err != nil {
		return nil, err
	}
	if string(want) != string(got) {
		return nil, fmt.Errorf("remote runner %s: another .gavel.yaml layer overrides the one written, so --start would start that one; check gavel remote list", name)
	}
	resolver, err := newRunnerResolver(".")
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
