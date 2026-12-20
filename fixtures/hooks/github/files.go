package github

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/fixtures"
)

type keyValue struct{ Name, Value string }

// results is what the files held once the attempt ended.
type results struct {
	env, outputs, state []keyValue
	paths               []string
	summary             string
}

func (f attemptFiles) read() (results, error) {
	var r results
	var errs []error
	for _, spec := range []struct {
		variable string
		target   *[]keyValue
	}{{envVar, &r.env}, {outputVar, &r.outputs}, {stateVar, &r.state}} {
		content, err := os.ReadFile(f[spec.variable])
		if err == nil {
			*spec.target, err = parseKeyValueFile(spec.variable, string(content))
		}
		errs = append(errs, err)
	}
	pathText, err := os.ReadFile(f[pathVar])
	errs = append(errs, err)
	for _, line := range strings.Split(string(pathText), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			r.paths = append(r.paths, line)
		}
	}
	summary, err := os.ReadFile(f[summaryVar])
	errs = append(errs, err)
	r.summary = string(summary)
	return r, errors.Join(errs...)
}

// parseKeyValueFile reads `NAME=value` lines and `NAME<<DELIM` … `DELIM`
// blocks; a malformed line is an error naming the file and line.
func parseKeyValueFile(file, content string) ([]keyValue, error) {
	var entries []keyValue
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		eq, heredoc := strings.Index(line, "="), strings.Index(line, "<<")
		switch {
		case heredoc > 0 && (eq < 0 || heredoc < eq):
			name, delimiter := line[:heredoc], line[heredoc+2:]
			if delimiter == "" {
				return nil, fmt.Errorf("%s line %d: heredoc %q has no delimiter", file, i+1, line)
			}
			end := i + 1
			for end < len(lines) && lines[end] != delimiter {
				end++
			}
			if end == len(lines) {
				return nil, fmt.Errorf("%s line %d: heredoc %s<<%s is not terminated by %q", file, i+1, name, delimiter, delimiter)
			}
			entries = append(entries, keyValue{name, strings.Join(lines[i+1:end], "\n")})
			i = end
		case eq > 0:
			entries = append(entries, keyValue{line[:eq], line[eq+1:]})
		default:
			return nil, fmt.Errorf("%s line %d: %q is neither NAME=value nor NAME<<DELIMITER", file, i+1, line)
		}
	}
	return entries, nil
}

// exportToScope exports GITHUB_ENV into the fixture Env for later steps (under
// the step's override setting) and prepends GITHUB_PATH to its PATH: PATH
// accumulates across steps, so it always overrides. A foreach item cannot
// export, as a foreach step cannot declare export:.
func (r results) exportToScope(step *fixtures.StepContext) error {
	if step.Iteration != nil && (len(r.env) > 0 || len(r.paths) > 0) {
		return fmt.Errorf("foreach item %d wrote %s or %s, but a foreach step cannot export: write %s and read %s.items in a later step",
			step.Iteration.Index, envVar, pathVar, outputVar, step.Spec.ID)
	}
	for _, entry := range r.env {
		if err := step.ExportEnv(entry.Name, entry.Value, step.Spec.Override); err != nil {
			return err
		}
	}
	if len(r.paths) == 0 {
		return nil
	}
	inherited := step.ChildEnv()["PATH"]
	return step.UpdateEnv("PATH", true, func(current string, set bool) string {
		if !set {
			current = inherited
		}
		return prependPath(current, r.paths)
	})
}

// prependPath puts each dir before path, the last written first, skipping a
// dir path already holds: a retried step writes its entries again.
func prependPath(path string, dirs []string) string {
	entries := filepath.SplitList(path)
	for _, dir := range dirs {
		if !slices.Contains(entries, dir) {
			entries = append([]string{dir}, entries...)
		}
	}
	return strings.Join(entries, string(os.PathListSeparator))
}

func keyValueMap(entries []keyValue) map[string]any {
	out := make(map[string]any, len(entries))
	for _, entry := range entries {
		out[entry.Name] = entry.Value
	}
	return out
}
