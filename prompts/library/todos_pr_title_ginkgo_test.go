package library_test

import (
	"strings"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("todos-pr-title.prompt", func() {
	It("asks a small API model for one title, with every signal verbatim", func() {
		tpl, err := promptlib.LoadFS(library.FS, "todos-pr-title.prompt")
		Expect(err).NotTo(HaveOccurred())
		spec, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: map[string]any{
			"prTitle": "Keep <context>", "signals": []string{"Test `a & b` passes", "Rename {{x}}"},
		}})
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Split(spec.Model.Name, ",")).To(HaveEach(HavePrefix("api:")), "an agent run is too slow and costly for every click")
		Expect(spec.Prompt.User).To(SatisfyAll(
			ContainSubstring("Pull request: Keep <context>"),
			ContainSubstring("<signal>\nTest `a & b` passes\n</signal>"),
			ContainSubstring("<signal>\nRename {{x}}\n</signal>"),
		))
		Expect(string(spec.Prompt.SchemaJSON)).To(MatchJSON(`{
			"type": "object", "additionalProperties": false, "required": ["title"],
			"properties": {"title": {"type": "string", "minLength": 1, "maxLength": 60,
				"description": "the TODO title: imperative, specific, at most 60 characters"}}
		}`))
	})
})
