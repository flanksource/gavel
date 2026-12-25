// Package todos provides functionality for parsing, discovering, and executing
// TODO markdown files with YAML frontmatter and executable test fixtures.
package todos

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/todos/types"
	"github.com/goccy/go-yaml"
)

// ParseTODO parses a TODO markdown file from the given path and returns a structured TODO object.
// The file is parsed as a fixture, with all frontmatter fields captured in metadata.
// TODO-specific fields (priority, status, language, etc.) are extracted from the fixture metadata.
//
//	---
//	priority: high|medium|low
//	status: draft|pending|in_progress|review|ask|failed|unverified|verified|completed|skipped
//	language: go|typescript|python
//	cwd: /path/to/working/dir
//	---
//	## Any Section Name
//	```bash
//	command to run
//	```
//
// Returns an error if the file cannot be read or parsing fails.
func ParseTODO(filePath string) (*types.TODO, error) {
	// Parse YAML frontmatter directly into TODOFrontmatter
	todoFrontmatter, body, err := parseTODOFrontmatter(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	if todoFrontmatter.CWD == "" {
		todoFrontmatter.CWD = findGitRoot(filePath)
	}

	if err := validateFrontmatter(&todoFrontmatter); err != nil {
		return nil, err
	}

	// Parse fixture tree for sections (Steps to Reproduce, Verification, etc.)
	fileNode, err := fixtures.ParseMarkdownFixturesWithTree(filePath, fixtures.ParseOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse markdown: %w", err)
	}
	cleanBody, verificationMarkdown, _ := SplitVerificationFixture(body)
	verification, err := ParseVerificationMarkdown(VerificationMarkdownOptions{
		Name: filePath, Markdown: verificationMarkdown, SourceDir: todoFrontmatter.CWD,
		FrontMatter: todoFrontmatter.FrontMatter,
	})
	if err != nil {
		return nil, err
	}

	return &types.TODO{
		FilePath:             filePath,
		FileNode:             fileNode,
		TODOFrontmatter:      todoFrontmatter,
		StepsToReproduce:     extractSection(fileNode, "Steps to Reproduce"),
		Implementation:       extractImplementationText(fileNode, "Implementation"),
		Verification:         verification,
		CustomValidations:    extractSection(fileNode, "Custom Validations"),
		MarkdownBody:         cleanBody,
		VerificationMarkdown: verificationMarkdown,
		AcceptanceCriteria:   ParseAcceptanceCriteria(cleanBody),
	}, nil
}

// ParseTODOContent parses a TODO from markdown content that did not originate
// from a local TODO file. Missing frontmatter fields are filled from defaults.
func ParseTODOContent(name, content, sourceDir string, defaults types.TODOFrontmatter) (*types.TODO, error) {
	body := content
	frontmatter := defaults
	if hasFrontmatter(content) {
		result, err := ParseFrontmatter(content)
		if err != nil {
			return nil, err
		}
		frontmatter = result.Frontmatter
		body = result.MarkdownContent
	}

	if frontmatter.Title == "" {
		frontmatter.Title = name
	}
	if frontmatter.Priority == "" {
		frontmatter.Priority = types.PriorityMedium
	}
	if frontmatter.Status == "" {
		frontmatter.Status = types.StatusPending
	}
	if frontmatter.CWD == "" {
		frontmatter.CWD = sourceDir
	}
	frontmatter.CleanMetadata()

	fixtureFrontmatter := frontmatter.FrontMatter
	fileNode, err := fixtures.ParseMarkdownContentWithTree(name, body, sourceDir, &fixtureFrontmatter, fixtures.ParseOptions{})
	if err != nil {
		return nil, err
	}
	cleanBody, verificationMarkdown, _ := SplitVerificationFixture(body)
	verification, err := ParseVerificationMarkdown(VerificationMarkdownOptions{
		Name: name, Markdown: verificationMarkdown, SourceDir: sourceDir,
		FrontMatter: fixtureFrontmatter,
	})
	if err != nil {
		return nil, err
	}

	return &types.TODO{
		FileNode:             fileNode,
		TODOFrontmatter:      frontmatter,
		StepsToReproduce:     extractSection(fileNode, "Steps to Reproduce"),
		Implementation:       extractImplementationText(fileNode, "Implementation"),
		Verification:         verification,
		CustomValidations:    extractSection(fileNode, "Custom Validations"),
		MarkdownBody:         cleanBody,
		VerificationMarkdown: verificationMarkdown,
		AcceptanceCriteria:   ParseAcceptanceCriteria(cleanBody),
	}, nil
}

type VerificationMarkdownOptions struct {
	Name        string
	Markdown    string
	SourceDir   string
	FrontMatter fixtures.FrontMatter
}

// ParseVerificationMarkdown parses dedicated verification markdown as its own
// fixture document so its H1/H2 subsections remain part of the definition of done.
func ParseVerificationMarkdown(opts VerificationMarkdownOptions) ([]*fixtures.FixtureNode, error) {
	markdown := strings.TrimSpace(opts.Markdown)
	if markdown == "" {
		return nil, nil
	}
	frontMatter := opts.FrontMatter
	if hasFrontmatter(markdown) {
		result, err := ParseFrontmatter(markdown)
		if err != nil {
			return nil, err
		}
		frontMatter = result.Frontmatter.FrontMatter
		markdown = result.MarkdownContent
	}
	tree, err := fixtures.ParseMarkdownContentWithTree(opts.Name+" verification", markdown, opts.SourceDir, &frontMatter, fixtures.ParseOptions{})
	if err != nil {
		return nil, err
	}
	return tree.Children, nil
}

func hasFrontmatter(content string) bool {
	return strings.HasPrefix(content, "---\n") || strings.HasPrefix(content, "---\r\n")
}

// parseTODOFrontmatter reads YAML frontmatter directly from a markdown file
// and unmarshals it into TODOFrontmatter, alongside the remaining markdown
// body. This works regardless of whether the file contains executable code
// blocks.
func parseTODOFrontmatter(filePath string) (types.TODOFrontmatter, string, error) {
	var fm types.TODOFrontmatter

	rawYAML, body, err := extractRawFrontmatter(filePath)
	if err != nil {
		return fm, "", err
	}
	if rawYAML == "" {
		return fm, body, nil
	}

	if err := yaml.Unmarshal([]byte(rawYAML), &fm); err != nil {
		return fm, "", fmt.Errorf("failed to unmarshal frontmatter: %w", err)
	}
	fm.CleanMetadata()
	return fm, body, nil
}

// extractRawFrontmatter reads the YAML frontmatter string (delimited by ---
// markers) and the remaining markdown body from a TODO file. A file with no
// frontmatter block returns an empty frontmatter string and the whole file
// as body.
func extractRawFrontmatter(filePath string) (frontmatter string, body string, err error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		return "", "", nil
	}
	firstLine := scanner.Text()
	if strings.TrimSpace(firstLine) != "---" {
		lines := []string{firstLine}
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		return "", strings.Join(lines, "\n"), scanner.Err()
	}

	var fmLines []string
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "---" {
			var bodyLines []string
			for scanner.Scan() {
				bodyLines = append(bodyLines, scanner.Text())
			}
			return strings.Join(fmLines, "\n"), strings.Join(bodyLines, "\n"), scanner.Err()
		}
		fmLines = append(fmLines, scanner.Text())
	}
	return strings.Join(fmLines, "\n"), "", scanner.Err()
}

// validateFrontmatter validates that required fields in the TODO frontmatter are present
// and contain valid values. Required fields include priority, status, and optionally language.
// Returns an error if validation fails.
func validateFrontmatter(fm *types.TODOFrontmatter) error {
	// Validate required fields
	if fm.Priority == "" {
		return fmt.Errorf("missing required field: priority")
	}

	// Validate priority value
	if fm.Priority != types.PriorityHigh && fm.Priority != types.PriorityMedium && fm.Priority != types.PriorityLow {
		return fmt.Errorf("invalid priority: must be high, medium, or low")
	}

	// Validate status value
	if !types.IsKnownStatus(fm.Status) {
		known := types.KnownStatuses()
		names := make([]string, len(known))
		for i, s := range known {
			names[i] = string(s)
		}
		return fmt.Errorf("invalid status %q: must be one of %s", fm.Status, strings.Join(names, ", "))
	}

	// Validate language value
	if fm.Language != "" {
		validLanguages := []types.Language{types.LanguageGo, types.LanguageTypeScript, types.LanguagePython}
		validLanguage := false
		for _, l := range validLanguages {
			if fm.Language == l {
				validLanguage = true
				break
			}
		}
		if !validLanguage {
			return fmt.Errorf("invalid language: must be go, typescript, or python")
		}
	}

	return nil
}

func findGitRoot(path string) string {
	dir := path
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		dir = filepath.Dir(path)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			if abs, err := filepath.Abs(dir); err == nil {
				return abs
			}
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// extractSection finds and returns all fixture nodes matching the specified section name
// by walking the fixture tree. Section names typically include "Steps to Reproduce",
// "Verification", and "Custom Validations". Returns an empty slice if no matches found.
func extractSection(root *fixtures.FixtureNode, sectionName string) []*fixtures.FixtureNode {
	var nodes []*fixtures.FixtureNode

	// Walk the tree and find section nodes matching the name
	var walk func(*fixtures.FixtureNode)
	walk = func(node *fixtures.FixtureNode) {
		if node.Type == fixtures.SectionNode && node.Name == sectionName {
			nodes = append(nodes, node)
			return
		}
		for _, child := range node.Children {
			walk(child)
		}
	}

	walk(root)
	return nodes
}

// extractImplementationText extracts the plain text content from the Implementation section.
// The Implementation section contains free-form instructions for Claude Code to execute.
// Returns an empty string if the section is not found.
func extractImplementationText(root *fixtures.FixtureNode, sectionName string) string {
	sections := extractSection(root, sectionName)
	if len(sections) == 0 {
		return ""
	}

	// For now, we'll extract text from the first matching section
	// In a real implementation, we might parse markdown content more thoroughly
	var texts []string
	var collectText func(*fixtures.FixtureNode)
	collectText = func(node *fixtures.FixtureNode) {
		if node.Test != nil && node.Test.Query != "" {
			texts = append(texts, node.Test.Query)
		}
		for _, child := range node.Children {
			collectText(child)
		}
	}

	collectText(sections[0])
	if len(texts) > 0 {
		return strings.Join(texts, "\n")
	}

	// Return section name as placeholder for now
	return sectionName + " content"
}
