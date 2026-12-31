package verify

import (
	"errors"
	"fmt"
	"net/url"
)

// UsesAPI reports whether gavel reaches a gavel-proxy builder over its HTTPS API and not its ssh listener.
func (s SSHRunner) UsesAPI() bool { return s.API != "" }

func (s SSHRunner) validateBuilder() error {
	if s.Dashboard != "" {
		if !s.Proxy {
			return errors.New("ssh.dashboard: only a gavel-proxy builder has a dashboard, set ssh.proxy: true too")
		}
		if err := ValidateDashboard(s.Dashboard); err != nil {
			return fmt.Errorf("ssh.dashboard: %w", err)
		}
	}
	if s.API == "" {
		return nil
	}
	if !s.Proxy {
		return errors.New("ssh.api: only a gavel-proxy builder has an API, set ssh.proxy: true too")
	}
	u, err := url.Parse(s.API)
	if err != nil {
		return fmt.Errorf("ssh.api %q: %w", s.API, err)
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("ssh.api %q: want https://host[:port]", s.API)
	}
	return nil
}
