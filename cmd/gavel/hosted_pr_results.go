package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/flanksource/gavel/pr/model"
	"github.com/google/uuid"
)

func hostedRunID(check model.StatusCheck) string {
	if !strings.HasPrefix(check.Name, "Gavel / ") {
		return ""
	}
	u, err := url.Parse(check.DetailsURL)
	if err != nil || u.Host == "" || u.User != nil {
		return ""
	}
	id, ok := strings.CutPrefix(u.Path, "/runs/")
	if !ok || uuid.Validate(id) != nil {
		return ""
	}
	return id
}

func hostedResults(repo string, pr *model.PRInfo) ([]json.RawMessage, error) {
	for _, check := range pr.StatusCheckRollup {
		if hostedRunID(check) == "" {
			continue
		}
		ctx := context.Background()
		server, err := openGavelServer(ctx)
		if err != nil {
			return nil, fmt.Errorf("read hosted checks: %w", err)
		}
		return server.checkResults(ctx, repo, pr.HeadRefOID, pr.StatusCheckRollup)
	}
	return nil, nil
}

// Details URLs are untrusted. Construct requests only against the signed-in
// server and verify both the repository and commit before loading results.
func (g gavelServer) checkResults(ctx context.Context, repo, sha string, checks model.StatusChecks) ([]json.RawMessage, error) {
	seen := map[string]bool{}
	var out []json.RawMessage
	for _, check := range checks {
		id := hostedRunID(check)
		if id == "" || seen[id] {
			continue
		}
		if check.DetailsURL != strings.TrimRight(g.session.Server, "/")+"/runs/"+id {
			return nil, fmt.Errorf("check %s belongs to a different Gavel server", check.Name)
		}
		seen[id] = true
		var runs []struct {
			ID, Repo, SHA, Kind, Status string
			ResultRuns                  []string
		}
		if err := g.call(ctx, http.MethodGet, "/api/sandbox-runs?id="+id, nil, &runs); err != nil {
			return nil, err
		}
		if len(runs) != 1 || runs[0].ID != id || runs[0].SHA != sha || !strings.EqualFold(runs[0].Repo, repo) {
			return nil, fmt.Errorf("hosted run %s does not match %s at %s", id, repo, sha)
		}
		run := runs[0]
		if (run.Kind != "test" && run.Kind != "lint") || (run.Status != "succeeded" && run.Status != "failed") || len(run.ResultRuns) == 0 {
			return nil, fmt.Errorf("hosted run %s has no completed test or lint snapshot", id)
		}
		for _, rid := range run.ResultRuns {
			if !strings.HasPrefix(rid, "run-") || strings.ContainsAny(rid, "/\\") {
				return nil, fmt.Errorf("invalid hosted result ID %q", rid)
			}
			var raw json.RawMessage
			path := "/api/projects/" + url.PathEscape(repo) + "/ci-runs/" + url.PathEscape(rid)
			if err := g.call(ctx, http.MethodGet, path, nil, &raw); err != nil {
				return nil, err
			}
			out = append(out, raw)
		}
	}
	return out, nil
}
