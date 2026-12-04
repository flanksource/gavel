package serve

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	dbgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
)

// OSRelease is what a dependency upgrade needs from /etc/os-release.
type OSRelease struct {
	ID, IDLike, Codename string
}

// ParseOSRelease reads ID, ID_LIKE and VERSION_CODENAME from /etc/os-release content.
func ParseOSRelease(content string) OSRelease {
	var release OSRelease
	for line := range strings.SplitSeq(content, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		value = strings.Trim(value, `"'`)
		switch key {
		case "ID":
			release.ID = value
		case "ID_LIKE":
			release.IDLike = value
		case "VERSION_CODENAME":
			release.Codename = value
		}
	}
	return release
}

// GitUpgrade installs a newer git on a Debian-family host from a source that
// carries one; its Commands run as root.
type GitUpgrade struct {
	Source   string
	Commands [][]string
}

func aptInstall(args ...string) []string {
	return append([]string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y"}, args...)
}

// PlanGitUpgrade is the upgrade for release: the git-core PPA on Ubuntu and
// its derivatives, backports on Debian; nil outside the Debian family.
func PlanGitUpgrade(release OSRelease) (*GitUpgrade, error) {
	family := append([]string{release.ID}, strings.Fields(release.IDLike)...)
	switch {
	case slices.Contains(family, "ubuntu"):
		return &GitUpgrade{Source: "ppa:git-core/ppa", Commands: [][]string{
			{"apt-get", "update"},
			aptInstall("software-properties-common"),
			{"add-apt-repository", "-y", "ppa:git-core/ppa"},
			aptInstall("git"),
		}}, nil
	case slices.Contains(family, "debian"):
		if release.Codename == "" {
			return nil, fmt.Errorf("cannot name the Debian backports suite: /etc/os-release has no VERSION_CODENAME")
		}
		suite := release.Codename + "-backports"
		return &GitUpgrade{Source: suite, Commands: [][]string{
			{"sh", "-c", fmt.Sprintf("echo 'deb http://deb.debian.org/debian %s main' > /etc/apt/sources.list.d/gavel-git-backports.list", suite)},
			{"apt-get", "update"},
			aptInstall("-t", suite, "git"),
		}}, nil
	}
	return nil, nil
}

// GitTooOld says why `git --version` output (empty without git) is older than
// the release commons-db recommends, or "" when it is not.
func GitTooOld(output string) (string, error) {
	wantMajor, wantMinor, feature := dbgit.RecommendedVersion()
	if strings.TrimSpace(output) == "" {
		return "git is not installed", nil
	}
	major, minor, err := dbgit.ParseVersion([]byte(output))
	if err != nil {
		return "", err
	}
	if major > wantMajor || major == wantMajor && minor >= wantMinor {
		return "", nil
	}
	return fmt.Sprintf("git %d.%d is older than %d.%d, which %s needs", major, minor, wantMajor, wantMinor, feature), nil
}

// installedGit is `git --version`, "" without git on PATH.
func installedGit() string {
	out, err := exec.Command("git", "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ensureDependencies upgrades this host's git when it is older than the
// recommended release, returning what it changed; with check it only says
// what it would change.
func ensureDependencies(check bool) ([]string, error) {
	before := installedGit()
	why, err := GitTooOld(before)
	if err != nil || why == "" {
		return nil, err
	}
	content, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return nil, fmt.Errorf("%s, and the distribution is unknown: %w", why, err)
	}
	release := ParseOSRelease(string(content))
	plan, err := PlanGitUpgrade(release)
	switch {
	case err != nil:
		return nil, err
	case plan == nil:
		return nil, fmt.Errorf("%s: --dependencies upgrades git only on Debian and Ubuntu, and this host is %q; upgrade git here yourself", why, release.ID)
	case check:
		return []string{fmt.Sprintf("upgrade git from %s (%s)", plan.Source, why)}, nil
	}
	for _, argv := range plan.Commands {
		if os.Geteuid() != 0 {
			argv = append([]string{"sudo", "-n"}, argv...)
		}
		logger.Infof("Upgrading git: %s", strings.Join(argv, " "))
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("upgrade git from %s: %s: %w", plan.Source, strings.Join(argv, " "), err)
		}
	}
	after := installedGit()
	still, err := GitTooOld(after)
	switch {
	case err != nil:
		return nil, fmt.Errorf("after installing git from %s: %w", plan.Source, err)
	case still != "":
		return nil, fmt.Errorf("after installing git from %s, %s", plan.Source, still)
	}
	return []string{fmt.Sprintf("upgraded %s to %s from %s", orNone(before), after, plan.Source)}, nil
}

func orNone(gitVersion string) string {
	if gitVersion == "" {
		return "no git"
	}
	return gitVersion
}
