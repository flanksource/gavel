package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/captain/pkg/aiflags"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/flags"
	"github.com/flanksource/commons/logger"
	commitpkg "github.com/flanksource/gavel/commit"
	prcreate "github.com/flanksource/gavel/pr/create"
	"github.com/flanksource/gavel/pr/model"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/spf13/cobra"
)

var (
	prCreateBase     string
	prCreateDraft    bool
	prCreateMainline int
	prCreateRepo     string
	prCreateModel    string
	prCreateNoCache  bool
)

// newPRCreateCmd builds `pr create` for one generated root: cobra hangs a command under one parent.
func newPRCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <SHA> [SHA...]",
		Short: "Cherry-pick commits onto --base without a checkout and open a PR",
		Long: `Open a PR from existing commits — the gavel alternative to gh pr create
for the "one commit, one PR" flow.

Cherry-picks each <SHA>, in the order given, onto --base (default: .gavel.yaml
pr.base, else origin's default branch) inside the repository's object store — no worktree
or checkout, so your working tree is untouched. A --base of <remote>/<branch>
(e.g. zim/main) pushes the topic branch to that remote and opens the PR in its
repository against <branch>. The PR title, body, and branch name are generated
by an LLM from the commits (never hand-rolled) — override the model with
--model. On a cherry-pick conflict nothing is pushed and the conflicted files
are listed.

For committing your current changes and opening a PR in one step, use
'gavel commit -p' instead.

Examples:
  gavel pr create HEAD                 # PR from the tip commit
  gavel pr create abc1234              # PR from a specific commit
  gavel pr create abc1234 def5678      # PR from two commits, picked in order
  gavel pr create HEAD --base main     # branch from a different base
  gavel pr create HEAD --base zim/main # PR into the zim remote's repository
  gavel pr create HEAD --draft         # open as a draft
  gavel pr create <merge-sha> --mainline 1   # cherry-pick a merge commit`,
		SilenceUsage: true,
		Args:         cobra.MinimumNArgs(1),
		RunE:         runPRCreate,
	}
	cmd.Flags().StringVar(&prCreateBase, "base", "", "Base ref to branch from; <remote>/<branch> targets that remote (default: .gavel.yaml pr.base, else origin's default branch)")
	cmd.Flags().BoolVar(&prCreateDraft, "draft", false, "Open as draft PR")
	cmd.Flags().IntVar(&prCreateMainline, "mainline", 0, "Mainline parent for cherry-picking a merge commit (1-based)")
	cmd.Flags().StringVarP(&prCreateRepo, "repo", "R", "", "GitHub owner/repo or hosted Azure DevOps repository URL (must match the --base remote)")
	cmd.Flags().StringVar(&prCreateModel, "model", "", "Override the LLM model used for PR title/body/branch")
	cmd.Flags().BoolVar(&prCreateNoCache, "no-cache", false, "Disable LLM response cache")
	flags.SetCategory(cmd.Flags().Lookup("model"), flags.CategoryModelSelection)
	flags.SetCategory(cmd.Flags().Lookup("no-cache"), flags.CategoryModelSelection)
	return cmd
}

func init() {
	clicky.RegisterSubCommandFn("pr", func(pr *cobra.Command) { pr.AddCommand(newPRCreateCmd()) }, clicky.SubCommandOptions{Plain: true})
}

func runPRCreate(cmd *cobra.Command, args []string) error {
	workDir, err := getWorkingDir(cmd.Context())
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}
	repoRoot, err := gitRepoRoot(workDir)
	if err != nil {
		return err
	}
	base, err := prcreate.ResolveBase(workDir, prCreateBase)
	if err != nil {
		return err
	}
	res, err := prcreate.Create(cmd.Context(), repoRoot, prcreate.Input{
		SHAs: args, Base: base, Draft: prCreateDraft, Mainline: prCreateMainline, Repo: prCreateRepo,
		Flags: modelFlagsFromCommand(aiflags.ModelFlags{Model: prCreateModel, NoCache: prCreateNoCache}, cmd),
		Deps:  prcreate.DefaultDeps(),
	})
	var conflict *prcreate.ConflictError
	if errors.As(err, &conflict) {
		printConflictHint(conflict)
	}
	if err != nil {
		return err
	}
	printPRCreateSummary(res.PR, res.Content)
	if err := testui.OpenBrowser(res.PR.URL); err != nil {
		logger.Warnf("open the new PR in a browser: %v", err)
	}
	return nil
}

func gitRepoRoot(workDir string) (string, error) {
	out, err := exec.Command("git", "-C", workDir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("locate repo root of %s: %s", workDir, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("locate repo root of %s: %w", workDir, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func printConflictHint(conflict *prcreate.ConflictError) {
	t := clicky.Text("cherry-pick conflict onto "+conflict.Base+" in:", "text-yellow-600").NewLine()
	for _, file := range conflict.Files {
		t = t.Append("  "+file, "font-bold").NewLine()
	}
	t = t.Append("rebase "+conflict.SHA[:8]+" onto "+conflict.Base+" and rerun with the rebased commit", "text-muted").NewLine()
	fmt.Println(t.ANSI())
}

func printPRCreateSummary(created *model.CreatePRResult, content commitpkg.PRContent) {
	t := clicky.Text(fmt.Sprintf("PR #%d", created.Number), "font-bold text-green-600").
		Space().Append(content.Title, "font-bold").NewLine().
		Append(created.URL, "text-muted").NewLine()
	if body := strings.TrimSpace(content.Body); body != "" {
		t = t.NewLine().Append(body, "")
	}
	fmt.Println(t.ANSI())
}
