package ui

import (
	"time"

	"github.com/google/uuid"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/todos"
)

// PRRow is one pull request of the cached "prs" listing.
type PRRow struct {
	Org uuid.UUID `json:"orgId"`
	github.PRListItem
	LinkedTodos  []todos.PRLinkedTODO `json:"linkedTodos"`
	ActiveRuns   []int64              `json:"activeRuns,omitempty"`
	Refresh      bool                 `json:"refresh,omitempty"`
	RefreshError string               `json:"refreshError,omitempty"`
	// RetryAt is when GitHub accepts this row's reads again after refusing them.
	RetryAt time.Time `json:"retryAt,omitzero"`
}

// ProjectRow is one project of the cached "projects" listing.
type ProjectRow struct {
	Org uuid.UUID `json:"orgId"`
	projectInfo
}

// TodoRow is one TODO of the cached "todos" listing.
type TodoRow struct {
	Org uuid.UUID `json:"orgId"`
	todoSummary
	// Hidden is the caller's own: the todo's workspace is one their
	// hidden-projects filter hides. Set per request by the listing's view.
	Hidden bool `json:"hidden"`
	// UpdatedAt is the issue's updated_at, LastRun's instant: the time the listing
	// ranks, orders and bounds its window by.
	UpdatedAt time.Time `json:"updatedAt" index:"updatedAt,sort" cache:"ref"`
}

// CommentRow is one comment thread of the cached "comments" listing. The cache
// holds what every member of the organization sees; ReadVersion and Unread are
// the caller's own, set per request by the listing's view.
type CommentRow struct {
	Org uuid.UUID `json:"orgId"`
	comments.Comment
	// The registry filters top-level fields: these lift the nested target and
	// author fields a list is filtered by.
	ScopeURI  string `json:"scopeUri"`
	TargetURI string `json:"targetUri"`
	// Path is the project file the target names, empty for other targets.
	Path        string `json:"path,omitempty"`
	Kind        string `json:"kind"`
	AuthorID    string `json:"authorId"`
	ReadVersion int64  `json:"readVersion"`
	Unread      bool   `json:"unread"`
	// Anchor is where the thread's patch anchor lies in its target now.
	Anchor *comments.PatchLocation `json:"anchor,omitempty"`
}
