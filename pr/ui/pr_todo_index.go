package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/google/uuid"
)

type indexedPRTodo struct {
	todo                todos.PRLinkedTODO
	visibility, creator string
}

type prTodoIndex map[string][]indexedPRTodo

func (index prTodoIndex) visible(ctx context.Context, id string) []todos.PRLinkedTODO {
	sees := native.Sees(ctx)
	result := []todos.PRLinkedTODO{}
	for _, entry := range index[strings.ToLower(id)] {
		if sees(entry.visibility, entry.creator) {
			result = append(result, entry.todo)
		}
	}
	return result
}

func (s *Server) loadPRTodoIndex(ctx context.Context) (prTodoIndex, error) {
	repository, err := s.todoRepository()
	if err != nil {
		return nil, err
	}
	links, err := repository.GitHubPRLinks(s.systemContext(ctx))
	if err != nil {
		return nil, err
	}
	workspaces := map[string]uuid.UUID{}
	if s.workspaces != nil {
		s.workspaceData.mu.RLock()
		for _, entry := range s.workspaceData.entries {
			if entry.Workspace != nil {
				for _, repo := range entry.Project.Repos {
					workspaces[strings.ToLower(repo)] = entry.Workspace.ID
				}
			}
		}
		s.workspaceData.mu.RUnlock()
	}
	index := prTodoIndex{}
	for _, link := range links {
		if s.workspaces != nil && workspaces[link.Repo] != link.Issue.WorkspaceID {
			continue
		}
		id := SyncStatusKey(strings.ToLower(link.Repo), link.Number)
		entry := indexedPRTodo{todo: todoruntime.LinkedTODO(link), visibility: string(link.Issue.Visibility)}
		if link.Issue.CreatedBy != nil {
			entry.creator = link.Issue.CreatedBy.String()
		}
		index[id] = append(index[id], entry)
	}
	return index, nil
}

func (d *workspaceData) currentPRTodos() prTodoIndex {
	if index := d.prTodos.Load(); index != nil {
		return *index
	}
	return nil
}

// Shared hosted PR rows must never contain user-private TODO data.
func (s *Server) cachePRTodos(row *PRRow) {
	if s.workspaceData != nil && !s.hosted {
		row.LinkedTodos = s.workspaceData.currentPRTodos().visible(s.systemContext(context.Background()), prKey(row.PRListItem))
	}
}

func (l *Listings) prView(ctx context.Context) (func(PRRow) PRRow, error) {
	s, err := l.server(tenant.FromContext(ctx).OrgID)
	if err != nil {
		return nil, err
	}
	if !s.hosted || s.workspaceData == nil {
		return func(row PRRow) PRRow { return row }, nil
	}
	return func(row PRRow) PRRow {
		row.LinkedTodos = s.workspaceData.currentPRTodos().visible(ctx, prKey(row.PRListItem))
		return row
	}, nil
}

func (s *Server) syncPRTodos(ctx context.Context) error {
	if s.listings.PRs == nil {
		return nil
	}
	d := s.workspaceData
	d.prMu.Lock()
	defer d.prMu.Unlock()
	index, err := s.loadPRTodoIndex(ctx)
	if err != nil {
		return err
	}
	previous := d.currentPRTodos()
	d.prTodos.Store(&index)
	s.mu.RLock()
	prs := s.prs
	s.mu.RUnlock()
	for _, pr := range prs {
		id := strings.ToLower(prKey(pr))
		if slices.Equal(previous[id], index[id]) {
			continue
		}
		err := s.updatePRSummary(ctx, listcache.Key(s.orgID(), prKey(pr)), func(row *PRRow) error {
			s.cachePRTodos(row)
			return nil
		})
		if err != nil {
			d.prTodos.Store(&previous)
			return fmt.Errorf("update TODO links for %s: %w", id, err)
		}
	}
	return nil
}
