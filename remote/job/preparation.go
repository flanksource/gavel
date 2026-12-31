package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Preparation is what a client asks to have prepared in a workspace, once for
// all the jobs that then run in copies of it (Job.Prepared).
type Preparation struct {
	Protocol int `json:"protocol"`
	// Tests and Lint are the kinds of job to prepare for, Frameworks and
	// Linters the ones of them and Paths where the tests are, all when empty.
	Tests      bool     `json:"tests,omitempty"`
	Frameworks []string `json:"frameworks,omitempty"`
	Paths      []string `json:"paths,omitempty"`
	Lint       bool     `json:"lint,omitempty"`
	Linters    []string `json:"linters,omitempty"`
	// Env is the environment of the jobs' children (Job.Env).
	Env map[string]string `json:"env,omitempty"`
}

// PreparationFor is what j needs.
func PreparationFor(j Job) Preparation {
	p := Preparation{Tests: j.Kind == KindTest, Frameworks: j.Frameworks, Lint: j.Kind == KindLint, Linters: j.Linters}
	if p.Tests {
		p.Paths = j.Paths
	}
	return p
}

// ReadPreparation decodes and checks the one a client sent.
func ReadPreparation(in io.Reader) (Preparation, error) {
	var p Preparation
	if err := json.NewDecoder(in).Decode(&p); err != nil {
		return p, fmt.Errorf("read the preparation: %w", err)
	}
	if p.Protocol != ProtocolVersion {
		return p, fmt.Errorf("the preparation speaks protocol %d but this runner's gavel speaks protocol %d", p.Protocol, ProtocolVersion)
	}
	if !p.Tests && !p.Lint {
		return p, errors.New("the preparation names neither tests nor lint")
	}
	return p, Job{Env: p.Env, Paths: p.Paths, Frameworks: p.Frameworks, Linters: p.Linters}.ValidateValues()
}
