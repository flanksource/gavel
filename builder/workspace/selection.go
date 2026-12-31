package workspace

import "slices"

// Selection names what a job runs. Preparation installs only what it needs. A
// request without one prepares everything the repository configures.
type Selection struct {
	// Targets are the test frameworks and linters the job runs, such as ginkgo.
	Targets []string `json:"targets,omitempty"`
	// Toolchains are the language toolchains they run on: go, node or python.
	Toolchains []string `json:"toolchains,omitempty"`
}

// Needs reports whether the job runs one of names, a target or a toolchain.
func (s *Selection) Needs(names ...string) bool {
	return s == nil || slices.ContainsFunc(names, func(name string) bool {
		return slices.Contains(s.Targets, name) || slices.Contains(s.Toolchains, name)
	})
}
