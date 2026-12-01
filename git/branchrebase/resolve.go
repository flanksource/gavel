package branchrebase

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// ConflictRequest names one conflicted path of a paused operation.
type ConflictRequest struct {
	Worktree  string `json:"worktree"`
	Operation string `json:"operation"`
	Path      string `json:"path"`
}

// ResolveRequest records the resolution of one conflicted path: its final
// Content, or its removal when Delete is set.
type ResolveRequest struct {
	Worktree  string `json:"worktree"`
	Operation string `json:"operation"`
	Path      string `json:"path"`
	Content   string `json:"content"`
	Delete    bool   `json:"delete,omitempty"`
}

// ConflictSide is one version git holds for an unmerged path. Present is false
// when that side added or deleted the file.
type ConflictSide struct {
	Label   string `json:"label"`
	Content string `json:"content"`
	Present bool   `json:"present"`
}

// ConflictFile is a conflicted path as the working tree has it (with conflict
// markers) beside the base and both sides. Ours is the line being built on —
// the target when rebasing, the branch when merging — and Theirs is what is
// being applied to it.
type ConflictFile struct {
	Path    string       `json:"path"`
	Content string       `json:"content"`
	Exists  bool         `json:"exists"`
	Base    ConflictSide `json:"base"`
	Ours    ConflictSide `json:"ours"`
	Theirs  ConflictSide `json:"theirs"`
}

// ReadConflict returns the working file and the three stages of one path the
// operation has stopped on.
func ReadConflict(ctx context.Context, req ConflictRequest) (ConflictFile, error) {
	op, path, unlock, err := pausedConflict(ctx, req.Worktree, req.Operation, req.Path)
	if err != nil {
		return ConflictFile{}, err
	}
	defer unlock()
	content, exists, err := readWorktreeFile(op.Worktree, path)
	if err != nil {
		return ConflictFile{}, err
	}
	ours, theirs, err := sideLabels(ctx, op)
	if err != nil {
		return ConflictFile{}, err
	}
	file := ConflictFile{Path: path, Content: content, Exists: exists}
	for stage, side := range map[int]*ConflictSide{1: &file.Base, 2: &file.Ours, 3: &file.Theirs} {
		side.Label = map[int]string{1: "common ancestor", 2: ours, 3: theirs}[stage]
		if side.Content, side.Present, err = stageContent(ctx, op.Worktree, stage, path); err != nil {
			return ConflictFile{}, err
		}
	}
	return file, nil
}

// Resolve writes (or deletes) a conflicted path and stages it, so the paused
// operation can continue once no unmerged paths remain.
func Resolve(ctx context.Context, req ResolveRequest) (*Operation, error) {
	op, path, unlock, err := pausedConflict(ctx, req.Worktree, req.Operation, req.Path)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if req.Delete {
		if _, err := git(ctx, op.Worktree, "rm", "-q", "--", path); err != nil {
			return op, err
		}
	} else {
		if line := conflictMarkerLine(req.Content); line > 0 {
			return op, fmt.Errorf("%s still contains conflict markers at line %d", path, line)
		}
		if err := writeWorktreeFile(op.Worktree, path, req.Content); err != nil {
			return op, err
		}
		if _, err := git(ctx, op.Worktree, "add", "--", path); err != nil {
			return op, err
		}
	}
	op.Conflicts, err = conflicts(ctx, op.Worktree)
	return op, err
}

// pausedConflict locks the worktree and loads req's operation, requiring git
// to hold that operation's own rebase or merge paused on path. It returns the
// conflicted path as git listed it, so only git's own spelling of the path is
// ever passed back to git.
func pausedConflict(ctx context.Context, worktree, operation, path string) (*Operation, string, func(), error) {
	root, err := git(ctx, worktree, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, "", nil, err
	}
	unlock, err := lock(ctx, root)
	if err != nil {
		return nil, "", nil, err
	}
	op, err := pausedOperation(ctx, root, operation)
	if err == nil {
		op.Conflicts, err = conflicts(ctx, root)
	}
	index := -1
	if err == nil {
		if index = slices.Index(op.Conflicts, path); index < 0 {
			err = fmt.Errorf("%q is not a conflicted path of operation %s", path, operation)
		}
	}
	if err != nil {
		unlock()
		return nil, "", nil, err
	}
	return op, op.Conflicts[index], unlock, nil
}

func pausedOperation(ctx context.Context, root, operation string) (*Operation, error) {
	op, err := load(root)
	if err != nil {
		return nil, err
	}
	if op == nil || op.ID != operation {
		return nil, fmt.Errorf("no rebase operation %q exists in %s", operation, root)
	}
	if op.Phase != "rebase" {
		return nil, fmt.Errorf("operation %s is in phase %q, not paused on conflicts", op.ID, op.Phase)
	}
	paused, err := pausedByOperation(ctx, op)
	if err != nil {
		return nil, err
	}
	if !paused {
		return nil, fmt.Errorf("git has no %s of operation %s paused", op.Strategy, op.ID)
	}
	return op, nil
}

// continueOperation resumes the operation's paused rebase or merge once every
// conflict is staged, then finalizes it as start does.
func continueOperation(ctx context.Context, op *Operation) error {
	if op.Phase != "rebase" {
		return fmt.Errorf("continue applies to a paused %s, not phase %q", op.Strategy, op.Phase)
	}
	paths, err := conflicts(ctx, op.Worktree)
	if err != nil {
		return err
	}
	if len(paths) > 0 {
		return fmt.Errorf("unresolved conflicts: %s", strings.Join(paths, ", "))
	}
	paused, err := pausedByOperation(ctx, op)
	if err != nil {
		return err
	}
	if paused {
		command, err := op.Strategy.command()
		if err != nil {
			return err
		}
		if _, err := git(ctx, op.Worktree, "-c", "core.editor=true", command, "--continue"); err != nil {
			return err
		}
	}
	return start(ctx, op)
}

// sideLabels names stage 2 and stage 3 of the operation's conflicts.
func sideLabels(ctx context.Context, op *Operation) (string, string, error) {
	target := strings.TrimPrefix(strings.TrimPrefix(op.Target, "refs/heads/"), "refs/remotes/")
	if op.Strategy == StrategyMerge {
		return op.Branch, target, nil
	}
	replayed, err := git(ctx, op.Worktree, "log", "-1", "--format=%h %s", "REBASE_HEAD", "--")
	if err != nil {
		return "", "", err
	}
	return target, replayed, nil
}

func stageContent(ctx context.Context, dir string, stage int, path string) (string, bool, error) {
	entry, err := git(ctx, dir, "ls-files", "--stage", "-z", "--", path)
	if err != nil {
		return "", false, err
	}
	if !strings.Contains(entry, fmt.Sprintf(" %d\t", stage)) {
		return "", false, nil
	}
	content, err := gitOutput(ctx, dir, "show", fmt.Sprintf(":%d:%s", stage, path))
	if err != nil {
		return "", false, err
	}
	if strings.ContainsRune(content, 0) {
		return "", false, fmt.Errorf("%s is binary; resolve it outside the conflict editor", path)
	}
	return content, true, nil
}

func readWorktreeFile(dir, path string) (string, bool, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", false, err
	}
	defer root.Close()
	data, err := root.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if strings.ContainsRune(string(data), 0) {
		return "", false, fmt.Errorf("%s is binary; resolve it outside the conflict editor", path)
	}
	return string(data), true, nil
}

func writeWorktreeFile(dir, path, content string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	mode := fs.FileMode(0o644)
	if info, err := root.Stat(path); err == nil {
		mode = info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return root.WriteFile(path, []byte(content), mode)
}

// conflictMarkerLine is the 1-based line of the first conflict marker git
// writes (<<<<<<<, ||||||| or >>>>>>>), or 0 when there is none. A bare
// ======= is also a Markdown/RST underline, so it alone does not count.
func conflictMarkerLine(content string) int {
	for i, text := range strings.Split(content, "\n") {
		text = strings.TrimSuffix(text, "\r")
		for _, marker := range []string{"<<<<<<<", "|||||||", ">>>>>>>"} {
			if text == marker || strings.HasPrefix(text, marker+" ") {
				return i + 1
			}
		}
	}
	return 0
}
