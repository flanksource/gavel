package verify

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// RemoteConfig names the runners gavel test/lint offload to (through rules)
// and fixture steps run on (through runsOn). Runners merge per name across
// layers (a later layer replaces a runner wholesale); rules accumulate in
// layer order.
type RemoteConfig struct {
	Runners map[string]RemoteRunner `yaml:"runners,omitempty" json:"runners,omitempty"`
	Rules   []RemoteRule            `yaml:"rules,omitempty" json:"rules,omitempty" merge:"append"`
	// Router places what no rule claims; nil leaves it on this machine.
	Router *RemoteRouter `yaml:"router,omitempty" json:"router,omitempty"`
	// Env is the environment every runner's jobs get, on top of the runner's own.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
}

// Validate refuses a runner whose name cannot name a container or pod, or
// whose config gavel cannot reach, start or sync, and a malformed rule or router.
func (c RemoteConfig) Validate() error {
	for _, name := range slices.Sorted(maps.Keys(c.Runners)) {
		if err := ValidateRunnerName(name); err != nil {
			return err
		}
		if name == LocalRunner {
			return fmt.Errorf("remote runner %s: the name means this machine; choose another", name)
		}
		if err := c.Runners[name].Validate(); err != nil {
			return fmt.Errorf("remote runner %s: %w", name, err)
		}
	}
	for i, rule := range c.Rules {
		if err := rule.validate(); err != nil {
			return fmt.Errorf("remote rule %q: %w", rule.Label(i), err)
		}
	}
	if c.Router == nil {
		return nil
	}
	return c.Router.Validate()
}

// Sync modes for RemoteRunnerSync.Mode.
const (
	SyncAuto  = "auto"
	SyncGit   = "git"
	SyncRsync = "rsync"
)

// Runner kinds, as RemoteRunner.Kind reports them.
const (
	RunnerProxy      = "proxy"
	RunnerSSH        = "ssh"
	RunnerHTTPS      = "https"
	RunnerDocker     = "docker"
	RunnerKubernetes = "kubernetes"
)

// ProxyRunner retains a named actor's caches when Workspace is set.
type ProxyRunner struct {
	SSHRunner `yaml:",inline"`
	Workspace string `yaml:"workspace,omitempty" json:"workspace,omitempty"`
}

// RemoteRunner is one named runner. Exactly one of Proxy, SSH, HTTPS, Docker or
// Kubernetes is set. WorkDir and Sync apply to docker and kubernetes runners;
// ssh runners sync with git only, and https runners run the pushed commit.
type RemoteRunner struct {
	Proxy      *ProxyRunner      `yaml:"proxy,omitempty" json:"proxy,omitempty"`
	SSH        *SSHRunner        `yaml:"ssh,omitempty" json:"ssh,omitempty"`
	HTTPS      *HTTPSRunner      `yaml:"https,omitempty" json:"https,omitempty"`
	Docker     *DockerRunner     `yaml:"docker,omitempty" json:"docker,omitempty"`
	Kubernetes *KubernetesRunner `yaml:"kubernetes,omitempty" json:"kubernetes,omitempty"`
	// WorkDir is the remote root; the workspace syncs to <workdir>/src.
	WorkDir string           `yaml:"workdir,omitempty" json:"workdir,omitempty"`
	Sync    RemoteRunnerSync `yaml:"sync,omitempty" json:"sync,omitempty"`
	// Env is this runner's environment, added to remote.env.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
}

// SSHRunner is a host running the `gavel ssh serve` service.
type SSHRunner struct {
	// Proxy marks a gavel-proxy builder, whose gavel comes with the builder and is not installed over ssh.
	Proxy bool `yaml:"proxy,omitempty" json:"proxy,omitempty"`
	// API is a gavel-proxy builder's https://host[:port] API. With it gavel uses the API, without it ssh.
	API           string `yaml:"api,omitempty" json:"api,omitempty"`
	DashboardPort uint16 `yaml:"dashboardPort,omitempty" json:"dashboardPort,omitempty"`
	// Dashboard is the address of a gavel-proxy builder's dashboard. Its path is a secret, the only thing that keeps
	// others out of it: show it nowhere but as a link on this machine (MaskDashboard).
	Dashboard  string `yaml:"dashboard,omitempty" json:"dashboard,omitempty"`
	URL        string `yaml:"url" json:"url"`                                   // ssh://host[:port][/<repo> or /<owner>/<repo>, used without a git origin]
	Identity   string `yaml:"identity,omitempty" json:"identity,omitempty"`     // private key path; default ssh-agent
	KnownHosts string `yaml:"knownHosts,omitempty" json:"knownHosts,omitempty"` // default ~/.ssh/known_hosts
}

// HTTPSRunner is a gavel endpoint reached by git push over https; the push
// itself is the run, so it takes gavel test/lint offload only.
type HTTPSRunner struct {
	URL string `yaml:"url" json:"url"` // https://host/<repo path>
}

// DockerRunner runs the runner as a docker or podman container.
type DockerRunner struct {
	Image   string   `yaml:"image" json:"image"`
	Binary  string   `yaml:"binary,omitempty" json:"binary,omitempty"` // docker (default) or podman
	Network string   `yaml:"network,omitempty" json:"network,omitempty"`
	Volumes []string `yaml:"volumes,omitempty" json:"volumes,omitempty"`
}

// KubernetesRunner runs the runner as a bare pod.
type KubernetesRunner struct {
	// Connection is a connection:// ref to a kubernetes connection; empty uses
	// the local kubeconfig.
	Connection string `yaml:"connection,omitempty" json:"connection,omitempty"`
	// Context is a context of the local kubeconfig; empty is its current
	// context. It cannot be set together with Connection.
	Context        string `yaml:"context,omitempty" json:"context,omitempty"`
	Namespace      string `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	Image          string `yaml:"image" json:"image"`
	ServiceAccount string `yaml:"serviceAccount,omitempty" json:"serviceAccount,omitempty"`
	// Resources are the pod's requests and limits; an unset value takes its
	// default (EffectiveResources).
	Resources    KubernetesResources `yaml:"resources,omitempty" json:"resources,omitempty"`
	NodeSelector map[string]string   `yaml:"nodeSelector,omitempty" json:"nodeSelector,omitempty"`
	// Tools are files copied from other images into the pod, on the PATH of
	// every command gavel runs there.
	Tools []KubernetesTool `yaml:"tools,omitempty" json:"tools,omitempty"`
}

// RemoteRunnerSync chooses how the workspace reaches the runner and which
// paths come back after each step.
type RemoteRunnerSync struct {
	Mode    string   `yaml:"mode,omitempty" json:"mode,omitempty"`       // auto (default), git or rsync
	Exclude []string `yaml:"exclude,omitempty" json:"exclude,omitempty"` // rsync only, on top of .gitignore
	Down    []string `yaml:"down,omitempty" json:"down,omitempty"`       // default [.gavel/]
}

// RemoteEnv is the environment an offloaded job runs with. It travels to the
// runner as one compact JSON push option on the offload push.
type RemoteEnv struct {
	// Forward names the client environment variables copied to the runner. A
	// name ending in '*' forwards every variable with that prefix; an exact
	// name must be set on the client.
	Forward []string `yaml:"forward,omitempty" json:"forward,omitempty" merge:"append,unique"`
	// Set gives variables literal values on the runner. A name may not be both
	// forwarded and set.
	Set map[string]string `yaml:"set,omitempty" json:"set,omitempty"`
}

// ResolveEnv is the environment a runner's jobs or a target's steps get:
// remote.env and own, own's set values winning. scope names the runner or
// target in errors ("remote runner builder"). lookup and environ read the
// client's environment (os.LookupEnv and os.Environ).
func (c RemoteConfig) ResolveEnv(scope string, own RemoteEnv, lookup func(string) (string, bool), environ []string) (map[string]string, error) {
	env := map[string]string{}
	for _, pattern := range append(slices.Clone(c.Env.Forward), own.Forward...) {
		if err := forwardEnv(env, pattern, lookup, environ); err != nil {
			return nil, fmt.Errorf("%s env.forward: %w", scope, err)
		}
	}
	set := maps.Clone(c.Env.Set)
	if set == nil {
		set = map[string]string{}
	}
	maps.Copy(set, own.Set)
	for name, value := range set {
		if err := ValidateRemoteEnvName(name); err != nil {
			return nil, fmt.Errorf("%s env.set: %w", scope, err)
		}
		if _, forwarded := env[name]; forwarded {
			return nil, fmt.Errorf("%s: %s is both forwarded and set; keep it in one of env.forward or env.set", scope, name)
		}
		env[name] = value
	}
	if len(env) == 0 {
		return nil, nil
	}
	return env, nil
}

// forwardEnv copies the client variables pattern names into env.
func forwardEnv(env map[string]string, pattern string, lookup func(string) (string, bool), environ []string) error {
	prefix, glob := strings.CutSuffix(pattern, "*")
	if !glob {
		if err := ValidateRemoteEnvName(pattern); err != nil {
			return err
		}
		value, ok := lookup(pattern)
		if !ok {
			return fmt.Errorf("%s is not set in this environment", pattern)
		}
		env[pattern] = value
		return nil
	}
	if !envNamePattern.MatchString(prefix) {
		return fmt.Errorf("pattern %q: must be a variable name or a name prefix followed by '*'", pattern)
	}
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(name, prefix) || ValidateRemoteEnvName(name) != nil {
			continue
		}
		env[name] = value
	}
	return nil
}

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// reservedRemoteEnv are the variables a runner keeps its own values for: its
// toolchain lookup, identity, git plumbing, workspaces and the remote UI token. A name
// ending in '*' reserves the prefix.
var reservedRemoteEnv = []string{"PATH", "HOME", "XDG_CACHE_HOME", "USER", "SHELL", "CI", "GAVEL_SLOT_HELD", "GAVEL_SLOT_COUNT", "GAVEL_UI_TOKEN", "GAVEL_PUSH_*", "GAVEL_HTTP_PUSH_*", "GAVEL_RESULT_FILE", "GAVEL_PREPARE_*", "GAVEL_SERVE_*", "LD_*", "DYLD_*", "GIT_*", "SSH_*"}

// ValidateRemoteEnvName refuses a name that is not a plain variable name or
// that a runner reserves.
func ValidateRemoteEnvName(name string) error {
	if !envNamePattern.MatchString(name) {
		return fmt.Errorf("env name %q: must match %s", name, envNamePattern)
	}
	for _, reserved := range reservedRemoteEnv {
		if prefix, glob := strings.CutSuffix(reserved, "*"); name == reserved || glob && strings.HasPrefix(name, prefix) {
			return fmt.Errorf("env name %q is reserved by the runner (%s)", name, reserved)
		}
	}
	return nil
}

// RemoteRule assigns the frameworks and linters it lists to Runner, or to
// whichever of Runners the router chooses, when its paths and when conditions
// pass. Either may name LocalRunner. The first matching rule wins.
type RemoteRule struct {
	Name       string   `yaml:"name,omitempty" json:"name,omitempty"`
	Runner     string   `yaml:"runner,omitempty" json:"runner,omitempty"`
	Runners    []string `yaml:"runners,omitempty" json:"runners,omitempty"`
	Frameworks []string `yaml:"frameworks,omitempty" json:"frameworks,omitempty"`
	Linters    []string `yaml:"linters,omitempty" json:"linters,omitempty"`
	Paths      []string `yaml:"paths,omitempty" json:"paths,omitempty"`
	When       string   `yaml:"when,omitempty" json:"when,omitempty"`
}
