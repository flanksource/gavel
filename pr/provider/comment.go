package provider

import (
	"context"
	"fmt"

	"github.com/flanksource/gavel/azuredevops"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/comment"
)

func (c gitHubClient) CommentTarget(number int) comment.Target {
	return github.CommentAPI{Options: c.opts}.CommentTarget(number)
}

func PublishComment(ctx context.Context, client Client, number int, doc comment.Document) (string, error) {
	if c, ok := client.(connectionClient); ok && c.Kind() == "azuredevops" {
		return doc.Publish(ctx, azuredevops.CommentTarget(c.remote, number))
	}
	writer, ok := client.(interface{ CommentTarget(int) comment.Target })
	if !ok {
		return "", fmt.Errorf("PR comments are not supported in this environment")
	}
	return doc.Publish(ctx, writer.CommentTarget(number))
}
