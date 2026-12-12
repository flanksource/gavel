package prcreate

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/verify"
)

// CommittedBase is the ref a PR from dir branches from, read only from what dir's working tree and
// branch cannot change: pr.base in the .gavel.yaml committed on origin's default branch, else that
// default branch. A guard against an agent's edits resolves its base here, since ResolveBase reads
// the .gavel.yaml the agent may have edited.
func CommittedBase(dir string) (string, error) {
	def, err := defaultBase(dir)
	if err != nil {
		return "", err
	}
	listed, err := gitText(dir, "ls-tree", "--name-only", def, "--", verify.GavelConfigFileName)
	if err != nil || listed == "" {
		return def, err
	}
	source := def + ":" + verify.GavelConfigFileName
	data, err := gitText(dir, "show", source)
	if err != nil {
		return "", err
	}
	cfg, err := verify.ParseGavelConfig(source, []byte(data))
	if err != nil {
		return "", fmt.Errorf("load PR configuration: %w", err)
	}
	if base := strings.TrimSpace(cfg.PR.Base); base != "" {
		return base, nil
	}
	return def, nil
}

func gitText(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		var stderr []byte
		if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
			stderr = exit.Stderr
		}
		return "", fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(out)), nil
}
