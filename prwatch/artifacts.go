package prwatch

import (
	"fmt"
	"slices"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
)

// SelectArtifacts chooses each workflow's newest upload per shard, even when a
// sticky comment still points at a superseded attempt.
func SelectArtifacts(head string, runs map[int64]*model.WorkflowRun, linked, uploaded []github.GavelArtifact) []github.GavelArtifact {
	type key struct {
		workflow, run int64
		name          string
	}
	byID := map[int64]github.GavelArtifact{}
	for _, a := range uploaded {
		byID[a.ArtifactID] = a
	}
	indices := map[key]int{}
	var result []github.GavelArtifact
	for _, a := range slices.Concat(uploaded, linked) {
		if a.CommentID != 0 {
			if _, ok := byID[a.ArtifactID]; ok {
				continue
			}
		}
		run := runs[a.RunID]
		if head != "" && (run == nil || run.HeadSHA != head || run.Stale != "") {
			continue
		}
		k := key{run: a.RunID, name: a.StickyID}
		if run != nil && run.WorkflowID != 0 {
			k.run = 0
			k.workflow = run.WorkflowID
		}
		if index, ok := indices[k]; ok {
			prev := result[index]
			if a.CreatedAt.After(prev.CreatedAt) || a.CreatedAt.Equal(prev.CreatedAt) && a.ArtifactID > prev.ArtifactID {
				result[index] = a
			}
			continue
		}
		indices[k] = len(result)
		result = append(result, a)
	}
	return result
}

func ResolveArtifacts(opts github.Options, pr *model.PRInfo, runs map[int64]*model.WorkflowRun) ([]github.GavelArtifact, error) {
	linked := github.FindGavelArtifacts(slices.Concat(pr.Comments, pr.ReviewThreads))
	if pr.HeadRefOID == "" {
		return linked, nil
	}
	var ids []int64
	for id, run := range runs {
		if run.HeadSHA == pr.HeadRefOID && run.Stale == "" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if len(ids) > 0 {
		linked = currentPRArtifacts(pr, linked)
	}
	var uploaded []github.GavelArtifact
	if len(ids) > 0 {
		var err error
		uploaded, err = github.FindRunGavelArtifacts(opts, ids)
		if err != nil {
			return nil, fmt.Errorf("list current PR artifacts: %w", err)
		}
	}
	for _, c := range pr.StatusCheckRollup {
		repo, run, id, err := github.ParseArtifactURL(c.DetailsURL)
		if err != nil || repo != opts.Repo || !slices.Contains(ids, run) {
			continue
		}
		if !slices.ContainsFunc(uploaded, func(a github.GavelArtifact) bool { return a.ArtifactID == id }) {
			a := github.GavelArtifact{RunID: run, ArtifactID: id, ArtifactURL: c.DetailsURL, StickyID: c.Name}
			if err := a.VerifyRun(opts, pr.HeadRefOID); err != nil {
				return nil, err
			}
			uploaded = append(uploaded, a)
		}
	}
	if len(ids) == 0 {
		for _, a := range linked {
			if err := a.VerifyRun(opts, pr.HeadRefOID); err != nil {
				return nil, err
			}
		}
		return linked, nil
	}
	return SelectArtifacts(pr.HeadRefOID, runs, linked, uploaded), nil
}
