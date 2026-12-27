package types

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

const greetPrompt = `---
name: greet
input:
  schemaType: json-schema
  schema:
    type: object
    required: [who]
    properties:
      who: {type: string}
output:
  schemaType: json-schema
  schema:
    type: object
    required: [greeting]
    properties:
      greeting: {type: string}
---
Say hello to {{who}}.
`

var _ = Describe("ai step prompt", func() {
	var dir string

	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		dir = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(dir, ".captain", "prompts"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, ".captain", "prompts", "greet.prompt"), []byte(greetPrompt), 0o600)).To(Succeed())
	})

	decode := func(config string) (aiPrompt, error) {
		var prompt aiPrompt
		err := json.Unmarshal([]byte(config), &prompt)
		return prompt, err
	}

	It("sends text as it is written", func() {
		prompt, err := decode(`"Say hello."`)
		Expect(err).NotTo(HaveOccurred())
		resolved, err := prompt.resolve(context.Background(), dir)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{resolved.User, len(resolved.SchemaJSON)}).To(Equal([]any{"Say hello.", 0}))
	})

	It("renders a library prompt with its args and output schema", func() {
		prompt, err := decode(`{"name": "greet", "args": {"who": "Ada"}}`)
		Expect(err).NotTo(HaveOccurred())
		resolved, err := prompt.resolve(context.Background(), dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(resolved.User).To(Equal("Say hello to Ada."))
		Expect(string(resolved.SchemaJSON)).To(ContainSubstring("greeting"))
	})

	It("refuses a prompt the library does not have, and an entry that is neither form", func() {
		_, err := aiPrompt{Name: "missing"}.resolve(context.Background(), dir)
		Expect(err).To(MatchError(ContainSubstring("missing")))
		_, err = decode(`3`)
		Expect(err).To(MatchError(ContainSubstring("text or {name, args}")))
	})

	It("accepts both forms in a step", func() {
		for _, config := range []string{`{"prompt": "hi"}`, `{"prompt": {"name": "greet", "args": {"who": "Ada"}}}`} {
			Expect(fixtures.ValidateKindConfig(AIKind{}, json.RawMessage(config))).To(Succeed(), config)
		}
		Expect(fixtures.ValidateKindConfig(AIKind{}, json.RawMessage(`{"prompt": {"args": {}}}`))).NotTo(Succeed())
	})
})
