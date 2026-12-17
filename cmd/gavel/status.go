package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/flanksource/captain/pkg/captainconfig"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	clickytask "github.com/flanksource/clicky/task"
	clickyai "github.com/flanksource/gavel/ai"
	"github.com/flanksource/gavel/internal/prompting"
	"github.com/flanksource/gavel/status"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type StatusOptions struct {
	WorkDir   string   `flag:"work-dir" help:"Working directory"`
	NoRepomap bool     `flag:"no-repomap" help:"Skip repomap enrichment (faster)"`
	AI        bool     `flag:"ai" help:"Add a one-line AI summary for each changed file"`
	Args      []string `json:"-" args:"true"`
}

func (o StatusOptions) Help() api.Textable {
	const (
		heading    = "font-bold text-purple-600"
		flagStyle  = "text-cyan-600 font-bold"
		muted      = "text-muted"
		staged     = "text-green-500 font-bold"
		modified   = "text-yellow-500 font-bold"
		untracked  = "text-purple-500 font-bold"
		conflicted = "text-red-600 font-bold underline"
		deleted    = "text-red-500 font-bold"
		renamed    = "text-blue-500 font-bold"
	)

	legend := func(sym, style, label string) api.Text {
		return clicky.Text("  ").
			Append(sym, style).
			Append("  ", "").
			Append(label, muted)
	}

	t := clicky.Text("gavel status", heading).Space().
		Append("— list changed files grouped by scope", muted).NewLine().NewLine().
		Append("Shows one row per file using ", "").
		Append("Starship git_status", "italic").
		Append(" symbols, plus line deltas, the working-tree age, inferred scopes, and repomap findings (Kubernetes refs, architecture violations).", "").
		NewLine().
		Append("When the last ", "").
		Append("gavel test", "italic").
		Append("/", "").
		Append("gavel lint", "italic").
		Append(" run left failures, a ", "").
		Append("Problems", "font-bold").
		Append(" section lists them (file · message). It caps each file by default — pass ", "").
		Append("-v", flagStyle).
		Append(" to show every error in full.", "").
		NewLine().
		Append("By default the listing is scoped to the current working directory. Pass a ", "").
		Append("[folder]", flagStyle).
		Append(" to scope to a different subdirectory of the repo, or ", "").
		Append(".", flagStyle).
		Append(" from the repo root for the whole repo.", "").
		NewLine().
		Append("Use ", "").
		Append("--ai", flagStyle).
		Append(" to add a one-line LLM summary of each file change.", muted).
		NewLine().NewLine().
		Append("SYMBOLS", heading).NewLine().
		Add(legend("+", staged, "staged")).NewLine().
		Add(legend("!", modified, "modified (unstaged)")).NewLine().
		Add(legend("?", untracked, "untracked")).NewLine().
		Add(legend("=", conflicted, "conflicted")).NewLine().
		Add(legend("✘", deleted, "deleted")).NewLine().
		Add(legend("»", renamed, "renamed / copied")).NewLine().NewLine().
		Append("FLAGS", heading).NewLine().
		Append("  --work-dir", flagStyle).Append("   path to a git repo (default: cwd)", muted).NewLine().
		Append("  --no-repomap", flagStyle).Append(" skip repomap enrichment (faster)", muted).NewLine().
		Append("  --ai", flagStyle).Append("         add one-line AI summaries per changed file", muted).NewLine().
		Append("  --ai-model", flagStyle).Append("   override the AI model used with --ai", muted).NewLine().
		Append("  -v", flagStyle).Append("           expand the Problems section to full test/lint logs", muted).NewLine().NewLine().
		Append("EXAMPLES", heading).NewLine().
		Append("  gavel status", flagStyle).Append("                 changes under cwd", muted).NewLine().
		Append("  gavel status .", flagStyle).Append("               whole repo (run from git root)", muted).NewLine().
		Append("  gavel status cmd/gavel", flagStyle).Append("       changes under cmd/gavel", muted).NewLine().
		Append("  gavel status --no-repomap", flagStyle).Append("    skip repomap lookup", muted).NewLine().
		Append("  gavel status --ai", flagStyle).Append("             include AI one-line file summaries", muted).NewLine().
		Append("  gavel status -v", flagStyle).Append("               show full test/lint error logs", muted).NewLine()

	return t
}

// Runtime fields remain sparse; only flags the operator changed enter the spec.
var statusAI = clickyai.AgentConfig{MaxConcurrent: 4, CacheTTL: 24 * time.Hour}
var statusAIFlags *pflag.FlagSet

func init() {
	statusCmd := clicky.AddNamedCommandWithContext("status", rootCmd, StatusOptions{}, runStatus)
	statusCmd.Use = "status [folder]"
	statusCmd.Args = cobra.MaximumNArgs(1)
	clickyai.BindFlags(statusCmd.Flags(), &statusAI)
	statusAIFlags = statusCmd.Flags()
}

func runStatus(parent context.Context, opts StatusOptions) (any, error) {
	ctx, stop := statusCommandContext(parent)
	defer stop()

	workDir, folderFilter, err := resolveStatusWorkDir(ctx, opts.WorkDir, opts.Args)
	if err != nil {
		return nil, err
	}

	verbose := clicky.Flags.LevelCount > 0

	if !opts.AI {
		result, err := status.Gather(workDir, status.Options{
			NoRepomap:    opts.NoRepomap,
			FolderFilter: folderFilter,
			Verbose:      verbose,
			Context:      ctx,
		})
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return result, nil
	}

	cfg, err := verify.LoadGavelConfig(workDir)
	if err != nil {
		return nil, err
	}
	saved, _, err := captainconfig.Load()
	if err != nil {
		return nil, fmt.Errorf("load saved AI defaults: %w", err)
	}
	summaryPrompt, err := status.ResolveSummaryPrompt(status.SummaryPromptOptions{
		Dir: workDir, Base: cfg.AI, Override: cfg.Status.Summary, Saved: saved,
		Request: clickyai.FlagSpec(statusAI, statusAIFlags),
	})
	if err != nil {
		return nil, err
	}

	gatherOpts := status.Options{
		NoRepomap:    opts.NoRepomap,
		FolderFilter: folderFilter,
		Verbose:      verbose,
		Context:      ctx,
	}

	result, err := status.GatherBase(workDir, gatherOpts)
	if err != nil {
		return nil, err
	}

	prompting.Prepare()
	result.PrepareAISummaries()

	// Render the status table through clicky's task manager so it owns the
	// terminal, ClearLines accounting, and the logger serializer — the AI
	// agent's per-call log lines then interleave cleanly instead of corrupting
	// an in-place redraw. The renderer paints result.Pretty() each tick; the
	// group's updates are folded into result via renderer.Apply.
	renderer := status.NewStatusRenderer(result)
	clickytask.SetLiveRenderer(renderer)
	defer clickytask.SetLiveRenderer(nil)

	updates := status.StreamAISummaries(ctx, status.SummaryOptions{
		WorkDir: workDir, Files: result.Files, MaxWorkers: statusAI.MaxConcurrent, Prompt: summaryPrompt,
		NewAgent: func(runtime captaincli.AIRuntimeResolved) (clickyai.Agent, error) {
			runtime.Config.CacheTTL, runtime.Config.CacheDBPath = statusAI.CacheTTL, statusAI.CacheDBPath
			runtime.Config.ProjectName = statusAI.ProjectName
			return clickyai.NewAgent(runtime.Config)
		},
	})
	for update := range updates {
		renderer.Apply(update)
	}
	clicky.WaitForGlobalCompletion()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return nil, nil
}

func statusCommandContext(parent context.Context) (context.Context, func()) {
	ctx, stopSignals := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	stopTasks := context.AfterFunc(ctx, func() {
		stopSignals()
		clicky.CancelAllGlobalTasks()
	})
	return ctx, func() {
		cancelled := ctx.Err() != nil
		stopTasks()
		stopSignals()
		if cancelled {
			clicky.CancelAllGlobalTasks()
		}
	}
}

// resolveStatusWorkDir resolves the git root to scan and the optional
// folder-relative-to-root filter. The first return is always the git root so
// status enrichment (numstat, repomap, snapshot) sees the full repo. The
// second return is a slash-separated path relative to the git root, or "" if
// no scoping is requested.
//
//   - workDirFlag is the value of --work-dir (may be empty).
//   - args is the positional argument list (0 or 1 entry per cobra config).
//
// When no positional arg is given the filter defaults to the current working
// directory, so `gavel status` from a subdirectory shows only that subtree.
// Pass `.` from the repo root to see the whole repo.
func resolveStatusWorkDir(ctx context.Context, workDirFlag string, args []string) (string, string, error) {
	workDir := workDirFlag
	if workDir == "" {
		wd, err := getWorkingDir(ctx)
		if err != nil {
			return "", "", err
		}
		workDir = wd
	}

	root := repomap.FindGitRoot(workDir)
	if root == "" {
		root = workDir
	}

	target := workDir
	if len(args) == 1 && args[0] != "" {
		target = args[0]
		if !filepath.IsAbs(target) {
			cwd, err := getWorkingDir(ctx)
			if err != nil {
				return "", "", err
			}
			target = filepath.Join(cwd, target)
		}
	}

	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", "", fmt.Errorf("resolve status path: %w", err)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", "", fmt.Errorf("resolve git root: %w", err)
	}

	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return "", "", fmt.Errorf("resolve status path relative to git root: %w", err)
	}
	rel = filepath.ToSlash(rel)
	if rel == "." {
		rel = ""
	}
	if strings.HasPrefix(rel, "../") || rel == ".." {
		return "", "", fmt.Errorf("path %q is outside git repository %q", absTarget, absRoot)
	}

	return absRoot, rel, nil
}
