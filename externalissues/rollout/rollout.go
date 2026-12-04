// Package rollout computes which branches carry commits that reference an issue key.
// It is pure: callers supply the commits of each branch.
package rollout

import (
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/gavel/externalissues"
)

type Commit struct {
	SHA        string    `json:"sha"`
	Subject    string    `json:"subject"`
	Body       string    `json:"body,omitempty"`
	Date       time.Time `json:"date"`
	Author     string    `json:"author,omitempty"`
	PortedFrom []string  `json:"portedFrom,omitempty"`
}

type BranchInfo struct {
	ID      string `json:"id"`
	Repo    string `json:"repo,omitempty"`
	Ref     string `json:"ref,omitempty"`
	Label   string `json:"label,omitempty"`
	Group   string `json:"group,omitempty"`
	HeadSHA string `json:"headSha,omitempty"`
	// Error is why the branch could not be read; its cells are Unavailable.
	Error string `json:"error,omitempty"`
}

type Branch struct {
	ID, Repo, Ref, Label, Group, HeadSHA string
	Commits                              []Commit
	// Error, when set, marks a branch whose head or history could not be read:
	// it keeps its column, every cell is Unavailable, and the rest of the
	// report is unaffected.
	Error string
}

func (b Branch) Info() BranchInfo {
	return BranchInfo{ID: b.ID, Repo: b.Repo, Ref: b.Ref, Label: b.Label, Group: b.Group, HeadSHA: b.HeadSHA, Error: b.Error}
}

type Status string

const (
	Present Status = "present"
	Absent  Status = "absent"
	// Unavailable is a branch that could not be read: whether it carries the key is unknown.
	Unavailable Status = "unavailable"
)

type Cell struct {
	BranchID string     `json:"branchId"`
	Status   Status     `json:"status"`
	Commits  []Commit   `json:"commits,omitempty"`
	FirstAt  *time.Time `json:"firstAt,omitempty"`
	LastAt   *time.Time `json:"lastAt,omitempty"`
}

// Summary counts the branches carrying the key out of those that could be
// read (Total); Unavailable counts the ones that could not.
type Summary struct {
	Present     int `json:"present"`
	Total       int `json:"total"`
	Unavailable int `json:"unavailable,omitempty"`
}

type IssueRollout struct {
	Key     string  `json:"key"`
	Cells   []Cell  `json:"cells"`
	Summary Summary `json:"summary"`
}

type Report struct {
	Branches []BranchInfo   `json:"branches"`
	Issues   []IssueRollout `json:"issues"`
}

// Compute returns, for every requested key (sorted, de-duplicated), one cell per
// branch in the given order. A commit matches when its subject or body mentions the key.
func Compute(keys []string, branches []Branch) (Report, error) {
	keys, err := normalizeKeys(keys)
	if err != nil {
		return Report{}, err
	}
	infos, err := branchInfos(branches)
	if err != nil {
		return Report{}, err
	}
	byBranch := make([]map[string][]Commit, len(branches))
	for i, b := range branches {
		byBranch[i] = commitsByKey(b.Commits)
	}
	report := Report{Branches: infos, Issues: make([]IssueRollout, 0, len(keys))}
	for _, key := range keys {
		issue := IssueRollout{Key: key, Cells: make([]Cell, len(branches))}
		for i, b := range branches {
			if b.Error != "" {
				issue.Cells[i] = Cell{BranchID: b.ID, Status: Unavailable}
				issue.Summary.Unavailable++
				continue
			}
			issue.Cells[i] = newCell(b.ID, byBranch[i][key])
			issue.Summary.Total++
			if issue.Cells[i].Status == Present {
				issue.Summary.Present++
			}
		}
		report.Issues = append(report.Issues, issue)
	}
	return report, nil
}

func normalizeKeys(keys []string) ([]string, error) {
	for _, key := range keys {
		if !externalissues.IsIssueKey(key) {
			return nil, fmt.Errorf("invalid issue key %q", key)
		}
	}
	keys = slices.Clone(keys)
	slices.Sort(keys)
	return slices.Compact(keys), nil
}

func branchInfos(branches []Branch) ([]BranchInfo, error) {
	seen := map[string]bool{}
	infos := make([]BranchInfo, 0, len(branches))
	for _, b := range branches {
		if b.ID == "" {
			return nil, fmt.Errorf("branch with empty ID (repo %q, ref %q)", b.Repo, b.Ref)
		}
		if seen[b.ID] {
			return nil, fmt.Errorf("duplicate branch ID %q", b.ID)
		}
		seen[b.ID] = true
		infos = append(infos, b.Info())
	}
	return infos, nil
}

func commitsByKey(commits []Commit) map[string][]Commit {
	byKey := map[string][]Commit{}
	for _, c := range commits {
		for _, key := range externalissues.ExtractKeys(c.Subject + "\n" + c.Body) {
			byKey[key] = append(byKey[key], c)
		}
	}
	return byKey
}

func newCell(branchID string, commits []Commit) Cell {
	if len(commits) == 0 {
		return Cell{BranchID: branchID, Status: Absent}
	}
	sorted := slices.Clone(commits)
	slices.SortStableFunc(sorted, func(a, b Commit) int { return b.Date.Compare(a.Date) })
	first, last := sorted[len(sorted)-1].Date, sorted[0].Date
	return Cell{BranchID: branchID, Status: Present, Commits: sorted, FirstAt: &first, LastAt: &last}
}
