// Hosted project actions: test, lint and verify run as sandbox jobs of the organization's repository
// on the branch or ref a member picks, a job per test cell its .gavel.yaml configures, and the
// repository's branches are listed to pick from.
package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

var (
	errProjectActionsNeedSandbox = errors.New("project actions need a sandbox: start gavel serve with --sandbox")
	errHostedActionScope         = errors.New("hosted test and lint run on the whole branch; files and options aren't supported")
)

// ProjectRepo is the organization's repository the project name names.
func (w HostedWorkspaces) ProjectRepo(ctx context.Context, org uuid.UUID, name string) (sandbox.Repo, error) {
	var repos []sandbox.Repo
	if err := w.repoQuery(ctx, org).Where("name = ?", name).Scan(&repos).Error; err != nil {
		return sandbox.Repo{}, fmt.Errorf("read repository %s of organization %s: %w", name, org, err)
	}
	if len(repos) == 0 {
		return sandbox.Repo{}, fmt.Errorf("project %q %w", name, errHostedWorkspace)
	}
	return repos[0], nil
}

// hostedProjectRepo reads the repository the request's project names, answering the request
// itself when it can't.
func (s *Server) hostedProjectRepo(w http.ResponseWriter, r *http.Request) (sandbox.Repo, bool) {
	if s.workspaces == nil {
		writeJSONError(w, http.StatusNotFound, errNoHostedWorkspaces)
		return sandbox.Repo{}, false
	}
	repo, err := s.workspaces.ProjectRepo(r.Context(), s.orgID(), r.PathValue("name"))
	if errors.Is(err, errHostedWorkspace) {
		writeJSONError(w, http.StatusNotFound, err)
		return sandbox.Repo{}, false
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return sandbox.Repo{}, false
	}
	return repo, true
}

// handleProjectBranches lists a hosted project's branches for a member to run an action on.
func (s *Server) handleProjectBranches(w http.ResponseWriter, r *http.Request) {
	if !s.hosted {
		writeJSONError(w, http.StatusNotFound, errors.New("branches are listed for a hosted organization's repositories"))
		return
	}
	repo, ok := s.hostedProjectRepo(w, r)
	if !ok {
		return
	}
	branches, err := s.workspaces.Sources.Branches(r.Context(), repo)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusOK, branches)
}

// hostedActionVerify tests and lints a commit, as a push check without an ssh.cmd does.
const hostedActionVerify projectAction = "verify"

// maxHostedJobs caps the sandbox jobs one action starts; an organization's budgets decide how many
// of them run at once.
const maxHostedJobs = 50

// startHostedProjectAction runs a hosted project's test, lint or verify as sandbox jobs on the
// branch or ref the request picks, as the request's user: one job per test cell the commit's
// .gavel.yaml configures. Commits only come from agent runs.
func (s *Server) startHostedProjectAction(w http.ResponseWriter, r *http.Request) {
	var request projectActionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid json")
		return
	}
	switch request.Action {
	case projectActionCommit:
		writeJSONError(w, commitsFromAgentRuns.status, errors.New(commitsFromAgentRuns.message))
		return
	case projectActionTest, projectActionLint, hostedActionVerify:
	default:
		respondError(w, http.StatusBadRequest, fmt.Sprintf("unsupported project action %q", request.Action))
		return
	}
	if s.agentRuns == nil {
		writeJSONError(w, http.StatusNotImplemented, errProjectActionsNeedSandbox)
		return
	}
	if len(request.Files) > 0 || request.Options != nil {
		writeJSONError(w, http.StatusBadRequest, errHostedActionScope)
		return
	}
	if (request.Branch == "") == (request.Ref == "") {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("pick the branch to run %s on", request.Action))
		return
	}
	repo, ok := s.hostedProjectRepo(w, r)
	if !ok {
		return
	}
	specs, err := s.hostedActionSpecs(r.Context(), repo, request)
	if errors.Is(err, sandbox.ErrUnknownBranch) || errors.Is(err, sandbox.ErrUnknownRef) || errors.Is(err, errHostedActionRequest) {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	config, err := s.hostedCheckConfig(r.Context(), repo, specs[0].SHA)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	// The jobs outlive the request that starts them.
	ctx := context.WithoutCancel(r.Context())
	started := make([]*sandbox.Run, 0, len(specs))
	status := projectActionStatus{Action: request.Action, Running: true, StartedAt: time.Now().UTC()}
	for _, spec := range specs {
		run, err := s.agentRuns.Dispatcher.Start(ctx, tenant.Current(ctx), spec, nil)
		if err != nil {
			// Part of a suite would pass for the whole, so what already started stops too.
			for _, run := range started {
				err = errors.Join(err, run.Cancel(ctx))
			}
			writeJSONError(w, startRunStatus(err), err)
			return
		}
		started = append(started, run)
		id := run.ID.String()
		status.Runs = append(status.Runs, projectActionRun{RunID: id, Kind: spec.Kind, Cell: spec.Cell, Href: "/runs/" + id})
	}
	if err := s.publishHostedChecks(ctx, repo, specs, started, request.Action == hostedActionVerify, config); err != nil {
		for _, run := range started {
			err = errors.Join(err, run.Cancel(ctx))
		}
		writeJSONError(w, http.StatusBadGateway, err)
		return
	}
	status.RunID, status.Href = status.Runs[0].RunID, status.Runs[0].Href
	if group := specs[0].Group; group != nil {
		status.Group = group.String()
	} else {
		status.Runs = nil
	}
	respondJSON(w, http.StatusAccepted, status)
}

// startRunStatus is the HTTP status of an error the dispatcher refused a run with.
func startRunStatus(err error) int {
	switch {
	case errors.Is(err, sandbox.ErrBudgetUsedUp):
		return http.StatusTooManyRequests
	case errors.Is(err, sandbox.ErrPaymentPastDue):
		return http.StatusPaymentRequired
	case errors.Is(err, sandbox.ErrStickySandboxNotFound):
		return http.StatusNotFound
	case errors.Is(err, sandbox.ErrStickyRun):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// errHostedActionRequest is an action the request or the commit's .gavel.yaml describes wrongly.
var errHostedActionRequest = errors.New("can't run this")

// hostedActionSpecs are the sandbox runs request asks for: a run per test cell, and a lint run of
// its own when a verify has cells. A sticky sandbox runs one job at a time, so a run there covers
// every cell itself unless the request names some.
func (s *Server) hostedActionSpecs(ctx context.Context, repo sandbox.Repo, request projectActionRequest) ([]sandbox.RunSpec, error) {
	sources := s.workspaces.Sources
	spec := sandbox.RunSpec{Kind: string(request.Action), RepoID: repo.ID}
	if request.Sandbox != "" {
		id, err := uuid.Parse(request.Sandbox)
		if err != nil {
			return nil, fmt.Errorf("%w: sticky sandbox ID %q: %w", errHostedActionRequest, request.Sandbox, err)
		}
		spec.Sandbox = &id
	}
	if request.Ref != "" {
		commit, err := sources.Commit(ctx, repo, request.Ref)
		if err != nil {
			return nil, err
		}
		spec.Ref, spec.SHA = commit.Ref, commit.SHA
	} else {
		sha, err := sources.BranchCommit(ctx, repo, request.Branch)
		if err != nil {
			return nil, err
		}
		spec.Ref, spec.SHA = "refs/heads/"+request.Branch, sha
	}
	if request.Action == projectActionLint {
		if len(request.Cells) > 0 {
			return nil, fmt.Errorf("%w: lint has no test cells", errHostedActionRequest)
		}
		return []sandbox.RunSpec{spec}, nil
	}

	spec.Kind = string(projectActionTest)
	var cells []string
	if spec.Sandbox == nil || len(request.Cells) > 0 {
		var err error
		if cells, err = commitCells(ctx, sources, repo, spec.SHA, request.Cells); err != nil {
			return nil, err
		}
	}
	if len(cells) == 0 {
		if request.Action == hostedActionVerify {
			spec.Args = []string{"--lint"}
		}
		return []sandbox.RunSpec{spec}, nil
	}
	group := uuid.New()
	spec.Group = &group
	var specs []sandbox.RunSpec
	for _, cell := range cells {
		run := spec
		run.Cell, run.Args = cell, []string{"--cell", cell}
		if request.Action == hostedActionVerify {
			// The lint run below lints for every cell, whatever test.options.lint says.
			run.Args = append(run.Args, "--lint=false")
		}
		specs = append(specs, run)
	}
	if request.Action == hostedActionVerify {
		run := spec
		run.Kind = string(projectActionLint)
		specs = append(specs, run)
	}
	if len(specs) > maxHostedJobs {
		return nil, fmt.Errorf("%w: it takes %d sandbox jobs, more than the %d one action starts; pick some of the test cells or make fewer in %s",
			errHostedActionRequest, len(specs), maxHostedJobs, verify.GavelConfigFileName)
	}
	return specs, nil
}

// commitCells are the names of the test cells the .gavel.yaml of repo's commit sha configures: all
// of them, or those of picked. The file is parsed and nothing it names is run.
func commitCells(ctx context.Context, sources *sandbox.Sources, repo sandbox.Repo, sha string, picked []string) ([]string, error) {
	data, err := sources.File(ctx, repo, sha, verify.GavelConfigFileName)
	if err != nil {
		return nil, err
	}
	var config verify.GavelConfig
	if data != nil {
		if config, err = verify.ParseGavelConfig(verify.GavelConfigFileName, data); err != nil {
			return nil, fmt.Errorf("%w: %w", errHostedActionRequest, err)
		}
	}
	names := slices.Compact(slices.Sorted(slices.Values(picked)))
	if len(names) > 0 {
		for _, name := range names {
			if _, err := config.Test.Cell(name); err != nil {
				return nil, fmt.Errorf("%w: %w", errHostedActionRequest, err)
			}
		}
	} else {
		cells, err := config.Test.Cells()
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errHostedActionRequest, verify.GavelConfigFileName, err)
		}
		for _, cell := range cells {
			names = append(names, cell.Name)
		}
	}
	return names, nil
}
