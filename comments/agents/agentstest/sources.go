package agentstest

import (
	captaincli "github.com/flanksource/captain/pkg/cli"
	promptlibrary "github.com/flanksource/gavel/prompts/library"
)

// HostSources are the prompt sources a gavel process hands agent delivery
// (promptlibrary.HostSources without a tool catalog). It panics if this test
// binary's own path cannot be resolved, which no test can recover from.
func HostSources() captaincli.PromptSources {
	sources, err := promptlibrary.HostSources(nil)
	if err != nil {
		panic(err)
	}
	return sources
}
