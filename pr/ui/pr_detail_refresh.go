package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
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
		if row.UpdatedAt.Before(now.Add(-PRWatchWindow)) || !row.active() {
			skipped = append(skipped, row)
			continue
		}
		rows, items = append(rows, row), append(items, row.PRListItem)
	}
	kept, err := ds.readActivities(ctx, items, func(i int, opts github.Options, snapshot *github.PRActivity) {
		err := snapshot.Error
		if err == nil {
			err = ds.refreshSummary(opts, &rows[i], snapshot)
		}
		rows[i].RefreshError = refreshProblem(err)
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

func (ds *DetailSyncer) refreshSummary(opts github.Options, row *PRRow, activity *github.PRActivity) error {
	key := listcache.Key(row.Org, prKey(row.PRListItem))
	if row.HeadSHA != activity.PR.HeadRefOID {
		row.ActiveRuns = nil
	}
	projectActivity(&row.PRListItem, activity.PR, activity.Checks)
	row.Refresh = false
	if details := ds.srv.listings.PRDetails; details != nil {
		if previous, hot := details.PeekL0(key); hot {
			return ds.refreshHotDetail(opts, row, key, previous, activity)
		}
	}
	if len(row.ActiveRuns) == 0 {
		return nil
	}
	runs, err := fetchHeadRuns(opts, row.ActiveRuns, github.RunLogOptions{Checks: activity.PR.StatusCheckRollup})
	row.ActiveRuns = slices.DeleteFunc(slices.Clone(row.ActiveRuns), func(id int64) bool { return workflowComplete(runs[id]) })
	return err
}

func (ds *DetailSyncer) refreshHotDetail(opts github.Options, row *PRRow, key collection.Key, previous PRDetailRow, activity *github.PRActivity) error {
	next := previous
	next.Opened = false
	if err := ds.refreshRow(opts, &next, activity); err != nil {
		return err
	}
	next.RefreshError = ""
	row.ActiveRuns = activeWorkflowIDs(next.Detail.Runs)
	if next.Detail.PR.HeadRefOID != row.HeadSHA || next.Detail.PR.UpdatedAt.After(row.UpdatedAt) {
		projectActivity(&row.PRListItem, next.Detail.PR, activity.Checks)
	}
	written, err := json.Marshal(next)
	if err != nil {
		return err
	}
	expected, err := json.Marshal(previous)
	if err != nil {
		return err
	}
	if bytes.Equal(written, expected) {
		return nil
	}
	_, err = ds.srv.listings.PRDetails.Update(opts.Context, key, func(current *PRDetailRow) error {
		stored, err := json.Marshal(current)
		if err != nil {
			return err
		}
		if !bytes.Equal(stored, expected) {
			return errPRDetailUnchanged
		}
		*current = next
		return nil
	})
	if errors.Is(err, errPRDetailUnchanged) || errors.Is(err, collection.ErrNotFound) {
		return nil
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
			row, err := listing.Get(ctx, key)
			if err == nil {
				skipped = append(skipped, row)
			} else if !errors.Is(err, collection.ErrNotFound) {
				return nil, err
			}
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
	kept, err := ds.readActivities(ctx, items, func(i int, options github.Options, snapshot *github.PRActivity) {
		err := snapshot.Error
		if err == nil {
			err = ds.refreshRow(options, &rows[i], snapshot)
		}
		rows[i].RefreshError = refreshProblem(err)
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

func (ds *DetailSyncer) readActivities(ctx context.Context, items []github.PRListItem, update func(int, github.Options, *github.PRActivity)) ([]bool, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if delay := ds.deferredFor(); delay > 0 {
		return nil, &collection.RefreshDeferred{After: delay}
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

func (ds *DetailSyncer) readActivityGroup(opts github.Options, items []github.PRListItem, group []int, kept []bool, update func(int, github.Options, *github.PRActivity)) error {
	prs := make([]github.PRListItem, len(group))
	for i, index := range group {
		prs[i] = items[index]
	}
	activities, limit, err := github.FetchPRActivities(opts, prs)
	ds.srv.SetRateLimit(limit)
	if err != nil {
		return err
	}
	var workers errgroup.Group
	workers.SetLimit(3)
	for i, snapshot := range activities {
		if snapshot == nil {
			continue
		}
		index := group[i]
		kept[index] = true
		workers.Go(func() error {
			options := opts
			options.Repo = prs[i].Repo
			update(index, options, snapshot)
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
	if !row.Complete || row.Refresh || previous == nil || previous.HeadRefOID != current.HeadRefOID || current.UpdatedAt.After(previous.UpdatedAt) {
		detail := ds.srv.fetchFullPRDetail(opts, row.Number, prDetailFetch{})
		if detail.Error != "" {
			return fmt.Errorf("refresh %s: %s", prKey(row.PRListItem), detail.Error)
		}
		row.Detail, row.Complete = detail, true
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
	next, err := fetchHeadRuns(opts, fetch, github.RunLogOptions{Checks: current.StatusCheckRollup})
	detail.RunsError = ""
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
