package main

import (
	"testing"
)

func TestLegacyFileBackedTODOSyncCLISurfacesAreRemoved(t *testing.T) {
	if err := mountEntityTree(); err != nil {
		t.Fatal(err)
	}
	pr, _, err := rootCmd.Find([]string{"pr"})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range pr.Commands() {
		if command.Name() == "fix" {
			t.Fatal("retired gavel pr fix command is still registered")
		}
	}

	for _, test := range []struct {
		path        []string
		flags       []string
		replacement string
	}{
		{path: []string{"pr", "status"}, flags: []string{"sync-todos"}},
		{path: []string{"lint"}, flags: []string{"sync-todos", "group-by"}},
		{path: []string{"test"}, flags: []string{"sync-todos", "todos-dir", "todo-template"}},
		// The driver vocabulary is gone: the execution mechanism is the compact
		// model's own mode segment, so there is no second axis to select it with.
		{path: []string{"todo", "run"}, flags: []string{"driver"}, replacement: "--model cli:opus:high"},
		// The run/plan mode, the prompt name and grouping are gone too: a run is
		// one lifecycle step for one todo, named with --step.
		{path: []string{"todo", "run"}, flags: []string{"mode", "prompt", "group-by"}, replacement: "--step"},
		// The checks suite is part of the todo's definition of done, rendered from
		// configuration; no run spec is consulted, so a per-run force flag had
		// nothing to force.
		{path: []string{"todo", "run"}, flags: []string{"check"}, replacement: ".gavel.yaml checks.enabled (loop budget: todos.run.workflow.verify.maxIterations)"},
	} {
		command, _, err := rootCmd.Find(test.path)
		if err != nil {
			t.Fatalf("find %v: %v", test.path, err)
		}
		for _, flag := range test.flags {
			if command.Flags().Lookup(flag) == nil {
				continue
			}
			if test.replacement != "" {
				t.Errorf("%v still exposes retired --%s; it is replaced by %s", test.path, flag, test.replacement)
				continue
			}
			t.Errorf("%v still exposes retired --%s", test.path, flag)
		}
	}
}
