package readiness

import (
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/gavel/pr/model"
)

type Checks struct {
	Required []string `json:"required"`
	Passing  []string `json:"passing"`
	Failed   []string `json:"failed"`
	Pending  []string `json:"pending"`
	Missing  []string `json:"missing"`
}

// CurrentRuns selects the latest execution of each workflow on this revision.
// Jobs from a superseded run must not satisfy a missing check on its successor.
func CurrentRuns(snapshot *model.StatusSnapshot) map[int64]bool {
	latest := map[int64]int64{}
	active := map[int64]bool{}
	for id, run := range snapshot.Runs {
		if run == nil || run.HeadSHA != snapshot.PR.HeadRefOID {
			continue
		}
		if run.WorkflowID == 0 {
			active[id] = true
			continue
		}
		latest[run.WorkflowID] = max(latest[run.WorkflowID], id)
	}
	for _, id := range latest {
		active[id] = true
	}
	return active
}

func evaluateChecks(in Input) Checks {
	p := in.Snapshot.PR
	c := Checks{[]string{}, []string{}, []string{}, []string{}, []string{}}
	c.Required = append(c.Required, in.Policy.RequiredChecks...)
	if bp := p.BranchProtection; bp != nil {
		c.Required = append(c.Required, bp.RequiredContexts...)
	}
	for _, check := range p.StatusCheckRollup {
		if check.Required != nil && *check.Required {
			c.Required = append(c.Required, check.Name)
		}
	}
	slices.Sort(c.Required)
	c.Required = slices.Compact(c.Required)
	active := CurrentRuns(in.Snapshot)
	seen := map[string]bool{}
	for _, check := range p.StatusCheckRollup {
		if in.Policy.Checks == "required" && !slices.Contains(c.Required, check.Name) {
			continue
		}
		run := in.Snapshot.Runs[check.RunID]
		if check.RunID != 0 && !active[check.RunID] {
			if run == nil || run.HeadSHA != p.HeadRefOID {
				c.Pending = append(c.Pending, check.Name)
			}
			continue
		}
		seen[check.Name] = true
		switch {
		case run != nil && (run.Stale != "" || !strings.EqualFold(run.Status, "completed")):
			c.Pending = append(c.Pending, check.Name)
		case !strings.EqualFold(check.Status, "completed") || check.Conclusion == "":
			c.Pending = append(c.Pending, check.Name)
		case check.LintError != "":
			c.Failed = append(c.Failed, check.Name)
		case slices.Contains([]string{"SUCCESS", "NEUTRAL", "SKIPPED"}, strings.ToUpper(check.Conclusion)):
			c.Passing = append(c.Passing, check.Name)
		default:
			c.Failed = append(c.Failed, check.Name)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(active)) {
		for _, job := range in.Snapshot.Runs[id].Jobs {
			if !model.IsFailureConclusion(job.Conclusion) || (in.Policy.Checks == "required" && !slices.Contains(c.Required, job.Name)) {
				continue
			}
			c.Passing = slices.DeleteFunc(c.Passing, func(name string) bool { return name == job.Name })
			if !slices.Contains(c.Failed, job.Name) {
				c.Failed = append(c.Failed, job.Name)
			}
		}
	}
	for _, name := range c.Required {
		if !seen[name] {
			c.Missing = append(c.Missing, name)
		}
	}
	if len(seen) == 0 && len(c.Required) == 0 && in.Policy.Checks != "required" {
		c.Missing = append(c.Missing, "no current checks")
	}
	return c
}
