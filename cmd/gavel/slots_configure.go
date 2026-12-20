package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/verify"
)

type SlotConfigureOptions struct {
	Project bool `flag:"project" help:"Edit only slots.project in the repository root .gavel.yaml"`
}

func slotForm(project bool) (json.RawMessage, error) {
	limit := func(title string) map[string]any {
		return map[string]any{"title": title, "type": "string", "pattern": `^([1-9][0-9]*|([1-9]|[1-9][0-9]|100)%)?$`}
	}
	order := []string{"global", "projectDefault", "adaptive", "compile", "link", "goAdaptive"}
	props := map[string]any{
		"global":         limit("Global ceiling"),
		"projectDefault": limit("Default per repository"),
		"adaptive":       map[string]any{"type": "boolean", "title": "Adapt test capacity", "description": "Sustained swapping can stop running tests."},
		"compile":        limit("Go compilers"),
		"link":           limit("Go linkers"),
		"goAdaptive":     map[string]any{"type": "boolean", "title": "Adapt Go tool capacity", "description": "Pause new Go tools during swapping."},
	}
	if project {
		order = []string{"project"}
		props = map[string]any{"project": limit("Repository limit (blank inherits the default)")}
	}
	return json.Marshal(map[string]any{"type": "object", "properties": props, "x-order": order, "additionalProperties": false})
}

func runSlotConfigure(ctx context.Context, opts SlotConfigureOptions) (any, error) {
	dir, err := configureTargetDir(ConfigureOptions{Global: !opts.Project})
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, verify.GavelConfigFileName)
	edit, err := verify.OpenSlotEdit(path, opts.Project)
	if err != nil {
		return nil, err
	}
	schema, err := slotForm(opts.Project)
	if err != nil {
		return nil, err
	}
	description := path + "\nEnter a count or CPU percentage (e.g. 50%). Clear a field to remove its limit."
	form := clicky.PromptFormOptions{Title: "Configure slots", Description: description, Schema: schema, Default: edit.Values()}
	for {
		values, err := clicky.PromptForm(ctx, form)
		if errors.Is(err, clicky.ErrPromptCancelled) {
			return clicky.Text("Cancelled. Nothing written."), nil
		}
		if err != nil {
			return nil, err
		}
		preview, err := edit.Preview(values)
		form.Default = values
		if err != nil {
			form.Description = description + "\n" + err.Error()
			continue
		}
		if preview == "" {
			return clicky.Text("Slot settings unchanged."), nil
		}
		choice, ok := clicky.PromptSelectCtx(ctx, []string{"Save", "Edit", "Cancel"}, clicky.PromptSelectOptions[string]{Title: fmt.Sprintf("%s\n%s\nApply these changes?", path, preview)})
		if !ok || choice == "Cancel" {
			return clicky.Text("Cancelled. Nothing written."), nil
		}
		if choice == "Edit" {
			form.Description = description
			continue
		}
		if choice != "Save" {
			return nil, fmt.Errorf("unknown slot action %q", choice)
		}
		if err := edit.Save(); err != nil {
			return nil, err
		}
		result := clicky.Text("Saved ", "text-green-500").Append(path, "font-mono")
		if !opts.Project {
			result = result.NewLine().Append("Go limits require -toolexec=gavel-go-tool in GOFLAGS. Remove the hook when clearing both limits.")
		}
		return result, nil
	}
}
