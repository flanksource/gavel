package verification

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func extract(source, body string) []Document {
	rest, section, found := todos.SplitVerificationFixture(body)
	docs, _ := fences(source, rest)
	if found {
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
	links, err := repo.ForOrg(tenant.FromContext(ctx).OrgID).ListPRLinkedIssues(ctx, native.PRLinkedIssuesQuery{URL: url})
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

type Input struct {
	Dir    string
	PR     *model.PRInfo
	Issues []model.PRComment
}

func Check(ctx context.Context, in Input) error {
	docs, err := linked(ctx, in.PR.URL)
	if err != nil {
		return fmt.Errorf("linked TODO verification: %w", err)
	}
	docs = append(docs, extract(in.PR.URL, in.PR.Body)...)
	// GitHub already flattens review thread comments into Comments. Azure returns them separately.
	comments := in.PR.Comments
	if in.PR.Provider == "azuredevops" {
		comments = in.PR.ReviewThreads
	}
	for _, items := range [][]model.PRComment{comments, in.Issues} {
		for _, item := range items {
			docs = append(docs, extract(item.URL, item.Body)...)
		}
	}
	local, err := configured(in.Dir)
	if err != nil {
		return err
	}
	docs = append(local, docs...)
	if len(docs) == 0 {
		return nil
	}
	if err := in.checkHead(ctx); err != nil {
		return err
	}
	if err := execute(ctx, in.Dir, docs); err != nil {
		return err
	}
	return in.checkHead(ctx)
}

func (in Input) checkHead(ctx context.Context) error {
	if in.Dir == "" {
		return fmt.Errorf("auto-merge fixtures require a local PR checkout")
	}
	head, err := git.RevParse(in.Dir, "HEAD")
	if err != nil {
		return err
	}
	if head != in.PR.HeadRefOID {
		return fmt.Errorf("verification requires PR head %s, checkout has %s", in.PR.HeadRefOID, head)
	}
	status, err := exec.CommandContext(ctx, "git", "-C", in.Dir, "status", "--porcelain").Output()
	if err != nil {
		return fmt.Errorf("check verification checkout: %w", err)
	}
	if len(status) > 0 {
		return fmt.Errorf("verification requires a clean PR checkout at %s", head)
	}
	return nil
}
