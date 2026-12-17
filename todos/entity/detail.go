package entity

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
)

// Detail is a TODO as `todo get` returns it: the whole record, plus its
// children. The record's fields stay at the top level, so a consumer reading a
// TODO from get reads the same document it always did; children is additive.
type Detail struct {
	*types.TODO
	// Children are a top-level TODO's children, finished ones included: the
	// parent's view is where a finished child is found.
	Children []Summary `json:"children,omitempty"`
}

func (d Deps) get(ctx context.Context, ref string) (*Detail, error) {
	provider, todo, err := d.lookup(ctx, ref)
	if err != nil {
		return nil, err
	}
	detail := &Detail{TODO: todo}
	if todo.ParentID != "" {
		return detail, nil
	}
	children, err := provider.List(ctx, todos.DiscoveryFilters{ParentID: todo.ID})
	if err != nil {
		return nil, fmt.Errorf("list children of %s: %w", todo.DisplayID(), err)
	}
	detail.Children = summarizeAll(children)
	return detail, nil
}

// Pretty renders the record the way `todo get` always printed it, followed by
// a "Children (done/total done)" table when the TODO has any.
func (d Detail) Pretty() api.Text {
	text := d.PrettyDetailed()
	if len(d.Children) == 0 {
		return text
	}
	done := 0
	for _, child := range d.Children {
		if child.Status == types.StatusVerified || child.Status == types.StatusCompleted {
			done++
		}
	}
	rows, err := clicky.Format(d.Children)
	if err != nil {
		rows = fmt.Sprintf("render children: %v", err)
	}
	return text.NewLine().
		Append(fmt.Sprintf("Children (%d/%d done)", done, len(d.Children)), "text-blue-600 font-bold").NewLine().
		Append(rows, "")
}
