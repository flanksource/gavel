package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/pr/comment"
)

func (a CommentAPI) CommentTarget(number int) comment.Target {
	var repoID int64
	check := func(ctx context.Context) error {
		if repoID != 0 {
			return nil
		}
		var pr struct {
			Base struct{ Repo struct{ ID int64 } }
		}
		path := fmt.Sprintf("/repos/%s/pulls/%d", a.Options.Repo, number)
		if err := a.request(ctx, http.MethodGet, path, nil, &pr); err != nil {
			return err
		}
		if pr.Base.Repo.ID <= 0 {
			return fmt.Errorf("missing GitHub base repository ID for PR #%d", number)
		}
		repoID = pr.Base.Repo.ID
		return nil
	}
	return comment.Target{
		Upload: func(ctx context.Context, image comment.Image) (string, error) {
			if err := check(ctx); err != nil {
				return "", err
			}
			query := url.Values{"repository_id": {strconv.FormatInt(repoID, 10)}, "name": {image.Name}, "content_type": {image.MediaType}}
			var uploaded struct {
				URL string `json:"url"`
			}
			err := a.request(ctx, http.MethodPost, "/user-attachments/assets?"+query.Encode(), image, &uploaded)
			return uploaded.URL, err
		},
		Post: func(ctx context.Context, body string) (string, error) {
			if err := check(ctx); err != nil {
				return "", err
			}
			uri := fmt.Sprintf("https://github.com/%s/pull/%d", a.Options.Repo, number)
			remote, err := a.Apply(ctx, "publish", comments.Publication{Comment: comments.Comment{Body: body, Target: comments.Target{URI: uri}}})
			if err == nil && remote.Binding.URL == "" {
				return "", fmt.Errorf("GitHub returned no comment URL for PR #%d", number)
			}
			return remote.Binding.URL, err
		},
	}
}
