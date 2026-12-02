package linters

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/models"
)

// FilterViolationsByGitIgnoreInResults removes gitignored violations from each
// result in place, using each result's own WorkDir to resolve every Git exclude
// source. Violations in a file listed in named (absolute paths the user asked
// to lint by name) are always kept. Returns the total number of filtered
// violations.
func FilterViolationsByGitIgnoreInResults(results []*LinterResult, named map[string]struct{}) (int, error) {
	filtered := 0
	for _, result := range results {
		if result == nil || len(result.Violations) == 0 {
			continue
		}
		before := len(result.Violations)
		violations, err := FilterViolationsByGitIgnore(result.Violations, result.WorkDir, named)
		if err != nil {
			return 0, err
		}
		result.Violations = violations
		filtered += before - len(result.Violations)
	}
	return filtered, nil
}

// FilterViolationsByGitIgnore removes violations whose File is matched by
// Git's repository, info, global, or XDG exclude rules for workDir. A violation
// whose File resolves (against workDir when relative) to a path in named is
// kept: naming a file asks for it to be linted even when it is gitignored.
func FilterViolationsByGitIgnore(violations []models.Violation, workDir string, named map[string]struct{}) ([]models.Violation, error) {
	if len(violations) == 0 {
		return violations, nil
	}

	absWork, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("resolve lint work directory %q: %w", workDir, err)
	}
	seen := make(map[string]bool, len(violations))
	var files []string
	var paths []git.VisibilityPath
	for _, v := range violations {
		if v.File == "" || seen[v.File] || isNamedFile(v.File, workDir, named) {
			continue
		}
		seen[v.File] = true
		rel := v.File
		if filepath.IsAbs(rel) {
			if rel, err = filepath.Rel(absWork, rel); err != nil {
				return nil, fmt.Errorf("relate violation file %q to %q: %w", v.File, absWork, err)
			}
		}
		// A file outside workDir is not governed by its ignore rules.
		if rel = filepath.Clean(rel); rel == "." || !filepath.IsLocal(rel) {
			continue
		}
		files = append(files, v.File)
		paths = append(paths, git.VisibilityPath{Path: filepath.ToSlash(rel)})
	}

	visibility, err := git.CheckVisibility(context.Background(), git.VisibilityOptions{Directory: absWork, Paths: paths, IgnoreIndex: true})
	if err != nil {
		return nil, fmt.Errorf("check ignored violation files in %q: %w", absWork, err)
	}
	ignored := make(map[string]bool, len(visibility))
	for i, path := range visibility {
		ignored[files[i]] = !path.Visible
	}

	var result []models.Violation
	for _, v := range violations {
		if v.File == "" || !ignored[v.File] {
			result = append(result, v)
		}
	}
	return result, nil
}

func isNamedFile(file, workDir string, named map[string]struct{}) bool {
	if len(named) == 0 {
		return false
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(workDir, file)
	}
	_, ok := named[filepath.Clean(file)]
	return ok
}
