package model

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/api/icons"
	"github.com/flanksource/gavel/models"
)

type PRInfo struct {
	MergeRules       []json.RawMessage     `json:"mergeRules,omitempty"`
	MergeRulesError  string                `json:"mergeRulesError,omitempty"`
	AutoMerge        *AutoMergeInfo        `json:"autoMerge,omitempty"`
	BranchProtection *BranchProtectionInfo `json:"branchProtection,omitempty"`
	Provider         string                `json:"provider,omitempty"`
	MergeReadiness   *MergeReadiness       `json:"mergeReadiness,omitempty"`
	Number           int                   `json:"number"`
	// NodeID is the GraphQL global node ID, required to merge/approve/enable
	// auto-merge on this PR. Empty when the PR was loaded from a source that
	// doesn't request it (e.g. the REST search path).
	NodeID         string   `json:"nodeId,omitempty"`
	Title          string   `json:"title"`
	Body           string   `json:"body,omitempty"`
	Author         PRAuthor `json:"author"`
	HeadRefName    string   `json:"headRefName"`
	BaseRefName    string   `json:"baseRefName"`
	State          string   `json:"state"`
	IsDraft        bool     `json:"isDraft"`
	ReviewDecision string   `json:"reviewDecision"`
	Mergeable      string   `json:"mergeable"`
	// MergeState is GitHub's mergeStateStatus: it says *why* a PR cannot merge
	// (DIRTY conflicts, BEHIND out of date, BLOCKED on reviews/required checks,
	// UNSTABLE failing optional checks) where Mergeable only says whether it can.
	MergeState string `json:"mergeStateStatus,omitempty"`
	// BaseRefOID is the base branch's *current* tip, not the PR's recorded
	// baseRefOid — the latter lags the branch and merges cleanly long after
	// GitHub has marked the PR CONFLICTING.
	BaseRefOID        string       `json:"baseRefOid,omitempty"`
	HeadRefOID        string       `json:"headRefOid,omitempty"`
	HeadRepositoryURL string       `json:"headRepositoryUrl,omitempty"`
	URL               string       `json:"url"`
	UpdatedAt         time.Time    `json:"updatedAt,omitzero"`
	Additions         int          `json:"additions"`
	Deletions         int          `json:"deletions"`
	ChangedFiles      int          `json:"changedFiles"`
	StatusCheckRollup StatusChecks `json:"statusCheckRollup"`
	// PRCommits are the commits in the PR, populated from the GraphQL detail query.
	PRCommits []PRCommitInfo `json:"prCommits,omitempty"`
	// PRFiles are the changed files in the PR, populated from the GraphQL detail query.
	PRFiles []PRFileInfo `json:"prFiles,omitempty"`
	// Comments and ReviewThreads are populated by FetchPR in a single GraphQL request.
	// Callers typically pass them through prwatch.MergeAndFilter to produce the actionable set.
	Comments      []PRComment  `json:"comments,omitempty"`
	ReviewThreads []PRComment  `json:"reviewThreads,omitempty"`
	Reviewers     []PRReviewer `json:"reviewers,omitempty"`
}

// PRCommitInfo is a commit in the PR.
type PRCommitInfo struct {
	OID             string `json:"oid"`
	MessageHeadline string `json:"messageHeadline"`
	MessageBody     string `json:"messageBody,omitempty"`
	CommittedDate   string `json:"committedDate"`
	AuthorName      string `json:"authorName,omitempty"`
	AuthorLogin     string `json:"authorLogin,omitempty"`
	AuthorAvatarURL string `json:"authorAvatarUrl,omitempty"`
	Additions       int    `json:"additions"`
	Deletions       int    `json:"deletions"`
	ChangedFiles    int    `json:"changedFiles"`
}

// PRFileInfo is a changed file in the PR.
type PRFileInfo struct {
	Path       string `json:"path"`
	Additions  int    `json:"additions"`
	Deletions  int    `json:"deletions"`
	ChangeType string `json:"changeType"`
}

type PRAuthor struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl,omitempty"`
}

type StatusChecks []StatusCheck

type StatusCheck struct {
	Required     *bool              `json:"required,omitempty"`
	NodeID       string             `json:"nodeId,omitempty"`
	AppSlug      string             `json:"appSlug,omitempty"`
	AppID        int64              `json:"appId,omitempty"`
	Lint         []models.Violation `json:"lint,omitempty"`
	LintError    string             `json:"lintError,omitempty"`
	RunID        int64              `json:"runId,omitempty"`
	JobID        string             `json:"jobId,omitempty"`
	Name         string             `json:"name"`
	Status       string             `json:"status"`
	Conclusion   string             `json:"conclusion"`
	WorkflowName string             `json:"workflowName"`
	DetailsURL   string             `json:"detailsUrl"`
}

type WorkflowRun struct {
	Attempt      int    `json:"attempt,omitempty"`
	DatabaseID   int64  `json:"databaseId"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	URL          string `json:"url"`
	HeadSHA      string `json:"headSha,omitempty"`
	WorkflowID   int64  `json:"workflowId,omitempty"`
	WorkflowPath string `json:"workflowPath,omitempty"`
	WorkflowYAML string `json:"workflowYaml,omitempty"`
	Jobs         []Job  `json:"jobs"`
	// Stale says why this is an earlier copy of the run: GitHub could not be
	// asked for the current one. Empty when the run is current.
	Stale   string    `json:"stale,omitempty"`
	RetryAt time.Time `json:"-"`
}

type Job struct {
	NativeID    string       `json:"nativeId,omitempty"`
	DatabaseID  int64        `json:"databaseId"`
	Name        string       `json:"name"`
	Status      string       `json:"status"`
	Conclusion  string       `json:"conclusion"`
	StartedAt   time.Time    `json:"startedAt"`
	CompletedAt time.Time    `json:"completedAt"`
	URL         string       `json:"url"`
	Steps       []Step       `json:"steps"`
	Logs        string       `json:"logs,omitempty"`
	LogHeadings []LogHeading `json:"logHeadings,omitempty"`
}

type Step struct {
	Name        string       `json:"name"`
	Status      string       `json:"status"`
	Conclusion  string       `json:"conclusion"`
	Number      int          `json:"number"`
	Logs        string       `json:"logs,omitempty"`
	LogHeadings []LogHeading `json:"logHeadings,omitempty"`
}

// LogHeading names a group of lines in Logs. Line is zero-based and EndLine is exclusive.
type LogHeading struct {
	Title   string `json:"title"`
	Line    int    `json:"line"`
	EndLine int    `json:"endLine"`
	Depth   int    `json:"depth"`
}

type PRComment struct {
	ThreadID   string    `json:"threadId,omitempty"`
	CanResolve bool      `json:"canResolve,omitempty"`
	ID         int64     `json:"id"`
	Body       string    `json:"body"`
	Author     string    `json:"author"`
	AuthorName string    `json:"authorName,omitempty"`
	AvatarURL  string    `json:"avatarUrl,omitempty"`
	URL        string    `json:"url"`
	CreatedAt  time.Time `json:"createdAt"`
	Path       string    `json:"path,omitempty"`
	Line       int       `json:"line,omitempty"`
	IsResolved bool      `json:"isResolved,omitempty"`
	IsOutdated bool      `json:"isOutdated,omitempty"`
	Severity   string    `json:"severity,omitempty"` // "critical", "major", "minor", "nitpick"
	BotType    string    `json:"botType,omitempty"`  // "coderabbit", "vercel", "copilot", "gavel"
	// IsReviewThread marks a comment that came from a GitHub review thread — the
	// only kind GitHub can resolve. IsResolved/IsOutdated are meaningful only
	// when this is true; on an issue comment, a review body, or a nitpick parsed
	// out of one they are inapplicable zero values, not observations.
	IsReviewThread bool `json:"isReviewThread,omitempty"`
	IsIssueComment bool `json:"isIssueComment,omitempty"` // Excludes top-level review bodies and inline threads.
}

// IsUnresolved reports whether a comment still needs a reply. Outdated counts as
// needing none: the code it was written against is gone.
func (c PRComment) IsUnresolved() bool { return !c.IsResolved && !c.IsOutdated }

func SeverityIcon(severity string) api.Text {
	switch severity {
	case "critical":
		return clicky.Text("🔴", "")
	case "major":
		return clicky.Text("🟠", "")
	case "minor":
		return clicky.Text("🟡", "")
	case "nitpick":
		return clicky.Text("🧹", "")
	default:
		return clicky.Text("💬", "")
	}
}

func (c PRComment) Pretty() api.Text {
	text := clicky.Text("  ", "").Add(SeverityIcon(c.Severity))
	if c.Path != "" {
		loc := c.Path
		if c.Line > 0 {
			loc = fmt.Sprintf("%s:%d", c.Path, c.Line)
		}
		text = text.Append(" "+loc, "text-cyan-600")
	}
	title := c.Title()
	if len(title) > 120 {
		title = title[:117] + "..."
	}
	style := ""
	if !c.IsUnresolved() {
		style = "text-gray-500 line-through"
	}
	text = text.Append(" "+title, style)
	return text
}

var htmlTagRegex = regexp.MustCompile(`<[^>]+>`)

func (c PRComment) Title() string {
	body := htmlTagRegex.ReplaceAllString(strings.TrimSpace(c.Body), "")
	for _, line := range strings.SplitN(body, "\n", 15) {
		line = strings.TrimSpace(line)
		if line == "" || isBadgeLine(line) {
			continue
		}
		if idx := strings.Index(line, "**"); idx != -1 {
			if end := strings.Index(line[idx+2:], "**"); end != -1 {
				return strings.TrimSpace(line[idx+2 : idx+2+end])
			}
		}
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line[2:])
		}
		return line
	}
	return strings.SplitN(body, "\n", 2)[0]
}

func isBadgeLine(line string) bool {
	if !strings.HasPrefix(line, "_") {
		return false
	}
	return strings.Contains(line, "🔴") || strings.Contains(line, "🟠") ||
		strings.Contains(line, "🟡") || strings.Contains(line, "⚠️")
}

func (sc StatusChecks) AllComplete() bool {
	if len(sc) == 0 {
		return false
	}
	for _, c := range sc {
		if c.Status != "COMPLETED" {
			return false
		}
	}
	return true
}

func (sc StatusChecks) HasFailure() bool {
	for _, c := range sc {
		if IsFailureConclusion(c.Conclusion) {
			return true
		}
	}
	return false
}

// IsFailureConclusion reports whether a GitHub Actions conclusion is a
// failure. GitHub returns lowercase conclusions on the REST API and uppercase
// on the GraphQL StatusCheckRollup, so the match is case-insensitive.
// "cancelled" is not a failure; NeedsJobLogs still fetches its logs.
func IsFailureConclusion(conclusion string) bool {
	switch strings.ToUpper(conclusion) {
	case "FAILURE", "TIMED_OUT", "STARTUP_FAILURE":
		return true
	default:
		return false
	}
}

// NeedsJobLogs reports whether a job with this conclusion has its logs fetched
// and rendered: a failure, or a cancellation, whose log is the only record of
// a runner shutdown or of what was running when the job was stopped.
func NeedsJobLogs(conclusion string) bool {
	return IsFailureConclusion(conclusion) || strings.EqualFold(conclusion, "CANCELLED")
}

// RunNeedsJobLogs reports whether any job in the run needs its logs.
func RunNeedsJobLogs(run *WorkflowRun) bool {
	for i := range run.Jobs {
		if NeedsJobLogs(run.Jobs[i].Conclusion) {
			return true
		}
	}
	return false
}

// RunHasFailedJob reports whether any job in the run has a failure conclusion.
// This is distinct from IsFailureConclusion(run.Conclusion): a run that is
// still in_progress (e.g. a slow e2e job) has an empty run-level conclusion
// even when other jobs have already failed, so log fetching/rendering must
// key off the jobs, not the run.
func RunHasFailedJob(run *WorkflowRun) bool {
	for i := range run.Jobs {
		if IsFailureConclusion(run.Jobs[i].Conclusion) {
			return true
		}
	}
	return false
}

func StatusIcon(status, conclusion string) api.Text {
	switch {
	case status == "COMPLETED" && (conclusion == "SUCCESS" || conclusion == "NEUTRAL"):
		return clicky.Text("").Add(icons.Check.WithStyle("text-green-600"))
	case status == "COMPLETED" && (conclusion == "FAILURE" || conclusion == "TIMED_OUT" || conclusion == "STARTUP_FAILURE"):
		return clicky.Text("").Add(icons.Cross.WithStyle("text-red-600"))
	case status == "COMPLETED" && conclusion == "CANCELLED":
		return clicky.Text("").Add(icons.Stop.WithStyle("text-gray-500"))
	case status == "COMPLETED" && conclusion == "SKIPPED":
		return clicky.Text("").Add(icons.Skip.WithStyle("text-gray-500"))
	case status == "COMPLETED" && conclusion == "PARTIAL_SUCCESS":
		return clicky.Text("!", "text-yellow-600")
	case status == "IN_PROGRESS":
		return clicky.Text("●", "text-yellow-600")
	case status == "QUEUED" || status == "PENDING" || status == "WAITING":
		return clicky.Text("○", "text-gray-500")
	default:
		return clicky.Text("?", "text-gray-500")
	}
}

func (s Step) Pretty() api.Text {
	text := clicky.Text("      ", "").
		Add(StatusIcon(strings.ToUpper(s.Status), strings.ToUpper(s.Conclusion))).
		Append(" "+s.Name, "text-gray-500")
	return appendLogLines(text, "        ", s.Logs, s.LogHeadings)
}

func (j Job) Pretty() api.Text {
	text := clicky.Text("    ", "").
		Add(StatusIcon(strings.ToUpper(j.Status), strings.ToUpper(j.Conclusion))).
		Append(" "+j.Name, "")
	if duration := FormatDuration(j); duration != "" {
		text = text.Append(" "+duration, "text-gray-500")
	}

	if !NeedsJobLogs(j.Conclusion) {
		return text
	}

	for _, step := range j.Steps {
		text = text.NewLine().Add(step.Pretty())
	}

	if j.Logs != "" || len(j.LogHeadings) > 0 {
		text = text.NewLine().Append("      ── Log tail ──────────", "text-red-600")
		text = appendLogLines(text, "        ", j.Logs, j.LogHeadings)
	}
	return text
}

func appendLogLines(text api.Text, indent, logs string, headings []LogHeading) api.Text {
	var lines []string
	if logs != "" {
		lines = strings.Split(logs, "\n")
	}
	var active []LogHeading
	for i := 0; i <= len(lines); i++ {
		for len(active) > 0 && active[len(active)-1].EndLine <= i {
			active = active[:len(active)-1]
		}
		for len(headings) > 0 && headings[0].Line == i {
			heading := headings[0]
			headings = headings[1:]
			text = text.NewLine().Append(indent+strings.Repeat("  ", heading.Depth)+heading.Title, "font-bold")
			if heading.EndLine > i {
				active = append(active, heading)
			}
		}
		if i < len(lines) {
			depth := 0
			if len(active) > 0 {
				depth = active[len(active)-1].Depth + 1
			}
			text = text.NewLine().Append(indent+strings.Repeat("  ", depth)+lines[i], "text-gray-500")
		}
	}
	return text
}

func (r WorkflowRun) Pretty() api.Text {
	return r.PrettyAs(r.Name)
}

// PrettyAs renders the run under a caller-supplied heading, so a workflow that
// ran more than once on the same PR can be disambiguated at the call site.
func (r WorkflowRun) PrettyAs(label string) api.Text {
	text := clicky.Text("  ", "").
		Add(StatusIcon(strings.ToUpper(r.Status), strings.ToUpper(r.Conclusion))).
		Append(" "+label, "")
	for _, job := range r.Jobs {
		text = text.NewLine().Add(job.Pretty())
	}
	return text
}

func (pr PRInfo) Pretty() api.Text {
	title := clicky.Text(fmt.Sprintf("PR #%d: ", pr.Number), "").
		Append(pr.Title, "")

	meta := clicky.Text("  ", "").
		Append(pr.BaseRefName, "text-cyan-600").
		Append(" ← ", "text-gray-500").
		Append(pr.HeadRefName, "text-cyan-600").
		Append(" | ", "text-gray-500").
		Append(cmp.Or(pr.Author.Name, pr.Author.Login), "text-blue-600")

	if pr.State != "" {
		meta = meta.Append(" | ", "text-gray-500").Append(pr.State, StateStyle(pr.State))
	}
	if pr.IsDraft {
		meta = meta.Append(" | ", "text-gray-500").Append("DRAFT", "text-gray-500")
	}
	if pr.ReviewDecision != "" {
		meta = meta.Append(" | Review: ", "text-gray-500").
			Append(pr.ReviewDecision, ReviewStyle(pr.ReviewDecision))
	}
	// Mergeability only means something while the PR is open, and GitHub
	// reports UNKNOWN once it is merged or closed — an unlabelled "UNKNOWN"
	// beside the state reads as an error rather than an absent answer.
	if pr.Mergeable != "" && pr.Mergeable != "UNKNOWN" && pr.State == "OPEN" {
		meta = meta.Append(" | Mergeable: ", "text-gray-500").
			Append(pr.Mergeable, MergeableStyle(pr.Mergeable))
		if reason := MergeStateReason(pr.MergeState); reason != "" {
			meta = meta.Append(" ("+reason+")", MergeStateStyle(pr.MergeState))
		}
	}

	if pr.MergeReadiness != nil && pr.State == "OPEN" {
		style := "text-yellow-600"
		if pr.MergeReadiness.State == "ready" {
			style = "text-green-600"
		}
		if pr.MergeReadiness.State == "conflicting" {
			style = "text-red-600"
		}
		meta = meta.Append(" | Merge readiness: ", "text-gray-500").Append(pr.MergeReadiness.State, style)
		for _, reason := range pr.MergeReadiness.Reasons {
			meta = meta.NewLine().Append("    "+reason, style)
		}
	}
	text := title.NewLine().Add(meta)
	if len(pr.Reviewers) == 0 {
		return text
	}
	text = text.NewLine().NewLine().Append("Reviewers:", "font-bold")
	for _, reviewer := range pr.Reviewers {
		text = text.NewLine().Append("  ", "").Add(reviewer.Pretty())
	}
	return text
}

// IsConflicting reports whether GitHub currently refuses to merge the PR
// because it conflicts with its base. Only meaningful while the PR is open:
// GitHub leaves Mergeable at UNKNOWN once it is merged or closed.
func (pr PRInfo) IsConflicting() bool {
	return pr.State == "OPEN" && (pr.Mergeable == "CONFLICTING" || (pr.MergeReadiness != nil && pr.MergeReadiness.State == "conflicting"))
}

// MergeStateReason turns GitHub's mergeStateStatus into the blocker it names.
// CLEAN, DRAFT and UNKNOWN only restate what the state and Mergeable fields
// already show, so they render nothing rather than a redundant second label.
func MergeStateReason(mergeState string) string {
	switch mergeState {
	case "DIRTY":
		return "conflicts with base"
	case "BEHIND":
		return "out of date with base"
	case "BLOCKED":
		return "blocked on required reviews or checks"
	case "UNSTABLE":
		return "non-required checks failing"
	case "HAS_HOOKS":
		return "blocked by a pre-receive hook"
	default:
		return ""
	}
}

// MergeStateStyle colours the blocker, not the verdict it sits beside. A
// BLOCKED PR is still MERGEABLE — painting its reason green with the verdict
// would read as "green, and also blocked".
func MergeStateStyle(mergeState string) string {
	if mergeState == "DIRTY" {
		return "text-red-600"
	}
	return "text-yellow-600"
}

func FormatDuration(job Job) string {
	if job.StartedAt.IsZero() {
		if strings.EqualFold(job.Status, "in_progress") {
			return "(running...)"
		}
		return ""
	}
	end := job.CompletedAt
	if end.IsZero() {
		end = time.Now()
		return fmt.Sprintf("(running %s...)", end.Sub(job.StartedAt).Truncate(time.Second))
	}
	// A job that never ran (skipped, or cancelled before it started) reports
	// equal start and end times; "(0s)" reads as a real measurement.
	if !end.After(job.StartedAt) {
		return ""
	}
	d := end.Sub(job.StartedAt).Truncate(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("(%s)", d)
	}
	return fmt.Sprintf("(%dm %ds)", int(d.Minutes()), int(d.Seconds())%60)
}

func StateStyle(state string) string {
	switch state {
	case "OPEN":
		return "text-green-600"
	case "MERGED":
		return "text-purple-600"
	case "CLOSED":
		return "text-red-600"
	default:
		return ""
	}
}

func ReviewStyle(decision string) string {
	switch decision {
	case ReviewApproved, ReviewApprovedWithSuggestions:
		return "text-green-600"
	case "CHANGES_REQUESTED", ReviewRejected:
		return "text-red-600"
	default:
		return "text-yellow-600"
	}
}

func MergeableStyle(mergeable string) string {
	switch mergeable {
	case "MERGEABLE":
		return "text-green-600"
	case "CONFLICTING":
		return "text-red-600"
	default:
		return "text-yellow-600"
	}
}
