package jira

import (
	"encoding/json"

	"github.com/flanksource/gavel/externalissues"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Issue.DescriptionMarkdown", func() {
	attachments := []externalissues.Attachment{
		{ID: "20001", Name: "screen.png", URL: "https://example.atlassian.net/rest/api/3/attachment/content/20001", MIMEType: "image/png"},
		{ID: "20002", Name: "report.pdf", URL: "https://example.atlassian.net/rest/api/3/attachment/content/20002", MIMEType: "application/pdf"},
	}
	issueWith := func(description *externalissues.Document) Issue {
		return Issue{Issue: externalissues.Issue{Key: "EXAMPLE-1", Description: description, Attachments: attachments}}
	}

	It("writes the description as Markdown with an inline image and a linked file attachment", func() {
		description := &externalissues.Document{Format: "adf", Content: json.RawMessage(`{"type":"doc","version":1,"content":[` +
			`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Steps"}]},` +
			`{"type":"paragraph","content":[{"type":"text","text":"Lapse","marks":[{"type":"strong"}]},{"type":"text","text":" after grace"}]},` +
			`{"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"media-uuid","type":"file","alt":"screen.png"}}]},` +
			`{"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"20002","type":"file"}}]}]}`)}
		text, err := issueWith(description).DescriptionMarkdown()
		Expect(err).NotTo(HaveOccurred())
		Expect(text).To(Equal("## Steps\n\n**Lapse** after grace\n\n" +
			"![screen.png](https://example.atlassian.net/rest/api/3/attachment/content/20001)\n\n" +
			"[report.pdf](https://example.atlassian.net/rest/api/3/attachment/content/20002)"))
	})

	It("answers an empty string for an issue without a description", func() {
		Expect(issueWith(nil).DescriptionMarkdown()).To(Equal(""))
	})

	It("fails on a description format it cannot render", func() {
		_, err := issueWith(&externalissues.Document{Format: "wiki", Content: json.RawMessage(`"h1. x"`)}).DescriptionMarkdown()
		Expect(err).To(MatchError(ContainSubstring(`issue EXAMPLE-1 description: unsupported document format "wiki"`)))
	})
})
