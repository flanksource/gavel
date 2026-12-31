package todos

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/todos/types"
)

const PRSignalVerificationMarker = "gavel:pr-signal-verification"

// PRSignalStepID identifies the generated pull_request step in a YAML
// verification fixture.
const PRSignalStepID = "pr-signals"

func PRVerificationFixture(pr *types.PR, fixture string) (string, error) {
	if pr == nil {
		return fixture, nil
	}
	if err := pr.Validate(); err != nil {
		return "", err
	}
	fixture = strings.TrimSpace(fixture)
	front, body, err := fixtures.SplitFrontMatter(fixture)
	if err != nil {
		return "", err
	}
	header := ""
	if front != nil {
		for i, line := range strings.SplitAfter(fixture, "\n") {
			header += line
			if i > 0 && strings.TrimSpace(line) == "---" {
				break
			}
		}
	}
	command := fmt.Sprintf("gavel pr status '%s' --whole-pr --head-sha HEAD --follow --fail-fast --logs --tail-logs 40 --json", strings.ReplaceAll(pr.URL, "'", "'\"'\"'"))
	block := "### Linked PR\n\n| Name | Command | CWD | Exit Code | OS | Arch | Skip |\n|------|---------|-----|-----------|----|------|------|\n| Entire PR at the verified revision | " + command + " | {{.GIT_ROOT_DIR}} | 0 | " + runtime.GOOS + " | " + runtime.GOARCH + " | false |"
	// Wait for the published revision before evaluating the one-shot signal snapshot.
	const marker = "<!-- " + PRSignalVerificationMarker + " -->"
	before, signals, found := strings.Cut(body, marker)
	if found {
		signals = marker + signals
	} else if yamlSignals, err := hasPRSignalStep(body); err != nil {
		return "", err
	} else if yamlSignals {
		before, signals = "", body
	}
	verification := ExtractVerificationFixture(UpsertMarkedVerificationBlock("## Verification\n\n"+before, "gavel:pr-status-verification", block))
	if signals != "" {
		verification += "\n\n" + signals
	}
	return header + "\n" + verification, nil
}

// hasPRSignalStep reports whether verification is a YAML fixture holding the
// generated PR signal step.
func hasPRSignalStep(verification string) (bool, error) {
	document, isYAML := UnwrapVerificationYAML(verification)
	if !isYAML {
		return false, nil
	}
	return VerificationYAMLHasStep(document, PRSignalStepID)
}
