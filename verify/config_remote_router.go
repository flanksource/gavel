package verify

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// LocalRunner names this machine in remote.rules, beside the configured runners.
const LocalRunner = "local"

// DefaultRouterMinGain is remote.router.minGain when it is unset.
const DefaultRouterMinGain = 5 * time.Second

// RemoteRouter spreads the frameworks and linters no rule claims over this
// machine and a pool of runners, by load and by how long the work took on each before.
type RemoteRouter struct {
	// Runners is the pool: only these are picked without a rule naming them.
	Runners []string `yaml:"runners,omitempty" json:"runners,omitempty"`
	// When is a CEL condition over the variables of a rule's when; false keeps
	// unclaimed work on this machine.
	When string `yaml:"when,omitempty" json:"when,omitempty"`
	// MinGain is how much sooner a runner must be expected to finish than this machine.
	MinGain string `yaml:"minGain,omitempty" json:"minGain,omitempty"`
}

// Gain is MinGain, or DefaultRouterMinGain when it is unset.
func (r RemoteRouter) Gain() (time.Duration, error) {
	if r.MinGain == "" {
		return DefaultRouterMinGain, nil
	}
	gain, err := time.ParseDuration(r.MinGain)
	if err != nil || gain < 0 {
		return 0, fmt.Errorf("remote.router.minGain %q: expected a nonnegative duration such as 5s", r.MinGain)
	}
	return gain, nil
}

// Validate checks what one config layer can: the runners it names may be
// configured by another (RemoteConfig.RouterPool).
func (r RemoteRouter) Validate() error {
	for _, name := range r.Runners {
		if name == LocalRunner {
			return errors.New("remote.router.runners: this machine always takes part, so leave out local")
		}
		if err := ValidateRunnerName(name); err != nil {
			return fmt.Errorf("remote.router.runners: %w", err)
		}
	}
	_, err := r.Gain()
	return err
}

// RouterPool is the merged config's pool, empty without a router. It refuses a
// runner that is not configured and one that cannot take routed shards.
func (c RemoteConfig) RouterPool() ([]string, error) {
	if c.Router == nil {
		return nil, nil
	}
	var pool []string
	for _, name := range c.Router.Runners {
		runner, ok := c.Runners[name]
		if !ok {
			return nil, fmt.Errorf("remote.router.runners: no runner named %q is configured", name)
		}
		if err := runner.Routable(); err != nil {
			return nil, fmt.Errorf("remote.router.runners: %s: %w", name, err)
		}
		if !slices.Contains(pool, name) {
			pool = append(pool, name)
		}
	}
	return pool, nil
}

// Routable refuses a runner whose load cannot be read, or that cannot run
// several shards of one run side by side.
func (r RemoteRunner) Routable() error {
	switch {
	case r.Kind() == RunnerHTTPS:
		return errors.New("an https runner reports no load, and each push to it is a whole run; assign it work with a rule")
	case r.Kind() == RunnerProxy:
		return errors.New("a proxy runner queues work on its own service and reports no load; assign it work with a rule")
	case r.SSH == nil && r.SyncMode() != SyncGit:
		return errors.New("set sync.mode: git, as rsync, which auto may pick, has every run share one directory")
	}
	return nil
}

// Targets are the runners the rule's work may run on, Runner alone or Runners.
func (r RemoteRule) Targets() []string {
	if r.Runner != "" {
		return []string{r.Runner}
	}
	return r.Runners
}

// Label names the rule in errors: its name, or its 1-based position.
func (r RemoteRule) Label(index int) string {
	if r.Name != "" {
		return r.Name
	}
	return fmt.Sprintf("#%d", index+1)
}

func (r RemoteRule) validate() error {
	switch {
	case r.Runner != "" && len(r.Runners) > 0:
		return errors.New("set one of runner and runners, not both")
	case r.Runner == "" && len(r.Runners) == 0:
		return errors.New("set runner or runners")
	}
	return nil
}
