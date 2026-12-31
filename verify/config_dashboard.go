package verify

import (
	"errors"
	"maps"
	"net/url"
	"slices"
)

// maskedPath is shown for the path of a builder's dashboard.
const maskedPath = "/[masked]/"

// ValidateDashboard checks the address of a builder's dashboard. Its error does not repeat it.
func ValidateDashboard(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path == "" || u.Path == "/" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("want http(s)://host[:port]/<private path>/, as gavel-proxy status --json prints it on the builder")
	}
	return nil
}

// MaskDashboard is an address on a builder's dashboard without its path, "" for none.
func MaskDashboard(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "[masked]"
	}
	masked := u.Scheme + "://" + u.Host + maskedPath
	if u.RawQuery != "" {
		masked += "?" + u.RawQuery
	}
	return masked
}

// Masked is the runner as output may show it.
func (r RemoteRunner) Masked() RemoteRunner {
	if r.SSH != nil && r.SSH.Dashboard != "" {
		ssh := *r.SSH
		ssh.Dashboard = MaskDashboard(ssh.Dashboard)
		r.SSH = &ssh
	}
	return r
}

// Masked is the config as output may show it.
func (c GavelConfig) Masked() GavelConfig {
	c.Remote.Runners = maps.Clone(c.Remote.Runners)
	for name, runner := range c.Remote.Runners {
		c.Remote.Runners[name] = runner.Masked()
	}
	return c
}

// Masked is the trace as output may show it.
func (t GavelConfigTrace) Masked() GavelConfigTrace {
	t.Merged, t.Sources = t.Merged.Masked(), slices.Clone(t.Sources)
	for i := range t.Sources {
		t.Sources[i].Config = t.Sources[i].Config.Masked()
	}
	return t
}
