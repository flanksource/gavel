package verification

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// checks matches what a Markdown section can run: a code fence or a table. Prose names no check.
var checks = regexp.MustCompile("(?m)^[ \\t]*(?:```|~~~|\\|)")

// extract finds the fixtures body declares: its Verification sections, and
// fixture documents in fences or as the whole body.
func extract(source, body string) []Document {
	rest, section, found := todos.SplitVerificationFixture(body)
	docs, _ := fences(source, rest)
	if found && checks.MatchString(section) {
		docs = append(docs, declared(source, section)...)
	} else if len(docs) == 0 && fixtureKind.MatchString(body) {
		docs = append(docs, Document{Source: source, Body: strings.TrimSpace(body), Remote: true})
	}
	return docs
}

func declared(source, body string) []Document {
	docs, rest := fences(source, body)
	if len(docs) == 0 || strings.Contains(rest, "```") || strings.Contains(rest, "~~~") || strings.Contains(rest, "|") {
		docs = append(docs, Document{Source: source, Body: strings.TrimSpace(rest), Remote: true})
	}
	return docs
}

func fences(source, body string) ([]Document, string) {
	data := []byte(body)
	root := goldmark.New().Parser().Parse(text.NewReader(data))
	var docs []Document
	var rest strings.Builder
	start := 0
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		fence, ok := node.(*ast.FencedCodeBlock)
		if !ok || fence.Info == nil {
			continue
		}
		info := strings.ToLower(strings.TrimSpace(string(fence.Info.Value(data))))
		content := strings.TrimSpace(string(fence.Lines().Value(data)))
		switch info {
		case "yaml", "yml":
			if !fixtureKind.MatchString(content) {
				continue
			}
		case "fixture", "gavel-fixture", "yaml fixture", "markdown fixture", "fixture yaml", "fixture markdown":
		default:
			continue
		}
		docs = append(docs, Document{Source: source, Body: content, Remote: true})
		open := strings.LastIndexByte(body[:fence.Info.Segment.Start], '\n') + 1
		rest.WriteString(body[start:open])
		end := fence.Info.Segment.Stop
		if lines := fence.Lines(); lines.Len() > 0 {
			end = lines.At(lines.Len() - 1).Stop
		} else if newline := strings.IndexByte(body[end:], '\n'); newline >= 0 {
			end += newline + 1
		}
		start = len(body)
		if newline := strings.IndexByte(body[end:], '\n'); newline >= 0 {
			start = end + newline + 1
		}
	}
	rest.WriteString(body[start:])
	return docs, rest.String()
}

func linked(ctx context.Context, url string) ([]Document, error) {
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	db, err := database.Shared(ctx)
	if err != nil {
		return nil, err
	}
	if db.Disabled() {
		return nil, nil
	}
	repo, err := native.NewRepository(db.Gorm())
	if err != nil {
		return nil, err
	}
	links, err := repo.ForOrg(scope.OrgID).ListPRLinkedIssues(ctx, native.PRLinkedIssuesQuery{URL: url})
	if err != nil {
		return nil, err
	}
	return todoDocuments(links), nil
}

func todoDocuments(links []native.PRLinkedIssue) []Document {
	var docs []Document
	for _, link := range links {
		issue := link.Issue
		source := "TODO " + issue.ID.String()
		docs = append(docs, extract(source, issue.Body)...)
		if strings.TrimSpace(issue.Verification) != "" {
			docs = append(docs, declared(source, issue.Verification)...)
		}
	}
	for i := range docs {
		docs[i].Remote = false
	}
	return docs
}

func init() { provider.RegisterAutoMergeVerifier(check) }

// check runs the fixtures of a project that sets pr.verification against the
// PR's head, which the checkout must have, unchanged, before and after.
// A hosted server has no such checkout, and never runs a project's fixtures.
func check(ctx context.Context, in provider.AutoMergeCheck) error {
	if tenant.Hosted() {
		return nil
	}
	docs, err := configured(in.Dir)
	if err != nil || len(docs) == 0 {
		return err
	}
	pr, err := in.PR()
	if err != nil {
		return err
	}
	fromTodos, err := linked(ctx, pr.URL)
	if err != nil {
		return fmt.Errorf("linked TODO verification: %w", err)
	}
	docs = append(docs, fromTodos...)
	docs = append(docs, extract(pr.URL, pr.Body)...)
	if in.Issues != nil {
		issues, err := in.Issues()
		if err != nil {
			return fmt.Errorf("read the issues the pull request closes: %w", err)
		}
		for _, issue := range issues {
			docs = append(docs, extract(issue.URL, issue.Body)...)
		}
	}
	if err := checkHead(ctx, in.Dir, pr.HeadRefOID); err != nil {
		return err
	}
	if err := execute(ctx, in.Dir, docs); err != nil {
		return err
	}
	return checkHead(ctx, in.Dir, pr.HeadRefOID)
}

func checkHead(ctx context.Context, dir, want string) error {
	head, err := git.RevParse(dir, "HEAD")
	if err != nil {
		return err
	}
	if head != want {
		return fmt.Errorf("pr.verification runs on the pull request's head %s, but %s has %s checked out", want, dir, head)
	}
	status, err := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain").Output()
	if err != nil {
		return fmt.Errorf("check verification checkout: %w", err)
	}
	if len(status) > 0 {
		return fmt.Errorf("pr.verification runs on the pull request's head alone, but %s has uncommitted changes", dir)
	}
	return nil
}
