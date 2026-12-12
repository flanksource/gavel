package lint

import (
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/verify"
)

// buildEntryPoints are the build files a gavel config's hooks and prepare steps hand off to.
var buildEntryPoints = []string{
	"Makefile", "makefile", "GNUmakefile", "*.mk",
	"Taskfile.yml", "Taskfile.yaml", "Taskfile.dist.yml", "Taskfile.dist.yaml",
	"taskfile.yml", "taskfile.yaml",
}

// HostConfigPatterns are the base-name globs of every file that decides what `gavel test`,
// `gavel lint` and `gavel commit` execute on the host: the .gavel.yaml layers (their hooks,
// prepare steps and linter commands), each lint adapter's config, the node runners' configs and
// dependency install, and the build files hooks call. It is the one list; HostConfigChanges adds
// the fixtures and the files a config's commands name.
func HostConfigPatterns() []string {
	patterns := []string{verify.GavelConfigFileName}
	for _, linter := range slices.Sorted(maps.Keys(linterDirectConfigPatterns)) {
		patterns = append(patterns, linterDirectConfigPatterns[linter]...)
	}
	return slices.Concat(patterns, runners.HostConfigPatterns(), buildEntryPoints)
}

// HostConfigChanges lists the changed paths, relative to the change set's root, that decide what
// test, lint or commit execute on the host: a HostConfigPatterns match, a fixture cfg selects, or a
// file one of cfg's commands or secrets configs names. A rename counts by both its names.
func HostConfigChanges(changes *changeset.ChangeSet, cfg verify.GavelConfig) []string {
	patterns, fixtures, referenced := HostConfigPatterns(), cfg.Fixtures.ResolvedFiles(), referencedPaths(cfg)
	var hits []string
	for _, change := range changes.Changes {
		for _, changed := range []string{change.Path, change.PreviousPath} {
			if changed != "" && (referenced[changed] || matchesAny(path.Base(changed), patterns) || matchesAny(changed, fixtures)) {
				hits = append(hits, changed)
			}
		}
	}
	slices.Sort(hits)
	return slices.Compact(hits)
}

func matchesAny(name string, globs []string) bool {
	return slices.ContainsFunc(globs, func(glob string) bool {
		matched, err := doublestar.Match(glob, name)
		return err == nil && matched
	})
}

// referencedPaths are the words of cfg's commit hooks, linter commands, prepare steps and secrets
// configs, cleaned as repository paths, so a script a hook runs counts as host config.
func referencedPaths(cfg verify.GavelConfig) map[string]bool {
	commands := slices.Clone(cfg.Secrets.Configs)
	for _, hook := range cfg.Commit.Hooks {
		commands = append(commands, hook.Run)
	}
	for _, linter := range cfg.Lint.Linters {
		commands = append(commands, linter.Command...)
		commands = append(commands, stepCommands(linter.Prepare)...)
	}
	for _, framework := range cfg.Test.Frameworks {
		commands = append(commands, stepCommands(framework.Prepare)...)
	}
	referenced := map[string]bool{}
	for _, command := range commands {
		for _, word := range strings.FieldsFunc(command, isShellSeparator) {
			referenced[path.Clean(word)] = true
		}
	}
	return referenced
}

func stepCommands(steps []verify.PrepareStep) []string {
	commands := make([]string, 0, len(steps))
	for _, step := range steps {
		commands = append(commands, step.Run)
	}
	return commands
}

func isShellSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(";&|()<>\"'`=", r)
}
