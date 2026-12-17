package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/pr/comment"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/spf13/cobra"
)

type PRCommentOptions struct {
	Repo     string   `flag:"repo" short:"R" help:"Repository owning the pull request"`
	Body     string   `flag:"body" short:"b" help:"Markdown text or @path without whitespace (use --body-file for paths with spaces)"`
	BodyFile string   `flag:"body-file" short:"F" help:"Markdown file with relative image links"`
	DryRun   bool     `flag:"dry-run" help:"Validate the comment and count images without uploading or posting"`
	Args     []string `args:"true"`
}

func (o PRCommentOptions) Help() api.Textable {
	return clicky.Text(`Post a Markdown comment to an explicit GitHub or Azure DevOps pull request.
Images under the Markdown file's directory are uploaded once per distinct file content.
Existing web links, code samples and the source file are preserved.

  gavel pr comment 42 --body-file release-notes.md --dry-run
  gavel pr comment 42 --body @release-notes.md
  gavel pr comment https://github.com/acme/widgets/pull/42 --body "Checks passed"`)
}

func (o PRCommentOptions) document(ctx context.Context) (comment.Document, error) {
	if (o.Body == "") == (o.BodyFile == "") {
		return comment.Document{}, fmt.Errorf("provide exactly one of --body or --body-file")
	}
	path := o.BodyFile
	if strings.HasPrefix(o.Body, "@") && !strings.ContainsAny(o.Body, " \t\n\r") {
		path = strings.TrimPrefix(o.Body, "@")
	}
	if path == "" {
		return comment.Prepare(o.Body, "")
	}
	if !filepath.IsAbs(path) {
		cwd, err := getWorkingDir(ctx)
		if err != nil {
			return comment.Document{}, err
		}
		path = filepath.Join(cwd, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return comment.Document{}, err
	}
	return comment.Prepare(string(data), filepath.Dir(path))
}

type prCommentResult struct {
	Provider string `json:"provider"`
	PR       int    `json:"pr"`
	Images   int    `json:"images"`
	DryRun   bool   `json:"dryRun"`
	URL      string `json:"url,omitempty"`
}

func runPRComment(ctx context.Context, opts PRCommentOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("pr comment takes one PR reference, got %d arguments", len(opts.Args))
	}
	ref, err := provider.ParseTarget(strings.Join(opts.Args, ""))
	if err != nil {
		return nil, err
	}
	if ref.PR <= 0 || ref.RunID != 0 {
		return nil, fmt.Errorf("an explicit PR number or URL is required")
	}
	doc, err := opts.document(ctx)
	if err != nil {
		return nil, err
	}
	workDir, err := getWorkingDir(ctx)
	if err != nil {
		return nil, err
	}
	client, err := provider.Resolve(provider.Options{WorkDir: workDir, Repo: cmp.Or(ref.Repo, opts.Repo)})
	if err != nil {
		return nil, err
	}
	result := prCommentResult{Provider: client.Kind(), PR: ref.PR, Images: doc.ImageCount(), DryRun: opts.DryRun}
	if !opts.DryRun {
		result.URL, err = provider.PublishComment(ctx, client, ref.PR, doc)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func init() {
	clicky.RegisterSubCommandFn("pr", func(pr *cobra.Command) {
		clicky.AddNamedCommandWithContext("comment", pr, PRCommentOptions{}, runPRComment).Short = "Post Markdown with uploaded images to a GitHub or Azure DevOps PR"
	}, clicky.SubCommandOptions{Plain: true})
}
