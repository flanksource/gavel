package provision

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/flanksource/gavel/verify"
)

// PrivateURL is an address on a builder's dashboard, whose path is a secret. All
// that prints or encodes it shows it masked: convert it to a string where it is a
// link for the user of this machine.
type PrivateURL string

func (u PrivateURL) String() string   { return verify.MaskDashboard(string(u)) }
func (u PrivateURL) GoString() string { return u.String() }

func (u PrivateURL) MarshalJSON() ([]byte, error) { return json.Marshal(u.String()) }
func (u PrivateURL) MarshalYAML() (any, error)    { return u.String(), nil }

// Job is where the dashboard shows a job and what it recorded of it, "" without a dashboard.
func (u PrivateURL) Job(id string) PrivateURL {
	if u == "" || id == "" {
		return ""
	}
	return u + "?" + PrivateURL("storage.view=jobs&jobs.id="+url.QueryEscape(id))
}

// DashboardHint is how to get links to a builder's dashboard, "" when they are there or Hint has to be followed first.
func (r StatusRow) DashboardHint() string {
	if !r.Proxy || r.Dashboard != "" || r.Unsaved {
		return ""
	}
	command, err := addCommand(ManageOptions{Name: r.Name, Runner: verify.RemoteRunner{SSH: &verify.SSHRunner{URL: r.URL}}, SSHPort: 22})
	if r.Kubernetes || err != nil {
		return fmt.Sprintf("Set remote.runners.%s.ssh.dashboard in ~/.gavel.yaml to its address for links to it", r.Name)
	}
	return "For links to it, run " + command + " with an ssh login that may use sudo there"
}

// readDashboard asks the builder's host for the address of its dashboard. The
// error, which is for people, says why there is none.
func (s *session) readDashboard(ctx context.Context) (string, error) {
	out, err := s.read.Exec(ctx, []string{"sudo", "-n", gavelProxy, "status", "--dashboard", "--json"}, nil)
	if err != nil && strings.Contains(err.Error(), "unknown flag: --dashboard") {
		// gavel-proxy v0.0.32 and older, which has the address in its whole status.
		out, err = s.read.Exec(ctx, []string{"sudo", "-n", gavelProxy, "status", "--json"}, nil)
	}
	if err != nil {
		return "", err
	}
	var status struct {
		DashboardURL string `json:"dashboardURL"`
	}
	// No error below repeats the answer, which has the secret path.
	if err := json.Unmarshal(out, &status); err != nil {
		return "", errors.New("its status is no JSON")
	}
	if status.DashboardURL == "" {
		return "", errors.New("it serves none now")
	}
	if err := verify.ValidateDashboard(status.DashboardURL); err != nil {
		return "", fmt.Errorf("the address it reports is unusable: %w", err)
	}
	reported, err := url.Parse(status.DashboardURL)
	if err != nil {
		return "", errors.New("the address it reports is unusable")
	}
	if ip := net.ParseIP(reported.Hostname()); reported.Hostname() == "localhost" || ip != nil && (ip.IsLoopback() || ip.IsUnspecified()) {
		return "", errors.New("it is served to its own host only")
	}
	return status.DashboardURL, nil
}

// saveDashboardStep saves the address of the builder's dashboard with a runner that is saved as a builder already. It
// takes an ssh login that may use sudo, which a user of a builder need not have: without one it saves nothing.
func (s *session) saveDashboardStep(name string) step {
	return step{name: stepDashboard, title: "save the address of the builder's dashboard", run: func(ctx context.Context, res *StepResult) error {
		saved, found, err := s.p.Store.HomeRunner(name)
		switch {
		case err != nil:
			return err
		case !found || saved.SSH == nil || !saved.SSH.Proxy:
			return res.unchanged("the runner is not saved as a builder in ~/.gavel.yaml")
		}
		address, err := s.readDashboard(ctx)
		switch {
		case ctx.Err() != nil:
			return context.Cause(ctx)
		case err != nil:
			return res.unchanged("no links to the builder's dashboard: " + err.Error())
		case address == saved.SSH.Dashboard:
			return res.unchanged("the address of the builder's dashboard is saved")
		}
		ssh := *saved.SSH
		ssh.Dashboard, saved.SSH = address, &ssh
		if !s.dryRun {
			if err := s.p.Store.UpsertHomeRunner(name, saved); err != nil {
				return err
			}
		}
		return res.changed(s.did("saved ", "save ") + verify.MaskDashboard(address) + " in ~/.gavel.yaml")
	}}
}
