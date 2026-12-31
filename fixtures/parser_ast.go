package fixtures

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/goccy/go-yaml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// commandBlockBuilder helps build a command fixture from markdown AST
type commandBlockBuilder struct {
	name        string
	content     string
	language    string
	frontmatter string
	validations []string
	origin      *FixtureOrigin
	config      *executableFenceConfig
}

type executableFenceConfig struct {
	Content    string                     `yaml:"content"`
	CWD        string                     `yaml:"cwd"`
	Env        map[string]any             `yaml:"env"`
	Terminal   string                     `yaml:"terminal"`
	Traces     *TraceSpecs                `yaml:"traces"`
	GoProfiles map[string]GoProfileOutput `yaml:"goProfiles"`
	OS         string                     `yaml:"os"`
	Arch       string                     `yaml:"arch"`
	Skip       string                     `yaml:"skip"`
	ExitCode   *int                       `yaml:"exitCode"`
	Stdout     string                     `yaml:"stdout"`
	Stderr     string                     `yaml:"stderr"`
	Error      string                     `yaml:"error"`
	Format     string                     `yaml:"format"`
	Count      *int                       `yaml:"count"`
	Output     string                     `yaml:"output"`
	Timeout    string                     `yaml:"timeout"`
	CEL        string                     `yaml:"cel"`
	Properties map[string]interface{}     `yaml:"properties"`
}

// parseMarkdownWithGoldmarkTree parses markdown content using goldmark AST parser and returns a tree structure
func parseMarkdownWithGoldmarkTree(content string, frontMatter *FrontMatter, sourceDir, name string) (*FixtureNode, error) {
	root := &FixtureNode{
		Name: "Content", Type: SectionNode, Children: make([]*FixtureNode, 0),
		Origin: &FixtureOrigin{File: name, Kind: "content"},
	}
	tree := markdownFixtureTree{
		root: root, section: root, source: []byte(content),
		frontMatter: frontMatter, sourceDir: sourceDir,
	}
	md := goldmark.New(goldmark.WithExtensions(extension.Table), goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	doc := md.Parser().Parse(text.NewReader(tree.source))
	if err := ast.Walk(doc, tree.walk); err != nil {
		return nil, fmt.Errorf("error walking AST: %w", err)
	}
	if err := tree.finishCommand(); err != nil {
		return nil, err
	}
	if err := lowerMarkdownParams(root, frontMatter, strings.TrimSuffix(name, filepath.Ext(name)), sourceDir); err != nil {
		return nil, err
	}
	if len(tree.steps) > 0 && frontMatter != nil && frontMatter.Params != nil {
		tree.steps = append([]parsedStep{{label: ParamsStepID, spec: root.Children[0].Test.Step}}, tree.steps...)
	}
	if err := validateSteps(tree.steps); err != nil {
		return nil, err
	}
	return root, nil
}

type markdownFixtureTree struct {
	steps         []parsedStep
	root, section *FixtureNode
	source        []byte
	frontMatter   *FrontMatter
	sourceDir     string

	sectionStack   []*FixtureNode
	parentHeading  string
	tableIndex     int
	inCommandBlock bool
	command        *commandBlockBuilder
}

func (t *markdownFixtureTree) walk(n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	var err error
	switch node := n.(type) {
	case *ast.Heading:
		err = t.heading(node)
	case *ast.FencedCodeBlock:
		err = t.fence(node)
	case *ast.List:
		err = t.validationList(node)
	case *extast.Table:
		err = t.table(node)
	}
	if err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, nil
}

func (t *markdownFixtureTree) finishCommand() error {
	if t.command == nil {
		return nil
	}
	if err := appendCommandFixture(t.section, t.command, t.frontMatter, t.sourceDir); err != nil {
		return err
	}
	t.command = nil
	return nil
}

func (t *markdownFixtureTree) heading(node *ast.Heading) error {
	heading := extractNodeText(node, t.source)
	if err := t.finishCommand(); err != nil {
		return err
	}

	t.inCommandBlock = strings.HasPrefix(strings.ToLower(heading), "command:")
	if t.inCommandBlock {
		name := strings.TrimSpace(strings.TrimPrefix(heading, "command:"))
		if name == "" {
			name = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(heading), "command:"))
		}
		t.command = &commandBlockBuilder{
			name: name, validations: make([]string, 0), origin: t.origin("command", node),
		}
		return nil
	}

	t.parentHeading = heading
	level := node.Level
	adjustSectionStack(&t.sectionStack, level-1)
	section := &FixtureNode{
		Name: heading, Type: SectionNode, Level: level,
		Origin: t.origin("section", node), Children: make([]*FixtureNode, 0),
	}
	parent := t.root
	if len(t.sectionStack) > 0 {
		parent = t.sectionStack[len(t.sectionStack)-1]
	}
	parent.AddChild(section)
	if len(t.sectionStack) >= level-1 {
		t.sectionStack = t.sectionStack[:level-1]
	}
	t.sectionStack = append(t.sectionStack, section)
	t.section = section
	return nil
}

func (t *markdownFixtureTree) fence(node *ast.FencedCodeBlock) error {
	var info string
	if node.Info != nil {
		info = string(node.Info.Segment.Value(t.source))
	}
	lang := strings.ToLower(extractLanguage(info))
	content := extractCodeBlockContent(&node.BaseBlock, t.source)
	if strings.Join(strings.Fields(info), " ") == "yaml pull_request" {
		if err := t.finishCommand(); err != nil {
			return err
		}
		t.inCommandBlock = false
		return t.addPullRequest(content, node)
	}
	if IsFixtureFence(info) {
		if err := t.finishCommand(); err != nil {
			return err
		}
		t.inCommandBlock = false
		return t.addFixtureDocument(content, node)
	}
	if kind := runnerStepKind(info); kind != "" {
		t.addRunnerStep(kind, content, node)
		return nil
	}
	if t.inCommandBlock {
		if t.command != nil {
			allowed := getCodeBlocksOrDefault(t.frontMatter)
			switch {
			case shouldExecuteCodeBlock(lang, allowed):
				t.command.setFence(lang, content)
			case lang == "frontmatter" || lang == "yaml":
				t.command.frontmatter = content
			default:
				logger.V(4).Infof("Skipping code block '%s' not in allowed %v", lang, allowed)
			}
		}
		return nil
	}
	if isExecutableLanguage(lang) {
		if err := t.finishCommand(); err != nil {
			return err
		}
		name := t.parentHeading
		if name == "" {
			name = lang + "-block"
		}
		t.command = &commandBlockBuilder{
			name: name, validations: make([]string, 0), origin: t.origin("standalone-code", node),
		}
		t.command.setFence(lang, content)
	} else if t.command != nil && (lang == "frontmatter" || lang == "yaml") {
		t.command.frontmatter = content
	}
	return nil
}

func (t *markdownFixtureTree) addPullRequest(content string, node *ast.FencedCodeBlock) error {
	var fields map[string]any
	if err := yaml.Unmarshal([]byte(content), &fields); err != nil {
		return fmt.Errorf("pull_request fence: %w", err)
	}
	if fields == nil || fields["kind"] != nil {
		return fmt.Errorf("pull_request fence expects step fields without kind")
	}
	fields["kind"] = "pull_request"
	raw, err := encodeOrderedJSON(fields)
	if err != nil {
		return err
	}
	spec, err := splitStep(raw)
	if err != nil {
		return err
	}
	origin := t.origin("pull_request", node)
	addDocumentStep(fixtureDocument{}, t.section, &spec, t.sourceDir, origin)
	if t.frontMatter != nil {
		t.section.Children[len(t.section.Children)-1].Test.FrontMatter = *t.frontMatter
	}
	t.steps = append(t.steps, parsedStep{label: fmt.Sprintf("pull_request at line %d", origin.Line), spec: &spec})
	return nil
}

func (cmd *commandBlockBuilder) setFence(lang, content string) {
	cmd.language = lang
	cmd.content = content
	if cfg, ok := parseExecutableFenceConfig(content); ok {
		cmd.content = cfg.Content
		cmd.config = &cfg
	}
}

func (t *markdownFixtureTree) addRunnerStep(kind, content string, node *ast.FencedCodeBlock) {
	name := t.parentHeading
	if name == "" {
		name = kind + "-step"
	}
	test := &FixtureTest{
		Name: name, SourceDir: t.sourceDir,
		RunnerStep: &RunnerStepSpec{Kind: kind, Config: content},
	}
	if t.frontMatter != nil {
		test.FrontMatter = *t.frontMatter
	}
	t.section.AddChild(&FixtureNode{
		Name: name, Type: TestNode, Test: test,
		Origin: t.origin("runner-step", node), Children: make([]*FixtureNode, 0),
	})
}

func (t *markdownFixtureTree) origin(kind string, node ast.Node) *FixtureOrigin {
	return &FixtureOrigin{
		Kind: kind, SectionPath: t.section.GetSectionPath(), Line: nodeStartLine(node, t.source),
	}
}

func (t *markdownFixtureTree) validationList(node *ast.List) error {
	if t.command == nil {
		return nil
	}
	listText := extractNodeText(node, t.source)
	isValidationList := strings.Contains(strings.ToLower(listText), "validation") ||
		strings.Contains(listText, "cel:") ||
		strings.Contains(listText, "regex:") ||
		strings.Contains(listText, "contains:")
	if !isValidationList {
		return nil
	}
	t.command.validations = append(t.command.validations, extractValidationsFromList(node, t.source)...)
	if !t.inCommandBlock {
		return t.finishCommand()
	}
	return nil
}

func (t *markdownFixtureTree) table(node *extast.Table) error {
	if t.inCommandBlock {
		return nil
	}
	t.tableIndex++
	table, err := parseTableFromAST(node, t.source, t.frontMatter, t.sourceDir, t.tableIndex, t.section.GetSectionPath())
	if err != nil {
		return err
	}
	if table != nil {
		t.section.AddChild(table)
	}
	return nil
}

// parseMarkdownWithGoldmark provides backwards compatibility by converting tree to flat list
func parseMarkdownWithGoldmark(content string, frontMatter *FrontMatter, sourceDir string) ([]FixtureNode, error) {
	tree, err := parseMarkdownWithGoldmarkTree(content, frontMatter, sourceDir, "")
	if err != nil {
		return nil, err
	}

	var fixtures []FixtureNode
	tree.Walk(func(node *FixtureNode) {
		if node.Test != nil {
			fixtures = append(fixtures, *node)
		}
	})

	return fixtures, nil
}

// extractNodeText extracts plain text content from an AST node
func extractNodeText(node ast.Node, source []byte) string {
	var buf strings.Builder

	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if text, ok := n.(*ast.Text); ok {
				buf.Write(text.Segment.Value(source))
			}
		}
		return ast.WalkContinue, nil
	})

	return buf.String()
}

// extractCodeBlockContent extracts the content from a fenced code block
func extractCodeBlockContent(node *ast.BaseBlock, source []byte) string {
	var buf strings.Builder

	for i := 0; i < node.Lines().Len(); i++ {
		line := node.Lines().At(i)
		buf.Write(line.Value(source))
	}

	return strings.TrimSpace(buf.String())
}

// extractValidationsFromList extracts validation expressions from a list node
func extractValidationsFromList(listNode *ast.List, source []byte) []string {
	var validations []string

	_ = ast.Walk(listNode, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if listItem, ok := n.(*ast.ListItem); ok {
				itemText := extractNodeText(listItem, source)
				itemText = strings.TrimSpace(itemText)

				// Skip empty items
				if itemText == "" {
					return ast.WalkSkipChildren, nil
				}

				// Process different validation types
				if strings.HasPrefix(itemText, "cel:") {
					validations = append(validations, strings.TrimSpace(strings.TrimPrefix(itemText, "cel:")))
				} else if strings.HasPrefix(itemText, "contains:") {
					containsText := strings.TrimSpace(strings.TrimPrefix(itemText, "contains:"))
					// Remove quotes if present
					containsText = strings.Trim(containsText, `"'`)
					validations = append(validations, fmt.Sprintf(`stdout.contains("%s")`, containsText))
				} else if strings.HasPrefix(itemText, "regex:") {
					regexText := strings.TrimSpace(strings.TrimPrefix(itemText, "regex:"))
					// Remove quotes if present
					regexText = strings.Trim(regexText, `"'`)
					// Escape quotes in the regex pattern for CEL string
					regexText = strings.ReplaceAll(regexText, `"`, `\"`)
					validations = append(validations, fmt.Sprintf(`stdout.matches("%s")`, regexText))
				} else if strings.HasPrefix(itemText, "not:") {
					notText := strings.TrimSpace(strings.TrimPrefix(itemText, "not:"))
					if strings.HasPrefix(notText, "contains:") {
						containsText := strings.TrimSpace(strings.TrimPrefix(notText, "contains:"))
						containsText = strings.Trim(containsText, `"'`)
						validations = append(validations, fmt.Sprintf(`!stdout.contains("%s")`, containsText))
					} else {
						validations = append(validations, fmt.Sprintf("!(%s)", notText))
					}
				} else if strings.Contains(itemText, ":") {
					// Generic validation format - assume it's a CEL expression
					validations = append(validations, itemText)
				}

				return ast.WalkSkipChildren, nil
			}
		}
		return ast.WalkContinue, nil
	})

	return validations
}

// appendCommandFixture builds a fixture from a completed command block and
// attaches it to section. Every completion site funnels through here so a
// rejected per-test frontmatter key fails the parse in one place.
func appendCommandFixture(section *FixtureNode, cmd *commandBlockBuilder, frontMatter *FrontMatter, sourceDir string) error {
	fixture, err := buildFixtureFromCommand(cmd, frontMatter, sourceDir)
	if err != nil || fixture == nil {
		return err
	}
	section.AddChild(&FixtureNode{
		Name:     fixture.Test.Name,
		Type:     TestNode,
		Test:     fixture.Test,
		Origin:   fixture.Origin,
		Children: make([]*FixtureNode, 0),
	})
	return nil
}

// buildFixtureFromCommand converts a commandBlockBuilder to a FixtureTest
func buildFixtureFromCommand(cmd *commandBlockBuilder, frontMatter *FrontMatter, sourceDir string) (*FixtureNode, error) {
	if cmd.name == "" || cmd.content == "" {
		return nil, nil
	}
	exec := ExecFixtureBase{
		Exec: cmd.language,
		Args: []string{cmd.content},
	}

	switch cmd.language {
	case "exec":
		exec.Exec = "bash"
		exec.Args = []string{"-c", cmd.content}
	case "bash", "sh":
		exec.Args = []string{"-c", cmd.content}
	case "shell":
		exec.Exec = "bash"
		exec.Args = []string{"-c", cmd.content}
	case "pwsh", "powershell":
		exec.Args = []string{"-Command", cmd.content}

	case "python", "python3":
		exec.Args = []string{"-c", cmd.content}

	case "typescript", "ts":
		exec.Exec = "ts-node"
		exec.Args = []string{"-e", cmd.content}
	case "javascript", "js":
		exec.Exec = "node"
		exec.Args = []string{"-e", cmd.content}

	// Add more languages as needed
	default:
		// For unrecognized languages, use as-is
	}
	// No special handling needed for Go

	fixture := FixtureTest{
		Name:            cmd.name,
		ExecFixtureBase: exec,
		SourceDir:       sourceDir,
		Expected: Expectations{
			Properties: make(map[string]interface{}),
		},
	}

	if err := cmd.applyFrontMatter(&fixture); err != nil {
		return nil, err
	}

	if cmd.config != nil {
		applyExecutableFenceConfig(&fixture, *cmd.config)
	}

	// Apply file-level frontmatter if present
	if frontMatter != nil {
		// Assign the entire frontmatter to preserve metadata
		fixture.FrontMatter = *frontMatter

		if frontMatter.Exec != "" {
			fixture.Exec = frontMatter.Exec
		}
		if frontMatter.Build != "" {
			fixture.Build = frontMatter.Build
		}
		if frontMatter.Env != nil && fixture.Env == nil {
			fixture.Env = frontMatter.Env
		}
	}

	// Combine validations into CEL expression
	if len(cmd.validations) > 0 {
		existingCEL := fixture.Expected.CEL
		nextCEL := ""
		if len(cmd.validations) == 1 {
			nextCEL = cmd.validations[0]
		} else {
			nextCEL = strings.Join(cmd.validations, " && ")
		}
		if existingCEL != "" {
			fixture.Expected.CEL = existingCEL + " && " + nextCEL
		} else {
			fixture.Expected.CEL = nextCEL
		}
	}

	return &FixtureNode{
		Type:   TestNode,
		Test:   &fixture,
		Origin: cmd.origin,
	}, nil
}

func (cmd *commandBlockBuilder) applyFrontMatter(fixture *FixtureTest) error {
	if cmd.frontmatter == "" {
		return nil
	}

	var cmdFrontMatter struct {
		CWD      string         `yaml:"cwd"`
		ExitCode *int           `yaml:"exitCode"`
		Env      map[string]any `yaml:"env"`
		Terminal string         `yaml:"terminal"`
		OS       string         `yaml:"os"`
		Arch     string         `yaml:"arch"`
		Skip     string         `yaml:"skip"`
		// Setup is bound only so it can be rejected. A setup is prepared once
		// per file and shared by every test in it, so a per-test block cannot be
		// honoured — and unknown keys here are otherwise dropped silently.
		Setup map[string]any `yaml:"setup"`
	}

	// `traces:` is decoded on its own, ahead of the tolerant decode below that
	// drops every key when any one of them fails: a mistyped trace must be a
	// red parse, not a fixture that silently traces nothing.
	var tracesOnly struct {
		Traces *TraceSpecs `yaml:"traces"`
	}
	if err := yaml.Unmarshal([]byte(cmd.frontmatter), &tracesOnly); err != nil {
		return fmt.Errorf("%s: %w", cmd.name, err)
	}
	if tracesOnly.Traces != nil {
		fixture.Traces = tracesOnly.Traces
	}
	var profilesOnly struct {
		GoProfiles map[string]GoProfileOutput `yaml:"goProfiles"`
	}
	if err := yaml.Unmarshal([]byte(cmd.frontmatter), &profilesOnly); err != nil {
		return fmt.Errorf("%s: goProfiles: %w", cmd.name, err)
	}
	if profilesOnly.GoProfiles != nil {
		fixture.GoProfiles = profilesOnly.GoProfiles
	}
	// Timeout must not disappear when the legacy tolerant decode below
	// rejects another field.
	var timeoutOnly struct {
		Timeout string `yaml:"timeout"`
	}
	if err := yaml.Unmarshal([]byte(cmd.frontmatter), &timeoutOnly); err != nil {
		return fmt.Errorf("%s: invalid timeout configuration: %w", cmd.name, err)
	}
	var ifOnly struct {
		If string `yaml:"if"`
	}
	if err := yaml.Unmarshal([]byte(cmd.frontmatter), &ifOnly); err != nil {
		return fmt.Errorf("%s: if: %w", cmd.name, err)
	}
	fixture.If = ifOnly.If
	if timeoutOnly.Timeout != "" {
		timeout, err := parseFixtureDuration(timeoutOnly.Timeout)
		if err != nil {
			return fmt.Errorf("command %q: invalid timeout %q: %w", cmd.name, timeoutOnly.Timeout, err)
		}
		fixture.Expected.Timeout = &timeout
	}

	if err := yaml.Unmarshal([]byte(cmd.frontmatter), &cmdFrontMatter); err == nil {
		if cmdFrontMatter.Setup != nil {
			return fmt.Errorf("%s: setup: is file-level frontmatter only, it cannot be set per-test", cmd.name)
		}
		if cmdFrontMatter.CWD != "" {
			fixture.CWD = cmdFrontMatter.CWD
		}
		if cmdFrontMatter.ExitCode != nil {
			fixture.Expected.ExitCode = cmdFrontMatter.ExitCode
		}
		if cmdFrontMatter.Env != nil {
			fixture.Env = cmdFrontMatter.Env
		}
		if cmdFrontMatter.Terminal != "" {
			fixture.Terminal = cmdFrontMatter.Terminal
		}
		if cmdFrontMatter.OS != "" {
			fixture.TestOS = cmdFrontMatter.OS
		}
		if cmdFrontMatter.Arch != "" {
			fixture.TestArch = cmdFrontMatter.Arch
		}
		if cmdFrontMatter.Skip != "" {
			fixture.TestSkip = cmdFrontMatter.Skip
		}
	}
	return nil
}

func parseExecutableFenceConfig(content string) (executableFenceConfig, bool) {
	var cfg executableFenceConfig
	if err := yaml.Unmarshal([]byte(content), &cfg); err != nil {
		return executableFenceConfig{}, false
	}
	if strings.TrimSpace(cfg.Content) == "" {
		return executableFenceConfig{}, false
	}
	return cfg, true
}

func applyExecutableFenceConfig(fixture *FixtureTest, cfg executableFenceConfig) {
	if cfg.CWD != "" {
		fixture.CWD = cfg.CWD
	}
	if cfg.Env != nil {
		fixture.Env = cfg.Env
	}
	if cfg.Terminal != "" {
		fixture.Terminal = cfg.Terminal
	}
	if cfg.Traces != nil {
		fixture.Traces = cfg.Traces
	}
	if cfg.GoProfiles != nil {
		fixture.GoProfiles = cfg.GoProfiles
	}
	if cfg.OS != "" {
		fixture.TestOS = cfg.OS
	}
	if cfg.Arch != "" {
		fixture.TestArch = cfg.Arch
	}
	if cfg.Skip != "" {
		fixture.TestSkip = cfg.Skip
	}
	if cfg.ExitCode != nil {
		fixture.Expected.ExitCode = cfg.ExitCode
	}
	if cfg.Stdout != "" {
		fixture.Expected.Stdout = cfg.Stdout
	}
	if cfg.Stderr != "" {
		fixture.Expected.Stderr = cfg.Stderr
	}
	if cfg.Error != "" {
		fixture.Expected.Error = cfg.Error
	}
	if cfg.Format != "" {
		fixture.Expected.Format = cfg.Format
	}
	if cfg.Count != nil {
		fixture.Expected.Count = cfg.Count
	}
	if cfg.Output != "" {
		fixture.Expected.Output = cfg.Output
	}
	if cfg.CEL != "" {
		fixture.Expected.CEL = cfg.CEL
	}
	if cfg.Timeout != "" {
		if timeout, err := time.ParseDuration(cfg.Timeout); err == nil {
			fixture.Expected.Timeout = &timeout
		}
	}
	if cfg.Properties != nil {
		fixture.Expected.Properties = cfg.Properties
	}
}

// parseTableFromAST parses table-based fixtures from AST (existing functionality)
func parseTableFromAST(tableAST *extast.Table, source []byte, frontMatter *FrontMatter, sourceDir string, tableIndex int, sectionPath string) (*FixtureNode, error) {
	tableFixtureNode := &FixtureNode{
		Name:     fmt.Sprintf("Table %d", tableIndex),
		Type:     TableNode,
		Children: make([]*FixtureNode, 0),
		Origin: &FixtureOrigin{
			Kind:        "table",
			SectionPath: sectionPath,
			TableIndex:  tableIndex,
			Line:        nodeStartLine(tableAST, source),
		},
	}
	var headers []string
	rowIndex := 0

	// Walk through table rows
	for child := tableAST.FirstChild(); child != nil; child = child.NextSibling() {
		if tableHead, ok := child.(*extast.TableHeader); ok {
			// Extract headers
			for headerChild := tableHead.FirstChild(); headerChild != nil; headerChild = headerChild.NextSibling() {
				if cell, ok := headerChild.(*extast.TableCell); ok {
					headerText := extractNodeText(cell, source)
					headers = append(headers, strings.TrimSpace(headerText))
				}
			}
		} else if tableRow, ok := child.(*extast.TableRow); ok {
			rowIndex++
			// Extract row data
			var values []string
			for cellChild := tableRow.FirstChild(); cellChild != nil; cellChild = cellChild.NextSibling() {
				if cell, ok := cellChild.(*extast.TableCell); ok {
					cellText := extractNodeText(cell, source)
					values = append(values, strings.TrimSpace(cellText))
				}
			}

			// Create fixture from row
			if len(headers) > 0 && len(values) == len(headers) {
				fixtureNode, err := parseTableRow(headers, values)
				if err != nil {
					return nil, err
				}
				if fixtureNode != nil {
					// Apply frontmatter and source directory
					if fixtureNode.Test != nil {
						applyFrontMatterToFixture(fixtureNode.Test, frontMatter)
						fixtureNode.Test.SourceDir = sourceDir
					}
					fixtureNode.Name = fixtureNode.Test.Name
					fixtureNode.Origin = &FixtureOrigin{
						Kind:        "table-row",
						SectionPath: sectionPath,
						TableIndex:  tableIndex,
						RowIndex:    rowIndex,
						Line:        nodeStartLine(tableRow, source),
					}
					tableFixtureNode.AddChild(fixtureNode)
				}
			}
		}
	}

	if len(tableFixtureNode.Children) == 0 {
		return nil, nil
	}

	return tableFixtureNode, nil
}

func nodeStartLine(node ast.Node, source []byte) int {
	lines := node.Lines()
	if lines == nil || lines.Len() == 0 {
		return 0
	}
	return lineNumberForOffset(source, lines.At(0).Start)
}

func lineNumberForOffset(source []byte, offset int) int {
	if offset < 0 {
		return 0
	}
	line := 1
	for i, b := range source {
		if i >= offset {
			return line
		}
		if b == '\n' {
			line++
		}
	}
	return line
}

// applyFrontMatterToFixture applies frontmatter settings to a fixture
func applyFrontMatterToFixture(fixture *FixtureTest, frontMatter *FrontMatter) {
	if frontMatter == nil {
		return
	}

	fixture.FrontMatter = *frontMatter

	if frontMatter.Build != "" {
		fixture.Build = frontMatter.Build
	}
	if frontMatter.Exec != "" {
		fixture.Exec = frontMatter.Exec
	}
	if frontMatter.Env != nil && fixture.Env == nil {
		fixture.Env = frontMatter.Env
	}
}
