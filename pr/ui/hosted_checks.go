package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/checks"
	"github.com/flanksource/gavel/sandbox"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

func hostedCheckName(spec sandbox.RunSpec) string {
	name := "Gavel / Test"
	if spec.Kind == "lint" {
		name = "Gavel / Lint"
	} else if slices.Contains(spec.Args, "--lint") {
		name = "Gavel / Verify"
	}
	if spec.Cell != "" {
		name += " / " + spec.Cell
	}
	return name
}

func (s *Server) hostedCheckConfig(ctx context.Context, repo sandbox.Repo, sha string) (checks.Config, error) {
	disabled := checks.Config{Enabled: "false"}
	if repo.Source != "github" || s.ghOpts.RepoTokenSource == nil {
		return disabled, nil
	}
	data, err := s.workspaces.Sources.File(ctx, repo, sha, verify.GavelConfigFileName)
	if err != nil {
		return disabled, err
	}
	if data == nil {
		return checks.Config{}, nil
	}
	cfg, err := verify.ParseGavelConfig(verify.GavelConfigFileName, data)
	return cfg.GitHub.Checks, err
}

// The event holds only public identity. The server resolves an installation
// token for each write, including when it resumes after a restart.
type checkIdentity struct {
	ID                        int64
	Name, ExternalID, Details string
}

func (s *Server) checkEvent(ctx context.Context, id uuid.UUID, kind string, c *checks.Run) error {
	data, err := json.Marshal(checkIdentity{c.ID, c.Name, c.ExternalID, c.Details})
	if err != nil {
		return err
	}
	return s.workspaces.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events(run_id,source,kind,message,data) VALUES (?, 'gavel', ?, ?, ?)`, id, kind, c.Name, string(data)).Error
}

func (s *Server) startHostedCheck(ctx context.Context, repo sandbox.Repo, config checks.Config, sha, name string, id uuid.UUID) (*checks.Run, error) {
	if config.Enabled == "false" {
		return nil, nil
	}
	opts := s.ghOpts
	opts.Context, opts.Repo = ctx, repo.Name
	check := &checks.Run{GitHub: opts, Writer: s.checkWriter, SHA: sha, Config: config, Name: name, ExternalID: "gavel:hosted:" + id.String() + ":" + name, Details: strings.TrimSuffix(s.workspaces.PublicURL, "/") + "/runs/" + id.String()}
	if err := check.Start(ctx); err != nil || check.ID == 0 {
		return nil, err
	}
	if err := s.checkEvent(ctx, id, "check-started", check); err != nil {
		return nil, errors.Join(err, check.Finish(ctx, nil, err))
	}
	return check, nil
}

func (s *Server) hostedSnapshot(ctx context.Context, repo sandbox.Repo, id uuid.UUID) (*testui.Snapshot, error) {
	var ids []string
	err := s.workspaces.DB.WithContext(ctx).Table("test_run_caches").Where("org_id = ? AND workspace_dir = ? AND sandbox_run_id = ?", repo.Org, RepoWorkspace(repo.ID), id).Order("started_ts").Pluck("run_id", &ids).Error
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("sandbox run %s uploaded no results", id)
	}
	store := s.ghOpts.Cache.OrgBlobs(repo.Org)
	if store == nil {
		return nil, errors.New("hosted results unavailable")
	}
	all := &testui.Snapshot{}
	for _, rid := range ids {
		if !ciRunID.MatchString(rid) {
			return nil, fmt.Errorf("invalid result ID %q", rid)
		}
		reader, err := blob.WithPrefix(store, RepoRunsPrefix(repo.ID)).Read(ctx, rid+".json")
		if err != nil {
			return nil, err
		}
		var part testui.Snapshot
		if err := errors.Join(json.NewDecoder(reader).Decode(&part), reader.Close()); err != nil {
			return nil, err
		}
		appendSnapshot(all, &part)
	}
	return all, nil
}

func appendSnapshot(all, part *testui.Snapshot) {
	if part == nil {
		return
	}
	all.Tests = append(all.Tests, part.Tests...)
	all.Lint = append(all.Lint, part.Lint...)
	if all.Git == nil {
		all.Git = part.Git
	}
	if all.Metadata == nil {
		all.Metadata = part.Metadata
	}
	if part.Error != "" {
		all.Error = part.Error
	}
}

func (s *Server) completeCheck(ctx context.Context, id uuid.UUID, c *checks.Run, snapshot *testui.Snapshot, err error) {
	if c == nil {
		return
	}
	copy := *c
	if failure := c.Finish(ctx, snapshot, err); failure != nil {
		logger.Errorf("complete hosted check %s: %v", id, failure)
		return
	}
	if c.ID == 0 {
		if failure := s.checkEvent(ctx, id, "check-completed", &copy); failure != nil {
			logger.Errorf("save hosted check %s: %v", id, failure)
		}
	}
}

type checkedJob struct {
	run   *sandbox.Run
	check *checks.Run
}

func (s *Server) followHostedChecks(ctx context.Context, repo sandbox.Repo, jobs []checkedJob, aggregate *checks.Run) {
	type result struct {
		snap *testui.Snapshot
		err  error
	}
	results := make(chan result, len(jobs))
	detached := make(chan bool, len(jobs))
	for _, job := range jobs {
		go func() {
			outcome, err := job.run.Wait(ctx)
			if errors.Is(err, promptrun.ErrDetached) {
				// The job runs on, and the serve that takes it over completes its checks.
				detached <- true
				return
			}
			detached <- false
			if err == nil && outcome.ExitCode != 0 {
				err = fmt.Errorf("sandbox exited with code %d", outcome.ExitCode)
			}
			snap, readErr := s.hostedSnapshot(ctx, repo, job.run.ID)
			err = errors.Join(err, readErr)
			s.completeCheck(ctx, job.run.ID, job.check, snap, err)
			results <- result{snap, err}
		}()
	}
	followed := 0
	for range jobs {
		if !<-detached {
			followed++
		}
	}
	var failed error
	var all testui.Snapshot
	for range followed {
		r := <-results
		appendSnapshot(&all, r.snap)
		failed = errors.Join(failed, r.err)
	}
	if followed < len(jobs) {
		return
	}
	s.completeCheck(ctx, jobs[0].run.ID, aggregate, &all, failed)
}

func (s *Server) publishHostedChecks(ctx context.Context, repo sandbox.Repo, specs []sandbox.RunSpec, runs []*sandbox.Run, verifyRun bool, cfg checks.Config) error {
	if cfg.Enabled == "false" {
		return nil
	}
	var jobs []checkedJob
	var aggregate *checks.Run
	var err error
	for i, spec := range specs {
		var check *checks.Run
		check, err = s.startHostedCheck(ctx, repo, cfg, spec.SHA, hostedCheckName(spec), runs[i].ID)
		if err != nil {
			break
		}
		jobs = append(jobs, checkedJob{runs[i], check})
	}
	if err == nil && verifyRun && len(specs) > 1 {
		aggregate, err = s.startHostedCheck(ctx, repo, cfg, specs[0].SHA, "Gavel / Verify", runs[0].ID)
	}
	if err != nil {
		for _, j := range jobs {
			s.completeCheck(ctx, j.run.ID, j.check, nil, err)
		}
		return err
	}
	if aggregate != nil || slices.ContainsFunc(jobs, func(j checkedJob) bool { return j.check != nil }) {
		go s.followHostedChecks(ctx, repo, jobs, aggregate)
	}
	return nil
}

// RecoverHostedChecks completes the checks of the organization's ended runs that no serve
// completed: a run failed as serve started, or one serve took over, its group's included once
// every run of the group has ended.
func (s *Server) RecoverHostedChecks(ctx context.Context) error {
	if s.ghOpts.RepoTokenSource == nil && s.checkWriter == nil {
		return nil
	}
	s.completingChecks.Lock()
	defer s.completingChecks.Unlock()
	var rows []struct {
		ID, RepoID              uuid.UUID
		Name, SHA, Status, Data string
		// Group is the group of runs the check is of, when it is its group's Gavel / Verify.
		Group *uuid.UUID
	}
	err := s.workspaces.DB.WithContext(ctx).Raw(`SELECT r.id,r.repo_id,p.name,r.sha,r.status,e.data::text AS data,
 CASE WHEN e.data->>'Name' = ? THEN (r.spec->>'group')::uuid END AS "group"
 FROM sandbox_runs r JOIN repos p ON p.id=r.repo_id AND p.org_id=r.org_id JOIN sandbox_run_events e ON e.run_id=r.id
 WHERE r.org_id=? AND r.finished_at IS NOT NULL AND e.source='gavel' AND e.kind='check-started'
 AND NOT EXISTS (SELECT 1 FROM sandbox_run_events f WHERE f.run_id=e.run_id AND f.kind='check-completed' AND f.data->>'ID'=e.data->>'ID')`,
		groupCheckName, s.orgID()).Scan(&rows).Error
	if err != nil {
		return err
	}
	for _, row := range rows {
		var ident checkIdentity
		if err := json.Unmarshal([]byte(row.Data), &ident); err != nil {
			return err
		}
		runs := []uuid.UUID{row.ID}
		if row.Group != nil {
			var ended bool
			if runs, ended, err = s.groupRuns(ctx, *row.Group); err != nil {
				return err
			}
			if !ended {
				// The serve following the group's last run completes it once that run ends.
				continue
			}
		}
		opts := s.ghOpts
		opts.Repo = row.Name
		run := &checks.Run{GitHub: opts, Writer: s.checkWriter, SHA: row.SHA, ID: ident.ID, ExternalID: ident.ExternalID, Name: ident.Name, Details: ident.Details}
		repo := sandbox.Repo{Org: s.orgID(), ID: row.RepoID}
		var all testui.Snapshot
		var failed error
		for _, id := range runs {
			snap, err := s.hostedSnapshot(ctx, repo, id)
			appendSnapshot(&all, snap)
			failed = errors.Join(failed, err, s.runFailure(ctx, id))
		}
		s.completeCheck(ctx, row.ID, run, &all, failed)
	}
	return nil
}

// groupCheckName is the check of a group of runs: a verify's, over each of its cells and its lint.
const groupCheckName = "Gavel / Verify"

// groupRuns are the runs of group, in the order they started, and whether all of them ended.
func (s *Server) groupRuns(ctx context.Context, group uuid.UUID) ([]uuid.UUID, bool, error) {
	var runs []struct {
		ID    uuid.UUID
		Ended bool
	}
	if err := s.workspaces.DB.WithContext(ctx).Raw(`SELECT id, finished_at IS NOT NULL AS ended FROM sandbox_runs
 WHERE org_id = ? AND spec->>'group' = ? ORDER BY created_at, id`, s.orgID(), group.String()).Scan(&runs).Error; err != nil {
		return nil, false, fmt.Errorf("read the runs of group %s: %w", group, err)
	}
	ids := make([]uuid.UUID, 0, len(runs))
	for _, run := range runs {
		if !run.Ended {
			return nil, false, nil
		}
		ids = append(ids, run.ID)
	}
	return ids, true, nil
}

// runFailure is why ended run id failed: its exit code, or that it was stopped before it could
// exit; nil once it succeeded.
func (s *Server) runFailure(ctx context.Context, id uuid.UUID) error {
	var run struct {
		Status   string
		ExitCode *int
	}
	if err := s.workspaces.DB.WithContext(ctx).Raw(`SELECT status, exit_code FROM sandbox_runs WHERE id = ?`, id).Scan(&run).Error; err != nil {
		return fmt.Errorf("read how sandbox run %s ended: %w", id, err)
	}
	switch {
	case run.Status == "succeeded":
		return nil
	case run.ExitCode != nil && *run.ExitCode != 0:
		return fmt.Errorf("sandbox exited with code %d", *run.ExitCode)
	default:
		return errors.New("hosted verification interrupted")
	}
}
