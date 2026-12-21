package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
)

type SlotConfigureOptions struct {
	Project bool `flag:"project" help:"Edit only slots.project in the repository root .gavel.yaml"`
}

func slotForm(project bool, values map[string]any) (json.RawMessage, error) {
	limit := func(title string) map[string]any {
		return map[string]any{"title": title, "type": "string", "pattern": `^([1-9][0-9]*|([1-9]|[1-9][0-9]|100)%)?$`}
	}
	order := []string{"global", "projectDefault", "adaptive", "cpuTarget", "compile", "link", "goAdaptive"}
	props := map[string]any{
		"global":         limit("Global ceiling"),
		"projectDefault": limit("Default per repository"),
		"adaptive":       map[string]any{"type": "boolean", "title": "Adapt test capacity", "description": "Sustained swapping can stop running tests."},
		"cpuTarget": map[string]any{"type": "string", "title": "Adaptive CPU target", "pattern": `^(([1-8][0-9]|9[0-5])%?)?$`,
			"description": "Busy CPU share adaptive capacity steers toward (10% to 95%, default 75%)."},
		"compile":    limit("Go compilers"),
		"link":       limit("Go linkers"),
		"goAdaptive": map[string]any{"type": "boolean", "title": "Adapt Go tool capacity", "description": "Pause new Go tools during swapping."},
	}
	if project {
		order = []string{"project"}
		props = map[string]any{"project": limit("Repository limit (blank inherits the default)")}
	} else {
		for _, key := range slices.Sorted(maps.Keys(values)) {
			kind, name, ok := strings.Cut(key, ".")
			if ok && (kind == "tools" || kind == "linters") {
				order = append(order, key)
				props[key] = limit(strings.TrimSuffix(kind, "s") + " · " + name)
			}
		}
	}
	return json.Marshal(map[string]any{"type": "object", "properties": props, "x-order": order, "additionalProperties": false})
}

func addSlotPool(ctx context.Context, action string, values map[string]any) error {
	key := ""
	if action == "Add linter" {
		dirs, err := commandDirs(ctx, "")
		if err != nil {
			return err
		}
		registry, err := lint.DefaultRegistry(dirs.Invocation, dirs.Invocation)
		if err != nil {
			return err
		}
		names := registry.List()
		slices.Sort(names)
		name, ok := clicky.PromptSelectCtx(ctx, names, clicky.PromptSelectOptions[string]{Title: "Linter"})
		if !ok {
			return nil
		}
		key = "linters." + name
	} else {
		name, ok := clicky.PromptTextCtx(ctx, clicky.PromptTextOptions{Title: "Executable name", Validate: func(s string) error {
			if !regexp.MustCompile(slots.NamePattern).MatchString(s) {
				return errors.New("enter an executable basename without a path")
			}
			return nil
		}})
		if !ok {
			return nil
		}
		key = "tools." + name
	}
	if _, exists := values[key]; !exists {
		values[key] = ""
	}
	return nil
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
	description := path + "\nEnter a count or CPU percentage (e.g. 50%). Clear a field to remove its limit."
	if !opts.Project {
		description += "\nContinue to add independent tool or linter pools."
	}
	form := clicky.PromptFormOptions{Title: "Configure slots", Description: description, Default: edit.Values()}
	for {
		form.Schema, err = slotForm(opts.Project, form.Default)
		if err != nil {
			return nil, err
		}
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
		if preview == "" && opts.Project {
			return clicky.Text("Slot settings unchanged."), nil
		}
		choices := []string{"Edit"}
		if !opts.Project {
			choices = append(choices, "Add linter", "Add tool")
		}
		if preview != "" {
			choices = append([]string{"Save"}, choices...)
		} else {
			choices = append([]string{"Done"}, choices...)
		}
		choice, ok := clicky.PromptSelectCtx(ctx, append(choices, "Cancel"), clicky.PromptSelectOptions[string]{Title: fmt.Sprintf("%s\n%s\nSlot settings", path, preview)})
		if !ok || choice == "Cancel" {
			return clicky.Text("Cancelled. Nothing written."), nil
		}
		if choice == "Done" {
			return clicky.Text("Slot settings unchanged."), nil
		}
		if choice == "Add linter" || choice == "Add tool" {
			if err := addSlotPool(ctx, choice, values); err != nil {
				return nil, err
			}
			continue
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
