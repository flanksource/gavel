package commit

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/changereport"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
)

// PushMode selects the commits --push publishes and seeds the PR from.
type PushMode string

const (
	// PushModeCommits publishes the commits ahead of the branch's upstream.
	PushModeCommits PushMode = ""
	// PushModeBranch publishes the whole branch: every commit ahead of the
	// default branch, so an already-pushed branch can still get its PR.
	PushModeBranch PushMode = "branch"
)

// pushTargetKind tags how we arrived at the chosen branch to push to.
type pushTargetKind int

const (
	pushTargetNone        pushTargetKind = iota
	pushTargetBranchMatch                // open PR's head branch equals local branch
	pushTargetAncestorPR                 // open PR's head is ancestor of HEAD — fast-forward safe
	pushTargetNewPR                      // create a new PR
)

type pushTarget struct {
	kind pushTargetKind
	pr   *github.PRListItem // populated for BranchMatch / AncestorPR
}

// pushFlags lets tests intercept the network/git side-effects without
// spinning up GitHub and git servers.
type pushDeps struct {
	searchPRs           func(github.Options, github.PRSearchOptions) (github.PRSearchResults, *github.RateLimit, error)
	defaultBranch       func(github.Options) (string, error)
	createPR            func(github.Options, model.CreatePRInput) (*model.CreatePRResult, error)
	isAncestor          func(workDir, ref, head string) bool
	gitPush             func(workDir, refspec string) error
	rebaseOnto          func(workDir, upstreamBranch string) error
	pickPR              func(ctx context.Context, header string, prs []github.PRListItem) (pushTarget, error)
	generatePRPrompt    func(ctx context.Context, in PRContentInput) (PRContent, error)
	aheadCommits        func(workDir, branch, defaultBase string) ([]CommitResult, error)
	confirmProtectedRef func(branch string) bool
	enableAutoMerge     func(github.Options, *model.CreatePRResult, string) error
	// changeReport runs pr.report.command; markdownPlatform is the PR host's Markdown.
	changeReport     func(ctx context.Context, workDir, command, base, head string) (changereport.Report, error)
	markdownPlatform api.MarkdownPlatform
}

func defaultPushDeps(ctx context.Context, opts Options) pushDeps {
	var pushedHead string
	return pushDeps{
		searchPRs:     github.SearchPRs,
		defaultBranch: github.DefaultBranch,
		createPR:      github.CreatePR,
		isAncestor:    gitIsAncestor,
		gitPush: func(workDir, refspec string) error {
			if err := runGitPush(ctx, remoteRef{WorkDir: workDir, Remote: opts.target.remoteName(), Ref: refspec, ForceWithLease: opts.ForceWithLease}); err != nil {
				return err
			}
			source, _, _ := strings.Cut(refspec, ":")
			head, err := gitRevList(workDir, source, "-1")
			if err != nil || len(head) == 0 {
				return fmt.Errorf("read the pushed head %q: %w", source, err)
			}
			pushedHead = head[0]
			return nil
		},
		rebaseOnto: func(workDir, branch string) error {
			return rebaseOnto(ctx, remoteRef{WorkDir: workDir, Remote: opts.target.remoteName(), Ref: branch})
		},
		pickPR:           choosePR,
		generatePRPrompt: GeneratePRContent,
		changeReport:     runChangeReport,
		aheadCommits:     loadAheadCommits,
		confirmProtectedRef: func(branch string) bool {
			return confirmProtectedBranchPush(ctx, branch)
		},
		enableAutoMerge: func(ghOpts github.Options, pr *model.CreatePRResult, method string) error {
			if ghOpts.Repo == "" {
				ghOpts.Repo = opts.target.repo
			}
			return enableAutoMergeAtHead(ctx, ghOpts, pr, method, pushedHead)
		},
	}
}

var autoMergeHeadPoll = struct{ Interval, Timeout time.Duration }{500 * time.Millisecond, 30 * time.Second}

// enableAutoMergeAtHead enables auto-merge pinned to the head this run pushed:
// GitHub learns of a push asynchronously, so it waits until the PR reports that
// head and retries the "expected head oid" rejection a lagging read still yields.
func enableAutoMergeAtHead(ctx context.Context, opts github.Options, pr *model.CreatePRResult, method, head string) error {
	deadline := time.Now().Add(autoMergeHeadPoll.Timeout)
	verified := false
	for {
		info, err := github.FetchPR(opts, pr.Number)
		if err != nil {
			return fmt.Errorf("read PR #%d before enabling auto-merge: %w", pr.Number, err)
		}
		if head == "" || info.HeadRefOID == head {
			nodeID := pr.NodeID
			if nodeID == "" {
				nodeID = info.NodeID
			}
			if !verified {
				check := provider.AutoMergeCheck{Dir: opts.WorkDir, Number: pr.Number, PR: func() (*model.PRInfo, error) { return info, nil },
					Issues: func() ([]model.PRComment, error) { return github.ClosingIssues(opts, nodeID) }}
				if err := provider.VerifyAutoMerge(ctx, check); err != nil {
					return err
				}
				verified, deadline = true, time.Now().Add(autoMergeHeadPoll.Timeout)
			}
			err = github.EnableAutoMerge(opts, github.MergeOptions{NodeID: nodeID, Method: method, HeadSHA: head})
			if err == nil || head == "" || !strings.Contains(err.Error(), "expected head oid") {
				return err
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("PR #%d did not report pushed head %s within %s (reports %s)", pr.Number, head, autoMergeHeadPoll.Timeout, info.HeadRefOID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(autoMergeHeadPoll.Interval):
		}
	}
}

// protectedBranches are remote branches gavel will never push to without
// explicit user confirmation. These are the names commonly configured as
// branch-protected on GitHub; pushing directly to them bypasses PR review.
var protectedBranches = map[string]bool{
	"main":    true,
	"master":  true,
	"develop": true,
	"trunk":   true,
}

func isProtectedBranch(name string) bool {
	return protectedBranches[strings.ToLower(strings.TrimSpace(name))]
}

// confirmProtectedBranchPush prompts the user before pushing to a
// protected remote branch. Returns true if the user confirmed.
func confirmProtectedBranchPush(ctx context.Context, branch string) bool {
	header := fmt.Sprintf("Pushing to protected branch %q bypasses PR review. Proceed?", branch)
	idx, ok := promptSelectIndex(ctx, header, []string{
		fmt.Sprintf("No, cancel push to %s", branch),
		fmt.Sprintf("Yes, push directly to %s", branch),
	})
	if !ok {
		return false
	}
	return idx == 1
}

// pushDepsForTest, when non-nil, replaces defaultPushDeps() inside
// pushAfterCommit. Only set from tests that drive Run() end-to-end and
// need to swap GitHub/git side effects.
var pushDepsForTest *pushDeps

// pushAfterCommit runs the push/PR flow after a successful commit (or in
// dry-run, simulates it). Called once per `Run` invocation — if CommitAll
// produced several commits, we still push the final HEAD once.
//
// When result.Commits is empty (i.e. --push was used with nothing staged),
// pushAfterCommit falls back to local commits ahead of upstream so there's
// still something to seed PR title/body generation with. If HEAD has no
// commits ahead of upstream either, returns ErrNothingToPush.
func pushAfterCommit(ctx context.Context, opts Options, result *Result) error {
	if err := opts.resolveTarget(); err != nil {
		return err
	}
	var deps pushDeps
	if pushDepsForTest != nil {
		deps = *pushDepsForTest
	} else {
		var err error
		deps, err = providerPushDeps(ctx, opts)
		if err != nil {
			return err
		}
	}
	return pushWithDeps(ctx, opts, result, deps)
}

func pushWithDeps(ctx context.Context, opts Options, result *Result, deps pushDeps) error {
	if result == nil {
		return nil
	}

	if err := opts.resolveTarget(); err != nil {
		return err
	}
	ghOpts, err := opts.pushGithubOptions()
	if err != nil {
		return err
	}
	branch, err := gitCurrentBranch(opts.WorkDir)
	if err != nil {
		return fmt.Errorf("resolve current branch: %w", err)
	}
	if branch == "" {
		return fmt.Errorf("cannot push from detached HEAD")
	}

	prSeed := result
	if len(result.Commits) == 0 || opts.PushMode == PushModeBranch || opts.Target != "" {
		base, baseErr := opts.pushBase(deps, ghOpts)
		if baseErr != nil {
			return fmt.Errorf("resolve default branch: %w", baseErr)
		}
		baseRef := ""
		if base != "" {
			baseRef = opts.target.remoteName() + "/" + base
		}
		// An empty branch makes the ahead base the default branch rather
		// than the branch's own upstream.
		aheadBranch := branch
		if opts.PushMode == PushModeBranch || opts.Target != "" {
			aheadBranch = ""
		}
		if opts.Target != "" && !validRef(opts.WorkDir, baseRef) {
			return fmt.Errorf("--target base %q is not available locally; fetch %s first", baseRef, opts.target.remoteName())
		}
		ahead, aErr := deps.aheadCommits(opts.WorkDir, aheadBranch, baseRef)
		if aErr != nil {
			return fmt.Errorf("read ahead commits: %w", aErr)
		}
		if opts.DryRun && !result.PushOnly {
			for _, c := range result.Commits {
				if c.Hash == "" {
					ahead = append(ahead, c)
				}
			}
		}
		if len(ahead) == 0 {
			return ErrNothingToPush
		}
		prSeed = &Result{Commits: ahead}
		if len(result.Commits) == 0 {
			result.Commits = ahead
			// In dry-run mode, runSingleCommit/runCommitAll would have printed
			// the commit preview; here we print it ourselves so the user sees
			// what's about to be pushed before the "would push ..." line.
			if opts.DryRun {
				printDryRunPreview(result)
			}
		}
	}

	if opts.PushBranch != "" {
		if err := pushHEADTo(opts, deps, opts.PushBranch); err != nil {
			return err
		}
		logger.Infof("Pushed %s to %s", branch, opts.PushBranch)
		return nil
	}

	if opts.target.head != "" {
		branch = opts.target.head
	}
	target, candidates, err := decidePushTarget(opts, ghOpts, branch, deps)
	if err != nil {
		return err
	}

	if target.kind == pushTargetAncestorPR && len(candidates) > 1 {
		target, err = deps.pickPR(ctx, "Multiple open PRs could accept this push — select one:", candidates)
		if err != nil {
			return fmt.Errorf("pick PR: %w", err)
		}
		if target.kind == pushTargetNone {
			return fmt.Errorf("push cancelled")
		}
	}

	var pushed *PushedPR
	switch target.kind {
	case pushTargetBranchMatch:
		pushed, err = executeExistingPRPush(opts, ghOpts, deps, target.pr, "branch-match")
	case pushTargetAncestorPR:
		pushed, err = executeExistingPRPush(opts, ghOpts, deps, target.pr, "ancestor-match")
	case pushTargetNewPR:
		pushed, err = executeNewPRPush(ctx, opts, ghOpts, deps, branch, prSeed)
	}
	result.PR = pushed
	return err
}

func decidePushTarget(opts Options, ghOpts github.Options, branch string, deps pushDeps) (pushTarget, []github.PRListItem, error) {
	prs, _, err := deps.searchPRs(ghOpts, github.PRSearchOptions{
		Author: "@me",
		State:  "open",
	})
	if err != nil {
		return pushTarget{}, nil, fmt.Errorf("search open PRs: %w", err)
	}
	if opts.target.base != "" {
		matching := make(github.PRSearchResults, 0, len(prs))
		for _, pr := range prs {
			if pr.Target == opts.target.base {
				matching = append(matching, pr)
			}
		}
		prs = matching
	}

	for i := range prs {
		if prs[i].Source == branch {
			return pushTarget{kind: pushTargetBranchMatch, pr: &prs[i]}, nil, nil
		}
	}

	if opts.target.head != "" {
		return pushTarget{kind: pushTargetNewPR}, nil, nil
	}
	opts.WorkDir = ghOpts.WorkDir
	cands := findAncestorPRs(opts, prs, deps.isAncestor)
	switch len(cands) {
	case 0:
		return pushTarget{kind: pushTargetNewPR}, nil, nil
	case 1:
		return pushTarget{kind: pushTargetAncestorPR, pr: &cands[0]}, cands, nil
	default:
		return pushTarget{kind: pushTargetAncestorPR}, cands, nil
	}
}

func findAncestorPRs(opts Options, prs github.PRSearchResults, isAncestor func(string, string, string) bool) []github.PRListItem {
	var out []github.PRListItem
	for _, pr := range prs {
		if pr.Source == "" {
			continue
		}
		// The PR head must exist locally on the selected remote; if it doesn't,
		// skip rather than failing — that PR isn't a clean target.
		ref := opts.target.remoteName() + "/" + pr.Source
		if isAncestor(opts.WorkDir, ref, "HEAD") {
			out = append(out, pr)
		}
	}
	return out
}

// executeExistingPRPush pushes HEAD to an open PR's head branch. A PR whose
// auto-merge could not be enabled is returned with the error, since the push
// already landed.
func executeExistingPRPush(opts Options, ghOpts github.Options, deps pushDeps, pr *github.PRListItem, reason string) (*PushedPR, error) {
	if opts.DryRun {
		fmt.Fprintf(dryRunOutput, "would push HEAD:%s (%s → PR #%d %s; remote %s)\n", pr.Source, reason, pr.Number, pr.URL, opts.target.remoteName())
		if opts.AutoMerge {
			fmt.Fprintf(dryRunOutput, "would enable auto-merge (%s) on PR #%d\n", opts.MergeType, pr.Number)
		}
		return nil, nil
	}
	if err := pushHEADTo(opts, deps, pr.Source); err != nil {
		return nil, err
	}
	logger.Infof("Pushed to PR #%d (%s): %s", pr.Number, pr.Source, pr.URL)
	pushed := &PushedPR{Number: pr.Number, URL: pr.URL, Title: pr.Title, Base: pr.Target, Branch: pr.Source}
	if opts.AutoMerge {
		existing := &model.CreatePRResult{Number: pr.Number, URL: pr.URL, Title: pr.Title, Base: pr.Target}
		if err := deps.enableAutoMerge(ghOpts, existing, opts.MergeType); err != nil {
			return pushed, fmt.Errorf("enable auto-merge on PR #%d: %w", pr.Number, err)
		}
		logger.Infof("Enabled auto-merge (%s) on PR #%d", opts.MergeType, pr.Number)
	}
	printExistingPRSummary(pr)
	return pushed, nil
}

// pushHEADTo rebases HEAD onto origin/<branch> and pushes it there, confirming
// first when branch is protected.
func pushHEADTo(opts Options, deps pushDeps, branch string) error {
	refspec := "HEAD:" + branch
	if opts.DryRun {
		fmt.Fprintf(dryRunOutput, "would push %s (remote %s)\n", refspec, opts.target.remoteName())
		return nil
	}
	if isProtectedBranch(branch) && !deps.confirmProtectedRef(branch) {
		return fmt.Errorf("push to protected branch %q cancelled", branch)
	}
	if err := deps.rebaseOnto(opts.WorkDir, branch); err != nil {
		return err
	}
	if err := deps.gitPush(opts.WorkDir, refspec); err != nil {
		return fmt.Errorf("git push %s: %w", refspec, err)
	}
	return nil
}

// executeNewPRPush pushes HEAD and opens a PR for it, returning the PR. A PR
// that opened but whose auto-merge could not be enabled is returned with the
// error, since it exists either way.
func executeNewPRPush(ctx context.Context, opts Options, ghOpts github.Options, deps pushDeps, branch string, result *Result) (*PushedPR, error) {
	base, baseErr := opts.pushBase(deps, ghOpts)
	if baseErr != nil {
		return nil, fmt.Errorf("resolve default branch: %w", baseErr)
	}

	prIn := PRContentInput{
		Commits: commitInputsFromResults(result.Commits), Options: opts,
	}
	content, err := prContent(ctx, opts, deps, prIn, opts.target.remoteName()+"/"+base)
	if err != nil {
		return nil, fmt.Errorf("generate PR title/body: %w", err)
	}

	// When the user is on a protected branch (e.g. main/master), pushing
	// HEAD:main bypasses review entirely. Use the AI-suggested branch
	// name as the head ref instead so the new PR is opened from a fresh
	// topic branch.
	headBranch := branch
	if opts.target.head != "" {
		headBranch = opts.target.head
	} else if isProtectedBranch(branch) || branch == base {
		if content.Branch == "" {
			return nil, fmt.Errorf("on protected branch %q, but AI did not suggest a branch name", branch)
		}
		headBranch = content.Branch
	}
	if headBranch == base {
		return nil, fmt.Errorf("PR topic branch %q must differ from base", headBranch)
	}
	refspec := "HEAD:" + headBranch

	if opts.DryRun {
		fmt.Fprintf(dryRunOutput, "would push %s and open PR against %s (remote %s)\n", refspec, base, opts.target.remoteName())
		fmt.Fprintf(dryRunOutput, "title: %s\n", content.Title)
		if content.Body != "" {
			fmt.Fprintf(dryRunOutput, "body:\n%s\n", content.Body)
		}
		if opts.AutoMerge {
			fmt.Fprintf(dryRunOutput, "would enable auto-merge (%s) on the new PR\n", opts.MergeType)
		}
		return nil, nil
	}

	// Guard against pushing directly to a protected remote branch. This
	// only fires when the LLM-suggested branch (or the user's current
	// branch on the non-protected path) collides with main/master/etc.
	if isProtectedBranch(headBranch) {
		if !deps.confirmProtectedRef(headBranch) {
			return nil, fmt.Errorf("push to protected branch %q cancelled", headBranch)
		}
	}

	// Skip the rebase when we're pushing to a brand-new branch derived
	// from HEAD: there's nothing remote to reconcile against.
	if headBranch == branch || opts.Target != "" {
		if err := deps.rebaseOnto(opts.WorkDir, base); err != nil {
			return nil, err
		}
	}

	if err := deps.gitPush(opts.WorkDir, refspec); err != nil {
		return nil, fmt.Errorf("git push %s: %w", refspec, err)
	}

	created, err := deps.createPR(ghOpts, model.CreatePRInput{
		Title: content.Title,
		Body:  content.Body,
		Head:  headBranch,
		Base:  base,
	})
	if err != nil {
		return nil, fmt.Errorf("create PR: %w", err)
	}
	logger.Infof("Opened PR #%d against %s: %s", created.Number, created.Base, created.URL)
	pushed := &PushedPR{Number: created.Number, URL: created.URL, Title: created.Title, Base: created.Base, Branch: headBranch, Created: true}

	if opts.AutoMerge {
		if err := deps.enableAutoMerge(ghOpts, created, opts.MergeType); err != nil {
			return pushed, fmt.Errorf("enable auto-merge on PR #%d: %w", created.Number, err)
		}
		logger.Infof("Enabled auto-merge (%s) on PR #%d", opts.MergeType, created.Number)
	}

	printNewPRSummary(created, content)
	return pushed, nil
}

// printNewPRSummary renders the just-opened PR's title, URL, and body on
// stdout. Replaces the trailing commit re-print: the user already saw
// "Committed <hash> ..." per commit, what they actually want at the end
// is the PR they just opened.
func printNewPRSummary(created *model.CreatePRResult, content PRContent) {
	if created == nil {
		return
	}
	t := clicky.Text(fmt.Sprintf("PR #%d", created.Number), "font-bold text-green-600").
		Space().Append(content.Title, "font-bold").NewLine().
		Append(created.URL, "text-muted").NewLine()
	if body := strings.TrimSpace(content.Body); body != "" {
		t = t.NewLine().Append(body, "")
	}
	fmt.Println(t.ANSI())
}

// printExistingPRSummary renders the target PR's title and URL after a
// successful push to an existing PR. PRListItem has no body field, so
// only title + URL are shown.
func printExistingPRSummary(pr *github.PRListItem) {
	if pr == nil {
		return
	}
	t := clicky.Text(fmt.Sprintf("PR #%d", pr.Number), "font-bold text-green-600").
		Space().Append(pr.Title, "font-bold").NewLine().
		Append(pr.URL, "text-muted").NewLine()
	fmt.Println(t.ANSI())
}

// --- git helpers ---

func gitCurrentBranch(workDir string) (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	if workDir != "" {
		cmd.Dir = workDir
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git branch --show-current: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func gitIsAncestor(workDir, ref, head string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", ref, head)
	if workDir != "" {
		cmd.Dir = workDir
	}
	err := cmd.Run()
	if err == nil {
		return true
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return false
	}
	logger.V(2).Infof("git merge-base --is-ancestor %s %s: %v", ref, head, err)
	return false
}

// --- PR picker ---

func choosePR(ctx context.Context, header string, prs []github.PRListItem) (pushTarget, error) {
	items := make([]string, len(prs)+1)
	for i, pr := range prs {
		items[i] = fmt.Sprintf("#%d  %s  (%s → %s)", pr.Number, pr.Title, pr.Source, pr.Target)
	}
	items[len(prs)] = "Create new PR"
	index, ok := promptSelectIndex(ctx, header, items)
	if !ok {
		return pushTarget{kind: pushTargetNone}, nil
	}
	if index == len(prs) {
		return pushTarget{kind: pushTargetNewPR}, nil
	}
	return pushTarget{kind: pushTargetAncestorPR, pr: &prs[index]}, nil
}
