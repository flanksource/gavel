package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/flanksource/gavel/pr/model"
)

func (c *Client) VerificationSources(ctx context.Context, number int) (*model.PRInfo, []model.PRComment, error) {
	if err := c.Preflight(ctx); err != nil {
		return nil, nil, err
	}
	path := c.repositoryPath() + "/pullrequests/" + strconv.Itoa(number)
	data, _, err := c.request(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	var pr pullRequest
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, nil, fmt.Errorf("decode Azure PR: %w", err)
	}
	if pr.ID != number || pr.Status != "active" || pr.Draft || pr.SourceCommit.ID == "" {
		return nil, nil, fmt.Errorf("expected active Azure PR #%d with a source commit", number)
	}
	info, err := c.prInfo(ctx, pr)
	if err != nil {
		return nil, nil, err
	}
	info.ReviewThreads, err = c.ReviewThreads(ctx, number)
	if err != nil {
		return nil, nil, err
	}
	refs, err := collection[struct{ ID string }](ctx, c, path+"/workitems", nil)
	if err != nil {
		return nil, nil, err
	}
	var issues []model.PRComment
	for _, ref := range refs {
		issue, err := c.workItem(ctx, ref.ID)
		if err != nil {
			return nil, nil, err
		}
		issues = append(issues, issue)
	}
	return info, issues, nil
}

func (c *Client) workItem(ctx context.Context, ref string) (model.PRComment, error) {
	id, err := strconv.Atoi(ref)
	if err != nil || id <= 0 {
		return model.PRComment{}, fmt.Errorf("invalid Azure work item ID %q", ref)
	}
	data, _, err := c.request(ctx, http.MethodGet, c.apiPath("wit/workitems/"+ref), nil, nil)
	if err != nil {
		return model.PRComment{}, err
	}
	var item struct {
		ID     int
		Fields struct {
			Description string `json:"System.Description"`
		}
	}
	if err := json.Unmarshal(data, &item); err != nil {
		return model.PRComment{}, fmt.Errorf("decode Azure work item %d: %w", id, err)
	}
	if item.ID != id {
		return model.PRComment{}, fmt.Errorf("expected Azure work item %d, got %d", id, item.ID)
	}
	return model.PRComment{URL: "Azure work item " + ref, Body: item.Fields.Description}, nil
}
