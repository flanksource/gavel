package ui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/pr/model"
	"golang.org/x/sync/errgroup"
)

func (ds *DetailSyncer) refreshSummaries(ctx context.Context, ids []string) ([]PRRow, error) {
	s := ds.srv
	org := s.orgID()
	var rows, skipped []PRRow
	var items []github.PRListItem
	var details []*prDetailSnapshot
	now := time.Now()
	for _, id := range ids {
		row, ok := s.listings.PRs.PeekL0(listcache.Key(org, id))
		if !ok {
			var err error
			row, err = readPRRow(s.listings, org, id)
			if errors.Is(err, collection.ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		if row.RetryAt.After(now) || row.UpdatedAt.Before(now.Add(-PRWatchWindow)) || !row.active() {
			skipped = append(skipped, row)
			continue
		}
		rows, items = append(rows, row), append(items, row.PRListItem)
		detail, err := ds.hotPRDetail(ctx, listcache.Key(org, id))
		if err != nil {
			return nil, err
		}
		details = append(details, detail)
	}
	kept, err := ds.readActivities(ctx, items, func(i int, opts github.Options, snapshot *github.PRActivity) bool {
		err := snapshot.Error
		if err == nil {
			err = ds.refreshSummary(opts, &rows[i], details[i], snapshot)
		}
		if err != nil {
			rows[i].RefreshError = err.Error()
			if until := github.RetryAt(err); until.After(rows[i].RetryAt) {
				rows[i].RetryAt = until
			}
		}
		return !errors.Is(err, github.ErrPRUnavailable)
	})
	if err != nil {
		return nil, err
	}
	for i, row := range rows {
		if kept[i] {
			skipped = append(skipped, row)
		} else if detail := details[i]; detail != nil {
			if err := detail.clear(); err != nil {
				return nil, err
			}
		}
	}
	return skipped, nil
}

type prDetailSnapshot struct {
	row    PRDetailRow
	commit func(PRDetailRow) (bool, error)
}

func (s *prDetailSnapshot) clear() error {
	row := s.row
	row.PRListItem = github.PRListItem{Repo: row.Repo, Number: row.Number}
	row.Detail, row.Complete = prDetail{}, false
	_, err := s.commit(row)
	if errors.Is(err, collection.ErrMoved) {
		return nil
	}
	return err
}

func (ds *DetailSyncer) hotPRDetail(ctx context.Context, key collection.Key) (*prDetailSnapshot, error) {
	if details := ds.srv.listings.PRDetails; details != nil {
		if _, hot := details.PeekL0(key); hot {
			row, commit, err := details.UpdateSnapshot(ctx, key)
			if err != nil {
				if errors.Is(err, collection.ErrNotFound) {
					return nil, nil
				}
				return nil, err
			}
			return &prDetailSnapshot{row: row, commit: commit}, nil
		}
	}
	return nil, nil
}

func (ds *DetailSyncer) refreshSummary(opts github.Options, row *PRRow, detail *prDetailSnapshot, activity *github.PRActivity) error {
	previous := *row
	headChanged := row.HeadSHA != activity.PR.HeadRefOID
	if headChanged {
		if detail == nil {
			if err := invalidateChangedPRPatches(opts, row.Number, row.HeadSHA, nil, activity.PR); err != nil {
				return err
			}
		}
		row.ActiveRuns = nil
	}
	projectActivity(&row.PRListItem, activity.PR, activity.Checks)
	if previous.State != row.State {
		ds.srv.observeLinkedPR(opts.Context, row.URL, row.State)
	}
	row.Refresh = false
	if detail != nil {
		if err := ds.refreshHotDetail(opts, row, detail, activity); !errors.Is(err, errPRDetailUnchanged) {
			return err
		}
		*row = previous
		return nil
	}
	row.RefreshError, row.RetryAt = "", time.Time{}
	return refreshSummaryRuns(opts, row, activity.PR, headChanged)
}

func refreshSummaryRuns(opts github.Options, row *PRRow, pr *model.PRInfo, headChanged bool) error {
	byRun := runChecks(pr.StatusCheckRollup)
	row.ActiveRuns = slices.DeleteFunc(slices.Clone(row.ActiveRuns), func(id int64) bool { return len(byRun[id]) == 0 })
	for id, checks := range byRun {
		pending := slices.ContainsFunc(checks, func(check model.StatusCheck) bool { return !strings.EqualFold(check.Status, "completed") })
		if (headChanged || pending) && !slices.Contains(row.ActiveRuns, id) {
			row.ActiveRuns = append(row.ActiveRuns, id)
		}
	}
	if len(row.ActiveRuns) == 0 {
		return nil
	}
	slices.Sort(row.ActiveRuns)
	runs, retryAt, err := fetchHeadRuns(opts, row.ActiveRuns, github.RunLogOptions{Checks: pr.StatusCheckRollup})
	row.RetryAt = retryAt
	row.ActiveRuns = slices.DeleteFunc(row.ActiveRuns, func(id int64) bool { return workflowComplete(runs[id]) })
	return err
}

func (ds *DetailSyncer) refreshHotDetail(opts github.Options, row *PRRow, snapshot *prDetailSnapshot, activity *github.PRActivity) error {
	next := snapshot.row
	next.Opened = false
	if err := ds.refreshRow(opts, &next, activity); err != nil {
		return err
	}
	next.RefreshError, next.RetryAt = "", next.Detail.RunsRetryAt
	row.RefreshError, row.RetryAt = next.Detail.RunsError, next.RetryAt
	row.ActiveRuns = activeWorkflowIDs(next.Detail.Runs)
	if next.Detail.PR.HeadRefOID != row.HeadSHA || next.Detail.PR.UpdatedAt.After(row.UpdatedAt) {
		projectActivity(&row.PRListItem, next.Detail.PR, activity.Checks)
	}
	committed, err := snapshot.commit(next)
	if errors.Is(err, collection.ErrMoved) || err == nil && !committed {
		return errPRDetailUnchanged
	}
	return err
}

func projectActivity(item *github.PRListItem, pr *model.PRInfo, checks *github.CheckSummary) {
	item.HeadSHA, item.State, item.UpdatedAt = pr.HeadRefOID, pr.State, pr.UpdatedAt
	item.Title, item.IsDraft = pr.Title, pr.IsDraft
	item.Mergeable, item.ReviewDecision = pr.Mergeable, pr.ReviewDecision
	item.CheckStatus = checks
}

func (ds *DetailSyncer) refreshHistorical(ctx context.Context, ids []string) ([]PRDetailRow, error) {
	s := ds.srv
	org, listing := s.orgID(), s.listings.PRDetails
	var rows, skipped []PRDetailRow
	var items []github.PRListItem
	for _, id := range ids {
		key := listcache.Key(org, id)
		row, hot := listing.PeekL0(key)
		if !hot {
			row, found, err := listing.Lookup(ctx, key)
			if err != nil {
				return nil, err
			}
			if found {
				skipped = append(skipped, row)
			}
			continue
		}
		if row.RetryAt.After(time.Now()) {
			skipped = append(skipped, row)
			continue
		}
		if s.listings.PRs != nil {
			if summary, known := s.listings.PRs.PeekL0(key); known && !summary.UpdatedAt.Before(time.Now().Add(-PRWatchWindow)) {
				row.Opened = false
				skipped = append(skipped, row)
				continue
			}
		}
		rows, items = append(rows, row), append(items, row.PRListItem)
	}
	kept, err := ds.readActivities(ctx, items, func(i int, options github.Options, snapshot *github.PRActivity) bool {
		err := snapshot.Error
		if err == nil {
			err = ds.refreshRow(options, &rows[i], snapshot)
		}
		rows[i].RefreshError, rows[i].RetryAt = refreshProblem(err), github.RetryAt(err)
		if err == nil {
			rows[i].RetryAt = rows[i].Detail.RunsRetryAt
		}
		return !errors.Is(err, github.ErrPRUnavailable)
	})
	if err != nil {
		return nil, err
	}
	for i, row := range rows {
		if kept[i] {
			skipped = append(skipped, row)
		}
	}
	return skipped, nil
}

func (ds *DetailSyncer) readActivities(ctx context.Context, items []github.PRListItem, update func(int, github.Options, *github.PRActivity) bool) ([]bool, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if ds.srv.IsPaused() {
		return nil, &collection.RefreshDeferred{After: prDetailIdleRefresh}
	}
	sources, err := ds.detailSources(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([][]int, len(sources))
	for i, item := range items {
		for j, source := range sources {
			if source.allows(item.Repo) {
				groups[j] = append(groups[j], i)
				break
			}
		}
	}
	kept := make([]bool, len(items))
	for i, group := range groups {
		if len(group) == 0 {
			continue
		}
		opts := sources[i].Options
		opts.Context = ctx
		if err := ds.readActivityGroup(opts, items, group, kept, update); err != nil {
			return nil, err
		}
	}
	return kept, nil
}

func (ds *DetailSyncer) readActivityGroup(opts github.Options, items []github.PRListItem, group []int, kept []bool, update func(int, github.Options, *github.PRActivity) bool) error {
	prs := make([]github.PRListItem, len(group))
	for i, index := range group {
		prs[i] = items[index]
	}
	activities, rate, err := github.FetchPRActivities(opts, prs)
	defer ds.srv.NoteRateLimits(opts, rate)
	if errors.Is(err, github.ErrPRUnavailable) {
		return nil
	}
	if err != nil {
		if limit.PriorityOf(opts.Context) != limit.Scheduled || github.RetryAt(err).IsZero() {
			return err
		}
		// Store the absolute deadline on each affected row. Clicky's batch
		// delay is relative to the start of the entire scan.
		for _, index := range group {
			kept[index] = update(index, opts, &github.PRActivity{Error: err})
		}
		return nil
	}
	var workers errgroup.Group
	workers.SetLimit(3)
	for i, snapshot := range activities {
		if snapshot == nil {
			continue
		}
		index := group[i]
		workers.Go(func() error {
			options := opts
			options.Repo = prs[i].Repo
			kept[index] = update(index, options, snapshot)
			return opts.Context.Err()
		})
	}
	return workers.Wait()
}

func refreshProblem(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (ds *DetailSyncer) refreshRow(opts github.Options, row *PRDetailRow, activity *github.PRActivity) error {
	current, previous := activity.PR, row.Detail.PR
	if !row.Complete || row.Refresh || !ds.srv.prDetailScopeMatches(*row, opts) || previous == nil || previous.HeadRefOID != current.HeadRefOID || previous.BaseRefName != current.BaseRefName || prBaseChanged(previous, current) || current.UpdatedAt.After(previous.UpdatedAt) {
		detail := ds.srv.fetchFullPRDetail(opts, row.Number, prDetailFetch{})
		if detail.Error != "" {
			if detail.sourceError != nil {
				return fmt.Errorf("refresh %s: %w", prKey(row.PRListItem), detail.sourceError)
			}
			return fmt.Errorf("refresh %s: %s", prKey(row.PRListItem), detail.Error)
		}
		if err := invalidateChangedPRPatches(opts, row.Number, row.HeadSHA, previous, detail.PR); err != nil {
			return err
		}
		row.Detail, row.Complete = detail, true
		row.InstallationID = opts.InstallationID()
		current = row.Detail.PR
	} else {
		row.Detail = refreshPRRuns(opts, row.Detail, current)
	}
	row.Refresh = false
	projectActivity(&row.PRListItem, current, activity.Checks)
	return nil
}

func refreshPRRuns(opts github.Options, detail prDetail, current *model.PRInfo) prDetail {
	previous := *detail.PR
	before, after := runChecks(previous.StatusCheckRollup), runChecks(current.StatusCheckRollup)
	previous.Title, previous.State, previous.IsDraft = current.Title, current.State, current.IsDraft
	previous.Mergeable, previous.MergeState, previous.ReviewDecision = current.Mergeable, current.MergeState, current.ReviewDecision
	previous.UpdatedAt, previous.StatusCheckRollup = current.UpdatedAt, current.StatusCheckRollup
	loadMergeRules(opts, &previous)
	detail.PR = &previous
	var fetch []int64
	runs := map[int64]*model.WorkflowRun{}
	ids := headRunIDs(current)
	for _, id := range ids {
		if run := detail.Runs[id]; workflowComplete(run) && reflect.DeepEqual(before[id], after[id]) {
			runs[id] = run
		} else {
			fetch = append(fetch, id)
		}
	}
	next, retryAt, err := fetchHeadRuns(opts, fetch, github.RunLogOptions{Checks: current.StatusCheckRollup})
	detail.RunsError, detail.RunsRetryAt = "", retryAt
	if err != nil {
		detail.RunsError = err.Error()
		for _, id := range fetch {
			if next[id] == nil && detail.Runs[id] != nil {
				runs[id] = detail.Runs[id]
			}
		}
	}
	for id, run := range next {
		runs[id] = run
	}
	detail.Runs = runs
	if len(detail.GavelResults) > 0 {
		detail.GavelResults = slices.Clone(detail.GavelResults)
		for i, result := range detail.GavelResults {
			if outdated := !slices.Contains(ids, result.RunID); outdated != result.Outdated {
				updated := *result
				updated.Outdated = outdated
				detail.GavelResults[i] = &updated
			}
		}
	}
	return detail
}

func runChecks(checks model.StatusChecks) map[int64]model.StatusChecks {
	byRun := map[int64]model.StatusChecks{}
	for _, check := range checks {
		if id, err := github.ExtractRunID(check.DetailsURL); err == nil {
			byRun[id] = append(byRun[id], check)
		}
	}
	return byRun
}

func activeWorkflowIDs(runs map[int64]*model.WorkflowRun) []int64 {
	var ids []int64
	for id, run := range runs {
		if !workflowComplete(run) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func workflowComplete(run *model.WorkflowRun) bool {
	if run == nil || !strings.EqualFold(run.Status, "completed") || run.Stale != "" {
		return false
	}
	for _, job := range run.Jobs {
		if !strings.EqualFold(job.Status, "completed") {
			return false
		}
	}
	return true
}
