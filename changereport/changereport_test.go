package changereport_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/changereport"
	"github.com/flanksource/repomap"
	"github.com/flanksource/repomap/changeclass"
)

func TestChangeReport(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Change report")
}

func sample() changereport.Report {
	report := changereport.Report{
		Title:   "Change log",
		Base:    changereport.Ref{Name: "main", SHA: "1111111111"},
		Head:    changereport.Ref{Name: "feat/fees", SHA: "2222222222"},
		Notes:   []string{"Impact left out: no symbol index for the base revision."},
		Commits: []api.CommitRef{{SHA: "abcdef1234", URL: "https://example.com/c/abcdef1234", Subject: "feat: annual fee"}},
	}
	Expect(report.Group([]changereport.Change{
		{ID: "c3", Source: "code", Path: "internal/fee/fee.go", Symbol: "fee.calc", Status: api.ChangeChanged, Category: changeclass.Behaviour, Severity: repomap.Medium,
			Lines: api.DiffStat{Added: 4, Removed: 1}, Commits: []string{"abcdef1234"},
			Impact: &changereport.Impact{Callers: 3, EntryPoints: []changereport.EntryPoint{{Kind: "cobra-command", Name: "oipa-cli fee"}}, EffectsAdded: []string{"network.io"}}},
		{ID: "c1", Source: "code", Path: "pkg/api/client.go", Symbol: "api.Client.Get", Status: api.ChangeChanged, Category: changeclass.BreakingAPI, Severity: repomap.Critical,
			Fields: []changereport.Field{{Label: "signature", Before: "Get(id string)", After: "Get(ctx context.Context, id string)"}}},
		{ID: "c4", Source: "code", Path: "internal/log/log.go", Symbol: "log.Info", Status: api.ChangeChanged, Category: changeclass.Behaviour, Severity: repomap.High,
			Repeat: &changereport.Repeat{Fingerprint: "f1", Tier: "exact", Count: 2, Sample: "-logger.Info(msg)\n+logger.Info(ctx, msg)",
				Sites: []changereport.Site{{Path: "a.go", Symbol: "a.Run"}, {Path: "b.go", Symbol: "b.Run"}}}},
		{ID: "c5", Source: "code", Path: "internal/util/strings.go", Symbol: "util.Trim", Status: api.ChangeAdded, Category: changeclass.RefactorMove, Severity: repomap.Low,
			Moves: []changereport.Move{{Kind: "extract", From: []changereport.Site{{Path: "a.go", Symbol: "a.Run"}}, To: []changereport.Site{{Path: "internal/util/strings.go", Symbol: "util.Trim"}}, Statements: 3}}},
		{ID: "c6", Source: "code", Path: "README", Status: api.ChangeChanged},
	})).To(Succeed())
	return report
}

var _ = Describe("Report", func() {
	It("groups by category in review order, most severe first", func() {
		report := sample()
		var shape []string
		for _, group := range report.Groups {
			for _, change := range group.Changes {
				shape = append(shape, string(group.Category)+"/"+string(group.Severity)+"/"+change.ID)
			}
		}
		Expect(shape).To(Equal([]string{"breaking-api/critical/c1", "behaviour/high/c4", "behaviour/high/c3", "refactor-move/low/c5"}))
		Expect(report.Unclassified).To(HaveLen(1))
	})

	It("refuses an unknown category", func() {
		var report changereport.Report
		Expect(report.Group([]changereport.Change{{ID: "x", Category: "nope"}})).To(MatchError(`change x: unknown category "nope"`))
	})

	It("keeps the committed schema in step with the types", func() {
		generated, err := changereport.GenerateSchema()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(changereport.Schema())).To(Equal(string(generated)), "run `go run gen_schema.go` in changereport/")
	})

	It("round-trips a report through the schema", func() {
		report := sample()
		data, err := json.Marshal(report)
		Expect(err).NotTo(HaveOccurred())
		Expect(changereport.Parse(data)).To(Equal(report))
	})

	It("rejects a report with an unknown category", func() {
		_, err := changereport.Parse([]byte(`{"base":{},"head":{},"groups":[{"category":"nope","severity":"low","changes":[]}]}`))
		Expect(err).To(MatchError(ContainSubstring("does not match urn:gavel:change-report:v1")))
	})

	DescribeTable("renders a pull request body",
		func(platform api.MarkdownPlatform, golden string) {
			body, err := sample().Body(platform)
			Expect(err).NotTo(HaveOccurred())
			path := filepath.Join("testdata", golden)
			if os.Getenv("UPDATE_GOLDEN") == "true" {
				Expect(os.WriteFile(path, []byte(body), 0o644)).To(Succeed())
			}
			want, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(body).To(Equal(string(want)))
		},
		Entry("GitHub", api.MarkdownPlatformGitHub, "body.gfm.md"),
		Entry("Azure DevOps", api.MarkdownPlatformAzureDevOps, "body.gfm-azure-devops.md"),
	)

	Describe("a large report", func() {
		large := func(summary string) changereport.Report {
			var changes []changereport.Change
			for i := range 2000 {
				category := []changeclass.Category{changeclass.Behaviour, changeclass.Tests, changeclass.BreakingAPI}[i%3]
				changes = append(changes, changereport.Change{
					ID: fmt.Sprint(i), Source: "code", Path: fmt.Sprintf("internal/pkg%d/file%d.go", i%40, i%7), Symbol: fmt.Sprintf("Symbol%d", i),
					Status: api.ChangeChanged, Category: category, Severity: repomap.Medium, Lines: api.DiffStat{Added: 3, Removed: 1},
				})
			}
			report := changereport.Report{Summary: summary, Base: changereport.Ref{Name: "main"}, Head: changereport.Ref{Name: "feat"}}
			Expect(report.Group(changes)).To(Succeed())
			return report
		}

		DescribeTable("shrinks to the host's description limit and keeps every category's count",
			func(platform api.MarkdownPlatform, limit int) {
				body, err := large("").Body(platform)
				Expect(err).NotTo(HaveOccurred())
				Expect(utf8.RuneCountInString(body)).To(BeNumerically("<=", limit))
				Expect(body).To(SatisfyAll(ContainSubstring("Breaking API changes (666)"), ContainSubstring("Behaviour (667)"), ContainSubstring("Tests (667)")))
			},
			Entry("GitHub", api.MarkdownPlatformGitHub, 65536),
			Entry("Azure DevOps", api.MarkdownPlatformAzureDevOps, 4000),
		)

		It("rolls the long tail up by file in the change log", func() {
			text := large("").Pretty().String()
			Expect(text).To(SatisfyAll(ContainSubstring("Show 641 more changes"), MatchRegexp(`internal/pkg\d+/file\d+\.go — \d+ changes: Symbol`)))
		})

		It("fails when even the counts do not fit", func() {
			_, err := large(strings.Repeat("x", 4001)).Body(api.MarkdownPlatformAzureDevOps)
			Expect(err).To(MatchError(ContainSubstring("over the 4000 a azure-devops description holds")))
		})
	})
})
