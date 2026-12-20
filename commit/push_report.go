package commit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/changereport"
	"github.com/flanksource/gavel/verify"
)

// runChangeReport runs pr.report.command in workDir with BASE and HEAD set
// and parses the change report it prints.
func runChangeReport(ctx context.Context, workDir, command, base, head string) (changereport.Report, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "BASE="+base, "HEAD="+head)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return changereport.Report{}, fmt.Errorf("pr.report.command %q: %w: %s", command, err, strings.TrimSpace(stderr.String()))
	}
	report, err := changereport.Parse(out)
	if err != nil {
		return changereport.Report{}, fmt.Errorf("pr.report.command %q: %w", command, err)
	}
	return report, nil
}

// prContent is the title, body and branch of a new PR. Without
// pr.report.command it is pr.content's AI output; with one, pr.report.mode
// decides how much AI writes around the rendered report.
func prContent(ctx context.Context, opts Options, deps pushDeps, in PRContentInput, base string) (PRContent, error) {
	if opts.Title != "" {
		return PRContent{Title: opts.Title, Body: opts.Body, Branch: sanitizeBranchName(opts.Title)}, nil
	}
	cfg := opts.PR.Report
	if cfg.Command == "" {
		return deps.generatePRPrompt(ctx, in)
	}
	report, err := deps.changeReport(ctx, opts.WorkDir, cfg.Command, base, "HEAD")
	if err != nil {
		return PRContent{}, err
	}
	platform := deps.markdownPlatform
	if platform == "" {
		platform = api.MarkdownPlatformGitHub
	}
	switch cfg.Mode {
	case verify.PRReportOff:
		if len(in.Commits) == 0 {
			return PRContent{}, fmt.Errorf("pr.report.mode off titles the PR from its first commit, and there are none")
		}
		title := strings.TrimSpace(strings.SplitN(in.Commits[0].Message, "\n", 2)[0])
		body, err := report.Body(platform)
		return PRContent{Title: title, Body: body, Branch: sanitizeBranchName(title)}, err
	case verify.PRReportSummary:
		in.Report = &report
		in.ReportBelow = true
		content, err := deps.generatePRPrompt(ctx, in)
		if err != nil {
			return PRContent{}, err
		}
		report.Summary = content.Body
		content.Body, err = report.Body(platform)
		return content, err
	case verify.PRReportFull, "":
		in.Report = &report
		return deps.generatePRPrompt(ctx, in)
	}
	return PRContent{}, fmt.Errorf("unknown pr.report.mode %q (want off, summary or full)", cfg.Mode)
}

// reportPromptData is the report as the PR-content prompt reads it: compact
// JSON, or empty without a report.
func reportPromptData(report *changereport.Report) (string, error) {
	if report == nil {
		return "", nil
	}
	data, err := json.Marshal(report)
	if err != nil {
		return "", fmt.Errorf("encode the change report for the PR-content prompt: %w", err)
	}
	return string(data), nil
}
