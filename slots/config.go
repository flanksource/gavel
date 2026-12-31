package slots

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

type Value string

func (v *Value) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, (*string)(v))
	}
	*v = Value(data)
	return nil
}

type Config struct {
	Tools          map[string]Value `json:"tools,omitempty" yaml:"tools,omitempty"`
	Linters        map[string]Value `json:"linters,omitempty" yaml:"linters,omitempty"`
	Go             *ToolConfig      `json:"go,omitempty" yaml:"go,omitempty"`
	Global         *Value           `json:"global,omitempty" yaml:"global,omitempty"`
	ProjectDefault *Value           `json:"projectDefault,omitempty" yaml:"projectDefault,omitempty"`
	Project        *Value           `json:"project,omitempty" yaml:"project,omitempty"`
	Adaptive       bool             `json:"adaptive,omitempty" yaml:"adaptive,omitempty"`
	// CPUTarget is the busy share of host CPU time adaptive admission steers
	// toward, a percentage from 10% to 95%.
	CPUTarget *Value `json:"cpuTarget,omitempty" yaml:"cpuTarget,omitempty"`
}

// CPUs is how many CPUs percentages are taken of: those the container may use, not the machine's. It reads
// the container's quota only when configs need it, so fixed limits work where the quota cannot be read.
func CPUs(configs ...Config) (int, error) {
	for _, c := range configs {
		if c.Adaptive || c.Go != nil && c.Go.Adaptive || runtime.GOOS == "linux" && c.hasPercentage() {
			cpus, err := EffectiveCPUs()
			if err != nil {
				return 0, fmt.Errorf("resolve slot CPU capacity: %w", err)
			}
			return cpus, nil
		}
	}
	return runtime.NumCPU(), nil
}

func (c Config) hasPercentage() bool {
	values := []*Value{c.Global, c.ProjectDefault, c.Project}
	if c.Go != nil {
		values = append(values, c.Go.Compile, c.Go.Link)
	}
	for _, pools := range []map[string]Value{c.Tools, c.Linters} {
		for _, value := range pools {
			values = append(values, &value)
		}
	}
	return slices.ContainsFunc(values, func(v *Value) bool { return v != nil && strings.HasSuffix(string(*v), "%") })
}

type Limits struct {
	Named    map[string]int `json:"named,omitempty"`
	Pool     string         `json:"pool,omitempty"`
	Go       ToolLimits     `json:"-"`
	Global   int            `json:"global,omitempty"`
	Project  int            `json:"project,omitempty"`
	Adaptive bool           `json:"adaptive,omitempty"`
	// CPUTarget is set whenever Adaptive is, as a fraction of CPU time.
	CPUTarget float64 `json:"cpu_target,omitempty"`
}

// cpuTarget resolves slots.cpuTarget to a fraction, defaulting to DefaultCPUTarget.
func (c Config) cpuTarget() (float64, error) {
	if c.CPUTarget == nil {
		return DefaultCPUTarget, nil
	}
	raw := strings.TrimSuffix(string(*c.CPUTarget), "%")
	n, err := strconv.Atoi(raw)
	if err != nil || n < 10 || n > 95 || strings.ContainsAny(raw, "+- ") {
		return 0, fmt.Errorf("slots.cpuTarget: expected a percentage from 10%% to 95%%, got %q", *c.CPUTarget)
	}
	return float64(n) / 100, nil
}

func (l Limits) Enabled() bool {
	return l.Global > 0 || l.Project > 0 || l.Adaptive || len(l.Named) > 0
}

func (l Limits) ForLinter(name string) Limits {
	if key := "linters/" + name; l.Named[key] > 0 {
		return Limits{Pool: key, Named: l.Named}
	}
	return l
}

func (l Limits) ForTool(binary string) Limits {
	if l.Pool != "" {
		return l
	}
	if key := "tools/" + filepath.Base(binary); l.Named[key] > 0 {
		return Limits{Pool: key, Named: l.Named}
	}
	l.Named = nil
	return l
}

const NamePattern = `^[a-zA-Z0-9_+@-][a-zA-Z0-9_+@.-]*$`

var validName = regexp.MustCompile(NamePattern)

func (c Config) namedLimits(cores int) (map[string]int, error) {
	if len(c.Tools)+len(c.Linters) == 0 {
		return nil, nil
	}
	limits := make(map[string]int)
	for kind, entries := range map[string]map[string]Value{"tools": c.Tools, "linters": c.Linters} {
		for name, value := range entries {
			if !validName.MatchString(name) {
				return nil, fmt.Errorf("slots.%s: invalid pool name %q", kind, name)
			}
			n, err := Parse("slots."+kind+"."+name, value, cores)
			if err != nil {
				return nil, err
			}
			limits[kind+"/"+name] = n
		}
	}
	return limits, nil
}

func Parse(key string, value Value, cores int) (int, error) {
	raw := string(value)
	percentage := strings.HasSuffix(raw, "%")
	if percentage {
		raw = strings.TrimSuffix(raw, "%")
	}
	for _, digit := range raw {
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("%s: invalid slot value %q", key, value)
		}
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || percentage && n > 100 {
		return 0, fmt.Errorf("%s: expected a positive integer or a percentage from 1%% to 100%%, got %q", key, value)
	}
	if percentage {
		if cores < 1 {
			return 0, fmt.Errorf("%s: core count must be positive, got %d", key, cores)
		}
		n = max(1, cores/100*n+cores%100*n/100)
	}
	return n, nil
}

func (c Config) Validate(cores int) error {
	if _, err := c.namedLimits(cores); err != nil {
		return err
	}
	if _, err := c.cpuTarget(); err != nil {
		return err
	}
	if c.Go != nil {
		if _, err := c.ToolLimits(cores); err != nil {
			return err
		}
	}
	for _, field := range []struct {
		key   string
		value *Value
	}{{"slots.global", c.Global}, {"slots.projectDefault", c.ProjectDefault}, {"slots.project", c.Project}} {
		if field.value != nil {
			if _, err := Parse(field.key, *field.value, cores); err != nil {
				return err
			}
		}
	}
	return nil
}

func Resolve(global, project Config, cores int) (Limits, error) {
	if err := global.Validate(cores); err != nil {
		return Limits{}, err
	}
	if err := project.Validate(cores); err != nil {
		return Limits{}, err
	}
	limits := Limits{Adaptive: global.Adaptive}
	tools, err := global.ToolLimits(cores)
	if err != nil {
		return Limits{}, err
	}
	limits.Go = tools
	limits.Named, err = global.namedLimits(cores)
	if err != nil {
		return Limits{}, err
	}
	if limits.Adaptive {
		if cores < 1 {
			return Limits{}, fmt.Errorf("slots.adaptive: effective CPU count must be positive, got %d", cores)
		}
		limits.Global = cores
		if limits.CPUTarget, err = global.cpuTarget(); err != nil {
			return Limits{}, err
		}
	}
	if global.Global != nil {
		limits.Global, err = Parse("slots.global", *global.Global, cores)
		if err != nil {
			return Limits{}, err
		}
	}
	projectValue, key := global.ProjectDefault, "slots.projectDefault"
	if project.Project != nil {
		projectValue, key = project.Project, "slots.project"
	}
	if projectValue != nil {
		limits.Project, err = Parse(key, *projectValue, cores)
		if err != nil {
			return Limits{}, err
		}
	}
	return limits, nil
}
