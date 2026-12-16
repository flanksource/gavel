package azuredevops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/pr/comment"
)

func CommentTarget(remote *git.Repository, number int) comment.Target {
	return comment.Target{
		Upload: func(ctx context.Context, image comment.Image) (string, error) {
			conn, opts, err := LocalConnection(ctx, remote.URL)
			if err != nil {
				return "", err
			}
			scope, err := git.ScopeOf(conn)
			if err != nil {
				return "", err
			}
			if err = scope.Owns(remote.URL); err != nil {
				return "", err
			}
			path := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests/%d/attachments/%s?api-version=7.1", strings.TrimSuffix(scope.API.String(), "/"), url.PathEscape(remote.URL.Project), url.PathEscape(remote.URL.Name), number, url.PathEscape(image.Name))
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, bytes.NewReader(image.Data))
			if err != nil {
				return "", err
			}
			if opts.TokenSource != nil {
				token, err := opts.TokenSource(ctx)
				if err != nil {
					return "", err
				}
				req.Header.Set("Authorization", "Bearer "+token)
			} else if conn.Password != "" {
				req.SetBasicAuth("", conn.Password)
			} else {
				return "", fmt.Errorf("missing Azure DevOps upload credentials")
			}
			return uploadAttachment(req)
		},
		Post: func(ctx context.Context, body string) (string, error) {
			return remote.Provider.CommentPullRequest(ctx, remote.URL, number, body)
		},
	}
}

func uploadAttachment(req *http.Request) (string, error) {
	req.Header.Set("Content-Type", "application/octet-stream")
	client := http.Client{Timeout: time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("Azure DevOps attachment upload: %s", resp.Status)
	}
	var attachment struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&attachment); err != nil {
		return "", fmt.Errorf("decode Azure attachment: %w", err)
	}
	return attachment.URL, nil
}
