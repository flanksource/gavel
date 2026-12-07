package jira

import (
	"context"
	"fmt"
	"net/http"

	"github.com/flanksource/clicky/markdown"
)

// DescriptionMarkdown is the issue's description as Markdown source, its inline media resolved to the issue's
// attachment URLs (an image attachment as an image, any other file as a link), for a host that renders Markdown
// itself. An issue without a description answers "".
func (i Issue) DescriptionMarkdown() (string, error) {
	if i.Description == nil {
		return "", nil
	}
	body, err := renderDocument(i.Description, documentRenderOptions{Context: "issue " + i.Key + " description", Attachments: i.Attachments})
	if err != nil {
		return "", fmt.Errorf("issue %s description: %w", i.Key, err)
	}
	node, ok := body.(markdown.Node)
	if !ok {
		return "", fmt.Errorf("issue %s description rendered as %T, not a Markdown node", i.Key, body)
	}
	return node.Markdown(), nil
}

// OpenAttachment opens an attachment's content for streaming, e.g. to proxy it to a browser that holds no Jira
// credentials. The caller closes the response body.
func (c *Client) OpenAttachment(ctx context.Context, id string) (*http.Response, error) {
	return c.api.OpenAttachment(ctx, id)
}
