package commit

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/linkeddeps"
)

var ErrLinkedDepsCancelled = errors.New("commit cancelled: staged manifest references a path outside the git root")

type LinkedDepDecision int

const (
	LinkedDepDecisionCancel LinkedDepDecision = iota
	LinkedDepDecisionIgnore
	LinkedDepDecisionUnstage
	LinkedDepDecisionUpgrade
)

// LinkedDepChoice carries the decider's decision plus any data needed to act
// on it. UpgradeVersion is populated only when Decision == LinkedDepDecisionUpgrade
// and is the tagged version (e.g. "v1.4.2") to pin in the require line.
type LinkedDepChoice struct {
	Decision       LinkedDepDecision
	UpgradeVersion string
}

type LinkedDepDecider func(ctx context.Context, v linkeddeps.Ref) (LinkedDepChoice, error)

type LinkedDepsParams struct {
	WorkDir     string
	GitRoot     string
	StagedFiles []string
	Changes     []stagedChange
	Mode        string
	Decider     LinkedDepDecider
}

var (
	interactiveLinkedDepDecider = runPromptLinkedDepDecider
)

// autoUnstageLinkedDepDecider answers every linked-dep violation with the
// default action (Unstage), without prompting. Used by `gavel commit -y`.
func autoUnstageLinkedDepDecider(_ context.Context, _ linkeddeps.Ref) (LinkedDepChoice, error) {
	return LinkedDepChoice{Decision: LinkedDepDecisionUnstage}, nil
}

// EvaluateLinkedDeps inspects the staged blob of each manifest in stagedFiles
// and returns every local reference whose resolved filesystem target escapes
// gitRoot. stagedFiles MUST be repo-relative paths as reported by
// `git diff --cached --name-only`. deletedFiles lists paths staged for deletion;
// those manifests are skipped because deletion cannot introduce a bad
// reference.
func EvaluateLinkedDeps(workDir, gitRoot string, stagedFiles, deletedFiles []string) ([]linkeddeps.Ref, error) {
	if len(stagedFiles) == 0 {
		return nil, nil
	}
	deleted := make(map[string]struct{}, len(deletedFiles))
	for _, d := range deletedFiles {
		deleted[d] = struct{}{}
	}

	var violations []linkeddeps.Ref
	for _, rel := range stagedFiles {
		if _, isDel := deleted[rel]; isDel || !linkeddeps.IsManifest(rel) {
			continue
		}
		blob, err := readStagedBlob(workDir, rel)
		if err != nil {
			return nil, err
		}
		vs, err := linkeddeps.ParseManifest(gitRoot, rel, blob)
		if err != nil {
			return nil, err
		}
		violations = append(violations, vs...)
	}
	return violations, nil
}

// readStagedBlob returns the contents of path as staged in the index.
func readStagedBlob(workDir, path string) ([]byte, error) {
	cmd := exec.Command("git", "show", ":"+path)
	cmd.Dir, cmd.Env = workDir, gitIndexEnv(workDir)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git show :%s: %w: %s", path, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// readHeadBlob returns the contents of path as stored in HEAD. The boolean is
// false when the repository has no HEAD yet or the path does not exist there.
func readHeadBlob(workDir, path string) ([]byte, bool, error) {
	cmd := exec.Command("git", "show", "HEAD:"+path)
	cmd.Dir = workDir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if missingHeadBlob(msg) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("git show HEAD:%s: %w: %s", path, err, msg)
	}
	return out, true, nil
}

func missingHeadBlob(stderr string) bool {
	return strings.Contains(stderr, "does not exist in 'HEAD'") ||
		strings.Contains(stderr, "exists on disk, but not in 'HEAD'") ||
		strings.Contains(stderr, "invalid object name 'HEAD'") ||
		strings.Contains(stderr, "bad revision 'HEAD'") ||
		strings.Contains(stderr, "Not a valid object name HEAD") ||
		strings.Contains(stderr, "not a valid object name HEAD")
}

// EvaluateLinkedDepsAgainstHEAD returns only the linked-dependency violations
// that are newly introduced or changed relative to HEAD for the staged
// changeset. Pre-existing violations in HEAD are ignored so unrelated manifest
// edits do not get blocked by old state.
func EvaluateLinkedDepsAgainstHEAD(workDir, gitRoot string, changes []stagedChange) ([]linkeddeps.Ref, error) {
	if len(changes) == 0 {
		return nil, nil
	}

	var out []linkeddeps.Ref
	for _, change := range changes {
		rel := change.Path
		if rel == "" {
			rel = change.PreviousPath
		}
		if rel == "" || change.Status == "deleted" || !linkeddeps.IsManifest(rel) {
			continue
		}

		stagedBlob, err := readStagedBlob(workDir, rel)
		if err != nil {
			return nil, err
		}
		stagedViolations, err := linkeddeps.ParseManifest(gitRoot, rel, stagedBlob)
		if err != nil {
			return nil, err
		}
		if len(stagedViolations) == 0 {
			continue
		}

		headPath := rel
		if change.PreviousPath != "" && linkeddeps.IsManifest(change.PreviousPath) {
			headPath = change.PreviousPath
		}

		headBlob, ok, err := readHeadBlob(workDir, headPath)
		if err != nil {
			return nil, err
		}

		var headViolations []linkeddeps.Ref
		if ok {
			headViolations, err = linkeddeps.ParseManifest(gitRoot, headPath, headBlob)
			if err != nil {
				return nil, err
			}
		}

		out = append(out, newLinkedDepViolations(stagedViolations, headViolations)...)
	}
	return out, nil
}

func newLinkedDepViolations(staged, head []linkeddeps.Ref) []linkeddeps.Ref {
	if len(staged) == 0 {
		return nil
	}
	if len(head) == 0 {
		return staged
	}

	seen := make(map[linkeddeps.RefKey]struct{}, len(head))
	for _, v := range head {
		seen[v.Key()] = struct{}{}
	}

	out := make([]linkeddeps.Ref, 0, len(staged))
	for _, v := range staged {
		if _, ok := seen[v.Key()]; ok {
			continue
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// RunLinkedDepsCheck evaluates staged manifests, prompts for each newly
// introduced or changed violation relative to HEAD, and applies the user's
// choice. The Mode field follows the same idiom as the gitignore check:
// "prompt" (default), "fail", or "skip"; non-TTY prompts without an injected
// Decider escalate to "fail".
func RunLinkedDepsCheck(ctx context.Context, p LinkedDepsParams) (CheckOutcome, error) {
	mode, err := normalizeCheckMode(p.Mode, "--precommit")
	if err != nil {
		return CheckOutcome{}, err
	}
	if mode == CheckModeSkip {
		return CheckOutcome{}, nil
	}

	violations, err := evaluateLinkedDepsForCheck(p)
	if err != nil {
		return CheckOutcome{}, err
	}
	if len(violations) == 0 {
		return CheckOutcome{}, nil
	}

	if mode == IgnoreCheckModePrompt && p.Decider == nil && !stdinIsTerminal() && !prompt.HasInteractiveSink() {
		logger.Warnf("linked-deps check: stdin is not a terminal; escalating to --precommit=fail")
		mode = IgnoreCheckModeFail
	}

	switch mode {
	case IgnoreCheckModeFail:
		return CheckOutcome{}, formatLinkedDepsError(violations)
	case IgnoreCheckModePrompt:
	default:
		return CheckOutcome{}, fmt.Errorf("unknown --precommit mode: %q", mode)
	}

	decider := p.Decider
	if decider == nil {
		decider = interactiveLinkedDepDecider
	}

	unstage := make(map[string]struct{})
	upgrades := make(map[string][]goModUpgrade) // keyed by violation.File
	for _, v := range violations {
		choice, err := decider(ctx, v)
		if err != nil {
			return CheckOutcome{}, fmt.Errorf("linked-deps prompt: %w", err)
		}
		switch choice.Decision {
		case LinkedDepDecisionCancel:
			return CheckOutcome{Cancelled: true}, nil
		case LinkedDepDecisionIgnore:
			continue
		case LinkedDepDecisionUnstage:
			unstage[v.File] = struct{}{}
		case LinkedDepDecisionUpgrade:
			upgrades[v.File] = append(upgrades[v.File], goModUpgrade{
				OldPath:    v.Name,
				OldVersion: v.OldVersion,
				OldTarget:  v.Target,
				NewVersion: choice.UpgradeVersion,
			})
		}
	}

	outcome := CheckOutcome{}

	if len(unstage) > 0 {
		files := make([]string, 0, len(unstage))
		for f := range unstage {
			files = append(files, f)
		}
		if err := resetFiles(ctx, p.WorkDir, files); err != nil {
			return CheckOutcome{}, fmt.Errorf("unstage: %w", err)
		}
		outcome.Unstaged = files
	}

	if len(upgrades) > 0 {
		gitRoot := rootOrWorkDir(p)
		for file, ups := range upgrades {
			if err := applyGoModReplaceUpgrade(ctx, p.WorkDir, gitRoot, file, ups); err != nil {
				return outcome, fmt.Errorf("apply go.mod upgrade for %s: %w", file, err)
			}
			outcome.Upgraded = append(outcome.Upgraded, file)
			outcome.PendingRestores = append(outcome.PendingRestores, pendingRestore{
				GoModFile: file,
				Replaces:  ups,
			})
		}
	}

	return outcome, nil
}

func evaluateLinkedDepsForCheck(p LinkedDepsParams) ([]linkeddeps.Ref, error) {
	gitRoot := rootOrWorkDir(p)
	if len(p.Changes) > 0 {
		return EvaluateLinkedDepsAgainstHEAD(p.WorkDir, gitRoot, p.Changes)
	}
	return EvaluateLinkedDeps(p.WorkDir, gitRoot, p.StagedFiles, deletedPaths(p.Changes))
}

func rootOrWorkDir(p LinkedDepsParams) string {
	if p.GitRoot != "" {
		return p.GitRoot
	}
	return p.WorkDir
}

func deletedPaths(changes []stagedChange) []string {
	var out []string
	for _, c := range changes {
		if c.Status == "deleted" {
			out = append(out, c.Path)
		}
	}
	return out
}

func formatLinkedDepsError(violations []linkeddeps.Ref) error {
	lines := []string{"staged manifests reference paths outside the git root:"}
	for _, v := range violations {
		lines = append(lines, fmt.Sprintf("  - %s: %s %q -> %s (raw: %s)",
			v.File, v.Kind, v.Name, v.Resolved, v.Target))
	}
	return errors.New(strings.Join(lines, "\n"))
}

func runPromptLinkedDepDecider(ctx context.Context, v linkeddeps.Ref) (LinkedDepChoice, error) {
	header := fmt.Sprintf("%s in %s: %q -> %s (outside git root)",
		v.Kind, v.File, v.Name, v.Resolved)

	// Top-level loop: redraws the menu when the Upgrade sub-flow is declined
	// or the version lookup fails.
	for {
		items, decisions := buildLinkedDepMenu(v)
		idx, ok := promptSelectIndex(ctx, header, items)
		if !ok {
			return LinkedDepChoice{Decision: LinkedDepDecisionCancel}, nil
		}
		picked := decisions[idx]
		if picked != LinkedDepDecisionUpgrade {
			return LinkedDepChoice{Decision: picked}, nil
		}

		logger.Infof("Resolving latest tagged version for %s …", v.Name)
		version, err := lookupLatestGoVersion(ctx, v.Name)
		if err != nil {
			logger.Warnf("upgrade lookup failed for %s: %v — choose another action", v.Name, err)
			continue
		}

		confirm := fmt.Sprintf("Upgrade %s from %s to %s?", v.Name, v.Target, version)
		confirmItems := []string{
			fmt.Sprintf("Yes, upgrade to %s", version),
			"No, choose different action",
		}
		cIdx, cOk := promptSelectIndex(ctx, confirm, confirmItems)
		if !cOk || cIdx == 1 {
			continue
		}
		return LinkedDepChoice{Decision: LinkedDepDecisionUpgrade, UpgradeVersion: version}, nil
	}
}

// buildLinkedDepMenu returns the menu items and a parallel slice mapping each
// item index to the decision it represents. The "Upgrade" item is included
// only for go.mod replace violations (filtered by file name to exclude
// go.work replace blocks, which produce the same Kind but cannot be rewritten
// the same way).
func buildLinkedDepMenu(v linkeddeps.Ref) ([]string, []LinkedDepDecision) {
	items := []string{
		fmt.Sprintf("Unstage %s (drop the edit from this commit)", v.File),
	}
	decisions := []LinkedDepDecision{LinkedDepDecisionUnstage}

	if v.Kind == linkeddeps.KindGoModReplace && filepath.Base(v.File) == "go.mod" {
		items = append(items, fmt.Sprintf("Upgrade %s to latest tagged version (drop replace, pin require)", v.Name))
		decisions = append(decisions, LinkedDepDecisionUpgrade)
	}

	items = append(items, "Ignore and keep it in this commit", "Cancel commit")
	decisions = append(decisions, LinkedDepDecisionIgnore, LinkedDepDecisionCancel)
	return items, decisions
}

// applyLinkedDepsCheck runs the check and, if any file was unstaged, re-reads
// the staged source so the caller sees the updated file list. Returns
// ErrLinkedDepsCancelled when the user cancels.
func applyLinkedDepsCheck(ctx context.Context, opts Options, source stagedSource) (stagedSource, error) {
	if !shouldRunPrecommitChecks(opts.PrecommitMode) {
		return source, nil
	}

	params := LinkedDepsParams{
		WorkDir:     opts.WorkDir,
		GitRoot:     opts.WorkDir,
		StagedFiles: source.Files,
		Changes:     source.Changes,
		Mode:        opts.PrecommitMode,
	}
	if opts.AssumeYes {
		params.Decider = autoUnstageLinkedDepDecider
	}
	outcome, err := RunLinkedDepsCheck(ctx, params)
	if err != nil {
		return source, err
	}
	if outcome.Cancelled {
		return source, ErrLinkedDepsCancelled
	}
	if len(outcome.Unstaged) == 0 && len(outcome.Upgraded) == 0 {
		// PendingRestores is empty in this branch; nothing to carry over.
		return source, nil
	}
	refreshed, err := readStagedSource(opts.WorkDir)
	if err != nil {
		return source, fmt.Errorf("re-read staged source after linked-deps changes: %w", err)
	}
	refreshed.PendingRestores = append(refreshed.PendingRestores, source.PendingRestores...)
	refreshed.PendingRestores = append(refreshed.PendingRestores, outcome.PendingRestores...)
	return refreshed, nil
}
