package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/todos/types"
)

// prActionRequest is the body of an approve or update-branch request: repo and number name the PR
// the action goes to through its provider, and the cached detail to invalidate once it lands.
type prActionRequest struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	// Approve-only field.
	Body string `json:"body,omitempty"`
	// Update-branch only: the head the UI saw, so GitHub refuses a moved branch.
	HeadSHA string `json:"headSha,omitempty"`
	// Draft only: true converts to a draft, false marks ready for review; nil is refused.
	Draft *bool `json:"draft,omitempty"`
}

// decodePRAction decodes and validates the fields shared by every PR action
// endpoint. It writes the error response itself and returns ok=false when the
// request is malformed, so callers can `if !ok { return }`.
func decodePRAction(w http.ResponseWriter, r *http.Request) (prActionRequest, bool) {
	var body prActionRequest
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return body, false
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return body, false
	}
	if strings.TrimSpace(body.Repo) == "" || body.Number <= 0 {
		http.Error(w, `{"error":"repo and a positive number are required"}`, http.StatusBadRequest)
		return body, false
	}
	return body, true
}

// errPRRepoNotFound refuses a PR action on a repository the caller's organization isn't granted.
var errPRRepoNotFound = errors.New("pull request repository not found")

// repoPRClient is the provider client of a GitHub repository the caller may act on, with the
// credentials that grant it: the host's, or the hosted organization's installation or git
// connection. A repository outside the organization's is errPRRepoNotFound.
func (s *Server) repoPRClient(ctx context.Context, repo string) (provider.Client, error) {
	opts, err := s.authorizedPRDetailOptions(ctx, repo)
	if err != nil {
		logger.Warnf("PR action on %s refused: %v", repo, err)
		return nil, errPRRepoNotFound
	}
	return provider.Resolve(provider.Options{Repo: repo, WorkDir: opts.WorkDir, Token: opts.Token,
		TokenSource: opts.TokenSource, Cache: opts.Cache, Context: ctx})
}

// prActionErrorStatus is the status a failed PR action answers with: 404 when it was refused before
// reaching the provider, else 502.
func prActionErrorStatus(err error) int {
	if errors.Is(err, errPRRepoNotFound) {
		return http.StatusNotFound
	}
	return http.StatusBadGateway
}

// afterPRAction revalidates mutable PR data and requests discovery to reconcile membership.
func (s *Server) afterPRAction(ctx context.Context, repo string, number int) {
	if repo != "" && number > 0 {
		if s.detailCache != nil {
			s.detailCache.Invalidate(SyncStatusKey(repo, number))
		}
		s.invalidateSharedPRDetail(repo, number)
		if opts, err := s.authorizedPRDetailOptions(ctx, repo); err == nil {
			if err := github.InvalidatePRFilePatches(opts, number); err != nil {
				logger.Warnf("invalidate file patches for %s#%d: %v", repo, number, err)
			}
			if s.listings != nil && s.listings.PRDetails != nil {
				if detail := s.readPRDetail(opts, number, prDetailFetch{Revalidate: true}); detail.Error != "" {
					logger.Warnf("refresh pull request %s#%d after action: %s", repo, number, detail.Error)
				}
			}
		}
	}
	s.requestPoll()
}

// requestPoll asks the poller for a full list fetch; one already requested
// covers this request too.
func (s *Server) requestPoll() {
	select {
	case s.refreshCh <- struct{}{}:
	default:
	}
}

type prMergePayload struct {
	URL string `json:"url"`
	model.MergeInput
}

// prMergeRefusal is the body of a merge the host refused: nothing was merged.
// RebaseNotAllowed tells the UI to offer squash, a merge commit, or the AI
// rebase (Rebase, or RebaseBlocked saying why it cannot run) instead.
type prMergeRefusal struct {
	Error            string           `json:"error"`
	Detail           string           `json:"detail,omitempty"`
	RebaseNotAllowed bool             `json:"rebaseNotAllowed,omitempty"`
	Rebase           *prRebaseRequest `json:"rebase,omitempty"`
	RebaseBlocked    string           `json:"rebaseBlocked,omitempty"`
}

// handlePRMerge completes a linked hosted PR using its native merge strategy.
func (s *Server) handlePRMerge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	var body prMergePayload
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	if listed, ok := s.connectionPRAt(body.URL); ok {
		s.mergeConnectionPR(w, r, listed, body.MergeInput)
		return
	}
	link, err := types.PRFromURL(body.URL)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	repo, err := linkedPRRepository(link.URL)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	if _, err := github.MergeMethodFor(body.Method); err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	client, number, err := s.linkedPRClient(r.Context(), link.URL)
	if err == nil {
		err = client.MergePR(r.Context(), number, body.MergeInput)
	}
	var rejected *github.GraphQLError
	refusal, status := prMergeRefusal{}, 0
	switch {
	case errors.Is(err, github.ErrRebaseNotAllowed):
		refusal.Error = "GitHub can't rebase this branch onto its base: its commits don't replay cleanly (the branch holds a merge commit or a commit conflicts). Squash it, create a merge commit, or rebase it with AI instead."
		refusal.RebaseNotAllowed, status = true, http.StatusConflict
		rebase, blocked := s.prRebaseRequest(r.Context(), repo, number)
		if blocked != nil {
			logger.Warnf("merge PR %s#%d: AI rebase unavailable: %v", repo, number, blocked)
			refusal.RebaseBlocked = blocked.Error()
		}
		refusal.Rebase = rebase
	case errors.As(err, &rejected):
		refusal.Error, status = "GitHub refused the merge: "+strings.Join(rejected.Messages, "; "), http.StatusUnprocessableEntity
	case err != nil:
		writeJSONError(w, http.StatusBadGateway, err)
		return
	}
	if status != 0 {
		refusal.Detail = err.Error()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(refusal) //nolint:errcheck
		return
	}
	s.finishPRMerge(w, r, link.URL, repo, number, body.Auto)
}

// handlePRApprove submits an APPROVE review on the PR with an optional comment.
func (s *Server) handlePRApprove(w http.ResponseWriter, r *http.Request) {
	body, ok := decodePRAction(w, r)
	if !ok {
		return
	}
	if listed, ok := s.connectionPR(body.Repo, body.Number); ok {
		s.approveConnectionPR(w, r, listed, body.Body)
		return
	}
	client, err := s.repoPRClient(r.Context(), body.Repo)
	if err == nil {
		err = client.ApprovePR(r.Context(), body.Number, body.Body)
	}
	if err != nil {
		logger.Warnf("approve PR %s#%d: %v", body.Repo, body.Number, err)
		writeJSONError(w, prActionErrorStatus(err), err)
		return
	}

	s.afterPRAction(r.Context(), body.Repo, body.Number)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

// handlePRDraft converts a GitHub PR to a draft or marks it ready for review.
func (s *Server) handlePRDraft(w http.ResponseWriter, r *http.Request) {
	body, ok := decodePRAction(w, r)
	if !ok {
		return
	}
	if body.Draft == nil {
		writeJSONError(w, http.StatusBadRequest, errors.New("draft is required: true or false"))
		return
	}
	if listed, ok := s.connectionPR(body.Repo, body.Number); ok {
		writeJSONError(w, http.StatusUnprocessableEntity, fmt.Errorf("the draft state of %s pull requests can't be changed from the dashboard", listed.Provider))
		return
	}
	client, err := s.repoPRClient(r.Context(), body.Repo)
	if err == nil {
		err = client.SetDraft(r.Context(), body.Number, *body.Draft)
	}
	if err != nil {
		logger.Warnf("set PR %s#%d draft=%t: %v", body.Repo, body.Number, *body.Draft, err)
		status := prActionErrorStatus(err)
		var rejected *github.GraphQLError
		if errors.As(err, &rejected) {
			status = http.StatusUnprocessableEntity
		}
		writeJSONError(w, status, err)
		return
	}

	s.afterPRAction(r.Context(), body.Repo, body.Number)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

// handlePRDraft converts a GitHub PR to a draft or marks it ready for review.
func (s *Server) handlePRDraft(w http.ResponseWriter, r *http.Request) {
	body, ok := decodePRAction(w, r)
	if !ok {
		return
	}
	if body.Draft == nil {
		writeJSONError(w, http.StatusBadRequest, errors.New("draft is required: true or false"))
		return
	}
	if listed, ok := s.connectionPR(body.Repo, body.Number); ok {
		writeJSONError(w, http.StatusUnprocessableEntity, fmt.Errorf("the draft state of %s pull requests can't be changed from the dashboard", listed.Provider))
		return
	}
	client, err := s.repoPRClient(r.Context(), body.Repo)
	if err == nil {
		err = client.SetDraft(r.Context(), body.Number, *body.Draft)
	}
	if err != nil {
		logger.Warnf("set PR %s#%d draft=%t: %v", body.Repo, body.Number, *body.Draft, err)
		status := http.StatusBadGateway
		var rejected *github.GraphQLError
		if errors.As(err, &rejected) {
			status = http.StatusUnprocessableEntity
		}
		writeJSONError(w, status, err)
		return
	}

	s.afterPRAction(r.Context(), body.Repo, body.Number)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

// prRebaseRequest is what the AI rebase (prompts/library/pr-rebase.prompt)
// needs to rebase a PR the update-branch refused: the local checkout it works
// in, the remote it force-pushes to, and the exact head and base commits —
// fetched into the checkout here, so the prompt's worktree can start from them.
type prRebaseRequest struct {
	Repo    string `json:"repo"`
	Remote  string `json:"remote"`
	Number  int    `json:"number"`
	URL     string `json:"url"`
	Branch  string `json:"branch"`
	Base    string `json:"base"`
	BaseSHA string `json:"baseSha"`
	Head    string `json:"head"`
}

// prUpdateConflict is the 409 body of an update-branch refused over conflicts.
// Rebase is set when the AI rebase can run; otherwise RebaseBlocked says why.
type prUpdateConflict struct {
	Error         string           `json:"error"`
	Conflict      bool             `json:"conflict"`
	Rebase        *prRebaseRequest `json:"rebase,omitempty"`
	RebaseBlocked string           `json:"rebaseBlocked,omitempty"`
}

// handlePRUpdateBranch rebases the PR's head branch onto its base — GitHub's
// "Update with rebase". A refusal over conflicts answers 409 with what the AI
// rebase needs, so the UI can offer it instead of a dead end.
func (s *Server) handlePRUpdateBranch(w http.ResponseWriter, r *http.Request) {
	body, ok := decodePRAction(w, r)
	if !ok {
		return
	}
	client, err := s.repoPRClient(r.Context(), body.Repo)
	if err == nil {
		err = client.UpdateBranch(r.Context(), body.Number, body.HeadSHA)
	}
	w.Header().Set("Content-Type", "application/json")
	switch {
	case errors.Is(err, github.ErrUpdateBranchConflict):
		conflict := prUpdateConflict{Error: err.Error(), Conflict: true}
		rebase, blocked := s.prRebaseRequest(r.Context(), body.Repo, body.Number)
		if blocked != nil {
			logger.Warnf("update branch PR %s#%d: AI rebase unavailable: %v", body.Repo, body.Number, blocked)
			conflict.RebaseBlocked = blocked.Error()
		}
		conflict.Rebase = rebase
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(conflict) //nolint:errcheck
	case err != nil:
		logger.Warnf("update branch PR %s#%d: %v", body.Repo, body.Number, err)
		writeJSONError(w, prActionErrorStatus(err), err)
	default:
		s.afterPRAction(r.Context(), body.Repo, body.Number)
		fmt.Fprint(w, `{"status":"ok"}`)
	}
}

// prRebaseRequest resolves the local checkout of repo from the project catalog
// and fetches the PR's head and base into it. The rebase force-pushes the head
// branch, so a PR from a fork — whose branch is not on the checkout's remote —
// is refused rather than pushed somewhere else.
func (s *Server) prRebaseRequest(ctx context.Context, repo string, number int) (*prRebaseRequest, error) {
	ps, err := visibleProjects(ctx, s)
	if err != nil {
		return nil, err
	}
	project, ok := projects.ForRepo(ps, repo)
	if !ok {
		return nil, fmt.Errorf("no project has a local checkout of %s; add one to rebase it with AI", repo)
	}
	opts := s.ghOpts
	opts.Repo, opts.WorkDir = repo, project.Dir
	pr, err := github.FetchPR(opts, number)
	if err != nil {
		return nil, err
	}
	if pr.HeadRepositoryURL != "" && !strings.HasSuffix(strings.ToLower(pr.HeadRepositoryURL), "/"+strings.ToLower(repo)) {
		return nil, fmt.Errorf("the head branch lives in %s, not %s; rebase it from a checkout of the fork", pr.HeadRepositoryURL, repo)
	}
	remote, err := github.RepoRemote(opts)
	if err != nil {
		return nil, err
	}
	if err := github.EnsurePRCommits(opts, pr); err != nil {
		return nil, err
	}
	return &prRebaseRequest{
		Repo: project.Dir, Remote: remote, Number: pr.Number, URL: pr.URL,
		Branch: pr.HeadRefName, Base: pr.BaseRefName, BaseSHA: pr.BaseRefOID, Head: pr.HeadRefOID,
	}, nil
}
