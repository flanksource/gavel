package git

import (
	"fmt"
	"strings"
)

// ValidateRefName applies the rules of `git check-ref-format` to a full ref
// name under refs/, without spawning git, so a ref built from a request is
// refused before it reaches `git update-ref` or any other git command line.
func ValidateRefName(ref string) error {
	switch {
	case !strings.HasPrefix(ref, "refs/"):
		return fmt.Errorf("invalid ref %q: must start with refs/", ref)
	case !branchNamePattern.MatchString(ref):
		return fmt.Errorf(`invalid ref %q: must not contain a space, a control character, or any of ~^:?*[\`, ref)
	}
	if err := ValidateBranchName(ref); err != nil {
		return fmt.Errorf("invalid ref %q: %w", ref, err)
	}
	return nil
}
