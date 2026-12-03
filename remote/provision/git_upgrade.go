package provision

import (
	"fmt"
	"strings"

	"github.com/flanksource/gavel/serve"
)

const dependenciesFlag = "--dependencies"

// planDependencies decides, before the steps render, whether the install step
// passes --dependencies so the runner upgrades its own git: with upgrade
// (--dependencies) at once, on a terminal after asking, otherwise it only
// warns. --dependencies on a runner outside the Debian family is an error.
func (p *Provisioner) planDependencies(pre Preflight, target Target, upgrade, dryRun bool) (bool, error) {
	why, err := serve.GitTooOld(pre.Git)
	if err != nil || why == "" {
		return false, err
	}
	why = target.String() + ": " + why
	plan, err := serve.PlanGitUpgrade(serve.OSRelease{ID: pre.OSID, IDLike: pre.OSLike, Codename: pre.Codename})
	switch {
	case err != nil:
		return false, err
	case plan == nil && upgrade:
		return false, fmt.Errorf("%s: %s upgrades git only on Debian and Ubuntu runners, and this one is %q", why, dependenciesFlag, pre.OSID)
	case plan == nil:
		return false, p.warn(why + "; upgrade git there to use those commands")
	case !upgrade && (p.Prompter == nil || dryRun):
		return false, p.warn(why + "; rerun with " + dependenciesFlag + " to install a newer git from " + plan.Source)
	case !upgrade:
		if err := p.warn(why + "."); err != nil {
			return false, err
		}
		yes, err := p.Prompter.Confirm(fmt.Sprintf("Upgrade git on %s from %s with sudo apt-get? [Y/n]", target, plan.Source))
		if err != nil || !yes {
			return false, err
		}
	}
	if !pre.CanSudo {
		lines := make([]string, len(plan.Commands))
		for i, argv := range plan.Commands {
			lines[i] = "  sudo " + shellJoin(argv)
		}
		return false, fmt.Errorf("%s: upgrading git needs passwordless sudo (sudo -n true failed); run there:\n%s", why, strings.Join(lines, "\n"))
	}
	return true, nil
}

func (p *Provisioner) warn(line string) error {
	_, err := fmt.Fprintln(p.Stderr, line)
	return err
}
