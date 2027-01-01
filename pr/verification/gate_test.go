package verification

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestVerification(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "PR verification")
}

const markdown = "```bash\nprintf ok\n```"
const structured = "kind: Fixture\nsteps:\n  - kind: exec\n    script: exit 9"

var _ = Describe("Auto-merge verification", func() {
	var dir string
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		Expect(exec.Command("git", "init", "-q", dir).Run()).To(Succeed())
	})
	It("extracts verification sections and explicit YAML fences without treating examples as commands", func() {
		Expect(extract("PR", markdown)).To(BeEmpty())
		Expect(extract("PR", "## Verification\n\n"+markdown)).To(Equal([]Document{{Source: "PR", Body: markdown, Remote: true}}))
		Expect(extract("PR", "example\n\n```yaml\n"+structured+"\n```")).To(Equal([]Document{{Source: "PR", Body: structured, Remote: true}}))
	})
	It("ignores a verification section that only describes what was done", func() {
		Expect(extract("PR", "## Verification\n\nRan `make test`, all green.\n\n- `lint` passes")).To(BeEmpty())
	})
	It("runs Markdown and blocks on the next failing YAML fixture", func(ctx SpecContext) {
		Expect(execute(ctx, dir, []Document{{Source: "YAML", Body: strings.ReplaceAll(structured, "exit 9", "exit 0")}})).To(Succeed())
		Expect(execute(ctx, dir, []Document{{Source: "todo", Body: markdown}})).To(Succeed())
		Expect(execute(ctx, dir, []Document{{Source: "todo", Body: markdown}, {Source: "issue", Body: structured}})).To(MatchError(ContainSubstring("issue")))
	})
	It("preserves Markdown checks alongside fenced YAML", func() {
		docs := extract("PR", "## Verification\n\n"+markdown+"\n\n```yaml\n"+structured+"\n```")
		Expect(docs).To(ConsistOf(Document{Source: "PR", Body: markdown, Remote: true}, Document{Source: "PR", Body: structured, Remote: true}))
	})
	It("rejects an empty definition of done", func(ctx SpecContext) {
		Expect(execute(ctx, dir, []Document{{Source: "empty", Body: "Just prose"}})).To(HaveOccurred())
	})
	It("never executes unapproved remote code, even when a local step comes first", func(ctx SpecContext) {
		remote := Document{Source: "comment", Body: markdown, Remote: true}
		Expect(execute(ctx, dir, []Document{{Source: "local", Body: "```bash\ntouch ran\n```"}, remote})).To(MatchError(ContainSubstring("SHA256")))
		Expect(filepath.Join(dir, "ran")).NotTo(BeAnExistingFile())
		GinkgoT().Setenv("GAVEL_TRUSTED_FIXTURES", fmt.Sprintf("%x", sha256.Sum256([]byte(markdown))))
		Expect(execute(ctx, dir, []Document{remote})).To(Succeed())
	})
	It("loads both inline and referenced fixtures from project config", func(ctx SpecContext) {
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("pr:\n  verification:\n    - inline: |\n        ```bash\n        printf ok\n        ```\n    - ref: check.yaml\n"), 0600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "check.yaml"), []byte(structured), 0600)).To(Succeed())
		docs, err := configured(dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(docs).To(HaveLen(2))
		Expect(execute(ctx, dir, docs)).To(MatchError(ContainSubstring("check.yaml")))
	})
	DescribeTable("rejects invalid project verification", func(config string) {
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("pr:\n  verification:\n    - "+config+"\n"), 0600)).To(Succeed())
		_, err := configured(dir)
		Expect(err).To(HaveOccurred())
	}, Entry("missing file", "ref: missing.md"), Entry("conflicting declarations", "{ref: foo.yaml, inline: test}"), Entry("parent directory", "ref: ../check.md"))
})
