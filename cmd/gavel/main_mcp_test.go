package main

import "testing"

func TestGavelMCPProfileExcludesLintAndTestSubcommands(t *testing.T) {
	excluded := gavelMCPExcludedCommands()
	for _, want := range []string{"^lint ", "^test ", "^login$", "^logout$", "^whoami$"} {
		if !containsString(excluded, want) {
			t.Fatalf("missing MCP exclude %q in %v", want, excluded)
		}
	}
}

func TestGavelMCPProfileIgnoresWorkflowOnlyParams(t *testing.T) {
	ignored := gavelMCPGlobalIgnoredParams()
	for _, want := range []string{
		"--ui",
		"--triage",
		"--baseline",
		"--work-dir",
	} {
		if !containsString(ignored, want) {
			t.Fatalf("missing MCP ignored param %q in %v", want, ignored)
		}
	}
}

func TestGavelMCPProfileDoesNotReferenceRetiredTODOSyncParams(t *testing.T) {
	ignored := gavelMCPGlobalIgnoredParams()
	for _, retired := range []string{"--sync-todos", "--todo-template", "--todos-dir"} {
		if containsString(ignored, retired) {
			t.Fatalf("retired TODO sync param %q remains in MCP profile: %v", retired, ignored)
		}
	}
}

func TestGavelMCPProfileIgnoresTestRunnerParams(t *testing.T) {
	ignored := gavelMCPTestIgnoredParams()
	for _, want := range []string{
		"addr",
		"bench",
		"detach",
		"diagnostics",
		"fixture-files",
		"fixtures",
		"idle-timeout",
		"lint",
		"lint-timeout",
		"nodes",
		"recursive",
		"skip-hooks",
	} {
		if !containsString(ignored, want) {
			t.Fatalf("missing test MCP ignored param %q in %v", want, ignored)
		}
	}
}

func TestGavelMCPProfileIgnoresCommitWorkflowParams(t *testing.T) {
	ignored := gavelMCPCommitIgnoredParams()
	for _, want := range []string{
		"batch",
		"force",
		"interactive",
		"lint",
		"lint-secrets",
		"model",
		"precommit",
		"tree",
	} {
		if !containsString(ignored, want) {
			t.Fatalf("missing commit MCP ignored param %q in %v", want, ignored)
		}
	}
	// An agent publishes through commit: ship pins these on its push aliases.
	for _, exposed := range []string{"push", "force-with-lease", "yes", "auto-merge", "merge-type", "target"} {
		if containsString(ignored, exposed) {
			t.Fatalf("commit MCP param %q must stay exposed, ignored: %v", exposed, ignored)
		}
	}
}

func TestGavelMCPProfileExposesStatus(t *testing.T) {
	if excluded := gavelMCPExcludedCommands(); containsString(excluded, "^status$") {
		t.Fatalf("status must be an MCP tool, excluded: %v", excluded)
	}
}

func TestGavelMCPProfileIgnoresPRListDashboardParams(t *testing.T) {
	ignored := gavelMCPPRListIgnoredParams()
	for _, want := range []string{
		"all",
		"interval",
		"menu-bar",
		"open",
		"persist-port",
		"port",
	} {
		if !containsString(ignored, want) {
			t.Fatalf("missing pr list MCP ignored param %q in %v", want, ignored)
		}
	}
}

func TestGavelMCPProfileIgnoresPRStatusFormatParams(t *testing.T) {
	ignored := gavelMCPPRStatusIgnoredParams()
	for _, want := range []string{
		"csv",
		"dump-schema",
		"filter",
		"html",
		"json",
		"markdown",
		"output",
		"pdf",
		"pretty",
		"slack",
		"table",
		"tree",
		"yaml",
		"interval",
	} {
		if !containsString(ignored, want) {
			t.Fatalf("missing pr status MCP ignored param %q in %v", want, ignored)
		}
	}
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}
