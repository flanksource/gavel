package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/pr/comment"
)

func (c *Client) CommentTarget(number int) comment.Target {
	return comment.Target{
		Upload: func(ctx context.Context, image comment.Image) (string, error) {
			if err := c.Preflight(ctx); err != nil {
				return "", err
			}
			path := fmt.Sprintf("%s/pullrequests/%d/attachments/%s", c.repositoryPath(), number, url.PathEscape(image.Name))
			data, _, err := c.request(ctx, http.MethodPost, path, nil, image.Data)
			if err != nil {
				return "", err
			}
			var attachment struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal(data, &attachment); err != nil {
				return "", fmt.Errorf("decode Azure attachment: %w", err)
			}
			return attachment.URL, nil
		},
		Post: func(ctx context.Context, body string) (string, error) {
			uri := fmt.Sprintf("%s/pullrequest/%d", c.repo.URL(), number)
			remote, err := c.ApplyComment(ctx, "publish", comments.Publication{Comment: comments.Comment{Body: body, Target: comments.Target{URI: uri}}})
			return remote.Binding.URL, err
		},
	}
}
