package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

// A successful merge request can mean queued (Azure) or auto-merge enabled.
// Only the requested PR is read here. Full discovery retries failed updates
// and checks siblings, independently of the browser's lifetime.
func (s *Server) finishPRMerge(w http.ResponseWriter, r *http.Request, url, repo string, number int, auto bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	defer cancel()
	response := map[string]string{"status": "ok"}
	if s.workspaceData != nil {
		ref, err := types.PRRefFromURL(url)
		state := "MERGED"
		if auto {
			state = "OPEN"
		} else if err == nil && ref.Provider == types.PRProviderAzure {
			state, err = s.connectionPRState(ctx, ref)
		}
		if err == nil {
			err = s.reconcilePRTodos(ctx, github.PRSearchResults{{URL: url, State: state}}, mergeAction)
		}
		if err != nil {
			logger.Warnf("reconcile TODOs after merge of %s: %v", url, err)
			response["warning"] = "The provider accepted the merge request, but Gavel couldn’t sync linked TODOs. Gavel will retry on refresh."
		}
	}
	s.afterPRAction(r.Context(), repo, number)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response) //nolint:errcheck
}

func (s *Server) connectionPRState(ctx context.Context, ref types.PRRef) (string, error) {
	if s.prRemote == nil {
		return "", errors.New("no pull request connection configured")
	}
	remote, err := s.prRemote(ctx, github.PRListItem{Provider: ref.Provider, URL: ref.URL, Repo: ref.Repo, Number: ref.Number})
	if err != nil {
		return "", err
	}
	pull, err := remote.Provider.GetPullRequest(ctx, remote.URL, ref.Number)
	if err != nil {
		return "", err
	}
	if pull.Number != ref.Number || provider.PRState(pull.State) == "" {
		return "", errors.New("provider did not confirm the requested PR state")
	}
	return provider.PRState(pull.State), nil
}

type prObservation int

const (
	partialRefresh prObservation = iota
	fullRefresh
	mergeAction
)

func (s *Server) observeLinkedPR(ctx context.Context, url, state string) {
	if err := s.reconcilePRTodos(ctx, github.PRSearchResults{{URL: url, State: state}}, partialRefresh); err != nil {
		logger.Warnf("refresh linked TODOs for %s: %v", url, err)
	}
}

func (s *Server) reconcilePRTodos(ctx context.Context, prs github.PRSearchResults, mode prObservation) error {
	if s.workspaceData == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(s.systemContext(ctx), 30*time.Second)
	defer cancel()
	repo, err := s.todoRepository()
	if err != nil {
		return err
	}
	var target *types.PRRef
	if mode != fullRefresh && len(prs) == 1 && prs[0].URL != "" {
		ref, err := types.PRRefFromURL(prs[0].URL)
		if err != nil {
			return err
		}
		target = &ref
	}
	links, err := repo.PendingPRLinks(ctx, target)
	if err != nil || len(links) == 0 {
		return err
	}
	states := map[cache.PRKey]string{}
	for _, pr := range prs {
		key := prIndexRow(pr).Key()
		if pr.Repo == "" || pr.Provider != "" {
			ref, err := types.PRRefFromURL(pr.URL)
			if err != nil {
				continue
			}
			key = cache.PRKey{Provider: ref.Provider, Repo: ref.Repo, Number: ref.Number}
		}
		states[key] = strings.ToUpper(pr.State)
	}
	if mode == fullRefresh {
		s.refreshMissingPRs(ctx, links, states)
	}
	changes := map[uuid.UUID][]native.PRStateChange{}
	for _, link := range links {
		state := states[linkKey(link)]
		if state == link.ObservedState {
			continue
		}
		if state != "OPEN" && state != "CLOSED" && state != "MERGED" {
			continue
		}
		changes[link.IssueID] = append(changes[link.IssueID], native.PRStateChange{PendingPRLink: link, State: state})
	}
	var failures []error
	for _, group := range changes {
		if err := repo.RecordPRStates(ctx, group, mode == mergeAction); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func linkKey(link native.PendingPRLink) cache.PRKey {
	return cache.PRKey{Provider: link.Provider, Repo: link.Repo, Number: link.Number}
}

// Discovery normally lists only open PRs. Absence isn't proof of a merge.
func (s *Server) refreshMissingPRs(ctx context.Context, links []native.PendingPRLink, states map[cache.PRKey]string) {
	missing := map[string][]github.PRListItem{}
	for _, link := range links {
		key := linkKey(link)
		if _, seen := states[key]; seen || (link.ObservedState != "" && link.ObservedState != "OPEN") {
			continue
		}
		states[key] = "UNKNOWN"
		if link.Provider == types.PRProviderGitHub {
			missing[link.Repo] = append(missing[link.Repo], github.PRListItem{Repo: link.Repo, Number: link.Number})
			continue
		}
		state, err := s.connectionPRState(ctx, link.Ref())
		if err != nil {
			logger.Warnf("refresh linked PR %s: %v", link.URL, err)
			continue
		}
		states[key] = state
	}
	for name, items := range missing {
		opts, err := s.prDetailOptions(ctx, name)
		if err != nil {
			continue
		}
		opts.Context = limit.WithPriority(ctx, limit.Scheduled)
		for batch := range slices.Chunk(items, github.PRActivityBatch) {
			if s.IsPaused() {
				return
			}
			activities, rate, err := github.FetchPRActivities(opts, batch)
			s.NoteRateLimits(opts, rate)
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
