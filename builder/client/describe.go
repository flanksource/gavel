package client

import (
	"slices"
	"strings"

	"github.com/flanksource/gavel/builder/workspace"
)

// maxDescription is how many characters of a command are shown.
const maxDescription = 1000

var gavelJob = []string{"gavel", "__run-job", "--stdio"}

// CommandLine is Job.Command: the arguments, without what looks like a secret.
func (r CreateJob) CommandLine() string { return shown(strings.Join(r.Argv, " ")) }

// Describe is Job.Description. A gavel job that nobody can read is described by its command, which refuses it.
func (r CreateJob) Describe() string {
	if slices.Equal(r.Argv, gavelJob) {
		if text, err := workspace.DescribeGavelJob(r.Stdin); err == nil {
			return shown(text)
		}
	}
	return r.CommandLine()
}

func shown(text string) string {
	text = workspace.Redact(text)
	if runes := []rune(text); len(runes) > maxDescription {
		return string(runes[:maxDescription]) + "…"
	}
	return text
}
