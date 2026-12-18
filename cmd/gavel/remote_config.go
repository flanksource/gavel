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
	Runtime string   `json:"runtime,omitempty" flag:"runtime" help:"ssh, proxy, docker, podman, kubernetes, substrate or https. A host argument installs over SSH"`
	Backend string   `json:"backend,omitempty" flag:"backend" help:"Substrate backend configured by captain sandbox substrate configure"`
	// ssh: provisioning a new runner.
	Port          int    `json:"port,omitempty" flag:"port" help:"ssh: the runner's gavel ssh port (default 2222)"`
	System        bool   `json:"system,omitempty" flag:"system" help:"ssh: install a root systemd service via sudo instead of a user-level service"`
	Identity      string `json:"identity,omitempty" flag:"identity" help:"SSH private key path. Existing endpoints default to ssh-agent. Installation tries ~/.ssh/id_ed25519 first"`
	CreateKey     bool   `json:"createKey,omitempty" flag:"create-key" help:"ssh: when the runner accepts no existing key, create ~/.ssh/id_ed25519 WITHOUT A PASSPHRASE and without asking (for scripts); on a terminal add asks first and ssh-keygen lets you pick a passphrase"`
	Dependencies  bool   `json:"dependencies,omitempty" flag:"dependencies" help:"ssh: have the runner upgrade an old git (Debian and Ubuntu: git-core PPA or backports, via sudo apt-get) without asking; on a terminal add asks first"`
	Binary        string `json:"binary,omitempty" flag:"binary" help:"ssh: gavel binary to upload, skipping the build or download"`
	Version       string `json:"version,omitempty" flag:"version" help:"ssh: release tag to download; default this gavel's version"`
	SSHConfig     string `json:"sshConfig,omitempty" flag:"ssh-config" help:"ssh: config file for the bootstrap ssh/scp (ssh -F); default ~/.ssh/config"`
	DryRun        bool   `json:"dryRun,omitempty" flag:"dry-run" help:"Check SSH provisioning or global proxy registration without writing changes"`
	Only          string `json:"only,omitempty" flag:"only" help:"ssh: run only these comma-separated steps: binary, authorize, host-key, install, config"`
	Skip          string `json:"skip,omitempty" flag:"skip" help:"ssh: skip these comma-separated steps: binary, authorize, host-key, install, config"`
	URL           string `json:"url,omitempty" flag:"url" help:"Register an existing ssh:// runner or proxy, or an https:// endpoint, without installation"`
	KnownHosts    string `json:"knownHosts,omitempty" flag:"known-hosts" help:"SSH runner or proxy host key file (default ~/.ssh/known_hosts)"`
	DashboardPort int    `json:"dashboardPort,omitempty" flag:"dashboard-port" help:"Private dashboard port served on the SSH runner host"`
	ProxyHostKey  string `json:"proxyHostKey,omitempty" flag:"proxy-host-key" help:"proxy: verify and pin the SSH public host key supplied by gavel-proxy install"`
	// docker, podman and kubernetes.
	Image                   string   `json:"image,omitempty" flag:"image" help:"docker/kubernetes: container image; its entrypoint is replaced with sleep infinity"`
	Network                 string   `json:"network,omitempty" flag:"network" help:"docker/podman: network the container joins"`
	Volume                  []string `json:"volume,omitempty" flag:"volume" help:"docker/podman: volume mount, as docker run -v takes it"`
	Context                 string   `json:"context,omitempty" flag:"context" help:"kubernetes: context of the local kubeconfig; default its current context"`
	Connection              string   `json:"connection,omitempty" flag:"connection" help:"kubernetes: connection:// ref to a kubernetes connection, instead of a kubeconfig context"`
	Namespace               string   `json:"namespace,omitempty" flag:"namespace" help:"kubernetes: pod namespace; default the context's namespace"`
	Workdir                 string   `json:"workdir,omitempty" flag:"workdir" help:"docker/kubernetes: absolute remote root; the workspace syncs to <workdir>/src (default /workspace)"`
	SyncMode                string   `json:"syncMode,omitempty" flag:"sync-mode" help:"docker/kubernetes: auto, git or rsync (default auto)"`
	SyncDown                []string `json:"syncDown,omitempty" flag:"sync-down" help:"Container, pod or existing SSH endpoint: path or doublestar glob pulled back after each step (default .gavel/)"`
	SyncExclude             []string `json:"syncExclude,omitempty" flag:"sync-exclude" help:"docker/kubernetes: extra rsync exclude"`
	EnvForward              []string `json:"envForward,omitempty" flag:"env-forward" help:"Client variable or NAME_* prefix forwarded to the runner. For SSH installs, use edit afterwards"`
	EnvSet                  []string `json:"envSet,omitempty" flag:"env-set" help:"NAME=value set on the runner. For SSH installs, use edit afterwards"`
	CPURequest              string   `json:"cpuRequest,omitempty" flag:"cpu-request" help:"kubernetes: cpu request (default 100m)"`
	CPULimit                string   `json:"cpuLimit,omitempty" flag:"cpu-limit" help:"kubernetes: cpu limit (default 2)"`
	MemoryRequest           string   `json:"memoryRequest,omitempty" flag:"memory-request" help:"kubernetes: memory request (default 128Mi)"`
	MemoryLimit             string   `json:"memoryLimit,omitempty" flag:"memory-limit" help:"kubernetes: memory limit (default 8Gi)"`
	EphemeralStorageRequest string   `json:"ephemeralStorageRequest,omitempty" flag:"ephemeral-storage-request" help:"kubernetes: ephemeral storage request (default unset: kubernetes uses the limit)"`
	EphemeralStorageLimit   string   `json:"ephemeralStorageLimit,omitempty" flag:"ephemeral-storage-limit" help:"kubernetes: ephemeral storage limit (default 20Gi)"`
	Start                   bool     `json:"start,omitempty" flag:"start" help:"docker/kubernetes: start, probe and provision the runner after writing it"`
	Global                  bool     `json:"global,omitempty" flag:"global" help:"Write ~/.gavel.yaml (default)"`
	Project                 bool     `json:"project,omitempty" flag:"project" help:"Write the repository's .gavel.yaml"`
	Yes                     bool     `json:"yes,omitempty" flag:"yes" help:"Never prompt: take every value from flags and fail on a missing one"`
	Force                   bool     `json:"force,omitempty" flag:"force" help:"add: replace a runner of the same name (an ssh runner is repaired by adding it again)"`
}

// RemoteEditOptions are the flags of `remote edit`.
type RemoteEditOptions RemoteAddOptions

func runRemoteAdd(ctx context.Context, opts RemoteAddOptions) (any, error) {
	if opts.ProxyHostKey != "" || opts.Runtime == verify.RuntimeProxy && opts.DryRun {
		return registerProxy(ctx, opts)
	}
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
		if c.path, err = runnerConfigPath(opts.Global, opts.Project); err != nil {
			return nil, err
		}
		if err := c.checkAddable(form.Runtime, opts.Force); err != nil {
			return nil, err
		}
		return addSSHRunner(ctx, c, form, opts)
	}
	return configureRunner(ctx, opts, false)
}

func registerProxy(ctx context.Context, opts RemoteAddOptions) (any, error) {
	name, err := runnerName(opts.Args, "add")
	if err != nil {
		return nil, err
	}
	if opts.Runtime != verify.RuntimeProxy || opts.Project || opts.Force || opts.KnownHosts != "" ||
		len(opts.SyncDown)+len(opts.EnvSet)+len(opts.EnvForward) != 0 {
		return nil, errors.New("proxy installation requires --runtime proxy --url and accepts only a global runner name and identity")
	}
	if opts.DashboardPort < 0 || opts.DashboardPort > 65535 {
		return nil, errors.New("--dashboard-port must be between 1 and 65535")
	}
	reg := provision.ProxyRegistration{Name: name, URL: opts.URL, Identity: opts.Identity, HostKey: opts.ProxyHostKey, DryRun: opts.DryRun, DashboardPort: uint16(opts.DashboardPort)}
	opts.DryRun, opts.ProxyHostKey = false, ""
	if err := opts.checkFlags(opts.Runtime, false); err != nil {
		return nil, err
	}
	path, err := verify.HomeConfigPath()
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner(path)
	if err != nil {
		return nil, err
	}
	if err := p.RegisterProxy(ctx, reg); err != nil {
		return nil, err
	}
	if reg.DryRun {
		return clicky.Text("Would register proxy runner " + name), nil
	}
	return clicky.Text("Registered proxy runner " + name), nil
}

func runRemoteEdit(ctx context.Context, opts RemoteEditOptions) (any, error) {
	return configureRunner(ctx, RemoteAddOptions(opts), true)
}

// addSSHRunner provisions gavel on form.Host and registers it as name.
func addSSHRunner(ctx context.Context, c runnerConfig, form verify.RunnerForm, opts RemoteAddOptions) (any, error) {
	target, err := provision.ParseTarget(form.Host)
	if err != nil {
		return nil, err
	}
	p, err := newProvisioner(c.path)
	if err != nil {
		return nil, err
	}
	port := form.Port
	if port == 0 {
		port = defaultGavelSSHPort
	}
	return p.Add(ctx, provision.AddOptions{
		Name: c.name, Target: target, SSHConfig: opts.SSHConfig, Port: port, System: form.System,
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
	endpoint := form.Runtime == verify.RuntimeSSH && form.URL != ""
	if err := opts.checkFlags(form.Runtime, edit || endpoint); err != nil {
		return nil, err
	}
	scope := form.Runtime
	if endpoint {
		scope = scopeSSHEdit
	}
	if err := c.checkAddable(scope, opts.Force); err != nil {
		return nil, err
	}
	if form.Runtime == verify.RuntimeSSH && !endpoint && !edit {
		return addSSHRunner(ctx, c, form, opts)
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
	if !start {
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
	if c.path, err = runnerConfigPath(opts.Global, opts.Project); err != nil {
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
	case found && existing.SSH != nil && existing.SSH.Proxy && (runtime == verify.RuntimeSSH || runtime == scopeSSHEdit):
		return fmt.Errorf("runner %s is managed by gavel-proxy: %s", c.name, existing.SSH.UpdateHint(c.name))
	case !found || force || (runtime == verify.RuntimeSSH && existing.Kind() == verify.RunnerSSH):
		return nil
	}
	return fmt.Errorf("remote runner %s is already in %s: change it with `gavel remote edit %s`, or add --force to replace it", c.name, c.path, c.name)
}

// runnerConfigPath is ~/.gavel.yaml, or with project the .gavel.yaml at the
// working directory's git root (else the directory itself).
func runnerConfigPath(global, project bool) (string, error) {
	if global && project {
		return "", errors.New("choose one of --global and --project")
	}
	if !project {
		return verify.HomeConfigPath()
	}
	wd, err := getWorkingDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(utils.GitRoot(wd), verify.GavelConfigFileName), nil
}

// form is the flags as form values; an unset flag leaves its field empty.
func (o RemoteAddOptions) form() (verify.RunnerForm, error) {
	if o.DashboardPort < 0 || o.DashboardPort > 65535 {
		return verify.RunnerForm{}, errors.New("--dashboard-port must be between 1 and 65535")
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
	return verify.RunnerForm{Runtime: o.Runtime, Port: o.Port, System: o.System, URL: o.URL, Identity: o.Identity, KnownHosts: o.KnownHosts, DashboardPort: uint16(o.DashboardPort),
		Backend: o.Backend, Image: o.Image, Network: o.Network, Volumes: o.Volume, Cluster: o.Context + o.Connection,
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
	scopeDocker     = []string{verify.RuntimeDocker, verify.RuntimePodman}
	scopeKubernetes = []string{verify.RuntimeKubernetes}
	scopeWorkspace  = append([]string{verify.RuntimeSubstrate}, scopeContainers...)
	scopeConfigured = append([]string{scopeSSHEdit, verify.RuntimeHTTPS}, scopeWorkspace...)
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
		{"proxy-host-key", o.ProxyHostKey != "", nil},
		{"port", o.Port != 0, sshAdd}, {"system", o.System, sshAdd}, {"create-key", o.CreateKey, sshAdd},
		{"dependencies", o.Dependencies, sshAdd}, {"binary", o.Binary != "", sshAdd}, {"version", o.Version != "", sshAdd},
		{"ssh-config", o.SSHConfig != "", sshAdd}, {"dry-run", o.DryRun, sshAdd}, {"only", o.Only != "", sshAdd}, {"skip", o.Skip != "", sshAdd},
		{"identity", o.Identity != "", []string{scopeSSHAdd, scopeSSHEdit}},
		{"known-hosts", o.KnownHosts != "", []string{scopeSSHEdit}},
		{"dashboard-port", o.DashboardPort != 0, []string{scopeSSHEdit}},
		{"url", o.URL != "", []string{scopeSSHEdit, verify.RuntimeHTTPS}},
		{"backend", o.Backend != "", []string{verify.RuntimeSubstrate}},
		{"image", o.Image != "", scopeContainers}, {"workdir", o.Workdir != "", scopeWorkspace}, {"sync-mode", o.SyncMode != "", scopeWorkspace},
		{"sync-exclude", len(o.SyncExclude) > 0, scopeWorkspace}, {"start", o.Start, scopeWorkspace},
		{"network", o.Network != "", scopeDocker}, {"volume", len(o.Volume) > 0, scopeDocker},
		{"context", o.Context != "", scopeKubernetes}, {"connection", o.Connection != "", scopeKubernetes}, {"namespace", o.Namespace != "", scopeKubernetes},
		{"cpu-request", o.CPURequest != "", scopeKubernetes}, {"cpu-limit", o.CPULimit != "", scopeKubernetes},
		{"memory-request", o.MemoryRequest != "", scopeKubernetes}, {"memory-limit", o.MemoryLimit != "", scopeKubernetes},
		{"ephemeral-storage-request", o.EphemeralStorageRequest != "", scopeKubernetes}, {"ephemeral-storage-limit", o.EphemeralStorageLimit != "", scopeKubernetes},
		{"sync-down", len(o.SyncDown) > 0, append([]string{scopeSSHEdit}, scopeWorkspace...)},
		{"env-forward", len(o.EnvForward) > 0, scopeConfigured}, {"env-set", len(o.EnvSet) > 0, scopeConfigured},
	}
}

// checkFlags refuses the flags set that do not apply to runtime.
func (o RemoteAddOptions) checkFlags(runtime string, edit bool) error {
	scope := runtime
	switch runtime {
	case verify.RuntimeProxy:
		scope = scopeSSHEdit
	case verify.RuntimeSSH:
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
	resolver, err := configuredRunnerResolver()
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
