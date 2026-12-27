package verify

import (
	"encoding/json"
	"fmt"
)

type GitHubCheckMode string

func (m *GitHubCheckMode) UnmarshalJSON(data []byte) error {
	if string(data) == "false" {
		*m = "false"
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = GitHubCheckMode(value)
	return nil
}

type GitHubConfig struct {
	Checks   GitHubChecks `json:"checks,omitempty" yaml:"checks,omitempty"`
	Comments struct {
		Enabled bool `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	} `json:"comments,omitempty" yaml:"comments,omitempty"`
}
type GitHubChecks struct {
	Enabled          GitHubCheckMode `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	Annotations      *bool           `json:"annotations,omitempty" yaml:"annotations,omitempty"`
	MaxAnnotations   int             `json:"max-annotations,omitempty" yaml:"max-annotations,omitempty"`
	MaxFindings      int             `json:"max-findings,omitempty" yaml:"max-findings,omitempty"`
	MaxPerFile       int             `json:"max-per-file,omitempty" yaml:"max-per-file,omitempty"`
	MaxMessageLength int             `json:"max-message-length,omitempty" yaml:"max-message-length,omitempty"`
}

func (c GitHubChecks) Validate() error {
	switch c.Enabled {
	case "", "auto", "required", "false":
	default:
		return fmt.Errorf("github.checks.enabled must be auto, required or false")
	}
	if c.MaxAnnotations < 0 || c.MaxAnnotations > 50 || c.MaxFindings < 0 || c.MaxPerFile < 0 || c.MaxMessageLength < 0 {
		return fmt.Errorf("GitHub check limits must be positive and max-annotations must not exceed 50")
	}
	return nil
}
func githubReportingSchema() map[string]any {
	return object("GitHub result reporting", map[string]any{
		"checks": object("Native Check Runs", map[string]any{
			"enabled":            map[string]any{"enum": []any{"auto", "required", "false", false}},
			"annotations":        boolWithDefault("Publish inline diagnostics", true),
			"max-annotations":    intWithDefault("Inline findings per check (up to 50)", 10),
			"max-findings":       intWithDefault("Summary rows", 10),
			"max-per-file":       intWithDefault("Inline findings per file", 3),
			"max-message-length": intWithDefault("Characters per diagnostic", 500),
		}),
		"comments": object("Sticky PR summaries", map[string]any{"enabled": boolWithDefault("Post a PR comment", false)}),
	})
}
