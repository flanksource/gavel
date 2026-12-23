package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// StepSync selects the workspace and any extra or private transfers.
type StepSync struct {
	Mode    string   `yaml:"mode,omitempty" json:"mode,omitempty"`
	Folder  string   `yaml:"folder,omitempty" json:"folder,omitempty"`
	Up      []string `yaml:"up,omitempty" json:"up,omitempty"`
	Down    []string `yaml:"down,omitempty" json:"down,omitzero"`
	Private string   `yaml:"private,omitempty" json:"private,omitempty"`
}

func (s *StepSync) UnmarshalJSON(data []byte) error {
	type fields StepSync
	v := fields{Mode: "git"}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if len(data) > 0 && data[0] == '"' {
		if err := dec.Decode(&v.Mode); err != nil {
			return err
		}
	} else if err := dec.Decode(&v); err != nil {
		return err
	}
	if v.Mode != "git" && v.Mode != "folder" {
		return fmt.Errorf("sync mode must be git or folder, got %q", v.Mode)
	}
	if v.Folder != "" && v.Mode != "folder" {
		return fmt.Errorf("sync.folder requires mode: folder")
	}
	*s = StepSync(v)
	return nil
}

func stepSyncSchema() map[string]any {
	paths := func(description string) map[string]any {
		return map[string]any{"type": "array", "description": description,
			"items": map[string]any{"type": "string", "minLength": 1}}
	}
	modes := []string{"git", "folder"}
	obj := map[string]any{"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"mode":   map[string]any{"type": "string", "enum": modes, "default": "git"},
			"folder": map[string]any{"type": "string", "minLength": 1, "description": "Directory for folder mode, relative to the fixture or absolute. Defaults to the fixture directory."},
			"up":     paths("Extra fixture-relative files or directories to upload, including ignored paths."),
			"down":   paths("Fixture-relative paths or globs to download. Overrides the runner default. An empty list disables downloads."),
			"private": map[string]any{"type": "string", "minLength": 1,
				"description": "Host directory staged privately for this step. Its runner path is GAVEL_SYNC_PRIVATE, and the runner copy is removed at teardown."},
		}}
	return map[string]any{"oneOf": []any{map[string]any{"type": "string", "enum": modes}, obj}}
}

func (r *remoteStep) folderMode() bool {
	return r.step.Spec.Sync != nil && r.step.Spec.Sync.Mode == "folder"
}

func (r *remoteStep) selectFolder(entry string) error {
	base := firstNonEmpty(r.step.Test.SourceDir, r.localRoot)
	dir := base
	if entry != "" {
		value, err := r.step.Expand(entry)
		if err != nil {
			return fmt.Errorf("sync.folder: %w", err)
		}
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("sync.folder resolved to an empty path")
		}
		dir = value
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(base, dir)
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("sync.folder: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("sync.folder %q is not a directory", abs)
	}
	r.localRoot = abs
	return nil
}

type folderProvider interface {
	Folder(context.Context, string) (runnerapi.Runner, error)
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
	private, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	if r.folderMode() {
		root, err := filepath.EvalSymlinks(r.localRoot)
		if err != nil {
			return "", err
		}
		resolved, err := filepath.EvalSymlinks(private)
		if err != nil {
			return "", fmt.Errorf("sync.private: %w", err)
		}
		if rel, err := filepath.Rel(root, resolved); err == nil && filepath.IsLocal(rel) {
			return "", fmt.Errorf("sync.private must be outside sync.folder to keep credentials out of Git")
		}
	}
	return private, nil
}

func (r *remoteStep) syncPaths(direction string, entries []string) ([]string, error) {
	if entries == nil {
		return nil, nil
	}
	base := firstNonEmpty(r.step.Test.SourceDir, r.localRoot)
	if r.folderMode() {
		base = r.localRoot
	}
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
