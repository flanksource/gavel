package todos

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AttachmentIDs", func() {
	const (
		screenshot = "0b5f7c2e-4d1a-4c8e-9f3a-1e2d3c4b5a69.png"
		log        = "7a1c9e4b-2f3d-4e5a-8b6c-9d0e1f2a3b4c.txt"
		bare       = "c3d2e1f0-a9b8-4c7d-8e6f-5a4b3c2d1e0f"
	)

	DescribeTable("returns each linked attachment id once, in order",
		func(body string, want []string) {
			Expect(AttachmentIDs(body)).To(Equal(want))
		},
		Entry("an image and a file link",
			"Broken layout:\n\n![screen.png](/api/todos/attachments/"+screenshot+")\n- [log.txt](/api/todos/attachments/"+log+")",
			[]string{screenshot, log}),
		Entry("an absolute link exported with the dashboard's origin",
			"See ![s](https://gavel.example.com:9092/api/todos/attachments/"+screenshot+")",
			[]string{screenshot}),
		Entry("an id without an extension, as an autolink and in prose",
			"<http://localhost:9092/api/todos/attachments/"+bare+"> and again /api/todos/attachments/"+bare+".",
			[]string{bare}),
		Entry("the same attachment linked relative and absolute",
			"![a](/api/todos/attachments/"+screenshot+") ![b](http://gavel.local/api/todos/attachments/"+screenshot+"?download=1)",
			[]string{screenshot}),
		Entry("bare links separated by one newline or space",
			"/api/todos/attachments/"+screenshot+"\n/api/todos/attachments/"+log+" /api/todos/attachments/"+bare,
			[]string{screenshot, log, bare}),
		Entry("unrelated URLs and malformed ids",
			"[x](/api/todos/attachments/not-an-id.png) [y](https://example.com/api/todos/attachmentsX/"+screenshot+") [z](/api/todos/items/"+log+")",
			nil),
		Entry("no body", "", nil),
	)
})
