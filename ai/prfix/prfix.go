// Package prfix owns the review and fix prompts for PR lifecycle actions and
// the fix prompt used by `gavel pr status --ai-fix`.
package prfix

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/prompts"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

//go:embed pr-status-fix.prompt
var prStatusFixPrompt string

//go:embed pr-review.prompt
var prReviewPrompt string

// Prompts returns the configurable PR prompt descriptors.
func Prompts() []prompts.Prompt {
	return []prompts.Prompt{{
		ID:          prompts.PRFix,
		Title:       "PR status AI fix",
		Description: "Fixes failing checks and unresolved comments, and declares its own verify/commit workflow.",
		ConfigPath:  prompts.PRFix,
		Default:     prStatusFixPrompt,
		UsedBy:      []string{"gavel pr status --ai-fix", "PR lifecycle"},
	}, {ID: prompts.PRReview, Title: "PR review", Description: "Reviews a PR from a manually selected lifecycle context.", ConfigPath: prompts.PRReview, Default: prReviewPrompt, UsedBy: []string{"PR lifecycle"}}}
}

// PRContext is the pull request identity the prompt renders. The caller builds it
// from a prwatch result so this package stays independent of prwatch (and of the
// GitHub models underneath it).
type PRContext struct {
	Number int
	Title  string
	URL    string
	Branch string
	// StatusText is the selected lifecycle event or the `gavel pr status` snapshot.
	StatusText string
	// UnresolvedComments is the count of review comments still awaiting a reply.
	UnresolvedComments int
	// BaseBranch is the branch the PR merges into.
	BaseBranch string
	// BaseSHA pins the base commit for reviews and conflict rebases.
	BaseSHA string
	// Conflicts are the paths GitHub's merge of BaseBranch conflicts on. Non-empty
	// means gavel started rebasing the agent's tree onto BaseSHA before the first
	// turn, and finishing that rebase comes before any CI fix.
	Conflicts []Conflict
}

// Conflict is one conflicted path and the kind git reported for it.
type Conflict struct {
	Path string `json:"path"`
	Kind string `json:"kind,omitempty"`
}

type ResolveOptions struct {
	Base      api.Spec
	Context   *api.Spec
	Prompt    verify.PromptSpec
	Dir       string
	PR        PRContext
	Reference string
	Inputs    map[string]any
	// RepositoryRoot confines hosted prompt reads to the trusted checkout. Dir
	// is the working directory shown to the agent, not the server's checkout.
	RepositoryRoot string
}

// Layers renders the operation before CLI flags and saved defaults are resolved.
func Layers(options ResolveOptions) ([]api.SpecLayer, error) {
	reference := options.Reference
	if reference == "" {
		reference = prompts.PRFix
	}
	defaultPrompt := prStatusFixPrompt
	switch {
	case reference == prompts.PRFix:
	case reference == prompts.PRReview:
		defaultPrompt = prReviewPrompt
	case strings.HasPrefix(reference, "file:"):
		options.Prompt.File = strings.TrimPrefix(reference, "file:")
	default:
		return nil, fmt.Errorf("unknown PR prompt reference %q", reference)
	}
	pr := options.PR
	data := map[string]any{
		"workDir":    options.Dir,
		"number":     pr.Number,
		"title":      pr.Title,
		"url":        pr.URL,
		"branch":     pr.Branch,
		"baseBranch": pr.BaseBranch,
		"statusText": strings.TrimRight(pr.StatusText, "\n"),
	}
	for key, value := range options.Inputs {
		data[key] = value
	}
	data["baseSha"] = pr.BaseSHA
	if len(pr.Conflicts) > 0 {
		conflicts := make([]map[string]any, 0, len(pr.Conflicts))
		for _, c := range pr.Conflicts {
			conflicts = append(conflicts, map[string]any{"path": c.Path, "kind": c.Kind})
		}
		data["conflicts"] = conflicts
	}
	// Handlebars treats 0 as falsy, so an empty count simply drops its section.
	if pr.UnresolvedComments > 0 {
		data["unresolvedComments"] = strconv.Itoa(pr.UnresolvedComments)
	}
	opts := verify.PromptResolveOptions{Base: options.Base, Context: options.Context, DefaultPrompt: defaultPrompt, Data: data, Dir: options.Dir, Name: reference}
	if options.RepositoryRoot != "" && options.Prompt.File != "" {
		data, err := utils.ReadFileWithin(options.RepositoryRoot, options.Prompt.File)
		if err != nil {
			return nil, fmt.Errorf("cannot read prompt %q inside the repository", options.Prompt.File)
		}
		source := string(data)
		opts.FileSource = &source
	}
	return options.Prompt.Layers(opts)
}
