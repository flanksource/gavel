package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/tenant"
)

// maxRunFetches bounds how many of a PR's workflow runs are fetched at once.
const maxRunFetches = 8

type prDetail struct {
	PR   *model.PRInfo                `json:"pr,omitempty"`
	Runs map[int64]*model.WorkflowRun `json:"runs,omitempty"`
	// RunsError says which workflow runs could not be loaded; Runs holds the rest.
	RunsRetryAt time.Time         `json:"runsRetryAt,omitzero"`
	RunsError   string            `json:"runsError,omitempty"`
	Comments    []model.PRComment `json:"comments,omitempty"`
	// GavelResults holds linked summaries followed by unlinked head uploads.
	GavelResults        []*GavelResultsSummary `json:"gavelResults,omitempty"`
	Error               string                 `json:"error,omitempty"`
	artifactsIncomplete bool
	sourceError         error
}

// problem says what GitHub could not confirm about the detail, or "".
func (d prDetail) problem() string {
	if d.Error != "" {
		return d.Error
	}
	if d.RunsError != "" {
		return d.RunsError
	}
	for id, run := range d.Runs {
		if run.Stale != "" {
			return fmt.Sprintf("workflow run %d is an earlier copy: %s", id, run.Stale)
		}
	}
	return ""
}

// prDetailFetch configures one fetch of a PR's detail.
type prDetailFetch struct {
	// Revalidate asks GitHub even for workflow runs cached as completed.
	Revalidate bool
	// Emit receives each section as it arrives; nil fetches silently.
	Emit detailEmitter
}

type detailEmitter func(event string, data any)

// prFrame builds the SSE `pr` payload. Comments are normalized to a non-nil
// slice: a PR with no actionable comments would otherwise marshal as
// `"comments":null`, which the UI rejects as a malformed frame.
func prFrame(pr *model.PRInfo, comments []model.PRComment) map[string]any {
	if comments == nil {
		comments = []model.PRComment{}
	}
	return map[string]any{"pr": pr, "comments": comments}
}

// emitRuns and emitGavel always send their section, empty ones included: the UI
// keeps what it last received, so a skipped frame would pin an older commit's.
func (emit detailEmitter) emitRuns(runs map[int64]*model.WorkflowRun, problem string) {
	if runs == nil {
		runs = map[int64]*model.WorkflowRun{}
	}
	emit("runs", map[string]any{"runs": runs, "error": problem})
}

func (emit detailEmitter) emitGavel(results []*GavelResultsSummary) {
	if results == nil {
		results = []*GavelResultsSummary{}
	}
	emit("gavel", map[string]any{"gavelResults": results})
}

func (s *Server) prDetailReader(ctx context.Context, repo string, number int) (func(prDetailFetch) prDetail, error) {
	if listed, ok := s.connectionPR(repo, number); ok {
		if tenant.Current(ctx).OrgID != s.orgID() {
			return nil, collection.ErrNotFound
		}
		if err := tenant.CheckMembership(ctx); err != nil {
			return nil, err
		}
		return func(fetch prDetailFetch) prDetail {
			detail := s.fetchConnectionPRDetail(ctx, listed)
			fetch.Emit.detail(detail)
			return detail
		}, nil
	}
	opts, err := s.authorizedPRDetailOptions(ctx, repo)
	if err != nil {
		return nil, err
	}
	return func(fetch prDetailFetch) prDetail {
		return s.readPRDetail(opts, number, fetch)
	}, nil
}

// handleDetail streams a PR's detail over SSE so the UI can render sections as
// they arrive. The cached detail is sent first; it is followed by a fetch from
// GitHub when it is stale. refresh=1 skips it, asks GitHub for everything, and
// re-polls the list so the PR row's status follows.
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	repo := r.URL.Query().Get("repo")
	numStr := r.URL.Query().Get("number")
	if repo == "" || numStr == "" {
		http.Error(w, `{"error":"repo and number params required"}`, http.StatusBadRequest)
		return
	}
	prNumber, err := strconv.Atoi(numStr)
	if err != nil || prNumber <= 0 {
		http.Error(w, `{"error":"invalid number"}`, http.StatusBadRequest)
		return
	}
	read, err := s.prDetailReader(r.Context(), repo, prNumber)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("pull request not found"))
		return
	}
	refresh := r.URL.Query().Get("refresh") == "1"
	if refresh {
		s.requestPoll()
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		// Fallback: non-streaming response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(read(prDetailFetch{Revalidate: refresh})) //nolint:errcheck
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	emit := detailEmitter(func(event string, data any) {
		b, err := json.Marshal(data)
		if err != nil {
			logger.Errorf("marshal PR detail %s frame: %v", event, err)
			return
		}
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		flusher.Flush()
	})
	defer emit("done", nil)
	if s.listings != nil && s.listings.PRDetails != nil {
		cursor, err := registry.ChangeCursor(r.Context(), s.listings.PRDetails.ChangesFor)
		if err != nil {
			logger.Warnf("resolve PR detail cursor: %v", err)
		} else if cursor != "" {
			emit("cursor", cursor)
		}
	}

	detail := read(prDetailFetch{Revalidate: refresh, Emit: emit})
	if detail.Error != "" {
		emit("error", map[string]string{"error": detail.Error})
	}
}

func (s *Server) readPRDetail(opts github.Options, number int, fetch prDetailFetch) prDetail {
	if s.hosted && opts.InstallationID() == 0 {
		return s.fetchPRDetailWithOptions(opts, number, fetch)
	}
	if s.listings != nil && s.listings.PRDetails != nil {
		key := s.prDetailKey(opts.Repo, number)
		if err := s.listings.PRDetails.Prewarm(opts.Context, key.Scope); err != nil {
			return prDetail{Error: err.Error()}
		}
		detail := s.readPRDetailListing(opts, number, fetch)
		if detail.Error == "" {
			if err := s.touchPRDetail(opts.Context, key); err != nil {
				detail.Error = fmt.Sprintf("touch PR detail %s: %v", key.ID, err)
			}
		}
		return detail
	}
	repo, emit := opts.Repo, fetch.Emit
	if !fetch.Revalidate && s.detailCache != nil {
		if entry, ok := s.detailCache.Get(SyncStatusKey(repo, number)); ok {
			emit.detail(entry.Detail)
			if entry.Detail.problem() == "" && s.detailCurrent(repo, number, entry.Detail.PR) {
				return entry.Detail
			}
		}
	}
	return s.loadPRDetail(opts, number, fetch)
}

func (emit detailEmitter) detail(detail prDetail) {
	if emit != nil && detail.PR != nil {
		emit("pr", prFrame(detail.PR, detail.Comments))
		emit.emitRuns(detail.Runs, detail.RunsError)
		emit.emitGavel(detail.GavelResults)
	}
}

func (s *Server) readPRDetailListing(opts github.Options, number int, fetch prDetailFetch) prDetail {
	ctx, repo := opts.Context, opts.Repo
	listing := s.listings.PRDetails
	key := s.prDetailKey(repo, number)
	access := listing.Access(collection.ResourceOptions[PRDetailRow]{Scopes: listcache.OrgScopes})
	_, hot := listing.PeekL0(key)
	row, found, err := listing.Lookup(ctx, key)
	if err != nil {
		return prDetail{Error: err.Error()}
	}
	if found && !fetch.Revalidate && s.prDetailScopeMatches(row, opts) && row.Complete && row.Detail.PR != nil && row.HeadSHA == row.Detail.PR.HeadRefOID {
		fetch.Emit.detail(row.Detail)
		if hot && !row.Refresh && row.RefreshError == "" && row.Detail.problem() == "" && s.detailCurrent(repo, number, row.Detail.PR) {
			return row.Detail
		}
	}
	progress := &prDetailProgress{emit: fetch.Emit, revalidate: fetch.Revalidate}
	ctx = context.WithValue(ctx, prDetailProgressKey{}, progress)
	var ticket uint64
	if s.detailCache != nil {
		ticket = s.detailCache.Begin()
	}
	if fetch.Revalidate || found {
		err = access.Refresh(ctx, key)
		if err == nil {
			row, found, err = listing.Lookup(ctx, key)
			if err == nil && !found {
				err = collection.ErrNotFound
			}
		}
	} else {
		row, err = access.Get(ctx, key)
	}
	if err == nil && !s.prDetailScopeMatches(row, opts) {
		err = collection.ErrNotFound
	}
	if err == nil && (!row.Complete || row.Detail.PR == nil) {
		err = fmt.Errorf("pull request detail %s changed while loading", key.ID)
	}
	if err != nil {
		detail := prDetail{Error: err.Error()}
		s.recordPRDetailResult(ctx, key, ticket, detail)
		return detail
	}
	if !reflect.DeepEqual(progress.detail, row.Detail) {
		fetch.Emit.detail(row.Detail)
	}
	s.recordPRDetailResult(ctx, key, ticket, row.Detail)
	return row.Detail
}

func (s *Server) recordPRDetailResult(ctx context.Context, key collection.Key, ticket uint64, detail prDetail) {
	if ctx.Err() != nil || s.detailCache != nil && !s.detailCache.Put(key.ID, ticket, detail) {
		return
	}
	if detail.PR != nil {
		repo, number, err := splitPRKey(key.ID)
		if err != nil {
			logger.Warnf("project pull request detail: %v", err)
			return
		}
		s.setGavelSummary(repo, number, aggregateGavelSummaries(detail.GavelResults))
		if err := s.projectPRDetailSummary(ctx, key, detail); err != nil {
			logger.Warnf("project pull request details for %s: %v", key.ID, err)
		}
	}
	s.notify()
}

// loadPRDetail fetches a PR's detail and caches it, unless a fetch that started
// later already did or ctx was cancelled.
func (s *Server) loadPRDetail(opts github.Options, number int, fetch prDetailFetch) prDetail {
	if s.detailCache == nil {
		return s.fetchPRDetailWithOptions(opts, number, fetch)
	}
	key := SyncStatusKey(opts.Repo, number)
	ticket := s.detailCache.Begin()
	detail := s.fetchFullPRDetail(opts, number, fetch)
	if opts.Context.Err() != nil || !s.detailCache.Put(key, ticket, detail) {
		return detail
	}
	if detail.Error == "" {
		s.setGavelSummary(opts.Repo, number, aggregateGavelSummaries(detail.GavelResults))
	}
	s.notify()
	return detail
}

// fetchFullPRDetail shares an ordinary first-view fetch with the refresh
// scheduler. Manual refreshes retain their own revalidation and stream.
func (s *Server) fetchFullPRDetail(opts github.Options, number int, fetch prDetailFetch) prDetail {
	if fetch.Revalidate || s.detailCache == nil {
		return s.fetchPRDetailWithOptions(opts, number, fetch)
	}
	leader := false
	value, _, _ := s.detailCache.loads.Do(SyncStatusKey(opts.Repo, number), func() (any, error) {
		leader = true
		return s.fetchPRDetailWithOptions(opts, number, fetch), nil
	})
	detail := value.(prDetail)
	if !leader && fetch.Emit != nil && detail.PR != nil && opts.Context.Err() == nil {
		fetch.Emit("pr", prFrame(detail.PR, detail.Comments))
		fetch.Emit.emitRuns(detail.Runs, detail.RunsError)
		fetch.Emit.emitGavel(detail.GavelResults)
	}
	return detail
}

// fetchPRDetailWithOptions loads full PR metadata, workflow runs, and comments from
// GitHub. Returns a prDetail with Error set on failure rather than an error
// value so callers (handleDetail, export) can embed it directly.
func (s *Server) fetchPRDetailWithOptions(opts github.Options, number int, fetch prDetailFetch) prDetail {
	emit := fetch.Emit
	if emit == nil {
		emit = func(string, any) {}
	}
	ctx, repo := opts.Context, opts.Repo

	pr, err := github.FetchPRWithRequirements(opts, number)
	if err != nil {
		if ctx.Err() == nil {
			logger.Warnf("failed to fetch PR %s#%d: %v", repo, number, err)
		}
		return prDetail{Error: err.Error(), sourceError: err}
	}
	loadMergeRules(opts, pr)
	detail := prDetail{PR: pr, Comments: prwatch.MergeAndFilter(pr.Comments, pr.ReviewThreads)}
	emit("pr", prFrame(pr, detail.Comments))

	// Scan all comments (including general issue comments, not just review
	// threads) for gavel sticky comments — one per matrix shard — and the head
	// runs for artifacts uploaded without one.
	artifacts := github.FindGavelArtifacts(slices.Concat(pr.Comments, pr.ReviewThreads))
	runIDs := headRunIDs(pr)
	var uploaded []github.GavelArtifact
	gavelDone := make(chan struct{})
	go func() {
		defer close(gavelDone)
		var listing sync.WaitGroup
		listing.Go(func() {
			var err error
			uploaded, err = listUploadedGavelArtifacts(opts, runIDs)
			detail.artifactsIncomplete = err != nil
		})
		detail.GavelResults = fetchGavelArtifacts(opts, artifacts)
		listing.Wait()
	}()

	runs, retryAt, err := fetchHeadRuns(opts, runIDs, github.RunLogOptions{Checks: pr.StatusCheckRollup, Revalidate: fetch.Revalidate})
	if err != nil {
		if ctx.Err() == nil {
			logger.Warnf("PR %s#%d: %v", repo, number, err)
		}
		detail.RunsError = err.Error()
	}
	detail.Runs, detail.RunsRetryAt = runs, retryAt
	emit.emitRuns(detail.Runs, detail.RunsError)

	<-gavelDone
	chosen := prwatch.SelectArtifacts(pr.HeadRefOID, runs, artifacts, uploaded)
	detail.GavelResults = append(detail.GavelResults, fetchGavelArtifacts(opts, unlinkedGavelArtifacts(artifacts, chosen, runs))...)
	for _, summary := range detail.GavelResults {
		summary.Outdated = !slices.Contains(runIDs, summary.RunID) || !slices.ContainsFunc(chosen, func(a github.GavelArtifact) bool { return a.ArtifactID == summary.ArtifactID })
		if !summary.Outdated && summary.Error != "" {
			detail.artifactsIncomplete = true
		}
	}
	emit.emitGavel(detail.GavelResults)
	return detail
}

func loadMergeRules(opts github.Options, pr *model.PRInfo) {
	pr.MergeRules, pr.MergeRulesError = nil, ""
	if pr.State != "OPEN" {
		return
	}
	rules, err := github.FetchBranchRules(opts, pr.BaseRefName)
	if err != nil {
		pr.MergeRulesError = err.Error()
		return
	}
	pr.MergeRules = rules
}

// headRunIDs lists the workflow runs behind the checks of the PR's head commit.
func headRunIDs(pr *model.PRInfo) []int64 {
	var ids []int64
	for _, check := range pr.StatusCheckRollup {
		if id, err := github.ExtractRunID(check.DetailsURL); err == nil && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// fetchHeadRuns keeps stale snapshots usable and reports the latest retry
// deadline across both stale and failed reads.
func fetchHeadRuns(opts github.Options, ids []int64, logOpts github.RunLogOptions) (map[int64]*model.WorkflowRun, time.Time, error) {
	fetched := make([]*model.WorkflowRun, len(ids))
	errs := make([]error, len(ids))
	slots := make(chan struct{}, maxRunFetches)
	var fetches sync.WaitGroup
	for i, id := range ids {
		fetches.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			run, err := github.FetchRunJobs(opts, id, logOpts)
			if err != nil {
				errs[i] = fmt.Errorf("load workflow run %d: %w", id, err)
				return
			}
			fetched[i] = run
		})
	}
	fetches.Wait()
	runs := make(map[int64]*model.WorkflowRun, len(ids))
	var retryAt time.Time
	for i, run := range fetched {
		until := github.RetryAt(errs[i])
		if run != nil {
			runs[ids[i]] = run
			until = run.RetryAt
		}
		if until.After(retryAt) {
			retryAt = until
		}
	}
	return runs, retryAt, errors.Join(errs...)
}

// populatePRDetail fills a PRViewNode's detail fields using the same fetch
// logic that powers /api/prs/detail. Returns a non-nil error only when the
// PR metadata fetch itself fails (in which case the node is left unchanged).
func (s *Server) populatePRDetail(ctx context.Context, node *PRViewNode) error {
	read, err := s.prDetailReader(ctx, node.Repo, node.Number)
	if err != nil {
		return err
	}
	detail := read(prDetailFetch{})
	if detail.Error != "" {
		return fmt.Errorf("%s", detail.Error)
	}
	node.PR = detail.PR
	node.Runs = detail.Runs
	node.Comments = detail.Comments
	node.GavelResults = detail.GavelResults
	node.Detail = detail.RunsError
	return nil
}

func (s *Server) detailCurrent(repo string, number int, detail *model.PRInfo) bool {
	pr, known := s.discoveredPR(repo, number)
	return !known || !pr.UpdatedAt.After(detail.UpdatedAt) && (pr.HeadSHA == "" || pr.HeadSHA == detail.HeadRefOID)
}
