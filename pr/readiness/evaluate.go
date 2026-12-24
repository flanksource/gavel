// Package readiness evaluates a single PR snapshot without performing I/O.
package readiness

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/pr/model"
)

type Policy struct {
	Checks                 string   `json:"checks"`
	RequiredChecks         []string `json:"requiredChecks"`
	RequireMergeable       *bool    `json:"requireMergeable"`
	RequireResolvedThreads *bool    `json:"requireResolvedThreads"`
	RequireApprovals       *bool    `json:"requireApprovals"`
}

type Input struct {
	Snapshot *model.StatusSnapshot
	Expected string
	Policy   Policy
	Threads  []string
	Evidence Evidence
}

type Evidence struct {
	Errors []string `json:"errors,omitempty"`
	Tests  Tests    `json:"tests"`
	Lint   Lint     `json:"lint"`
	Stale  []string `json:"stale"`
}

type Tests struct {
	Total    int      `json:"total"`
	Passed   int      `json:"passed"`
	Failed   int      `json:"failed"`
	Skipped  int      `json:"skipped"`
	Failures []string `json:"failures"`
}

type Lint struct {
	Failed     int `json:"failed"`
	Violations int `json:"violations"`
	Linters    int `json:"linters"`
}

type Revision struct {
	SHA        string `json:"sha"`
	Branch     string `json:"branch"`
	Repository string `json:"repository"`
}

type PullRequest struct {
	Mergeable  string   `json:"mergeable"`
	Number     int      `json:"number"`
	URL        string   `json:"url"`
	State      string   `json:"state"`
	Draft      bool     `json:"draft"`
	Ready      bool     `json:"ready"`
	Actionable bool     `json:"actionable"`
	Blocked    bool     `json:"blocked"`
	Readiness  string   `json:"readiness"`
	Reasons    []string `json:"reasons"`
}

type Threads struct {
	Unresolved []string `json:"unresolved"`
	Actionable []string `json:"actionable"`
	Selected   []string `json:"selected"`
	Resolved   []string `json:"resolved"`
}

type Reviews struct {
	Decision         string `json:"decision"`
	Required         int    `json:"required"`
	Approvals        int    `json:"approvals"`
	ChangesRequested bool   `json:"changesRequested"`
}

type Conflicts struct {
	Present     bool     `json:"present"`
	Files       []string `json:"files"`
	Unavailable string   `json:"unavailable"`
}

type Base struct {
	Revision
	MergeBase   string `json:"mergeBase"`
	Unavailable string `json:"unavailable"`
}

type Comment struct {
	Actionable bool `json:"actionable"`
}

type Status struct {
	Comments  map[string]Comment   `json:"comments"`
	PR        PullRequest          `json:"pr"`
	Git       Revision             `json:"git"`
	Base      Base                 `json:"base"`
	Target    Revision             `json:"target"`
	Checks    Checks               `json:"checks"`
	Threads   Threads              `json:"threads"`
	Reviews   Reviews              `json:"reviews"`
	Conflicts Conflicts            `json:"conflicts"`
	AutoMerge *model.AutoMergeInfo `json:"autoMerge,omitempty"`
	Evidence
}

func Evaluate(in Input) Status {
	p := in.Snapshot.PR
	out := Status{
		PR:        PullRequest{Number: p.Number, URL: p.URL, State: p.State, Mergeable: p.Mergeable, Draft: p.IsDraft, Reasons: []string{}},
		Comments:  map[string]Comment{},
		Git:       Revision{p.HeadRefOID, p.HeadRefName, p.HeadRepositoryURL},
		Base:      Base{Revision: Revision{SHA: p.BaseRefOID, Branch: p.BaseRefName}},
		Target:    Revision{cmp.Or(in.Expected, p.HeadRefOID), p.HeadRefName, p.HeadRepositoryURL},
		AutoMerge: p.AutoMerge, Evidence: in.Evidence,
		Checks: evaluateChecks(in), Threads: classifyThreads(p, in.Threads),
		Conflicts: Conflicts{Present: p.IsConflicting() || p.MergeState == "DIRTY", Files: []string{}},
	}
	for _, c := range p.Comments {
		out.Comments[strconv.FormatInt(c.ID, 10)] = Comment{}
	}
	for _, c := range p.ReviewThreads {
		out.Comments[strconv.FormatInt(c.ID, 10)] = Comment{Actionable: c.IsUnresolved()}
	}
	if out.Tests.Failures == nil {
		out.Tests.Failures = []string{}
	}
	if out.Stale == nil {
		out.Stale = []string{}
	}
	switch p.State {
	case "MERGED", "CLOSED":
		out.PR.reject(strings.ToLower(p.State), "PR is "+p.State)
	case "OPEN":
		out.evaluateOpen(in)
	default:
		out.PR.reject("blocked", "unknown PR state")
	}
	out.PR.Readiness = cmp.Or(out.PR.Readiness, "ready")
	out.PR.Ready = out.PR.Readiness == "ready"
	out.PR.Blocked = slices.Contains([]string{"blocked", "closed", "merged"}, out.PR.Readiness)
	out.PR.Actionable = out.PR.Readiness == "actionable"
	return out
}

func (v *PullRequest) reject(state, reason string) {
	v.Reasons = append(v.Reasons, reason)
	if v.Readiness == "" || v.Readiness == "pending" || state == "blocked" {
		v.Readiness = state
	}
}

func enabled(option *bool) bool { return option == nil || *option }

func (out *Status) evaluateOpen(in Input) {
	p, v := in.Snapshot.PR, &out.PR
	if p.HeadRefOID == "" || p.HeadRefOID != out.Target.SHA {
		v.reject("blocked", "PR head does not match expected revision")
	}
	if p.BaseRefOID == "" {
		v.reject("pending", "base SHA unavailable")
	}
	if p.IsDraft {
		v.reject("blocked", "draft pull request")
	}
	if out.Conflicts.Present || p.MergeState == "BEHIND" {
		v.reject("actionable", "conflicting or behind base")
	}
	if len(out.Checks.Failed) > 0 || out.Tests.Failed > 0 || out.Lint.Failed > 0 {
		v.reject("actionable", "failing checks, tests or linters")
	}
	for _, message := range out.Errors {
		v.reject("actionable", "incomplete Gavel evidence: "+message)
	}
	if len(out.Checks.Pending)+len(out.Checks.Missing)+len(out.Stale) > 0 {
		v.reject("pending", "pending, missing or stale evidence")
	}
	if len(out.Threads.Selected) != len(in.Threads) {
		v.reject("blocked", "unknown review thread selection")
	}
	if len(out.Threads.Actionable) > 0 && enabled(in.Policy.RequireResolvedThreads) {
		v.reject("actionable", "unresolved review feedback")
	}
	if p.BranchProtection != nil && p.BranchProtection.RequiresConversationResolution && len(out.Threads.Unresolved) > 0 {
		v.reject("actionable", "provider requires thread resolution")
	}
	out.evaluateReviews(p, in.Policy)
	out.evaluateMerge(p, in.Policy)
}

func (out *Status) evaluateMerge(p *model.PRInfo, policy Policy) {
	v := &out.PR
	if r := p.MergeReadiness; r != nil {
		switch r.State {
		case "ready", "conflicting":
		case "pending", "unknown":
			v.reject("pending", cmp.Or(strings.Join(r.Reasons, ", "), "provider readiness pending"))
		default:
			if !r.WaitingForBuilds && !r.WaitingForMerge && v.Readiness != "actionable" {
				v.reject("blocked", cmp.Or(strings.Join(r.Reasons, ", "), "provider blocked merge"))
			} else {
				v.reject("pending", "provider requirements pending")
			}
		}
	} else if (enabled(policy.RequireMergeable) || p.Mergeable == "UNKNOWN") && p.Mergeable != "MERGEABLE" && !out.Conflicts.Present {
		v.reject("pending", "unknown mergeability")
	}
	switch p.MergeState {
	case "BLOCKED":
		if v.Readiness == "" {
			v.reject("blocked", model.MergeStateReason(p.MergeState))
		}
	case "HAS_HOOKS", "DRAFT":
		v.reject("blocked", "provider prevents merge")
	case "UNKNOWN":
		v.reject("pending", "provider computing merge status")
	case "UNSTABLE":
		if policy.Checks != "required" {
			v.reject("actionable", model.MergeStateReason(p.MergeState))
		}
	case "", "CLEAN", "DIRTY", "BEHIND":
	default:
		v.reject("blocked", "unknown merge state "+p.MergeState)
	}
}

func (out *Status) evaluateReviews(p *model.PRInfo, policy Policy) {
	r := &out.Reviews
	r.Decision = p.ReviewDecision
	if bp := p.BranchProtection; bp != nil {
		r.Required = bp.RequiredApprovals
		if bp.RequiresApprovingReviews {
			r.Required = max(1, r.Required)
		}
	}
	for _, review := range p.Reviewers {
		switch review.State {
		case model.ReviewApproved, model.ReviewApprovedWithSuggestions:
			r.Approvals++
		case model.ReviewRejected, model.ReviewWaitingForAuthor:
			r.ChangesRequested = true
		default:
			if review.Required {
				out.PR.reject("blocked", "required reviewer has not approved")
			}
		}
	}
	r.ChangesRequested = r.ChangesRequested || r.Decision == "CHANGES_REQUESTED" || r.Decision == model.ReviewWaitingForAuthor
	if r.ChangesRequested && (enabled(policy.RequireApprovals) || r.Required > 0) {
		out.PR.reject("actionable", "changes requested")
	} else if r.Decision == model.ReviewRequired || (r.Required > 0 && r.Decision != model.ReviewApproved && r.Approvals < r.Required) {
		out.PR.reject("blocked", fmt.Sprintf("required reviews outstanding (%d required)", r.Required))
	}
}

func classifyThreads(p *model.PRInfo, ids []string) Threads {
	t := Threads{[]string{}, []string{}, []string{}, []string{}}
	seen := map[string]bool{}
	for _, comment := range p.ReviewThreads {
		id := comment.ThreadID
		if seen[id] {
			continue
		}
		seen[id] = true
		selected := slices.Contains(ids, id)
		if selected {
			t.Selected = append(t.Selected, id)
		}
		if comment.IsResolved {
			t.Resolved = append(t.Resolved, id)
			continue
		}
		t.Unresolved = append(t.Unresolved, id)
		if comment.IsUnresolved() && (len(ids) == 0 || selected) {
			t.Actionable = append(t.Actionable, id)
		}
	}
	return t
}
