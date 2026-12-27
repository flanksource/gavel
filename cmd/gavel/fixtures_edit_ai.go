package main

import (
	"context"
	"fmt"
	"path"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"

	fixturetypes "github.com/flanksource/gavel/fixtures/types"
	"github.com/flanksource/gavel/prompts/library"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// fixtureEditorPrompts lists the library prompts an ai step of a fixture in
// dir can name, with the schemas of their args and reply.
func fixtureEditorPrompts(ctx context.Context, dir string) ([]testui.FixtureEditPrompt, error) {
	directory := fixturetypes.PromptDirectory(dir)
	ctx, err := library.Context(ctx, directory)
	if err != nil {
		return nil, err
	}
	summaries, err := captaincli.DiscoverPrompts(ctx, directory, captaincli.PromptListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list prompts: %w", err)
	}
	prompts := make([]testui.FixtureEditPrompt, 0, len(summaries))
	for _, summary := range summaries {
		if summary.ParseError != "" || summary.SourceKind == "executed" {
			continue
		}
		name := promptReference(ctx, directory, summary)
		if name == "" {
			continue
		}
		detail, err := captaincli.InspectPrompt(ctx, directory, summary.ID)
		if err != nil {
			return nil, fmt.Errorf("read prompt %s: %w", summary.Name, err)
		}
		prompts = append(prompts, testui.FixtureEditPrompt{
			Name: name, Title: summary.Name, Description: summary.Description, Source: summary.Source, InputSchema: detail.InputSchema, OutputSchema: detail.OutputSchema,
		})
	}
	return prompts, nil
}

// promptReference is what a fixture names a prompt by: its file's name, its id
// where that name is ambiguous, or "" when another source's prompt takes the
// name, as a copy in the user's own prompts does over the one gavel ships.
func promptReference(ctx context.Context, directory string, summary captaincli.PromptSummary) string {
	name := strings.TrimSuffix(path.Base(summary.RelPath), ".prompt")
	named, err := captaincli.InspectPrompt(ctx, directory, name)
	switch {
	case err != nil:
		return summary.ID
	case named.ID == summary.ID:
		return name
	}
	return ""
}

// fixtureEditorRuntimes is captain's models and runtimes on this host, as its
// runtime bar reads them.
func fixtureEditorRuntimes(context.Context) (any, error) {
	var configured []string
	for _, provider := range api.Providers() {
		if provider.VaultMode() == "" {
			continue
		}
		key, err := captainai.ResolveAPIKey(provider, provider.VaultMode())
		if err != nil {
			return nil, fmt.Errorf("resolve %s credentials: %w", provider.Name, err)
		}
		if key.Token != "" {
			configured = append(configured, provider.Name)
		}
	}
	models, err := captainai.LiveCatalogInfo(configured)
	if err != nil {
		return nil, fmt.Errorf("list models: %w", err)
	}
	families, err := captainai.LiveRuntimeCatalog()
	if err != nil {
		return nil, fmt.Errorf("list runtimes: %w", err)
	}
	return map[string]any{"models": models, "families": families}, nil
}
