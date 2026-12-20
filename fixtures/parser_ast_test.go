package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Parser AST", func() {
	It("records the file path and lines each command block spans, counting the front matter", func() {
		path := writeDocument("spans.md", "---\n"+
			"codeBlocks: [bash]\n"+
			"---\n"+
			"# Checks\n"+
			"\n"+
			"## command: first\n"+
			"\n"+
			"```bash\n"+
			"echo one\n"+
			"```\n"+
			"\n"+
			"Validations:\n"+
			"* cel: exitCode == 0\n"+
			"\n"+
			"## command: second\n"+
			"\n"+
			"```bash\n"+
			"echo two\n"+
			"```\n")
		tree, err := ParseMarkdownFixturesWithTree(path, ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		var origins []FixtureOrigin
		tree.Walk(func(n *FixtureNode) {
			if n.Test != nil {
				origins = append(origins, FixtureOrigin{File: n.Origin.File, Line: n.Origin.Line, EndLine: n.Origin.EndLine})
			}
		})
		Expect(origins).To(Equal([]FixtureOrigin{
			{File: path, Line: 6, EndLine: 13},
			{File: path, Line: 15, EndLine: 19},
		}))
	})

	Context("when parsing markdown with goldmark command blocks", func() {
		DescribeTable("should parse different command block structures",
			func(content string, expectedLen int, validateFunc func(fixtures []FixtureNode)) {
				fixtures, err := parseMarkdownWithGoldmark(content, nil, "/tmp/test")
				Expect(err).NotTo(HaveOccurred())
				Expect(fixtures).To(HaveLen(expectedLen))

				if validateFunc != nil {
					validateFunc(fixtures)
				}
			},
			Entry("simple command block", `
### command: test help

`+"```bash"+`
--help
`+"```"+`

`+"```frontmatter"+`
cwd: .
exitCode: 0
`+"```"+`

Validations:
* cel: stdout.contains("Usage")
* cel: exitCode == 0
`, 1, func(fixtures []FixtureNode) {
				f := fixtures[0]
				Expect(f.Test.Name).To(Equal("test help"))
				// bash commands are wrapped with -c flag
				Expect(f.Test.Args).To(Equal([]string{"-c", "--help"}))
				Expect(f.Test.CWD).To(Equal("."))
				// exitCode is stored in Expected.ExitCode, not Properties
				Expect(f.Test.Expected.ExitCode).NotTo(BeNil())
				Expect(*f.Test.Expected.ExitCode).To(Equal(0))
				Expect(f.Test.Expected.CEL).To(ContainSubstring("stdout.contains(\"Usage\")"))
				Expect(f.Test.Expected.CEL).To(ContainSubstring("exitCode == 0"))
			}),

			Entry("command block with different validation types", `
### command: validation types test

`+"```bash"+`
ast * --format json
`+"```"+`

`+"```frontmatter"+`
exitCode: 0
`+"```"+`

Validations:
* cel: json.length > 0
* contains: node_type
* regex: .*"file_path".*
* not: contains: error
`, 1, func(fixtures []FixtureNode) {
				f := fixtures[0]
				Expect(f.Test.Name).To(Equal("validation types test"))
				// bash commands are wrapped with -c flag and content is passed as single arg
				Expect(f.Test.Args).To(Equal([]string{"-c", "ast * --format json"}))

				// Check that different validation types are converted correctly
				cel := f.Test.Expected.CEL
				Expect(cel).To(ContainSubstring("json.length > 0"))
				Expect(cel).To(ContainSubstring("stdout.contains(\"node_type\")"))
				Expect(cel).To(ContainSubstring("stdout.matches(\".\\\"file_path\\\".\")"))
				Expect(cel).To(ContainSubstring("!stdout.contains(\"error\")"))
			}),

			Entry("command block with environment variables", `
### command: env test

`+"```bash"+`
ast * --verbose
`+"```"+`

`+"```frontmatter"+`
cwd: ./test
exitCode: 0
env:
  LOG_LEVEL: debug
  OUTPUT: json
`+"```"+`

Validations:
* cel: exitCode == 0
`, 1, func(fixtures []FixtureNode) {
				f := fixtures[0]
				Expect(f.Test.Name).To(Equal("env test"))
				Expect(f.Test.CWD).To(Equal("./test"))
				Expect(f.Test.Env).NotTo(BeNil())
				Expect(f.Test.Env["LOG_LEVEL"]).To(Equal("debug"))
				Expect(f.Test.Env["OUTPUT"]).To(Equal("json"))
			}),

			Entry("multiple command blocks", `
### command: first test

`+"```bash"+`
--help
`+"```"+`

Validations:
* cel: exitCode == 0

### command: second test

`+"```bash"+`
--version
`+"```"+`

Validations:
* contains: arch-unit
`, 2, func(fixtures []FixtureNode) {
				Expect(fixtures[0].Test.Name).To(Equal("first test"))
				// bash commands are wrapped with -c flag
				Expect(fixtures[0].Test.Args).To(Equal([]string{"-c", "--help"}))
				Expect(fixtures[0].Test.Expected.CEL).To(Equal("exitCode == 0"))

				Expect(fixtures[1].Test.Name).To(Equal("second test"))
				Expect(fixtures[1].Test.Args).To(Equal([]string{"-c", "--version"}))
				Expect(fixtures[1].Test.Expected.CEL).To(Equal("stdout.contains(\"arch-unit\")"))
			}),
		)
	})

	Context("when parsing mixed format markdown", func() {
		It("should handle both table and command block formats", func() {
			content := `
# Mixed Format Test

## Table Format

| Test Name | CLI Args | CEL Validation |
|-----------|----------|----------------|
| Table Test | --help | stdout.contains("Usage") |

## Command Format

### command: block test

` + "```bash" + `
ast * --format json
` + "```" + `

Validations:
* cel: stdout.contains("json")
`

			fixtures, err := parseMarkdownWithGoldmark(content, nil, "/tmp/test")
			Expect(err).NotTo(HaveOccurred())
			Expect(fixtures).To(HaveLen(2))

			// Check table fixture
			tableFixture := fixtures[0]
			Expect(tableFixture.Test.Name).To(Equal("Table Test"))
			Expect(tableFixture.Test.Args).To(Equal([]string{"--help"}))
			Expect(tableFixture.Test.Expected.CEL).To(Equal("stdout.contains(\"Usage\")"))

			// Check command block fixture
			commandFixture := fixtures[1]
			Expect(commandFixture.Test.Name).To(Equal("block test"))
			// bash commands are wrapped with -c flag and content is passed as single arg
			Expect(commandFixture.Test.Args).To(Equal([]string{"-c", "ast * --format json"}))
			Expect(commandFixture.Test.Expected.CEL).To(Equal("stdout.contains(\"json\")"))
		})
	})

	Context("when extracting validations from list", func() {
		DescribeTable("should convert different validation types to CEL",
			func(listContent string, expectedCEL []string) {
				// Parse the list content as markdown and extract validations
				content := "Validations:\n" + listContent
				fixtures, err := parseMarkdownWithGoldmark("### command: test\n```bash\necho\n```\n\n"+content, nil, "/tmp")
				Expect(err).NotTo(HaveOccurred())
				Expect(fixtures).To(HaveLen(1))

				// Check that the validations were parsed correctly
				cel := fixtures[0].Test.Expected.CEL
				for _, expected := range expectedCEL {
					Expect(cel).To(ContainSubstring(expected))
				}
			},
			Entry("cel validations",
				"* cel: stdout.contains(\"test\")\n* cel: exitCode == 0",
				[]string{"stdout.contains(\"test\")", "exitCode == 0"}),

			Entry("contains validations",
				"* contains: expected text\n* contains: another text",
				[]string{"stdout.contains(\"expected text\")", "stdout.contains(\"another text\")"}),

			Entry("regex validations",
				"* regex: .*pattern.*\n* regex: ^start.*end$",
				[]string{"stdout.matches(\".pattern.\")", "stdout.matches(\"^start.*end$\")"}),

			Entry("not validations",
				"* not: contains: error\n* not: (stdout.contains(\"fail\"))",
				[]string{"!stdout.contains(\"error\")", "!((stdout.contains(\"fail\")))"}),
		)
	})

	Context("when building fixture from command", func() {
		DescribeTable("should build correct fixture structure",
			func(cmd *commandBlockBuilder, expectedTest FixtureTest) {
				fixtureNode, err := buildFixtureFromCommand(cmd, nil, "/tmp/test")
				Expect(err).NotTo(HaveOccurred())
				Expect(fixtureNode).NotTo(BeNil())

				fixture := *fixtureNode.Test
				Expect(fixture.Name).To(Equal(expectedTest.Name))
				Expect(fixture.Args).To(Equal(expectedTest.Args))
				Expect(fixture.CWD).To(Equal(expectedTest.CWD))
				Expect(fixture.Expected.CEL).To(Equal(expectedTest.Expected.CEL))

				if expectedTest.Env != nil {
					Expect(fixture.Env).To(Equal(expectedTest.Env))
				}

				// exitCode is stored in Expected.ExitCode, not Properties
				if expectedTest.Expected.ExitCode != nil {
					Expect(fixture.Expected.ExitCode).NotTo(BeNil())
					Expect(*fixture.Expected.ExitCode).To(Equal(*expectedTest.Expected.ExitCode))
				}
			},
			Entry("basic command",
				&commandBlockBuilder{
					name:        "test command",
					content:     "--help",
					validations: []string{"exitCode == 0"},
				},
				FixtureTest{
					Name: "test command",
					ExecFixtureBase: ExecFixtureBase{
						Args: []string{"--help"},
					},

					Expected: Expectations{
						CEL:        "exitCode == 0",
						Properties: make(map[string]interface{}),
					},
				}),

			Entry("command with frontmatter",
				&commandBlockBuilder{
					name:        "complex test",
					content:     "ast * --format json",
					frontmatter: "cwd: ./test\nexitCode: 0\nenv:\n  DEBUG: true",
					validations: []string{"stdout.contains(\"json\")", "exitCode == 0"},
				},
				func() FixtureTest {
					exitCode := 0
					return FixtureTest{
						Name: "complex test",
						ExecFixtureBase: ExecFixtureBase{
							Args: []string{"ast * --format json"},
							CWD:  "./test",
							Env:  map[string]any{"DEBUG": true},
						},
						Expected: Expectations{
							CEL:        "stdout.contains(\"json\") && exitCode == 0",
							ExitCode:   &exitCode,
							Properties: make(map[string]interface{}),
						},
					}
				}()),
		)
	})

	Context("when parsing error cases", func() {
		DescribeTable("should handle incomplete command structures gracefully",
			func(content string) {
				fixtures, err := parseMarkdownWithGoldmark(content, nil, "/tmp")
				// Should not error, but should produce no fixtures for incomplete cases
				Expect(err).NotTo(HaveOccurred())
				Expect(fixtures).To(HaveLen(0))
			},
			Entry("command without bash block", `### command: incomplete test
Validations:
* cel: exitCode == 0`),

			Entry("command without name", `### command:

`+"```bash"+`
--help
`+"```"),
		)
	})

	Context("when parsing tables with custom columns as template variables", func() {
		It("should store custom columns in Properties for templating", func() {
			content := `
| Name | Args | url | token |
|------|------|-----|-------|
| fetch api | {{.url}} --header "Authorization: {{.token}}" | https://example.com | secret123 |
`
			fixtures, err := parseMarkdownWithGoldmark(content, nil, "/tmp/test")
			Expect(err).NotTo(HaveOccurred())
			Expect(fixtures).To(HaveLen(1))

			f := fixtures[0].Test
			Expect(f.Name).To(Equal("fetch api"))
			Expect(f.Expected.Properties["url"]).To(Equal("https://example.com"))
			Expect(f.Expected.Properties["token"]).To(Equal("secret123"))

			// Verify custom columns are available in AsMap for templating
			m := f.AsMap()
			Expect(m["url"]).To(Equal("https://example.com"))
			Expect(m["token"]).To(Equal("secret123"))
		})

		It("should use frontmatter metadata as global defaults for custom columns", func() {
			fm := &FrontMatter{
				Metadata: map[string]any{
					"baseUrl": "https://api.example.com",
					"env":     "staging",
				},
			}
			fm.CleanMetadata()

			content := `
| Name | Args | env |
|------|------|-----|
| test1 | {{.baseUrl}}/v1 --env {{.env}} | production |
| test2 | {{.baseUrl}}/v2 --env {{.env}} | |
`
			fixtures, err := parseMarkdownWithGoldmark(content, fm, "/tmp/test")
			Expect(err).NotTo(HaveOccurred())
			Expect(fixtures).To(HaveLen(2))

			// test1: column "env" overrides frontmatter "env"
			m1 := fixtures[0].Test.AsMap()
			Expect(m1["baseUrl"]).To(Equal("https://api.example.com"))
			Expect(m1["env"]).To(Equal("production"))

			// test2: empty column, frontmatter "env" is used
			m2 := fixtures[1].Test.AsMap()
			Expect(m2["baseUrl"]).To(Equal("https://api.example.com"))
		})
	})

	Context("when falling back to legacy parser", func() {
		It("should handle legacy table parsing", func() {
			// Test that legacy table parsing still works
			content := `
| Test Name | CLI Args | CEL Validation |
|-----------|----------|----------------|
| Legacy Test | --help | stdout.contains("Usage") |
`

			fixtures, err := parseMarkdownContentWithSourceDir(content, nil, "/tmp")
			Expect(err).NotTo(HaveOccurred())
			Expect(fixtures).To(HaveLen(1))

			fixture := fixtures[0]
			Expect(fixture.Test.Name).To(Equal("Legacy Test"))
			Expect(fixture.Test.Args).To(Equal([]string{"--help"}))
			Expect(fixture.Test.Expected.CEL).To(Equal("stdout.contains(\"Usage\")"))
			Expect(fixture.Test.SourceDir).To(Equal("/tmp"))
		})
	})
})
