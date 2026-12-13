package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
)

type GitProgress interface {
	Plan(repos []string)
	Push(repo string, run func(io.Writer) error) error
}

type gitProgressKey struct{}

func WithGitProgress(ctx context.Context, progress GitProgress) context.Context {
	return context.WithValue(ctx, gitProgressKey{}, progress)
}

func planGitPushes(ctx context.Context, main string, links []linkedCheckout) {
	progress, ok := ctx.Value(gitProgressKey{}).(GitProgress)
	if !ok {
		return
	}
	var repos []string
	if main != "" {
		repos = append(repos, main)
	}
	for _, c := range links {
		repos = append(repos, c.link.Repo)
	}
	progress.Plan(repos)
}

func runGitPush(ctx context.Context, repo string, output io.Writer, push func(io.Writer) error) error {
	if progress, ok := ctx.Value(gitProgressKey{}).(GitProgress); ok {
		return progress.Push(repo, push)
	}
	if output != nil {
		return push(output)
	}
	var log bytes.Buffer
	if err := push(&log); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(log.String()))
	}
	return nil
}
