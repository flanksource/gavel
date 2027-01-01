package fixtures

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ParseMarkdownFixtures parses markdown files containing test fixtures
func ParseMarkdownFixtures(fixtureFilePath string) ([]FixtureNode, error) {
	file, err := os.Open(fixtureFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open fixture file: %w", err)
	}
	defer func() { _ = file.Close() }()

	// Get the directory containing the fixture file
	sourceDir := filepath.Dir(fixtureFilePath)

	// Parse front-matter if present
	frontMatter, content, err := parseFrontMatter(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse front-matter: %w", err)
	}
	if frontMatter != nil {
		frontMatter.CleanMetadata()
		if len(frontMatter.Include) > 0 || len(frontMatter.Hooks) > 0 || frontMatter.On != nil {
			return nil, fmt.Errorf("%s: front-matter include:/hooks:/on: need the tree parser (ParseMarkdownFixturesWithTree)", fixtureFilePath)
		}
	}

	// If we have content after front-matter, parse that
	if content != "" {
		nodes, err := parseMarkdownContentWithSourceDir(content, frontMatter, sourceDir)
		if err != nil {
			return nil, err
		}
		// Expand fixtures for file patterns if specified
		nodes, err = expandFixturesForFiles(nodes, frontMatter, sourceDir)
		if err != nil {
			return nil, fmt.Errorf("failed to expand fixtures for files: %w", err)
		}
		// Set SourceDir on all fixture tests
		setSourceDirOnNodes(nodes, sourceDir)
		return nodes, nil
	}

	// No front-matter found, read the entire file
	_, _ = file.Seek(0, 0)
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading fixture file: %w", err)
	}

	fullContent := strings.Join(lines, "\n")
	nodes, err := parseMarkdownContentWithSourceDir(fullContent, nil, sourceDir)
	if err != nil {
		return nil, err
	}
	// No file expansion without frontmatter
	// Set SourceDir on all fixture tests
	setSourceDirOnNodes(nodes, sourceDir)
	return nodes, nil
}

// parseTableRow converts a table row into a FixtureTest. It returns a nil node
// for a row that declares no test, and an error for a row that declares one
// badly — a mistyped trace kind is a red parse, not a silently absent trace.
func parseTableRow(headers, values []string) (*FixtureNode, error) {
	if len(headers) != len(values) {
		return nil, nil
	}

	fixture := FixtureTest{
		Expected: Expectations{},
	}

	for i, header := range headers {
		value := values[i]
		header = strings.ToLower(strings.TrimSpace(header))

		switch header {
		case "test name", "name":
			fixture.Name = value
		case "cwd", "working directory", "dir":
			fixture.CWD = value
		case "query":
			fixture.Query = value
		case "cli", "command", "exec":
			fixture.Exec = value
		case "terminal", "term":
			fixture.Terminal = value
		case "traces", "trace":
			specs, err := ParseTraces(value)
			if err != nil {
				return nil, err
			}
			fixture.Traces = specs
		case "os":
			fixture.TestOS = value
		case "arch":
			fixture.TestArch = value
		case "skip":
			fixture.TestSkip = value
		case "if":
			fixture.If = value
		case "cli args", "args", "arguments":
			fixture.Args = strings.Split(value, " ")
		case "exit code", "exitcode", "expected exit code":
			if value != "" && value != "-" {
				code, err := strconv.Atoi(value)
				if err == nil {
					fixture.Expected.ExitCode = &code
				}
			}
		case "expected count", "count":
			if value != "" && value != "-" {
				count, err := strconv.Atoi(value)
				if err == nil {
					fixture.Expected.Count = &count
				}
			}
		case "expected output", "output", "stdout":
			fixture.Expected.Stdout = value
		case "expected format", "format":
			fixture.Expected.Format = value
		case "expected error", "error":
			fixture.Expected.Error = value
		case "stderr":
			fixture.Expected.Stderr = value
		case "expected matches", "matches":
			fixture.Expected.Output = value
		case "expected results", "results":
			fixture.Expected.Output = value
		case "expected files", "files":
			fixture.Expected.Output = value
		case "template output":
			fixture.Expected.Output = value
		case "cel validation", "cel", "validation", "expr":
			fixture.Expected.CEL = value
		case "timeout":
			if value != "" && value != "-" {
				timeout, err := parseFixtureDuration(value)
				if err != nil {
					return nil, fmt.Errorf("fixture %q: invalid timeout %q: %w", fixture.Name, value, err)
				}
				fixture.Expected.Timeout = &timeout
			}
		default:
			if value != "" {
				if fixture.Expected.Properties == nil {
					fixture.Expected.Properties = make(map[string]any)
				}
				fixture.Expected.Properties[header] = value
			}
		}
	}

	// Don't return fixtures without names
	if fixture.Name == "" {
		return nil, nil
	}

	return &FixtureNode{
		Type: TestNode,
		Test: &fixture,
	}, nil
}

func parseFixtureDuration(value string) (time.Duration, error) {
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second, nil
	}
	return time.ParseDuration(value)
}

// parseFrontMatter extracts YAML front-matter from a markdown file
func parseFrontMatter(file io.ReadSeeker) (*FrontMatter, string, error) {
	scanner := bufio.NewScanner(file)

	// Check for front-matter delimiter
	if !scanner.Scan() {
		return nil, "", nil
	}

	firstLine := strings.TrimSpace(scanner.Text())
	if firstLine != "---" {
		// No front-matter
		_, _ = file.Seek(0, 0)
		return nil, "", nil
	}

	// Collect front-matter lines
	var frontMatterLines []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			// End of front-matter
			break
		}
		frontMatterLines = append(frontMatterLines, line)
	}

	// Parse YAML front-matter
	frontMatterYAML := strings.Join(frontMatterLines, "\n")
	frontMatter, err := unmarshalFrontMatter([]byte(frontMatterYAML))
	if err != nil {
		return nil, "", err
	}

	// Collect remaining content
	var contentLines []string
	for scanner.Scan() {
		contentLines = append(contentLines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, "", err
	}

	if len(contentLines) == 0 {
		return frontMatter, "", nil
	}
	// Blank lines stand in for the front matter so that line numbers in the
	// content are the file's own.
	padding := strings.Repeat("\n", len(frontMatterLines)+2)
	return frontMatter, padding + strings.Join(contentLines, "\n"), nil
}

// parseMarkdownContentWithSourceDir parses markdown content with source directory context
func parseMarkdownContentWithSourceDir(content string, frontMatter *FrontMatter, sourceDir string) ([]FixtureNode, error) {
	// Try goldmark parser first (supports command: format)
	return parseMarkdownWithGoldmark(content, frontMatter, sourceDir)
}

// ParseAllFixtures parses all markdown files in a directory
func ParseAllFixtures(dir string) ([]FixtureNode, error) {
	var allFixtures []FixtureNode

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read fixtures directory: %w", err)
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".md") {
			filepath := dir + "/" + file.Name()
			fixtures, err := ParseMarkdownFixtures(filepath)
			if err != nil {
				return nil, fmt.Errorf("failed to parse %s: %w", file.Name(), err)
			}
			allFixtures = append(allFixtures, fixtures...)
		}
	}

	return allFixtures, nil
}

// GroupFixturesByCategory groups fixtures by their markdown file or section
func GroupFixturesByCategory(fixtures []FixtureTest) map[string][]FixtureTest {
	grouped := make(map[string][]FixtureTest)

	for _, fixture := range fixtures {
		// Use CWD as a simple categorization for now
		category := fixture.CWD
		if category == "" {
			category = "default"
		}
		grouped[category] = append(grouped[category], fixture)
	}

	return grouped
}

// GetFixtureByName finds a specific fixture by name
func GetFixtureByName(fixtures []FixtureTest, name string) *FixtureTest {
	for _, fixture := range fixtures {
		if fixture.Name == name {
			return &fixture
		}
	}
	return nil
}

// ParseFixtureForTest parses a fixture file and returns the parsed structure
// without executing any commands. Used for validating parsing logic in tests.
func ParseFixtureForTest(filePath string, opts ParseOptions) (*FixtureNode, error) {
	return ParseMarkdownFixturesWithTree(filePath, opts)
}

// ParseMarkdownContentWithTree parses markdown content into a fixture tree.
// It is used by callers whose fixture source is not a local file, such as
// issue bodies fetched from external task providers. opts.Includes and the
// front matter's include: are merged under the front matter (resolveMarkdownIncludes),
// and its hooks are lowered onto every row (lowerMarkdownHooks).
func ParseMarkdownContentWithTree(name, content, sourceDir string, frontMatter *FrontMatter, opts ParseOptions) (*FixtureNode, error) {
	if sourceDir == "" {
		sourceDir = "."
	}
	frontMatter, err := resolveMarkdownIncludes(name, sourceDir, frontMatter, opts)
	if err != nil {
		return nil, err
	}
	fileTree := &FixtureNode{
		Name:     name,
		Type:     FileNode,
		Children: make([]*FixtureNode, 0),
		Origin: &FixtureOrigin{
			File: name,
			Kind: "content",
		},
	}

	contentTree, err := parseMarkdownWithGoldmarkTree(content, frontMatter, sourceDir, name)
	if err != nil {
		return nil, fmt.Errorf("failed to parse markdown content: %w", err)
	}
	if frontMatter != nil && frontMatter.AI != nil {
		aiTree, err := parseAIFixtureTree(content, frontMatter, sourceDir)
		if err != nil {
			return nil, fmt.Errorf("failed to parse markdown content: %w", err)
		}
		for _, child := range aiTree.Children {
			contentTree.AddChild(child)
		}
	}

	for _, child := range contentTree.Children {
		fileTree.AddChild(child)
	}
	setOriginFile(fileTree, name)

	if err := expandGlobInRows(fileTree, sourceDir); err != nil {
		return nil, fmt.Errorf("expand row globs: %w", err)
	}
	if frontMatter != nil {
		if err := lowerMarkdownHooks(fileTree, frontMatter.Hooks); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		fileTree.On = frontMatter.On
	}
	if err := validateEventRoots(fileTree); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return fileTree, nil
}

// ParseMarkdownFixturesWithTree parses markdown files into a hierarchical tree structure
func ParseMarkdownFixturesWithTree(filePath string, opts ParseOptions) (*FixtureNode, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return parseMarkdownFixture(filePath, data, opts)
}

// parseMarkdownFixture parses data as the markdown fixture file at filePath.
func parseMarkdownFixture(filePath string, data []byte, opts ParseOptions) (*FixtureNode, error) {
	sourceDir := filepath.Dir(filePath)

	frontMatter, content, err := parseFrontMatter(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse front-matter: %w", err)
	}
	if frontMatter != nil {
		frontMatter.CleanMetadata()
	}

	// If no content after front-matter, use the entire file
	if content == "" {
		content = strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	}

	fileTree, err := ParseMarkdownContentWithTree(filepath.Base(filePath), content, sourceDir, frontMatter, opts)
	if err != nil {
		return nil, err
	}
	if err := expandFixtureTreeForFiles(fileTree, frontMatter, sourceDir); err != nil {
		return nil, fmt.Errorf("failed to expand fixtures for files: %w", err)
	}
	setOriginFile(fileTree, filePath)
	fileTree.Walk(func(node *FixtureNode) {
		// ParseMarkdownContentWithTree knew the file only by its base name.
		if node.Origin.File == filepath.Base(filePath) {
			node.Origin.File = filePath
		}
	})
	setMarkdownEndLines(fileTree, content)
	if fileTree.Origin != nil {
		fileTree.Origin.File = filePath
		fileTree.Origin.Kind = "file"
	}
	return fileTree, nil
}

func setOriginFile(node *FixtureNode, filePath string) {
	if node == nil {
		return
	}
	if node.Origin == nil {
		node.Origin = &FixtureOrigin{}
	}
	if node.Origin.File == "" {
		node.Origin.File = filePath
	}
	for _, child := range node.Children {
		setOriginFile(child, filePath)
	}
}

// buildSectionPath constructs a section path from the stack

// adjustSectionStack adjusts the section stack to the correct level
func adjustSectionStack(stack *[]*FixtureNode, targetLevel int) {
	if targetLevel < 0 {
		*stack = []*FixtureNode{}
		return
	}

	if len(*stack) > targetLevel {
		*stack = (*stack)[:targetLevel]
	}
}

// setSourceDirOnNodes recursively sets the SourceDir on all fixture tests in the node tree
func setSourceDirOnNodes(nodes []FixtureNode, sourceDir string) {
	for i := range nodes {
		setSourceDirOnNode(&nodes[i], sourceDir)
	}
}

// setSourceDirOnNode recursively sets SourceDir on a node and its children
func setSourceDirOnNode(node *FixtureNode, sourceDir string) {
	if node.Test != nil {
		node.Test.SourceDir = sourceDir
	}
	for _, child := range node.Children {
		setSourceDirOnNode(child, sourceDir)
	}
}

// expandFixturesForFiles expands a fixture into multiple fixtures based on file glob pattern
func expandFixturesForFiles(fixtures []FixtureNode, frontMatter *FrontMatter, sourceDir string) ([]FixtureNode, error) {
	// If no files pattern specified, return fixtures as-is
	if frontMatter == nil || frontMatter.Files == "" {
		return fixtures, nil
	}

	matches, err := matchFixtureFiles(frontMatter.Files, sourceDir)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return fixtures, nil
	}
	expandedFixtures := make([]FixtureNode, 0, len(fixtures)*len(matches))

	// For each matched file, create a copy of each fixture with template variables
	for _, matchedFile := range matches {
		for _, fixture := range fixtures {
			expandedFixture := fixture
			if expandedFixture.Test != nil {
				expandedFixture.Test = expandFixtureTestForFile(expandedFixture.Test, matchedFile, sourceDir)
			}
			expandedFixtures = append(expandedFixtures, expandedFixture)
		}
	}
	return expandedFixtures, nil
}
