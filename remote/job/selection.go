package job

import (
	"fmt"
	"regexp"
	"slices"
)

// Selection names what a job runs, so the runner installs only what that needs.
// It is known before the job's workspace exists, unlike the Job itself.
type Selection struct {
	// Targets are test frameworks and linters, by name.
	Targets []string `json:"targets,omitempty"`
	// Toolchains are the language toolchains they run on: go, node or python.
	Toolchains []string `json:"toolchains,omitempty"`
}

var selectionName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 _.-]{0,63}$`)

// Validate rejects names that no framework, linter or toolchain has.
func (s *Selection) Validate() error {
	if s == nil {
		return nil
	}
	for _, name := range slices.Concat(s.Targets, s.Toolchains) {
		if !selectionName.MatchString(name) {
			return fmt.Errorf("invalid framework, linter or toolchain name %q", name)
		}
	}
	return nil
}

// Args are the `gavel __workspace job` arguments that carry s.
func (s *Selection) Args() []string {
	if s == nil {
		return nil
	}
	args := []string{}
	for _, name := range s.Targets {
		args = append(args, "--target", name)
	}
	for _, name := range s.Toolchains {
		args = append(args, "--toolchain", name)
	}
	return args
}
