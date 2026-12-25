package ui

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

func (s *Server) observeLinkedPR(ctx context.Context, url, state string) {
	if !strings.EqualFold(state, "merged") && !strings.EqualFold(state, "closed") {
		return
	}
	ref, err := types.PRRefFromURL(url)
	if err == nil {
		s.reconcilePRTodos(ctx, github.PRSearchResults{{Provider: ref.Provider, Repo: ref.Repo, Number: ref.Number, State: state}}, false)
	}
}

func linkKey(link native.PendingPRLink) cache.PRKey {
	return cache.PRKey{Provider: link.Provider, Repo: link.Repo, Number: link.Number}
}

// Full discovery normally lists only open PRs. Verify missing links with GitHub:
// a PR disappearing from search is not evidence that it merged.
func (s *Server) reconcilePRTodos(ctx context.Context, prs github.PRSearchResults, full bool) {
	if s.workspaceData == nil {
		return
	}
	states := map[cache.PRKey]string{}
	hasTerminal := false
	for _, pr := range prs {
		state := strings.ToUpper(pr.State)
		states[prIndexRow(pr).Key()] = state
		hasTerminal = hasTerminal || state == "MERGED" || state == "CLOSED"
	}
	if !full && !hasTerminal {
		return
	}
	touched := func(link native.PendingPRLink) bool {
		state := states[linkKey(link)]
		return full || state == "MERGED" || state == "CLOSED"
	}
	ctx, cancel := context.WithTimeout(s.systemContext(ctx), 30*time.Second)
	defer cancel()
	repo, err := s.todoRepository()
	if err != nil {
		logger.Warnf("reconcile PR TODOs: %v", err)
		return
	}
	links, err := repo.PendingPRLinks(ctx)
	if err != nil {
		logger.Warnf("read pending PR links: %v", err)
		return
	}
	issues := map[uuid.UUID][]native.PendingPRLink{}
	for _, link := range links {
		issues[link.IssueID] = append(issues[link.IssueID], link)
	}
	missing := map[string][]github.PRListItem{}
	for id, group := range issues {
		if !slices.ContainsFunc(group, touched) {
			delete(issues, id)
			continue
		}
		for _, link := range group {
			key := linkKey(link)
			if _, seen := states[key]; !seen && !link.Merged && link.Provider == types.PRProviderGitHub {
				states[key] = "UNKNOWN"
				missing[link.Repo] = append(missing[link.Repo], github.PRListItem{Repo: link.Repo, Number: link.Number})
			}
		}
	}
	s.refreshMissingPRs(ctx, missing, states)
	for id, group := range issues {
		var merged []types.PRRef
		hasMerge, allTerminal := false, true
		for _, link := range group {
			switch {
			case link.Merged:
				hasMerge = true
			case states[linkKey(link)] == "MERGED":
				hasMerge = true
				merged = append(merged, link.Ref())
			case states[linkKey(link)] != "CLOSED":
				allTerminal = false
			}
		}
		complete := hasMerge && allTerminal
		if len(merged) > 0 || complete {
			if err := repo.RecordPRMerges(ctx, id, group[0].Version, merged, complete); err != nil {
				logger.Warnf("record PR merges for TODO %s: %v", id, err)
			}
		}
	}
}

func (s *Server) refreshMissingPRs(ctx context.Context, missing map[string][]github.PRListItem, states map[cache.PRKey]string) {
	for name, items := range missing {
		opts, err := s.prDetailOptions(ctx, name)
		if err != nil {
			continue
		}
		for batch := range slices.Chunk(items, github.PRActivityBatch) {
			activities, limit, err := github.FetchPRActivities(opts, batch)
			s.SetRateLimit(limit)
			if err != nil {
				logger.Warnf("refresh linked PRs in %s: %v", name, err)
				continue
			}
			for i, activity := range activities {
				if activity != nil && activity.Error == nil && activity.PR != nil {
					states[prIndexRow(batch[i]).Key()] = activity.PR.State
				}
			}
		}
	}
}
