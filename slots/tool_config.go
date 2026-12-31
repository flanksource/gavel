package slots

import "fmt"

type ToolConfig struct {
	Compile  *Value `json:"compile,omitempty" yaml:"compile,omitempty"`
	Link     *Value `json:"link,omitempty" yaml:"link,omitempty"`
	Adaptive bool   `json:"adaptive,omitempty" yaml:"adaptive,omitempty"`
}

type ToolLimits struct {
	Compile, Link int
	Adaptive      bool
	Ceiling       int
	// CPUTarget is set whenever Adaptive is, as a fraction of CPU time.
	CPUTarget float64
}

func (c Config) ToolLimits(cores int) (ToolLimits, error) {
	if c.Go == nil {
		return ToolLimits{}, nil
	}
	limits := ToolLimits{Adaptive: c.Go.Adaptive}
	for _, item := range []struct {
		key    string
		value  *Value
		target *int
	}{{"compile", c.Go.Compile, &limits.Compile}, {"link", c.Go.Link, &limits.Link}} {
		if item.value != nil {
			n, err := Parse("slots.go."+item.key, *item.value, cores)
			if err != nil {
				return ToolLimits{}, err
			}
			*item.target = n
		}
	}
	if limits.Adaptive {
		target, err := c.cpuTarget()
		if err != nil {
			return ToolLimits{}, err
		}
		limits.Ceiling, limits.CPUTarget = cores, target
		if c.Adaptive && c.Global != nil {
			n, err := Parse("slots.global", *c.Global, cores)
			if err != nil {
				return ToolLimits{}, err
			}
			limits.Ceiling = n
		}
		if limits.Ceiling < 1 || max(limits.Compile, limits.Link) == 0 {
			return ToolLimits{}, fmt.Errorf("slots.go.adaptive requires positive CPU capacity and a compile or link limit")
		}
	}
	return limits, nil
}

func (l ToolLimits) Limit(tool string) int {
	switch tool {
	case "compile":
		return l.Compile
	case "link":
		return l.Link
	}
	return 0
}

func (p PressureStatus) ForTool(limit int) *PressureStatus {
	if p.Effective > 0 {
		p.Effective = max(1, int(float64(p.Effective)/float64(p.Ceiling)*float64(limit)))
	}
	p.Ceiling = limit
	p.Stopping = ""
	return &p
}
