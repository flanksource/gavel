package changereport_test

import (
	"fmt"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/changereport"
	"github.com/flanksource/repomap"
	"github.com/flanksource/repomap/changeclass"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"strings"
	"unicode/utf8"
)

var _ = Describe("Hierarchy markdown", func() {
	It("uses a self-contained statement when the shared definition would be omitted", func() {
		r := changereport.Report{Unclassified: []changereport.Change{
			{ID: "long", Symbol: "Long", Hierarchy: []string{"Product"}, Description: strings.Repeat("x", 5000)},
			{ID: "site", Symbol: "Site", Hierarchy: []string{"Product"}, Description: "  // S1", Evidence: []changereport.Evidence{{Kind: "statement", Text: "+ region = lookup();"}}},
		}}
		body, err := r.Body(api.MarkdownPlatformAzureDevOps)
		Expect(err).NotTo(HaveOccurred())
		Expect(body).To(ContainSubstring("+ region = lookup();"))
		Expect(body).NotTo(ContainSubstring("// S1"))
	})
	It("keeps smaller entries after an oversized rule in the Azure description", func() {
		var r changereport.Report
		for i, description := range []string{"", strings.Repeat("long statement ", 500), "lookup(country)"} {
			name := fmt.Sprintf("Rule%d", i)
			r.Unclassified = append(r.Unclassified, changereport.Change{ID: name, Hierarchy: []string{"Product"}, Source: "config", Path: name, Symbol: name, Description: description, Category: changeclass.Behaviour, Severity: repomap.High, Status: api.ChangeChanged})
		}
		body, err := r.Body(api.MarkdownPlatformAzureDevOps)
		Expect(err).NotTo(HaveOccurred())
		Expect(body).To(ContainSubstring("lookup(country)"))
	})
	It("renders a shared parent once, folds empty chains and fences statement diffs", func() {
		var r changereport.Report
		var changes []changereport.Change
		for i, path := range [][]string{{"Company", "", "Products", "Life"}, {"Company", "Products", "Life", "Gold"}, {"Company", "Products", "Savings"}} {
			name := fmt.Sprintf("Rule%d", i)
			changes = append(changes, changereport.Change{ID: name, Hierarchy: path, Source: "config", Path: name, Symbol: name, Description: "- country = old();\n+ country = lookup();", Evidence: []changereport.Evidence{{Kind: "statement"}}, Category: changeclass.Behaviour, Severity: repomap.High, Status: api.ChangeChanged})
		}
		Expect(r.Group(changes)).To(Succeed())
		for _, platform := range []api.MarkdownPlatform{api.MarkdownPlatformAzureDevOps, api.MarkdownPlatformGitHub} {
			md := r.Comment(platform)
			Expect(strings.Count(md, "Company")).To(Equal(1))
			Expect(md).To(And(ContainSubstring("## Company › Products"), ContainSubstring("### Life"), ContainSubstring("#### Gold"), ContainSubstring("### Savings"), ContainSubstring("##### `Rule1`"), ContainSubstring("```diff\n- country = old();\n+ country = lookup();\n```")))
		}
	})
	It("retains the last statement in a long comment and a meaningful entry in a short description", func() {
		var r changereport.Report
		var changes []changereport.Change
		for i := range 50 {
			name := fmt.Sprintf("Product%02d", i)
			changes = append(changes, changereport.Change{ID: name, Hierarchy: []string{"Company", name}, Source: "config", Path: name, Symbol: name + "Rule", Description: strings.Repeat("Lookup() ", 15) + name + "Result", Category: changeclass.Behaviour, Severity: repomap.High, Status: api.ChangeChanged})
		}
		Expect(r.Group(changes)).To(Succeed())
		comment := r.Comment(api.MarkdownPlatformAzureDevOps)
		Expect(utf8.RuneCountInString(comment)).To(BeNumerically(">", 4000))
		Expect(comment).To(ContainSubstring("Product49Result"))
		body, err := r.Body(api.MarkdownPlatformAzureDevOps)
		Expect(err).NotTo(HaveOccurred())
		Expect(utf8.RuneCountInString(body)).To(BeNumerically("<=", 4000))
		Expect(body).To(ContainSubstring("Product00Rule"))
		Expect(strings.Count(body, "Company")).To(Equal(1))
	})
})
