package prwatch

import (
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/todos"
	"github.com/goccy/go-yaml"
)

type PRStatusVerification struct {
	Conflicts  bool
	URL        string
	PRNumber   int
	Repo       string
	CommentIDs []int64
	Actions    []string
}

const prSignalStepName = "Verify selected PR feedback"

// UpsertPRStatusVerification gates the todo on the selected PR signals with one
// pull_request step, kept in the verification's own format: a step of its YAML
// fixture document (a new verification is YAML), or a marked `yaml
// pull_request` fence in fixture markdown.
func UpsertPRStatusVerification(body string, v PRStatusVerification) (string, error) {
	url, cel := prSignalGate(v)
	if cel == "" {
		return body, nil
	}
	existing := todos.ExtractVerificationFixture(body)
	document, isYAML := todos.UnwrapVerificationYAML(existing)
	if strings.TrimSpace(existing) != "" && !isYAML {
		block := "### " + prSignalStepName + "\n\n```yaml pull_request\nurl: " + strconv.Quote(url) +
			"\ncel: >-\n  " + strings.ReplaceAll(cel, "\n", "\n  ") + "\n```"
		return todos.UpsertMarkedVerificationBlock(body, todos.PRSignalVerificationMarker, block), nil
	}
	if !isYAML {
		document = "kind: Fixture\n"
	}
	document, err := todos.UpsertVerificationYAMLStep(document, yaml.MapSlice{
		{Key: "id", Value: todos.PRSignalStepID},
		{Key: "name", Value: prSignalStepName},
		{Key: "kind", Value: "pull_request"},
		{Key: "url", Value: url},
		{Key: "cel", Value: cel},
	})
	if err != nil {
		return "", err
	}
	return todos.UpsertVerificationFixture(body, todos.WrapVerificationYAML(document)), nil
}

// prSignalGate returns the PR's URL and the CEL assertion over its status that
// holds once every selected signal is addressed; no selection asserts nothing.
func prSignalGate(v PRStatusVerification) (string, string) {
	if v.PRNumber <= 0 {
		return "", ""
	}
	var assertions []string
	if v.Conflicts {
		assertions = append(assertions, `pr.state == "OPEN" && pr.mergeable == "MERGEABLE" && !conflicts.present`)
	}
	ids := normalizeCommentIDs(v.CommentIDs)
	if len(ids) > 0 {
		values := make([]string, len(ids))
		for i, id := range ids {
			values[i] = strconv.Quote(strconv.FormatInt(id, 10))
		}
		assertions = append(assertions, "["+strings.Join(values, ", ")+"].all(id, id in comments && !comments[id].actionable)")
	}
	if slices.Contains(v.Actions, "*") {
		assertions = append(assertions, "size(checks.passing) > 0 && size(checks.failed) == 0 && size(checks.pending) == 0 && size(checks.missing) == 0")
	} else {
		var checks []string
		for _, name := range v.Actions {
			if strings.TrimSpace(name) != "" && !slices.Contains(checks, strconv.Quote(name)) {
				checks = append(checks, strconv.Quote(name))
			}
		}
		if len(checks) > 0 {
			assertions = append(assertions, "["+strings.Join(checks, ", ")+"].all(name, name in checks.passing && !(name in checks.failed) && !(name in checks.pending))")
		}
	}
	if len(assertions) == 0 {
		return "", ""
	}
	url := v.URL
	if url == "" {
		url = "https://github.com/" + strings.TrimSpace(v.Repo) + "/pull/" + strconv.Itoa(v.PRNumber)
	}
	return url, strings.Join(assertions, " &&\n")
}

func normalizeCommentIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}
