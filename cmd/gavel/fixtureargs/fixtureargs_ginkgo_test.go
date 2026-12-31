package fixtureargs_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/pflag"

	"github.com/flanksource/gavel/cmd/gavel/fixtureargs"
	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/hooks/github"
	_ "github.com/flanksource/gavel/fixtures/types"
)

var _ = Describe("a gavel fixtures command line read before cobra", func() {
	var (
		local, inherited *pflag.FlagSet
		includes         []string
	)
	BeforeEach(func() {
		includes = nil
		local = pflag.NewFlagSet("fixtures", pflag.ContinueOnError)
		local.StringArrayVar(&includes, fixtureargs.IncludeFlag, nil, "")
		local.String("params", "", "")
		local.Bool("ui", false, "")
		inherited = pflag.NewFlagSet("root", pflag.ContinueOnError)
		inherited.CountP("verbose", "v", "")
		inherited.String("work-dir", "", "")
	})

	It("never takes a flag's value for a fixture path, and sets no real flag", func() {
		positional, values, err := fixtureargs.Split([]string{
			"--include", "ci.partial.yaml", "--params", "p.yaml", "a.fixture.yaml", "--ui", "--work-dir", "elsewhere",
			"--queue", "Orders.Out", "-vv", "b.md", "--include=gavel:github-actions",
		}, local, inherited)
		Expect(err).NotTo(HaveOccurred())
		Expect(positional).To(Equal([]string{"a.fixture.yaml", "b.md"}))
		Expect(values).To(Equal(map[string][]string{
			"include": {"ci.partial.yaml", "gavel:github-actions"}, "params": {"p.yaml"},
			"ui": {"true"}, "work-dir": {"elsewhere"}, "verbose": {"+1", "+1"},
		}))
		Expect(includes).To(BeEmpty())
		Expect(local.Changed(fixtureargs.IncludeFlag)).To(BeFalse())
	})

	It("loads a file that narrows a hook only its --include declares", func() {
		dir := GinkgoT().TempDir()
		partial := filepath.Join(dir, "ci.partial.yaml")
		Expect(os.WriteFile(partial, []byte("kind: FixturePartial\ninclude: [gavel:github-actions]\n"), 0o600)).To(Succeed())
		doc := filepath.Join(dir, "doc.fixture.yaml")
		Expect(os.WriteFile(doc, []byte("kind: Fixture\nhooks: [{name: file-commands, on: {kinds: [exec]}}]\nsteps: [{id: hi, exec: echo hi}]\n"), 0o600)).To(Succeed())

		line, err := fixtureargs.Read([]string{"--include", partial, doc}, dir, local, inherited)
		Expect(err).NotTo(HaveOccurred())
		Expect(line.Files).To(Equal([]string{doc}))
		Expect(line.Parse).To(Equal(fixtures.ParseOptions{Includes: []string{partial}, BaseDir: dir, Origin: "--include"}))
		_, err = fixtures.ParseFixtureFile(doc, line.Parse)
		Expect(err).NotTo(HaveOccurred())

		_, err = fixtures.ParseFixtureFile(doc, fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring(`hook "file-commands" names no kind`)))

		line, err = fixtureargs.Read([]string{doc, "--include", "gavel:nope"}, dir, local, inherited)
		Expect(err).NotTo(HaveOccurred())
		_, err = fixtures.ParseFixtureFile(doc, line.Parse)
		Expect(err).To(MatchError(ContainSubstring("include gavel:nope (from --include)")))
	})

	It("resolves relative includes against the fixture paths' base, leaving gavel: and absolute ones", func() {
		Expect(fixtureargs.AbsoluteIncludes([]string{"ci.partial.yaml", "../shared/x.partial.yaml", "/abs/y.partial.yaml", "gavel:github-actions"}, "/work/repo")).
			To(Equal([]string{"/work/repo/ci.partial.yaml", "/work/shared/x.partial.yaml", "/abs/y.partial.yaml", "gavel:github-actions"}))
	})
})
