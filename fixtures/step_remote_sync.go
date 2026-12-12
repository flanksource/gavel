package fixtures

import (
	"fmt"
	"path/filepath"
	"strings"
)

// StepSync carries fixture-relative files beyond the normal workspace sync.
type StepSync struct {
	Up      []string `yaml:"up,omitempty" json:"up,omitempty"`
	Down    []string `yaml:"down,omitempty" json:"down,omitzero"`
	Private string   `yaml:"private,omitempty" json:"private,omitempty"`
}

func stepSyncSchema() map[string]any {
	paths := func(description string) map[string]any {
		return map[string]any{"type": "array", "description": description,
			"items": map[string]any{"type": "string", "minLength": 1}}
	}
	return map[string]any{"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"up":   paths("Extra fixture-relative files or directories to upload, including ignored paths."),
			"down": paths("Fixture-relative paths or globs to download. Overrides the runner default. An empty list disables downloads."),
			"private": map[string]any{"type": "string", "minLength": 1,
				"description": "Host directory staged privately for this step. Its runner path is GAVEL_SYNC_PRIVATE, and the runner copy is removed at teardown."},
		}}
}

func (r *remoteStep) privateSyncPath(entry string) (string, error) {
	value, err := r.step.Expand(entry)
	if err != nil {
		return "", fmt.Errorf("sync.private: %w", err)
	}
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("sync.private must name a host directory")
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(firstNonEmpty(r.step.Test.SourceDir, r.localRoot), value)
	}
	return filepath.Abs(value)
}

func (r *remoteStep) syncPaths(direction string, entries []string) ([]string, error) {
	if entries == nil {
		return nil, nil
	}
	base := firstNonEmpty(r.step.Test.SourceDir, r.localRoot)
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		value, err := r.step.Expand(entry)
		if err != nil {
			return nil, fmt.Errorf("sync.%s %q: %w", direction, entry, err)
		}
		if !filepath.IsLocal(value) || filepath.Clean(value) == "." || strings.ContainsAny(value, "\r\n\x00") {
			return nil, fmt.Errorf("sync.%s %q must name a path inside the fixture directory", direction, value)
		}
		relative, err := filepath.Rel(r.localRoot, filepath.Join(base, value))
		if err != nil || !filepath.IsLocal(relative) {
			return nil, fmt.Errorf("sync.%s %q must name a path inside the synced workspace", direction, value)
		}
		paths = append(paths, filepath.ToSlash(relative))
	}
	return paths, nil
}
