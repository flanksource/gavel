package github

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

type workflowDefinition struct {
	Path string
	YAML string
}

// FetchWorkflowDefinition resolves a workflow at the run's commit, or at HEAD
// when the caller has no run commit. It fills the path and YAML on the run.
func FetchWorkflowDefinition(opts Options, run *model.WorkflowRun) (string, error) {
	if run == nil {
		return "", fmt.Errorf("workflow run is required")
	}
	if run.WorkflowID <= 0 {
		return "", fmt.Errorf("workflow ID not set on run %d", run.DatabaseID)
	}
	reader, err := newWorkflowReader(opts)
	if err != nil {
		return "", err
	}
	pinned := fullSHA.MatchString(run.HeadSHA)
	ref := cmp.Or(run.HeadSHA, "HEAD")
	if pinned {
		ref = strings.ToLower(ref)
	}
	req := reader.request("workflow-definitions", fmt.Sprintf("%d/%s", run.WorkflowID, ref))
	req.TTL = commitTTL(ref)
	def, err := resource.Read(opts.context(), req, func(ctx resource.LoadContext) (workflowDefinition, error) {
		return reader.loadDefinition(ctx, run, ref, pinned)
	})
	if err != nil {
		return "", err
	}
	if err := opts.context().Err(); err != nil {
		return "", err
	}
	run.WorkflowPath, run.WorkflowYAML = def.Path, def.YAML
	return def.YAML, nil
}

func (r workflowReader) loadDefinition(ctx resource.LoadContext, run *model.WorkflowRun, ref string, pinned bool) (workflowDefinition, error) {
	store := r.opts.cacheStore()
	var path string
	if pinned {
		yaml, cachedPath, found, err := store.GetWorkflowDef(ctx, r.scope, r.repo, run.WorkflowID, ref)
		if err != nil {
			return workflowDefinition{}, err
		}
		if found {
			return workflowDefinition{Path: cachedPath, YAML: yaml}, nil
		}
		path = workflowFilePath(run.WorkflowPath)
	}
	if path == "" {
		var err error
		path, err = r.fetchWorkflowPath(ctx, run.WorkflowID)
		if err != nil {
			return workflowDefinition{}, err
		}
	}
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	contentPath := fmt.Sprintf("/repos/%s/contents/%s?ref=%s", r.repo, strings.Join(segments, "/"), url.QueryEscape(ref))
	body, err := restGet(ctx, r.token, contentPath, "application/vnd.github.raw+json")
	if err != nil {
		return workflowDefinition{}, err
	}
	def := workflowDefinition{Path: path, YAML: string(body)}
	if pinned {
		return def, store.PutWorkflowDef(ctx, r.scope, r.repo, run.WorkflowID, ref, def.Path, def.YAML)
	}
	return def, nil
}

func workflowFilePath(path string) string {
	for _, extension := range []string{".yml", ".yaml"} {
		if index := strings.Index(path, extension+"@"); index >= 0 {
			return path[:index+len(extension)]
		}
	}
	return path
}

func (r workflowReader) fetchWorkflowPath(ctx resource.LoadContext, workflowID int64) (string, error) {
	path := fmt.Sprintf("/repos/%s/actions/workflows/%d", r.repo, workflowID)
	body, err := restGet(ctx, r.token, path, "")
	if err != nil {
		return "", err
	}
	var workflow struct {
		ID   int64  `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal(body, &workflow); err != nil {
		return "", fmt.Errorf("parse workflow response: %w", err)
	}
	if workflow.ID != workflowID || workflow.Path == "" {
		return "", fmt.Errorf("GitHub returned workflow ID %d and path %q for requested workflow %d", workflow.ID, workflow.Path, workflowID)
	}
	return workflow.Path, nil
}
