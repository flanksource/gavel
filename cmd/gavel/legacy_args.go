package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// argAdapter accepts the positional forms a command took before it was
// generated from an entity: it sets the flags they stand for and returns the
// arguments that remain.
type argAdapter func(cmd *cobra.Command, args []string) ([]string, error)

// keepCommandLines lets every command line that worked before the entities
// keep working unchanged.
func keepCommandLines(root *cobra.Command) error {
	adapters := map[string]argAdapter{
		"todo create":  joinInto("title", 0),
		"todo comment": joinInto("body", 1),
		"todo link":    secondInto("to"),
		"todo unlink":  secondInto("to"),
		"todo sync":    eachInto("path"),
		"todo import":  eachInto("file"),
		"todo run":     foregroundRun,
	}
	for _, name := range []string{"status", "logs", "merge", "close", "reopen", "resolve-thread", "ai-fix", "blame", "comment"} {
		adapters["pr "+name] = repoAndNumber
	}
	for path, adapter := range adapters {
		cmd, err := generatedCommand(root, path)
		if err != nil {
			return err
		}
		adaptArgs(cmd, adapter)
	}
	for path, aliases := range map[string][]string{
		"todo create":       {"new"},
		"project list":      {"ls"},
		"pr resolve-thread": {"resolve"},
	} {
		cmd, err := generatedCommand(root, path)
		if err != nil {
			return err
		}
		for _, alias := range aliases {
			if !slices.Contains(cmd.Aliases, alias) {
				cmd.Aliases = append(cmd.Aliases, alias)
			}
		}
	}
	run, err := generatedCommand(root, "todo run")
	if err != nil {
		return err
	}
	run.Flags().Lookup("follow").DefValue = "true"
	run.Flags().Var(&ignoredFlag{}, "runtime-profile", "Retired; use --preset")
	run.SetFlagErrorFunc(retiredFlagError)
	return run.Flags().MarkDeprecated("runtime-profile", "runtime profiles are ignored; use --preset")
}

// ignoredFlag accepts any value of a flag that no longer does anything.
type ignoredFlag struct{}

func (*ignoredFlag) String() string   { return "" }
func (*ignoredFlag) Set(string) error { return nil }
func (*ignoredFlag) Type() string     { return "string" }

// retiredTodoRunFlags maps each flag `todo run` no longer accepts to what
// replaced it. The MANUAL's retired-flags table is the prose form of this map.
var retiredTodoRunFlags = map[string]string{
	"driver":   "the compact model form, e.g. --model cli:opus:high",
	"mode":     "--step (a run is one lifecycle step for one todo)",
	"prompt":   "--step",
	"group-by": "--step (grouping is gone; runs dispatch per todo)",
	"check":    ".gavel.yaml checks.enabled (loop budget: todos.run.workflow.verify.maxIterations)",
}

func retiredFlagError(cmd *cobra.Command, err error) error {
	var name string
	if _, scanErr := fmt.Sscanf(err.Error(), "unknown flag: --%s", &name); scanErr != nil {
		return err
	}
	replacement, retired := retiredTodoRunFlags[name]
	if !retired {
		return err
	}
	return fmt.Errorf("--%s was retired from %s; use %s", name, cmd.CommandPath(), replacement)
}

func generatedCommand(root *cobra.Command, path string) (*cobra.Command, error) {
	cmd, rest, err := root.Find(strings.Fields(path))
	if err != nil || len(rest) > 0 || cmd == root {
		return nil, fmt.Errorf("command %q was not generated: %v", path, err)
	}
	return cmd, nil
}

// adaptArgs runs adapter before cobra validates the arguments and the required
// flags, and hands the remaining arguments to the command.
func adaptArgs(cmd *cobra.Command, adapter argAdapter) {
	validate, run := cmd.Args, cmd.RunE
	var remaining []string
	adapted := false
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		var err error
		if remaining, err = adapter(cmd, args); err != nil {
			return err
		}
		adapted = true
		if validate == nil {
			return nil
		}
		return validate(cmd, remaining)
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if adapted {
			args, adapted = remaining, false
		}
		return run(cmd, args)
	}
}

// joinInto joins the arguments after the first keep into flag. An explicit flag wins.
func joinInto(flag string, keep int) argAdapter {
	return func(cmd *cobra.Command, args []string) ([]string, error) {
		if len(args) <= keep || cmd.Flags().Changed(flag) {
			if keep == 0 {
				return nil, nil
			}
			return args, nil
		}
		return args[:keep], cmd.Flags().Set(flag, strings.Join(args[keep:], " "))
	}
}

func secondInto(flag string) argAdapter {
	return func(cmd *cobra.Command, args []string) ([]string, error) {
		if len(args) != 2 || cmd.Flags().Changed(flag) {
			return args, nil
		}
		return args[:1], cmd.Flags().Set(flag, args[1])
	}
}

func eachInto(flag string) argAdapter {
	return func(cmd *cobra.Command, args []string) ([]string, error) {
		if len(args) == 0 {
			return nil, nil
		}
		target := cmd.Flags().Lookup(flag)
		values, ok := target.Value.(pflag.SliceValue)
		if !ok {
			return nil, fmt.Errorf("--%s of %s is not a list", flag, cmd.CommandPath())
		}
		for _, arg := range args {
			if err := values.Append(arg); err != nil {
				return nil, err
			}
		}
		target.Changed = true
		return nil, nil
	}
}

// foregroundRun runs in this terminal unless --follow=false, and takes a
// leading lifecycle step: `todo run plan <id>`.
func foregroundRun(cmd *cobra.Command, args []string) ([]string, error) {
	if !cmd.Flags().Changed("follow") {
		if err := cmd.Flags().Set("follow", "true"); err != nil {
			return nil, err
		}
	}
	if len(args) < 2 || cmd.Flags().Changed("step") {
		return args, nil
	}
	dir, err := getWorkingDir(cmd.Context())
	if err != nil {
		return nil, err
	}
	host, err := lifecycle.NewHost(nil, dir, lifecycle.HostCLI)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(host.Def.Definition().StepNames(), args[0]) {
		return args, nil
	}
	return args[1:], cmd.Flags().Set("step", args[0])
}

// repoAndNumber takes a PR as `owner/repo 123`.
func repoAndNumber(cmd *cobra.Command, args []string) ([]string, error) {
	if len(args) != 2 {
		return args, nil
	}
	if number, err := strconv.Atoi(args[1]); err != nil || number <= 0 {
		return nil, fmt.Errorf("invalid PR number %q: expected a positive integer", args[1])
	}
	repo := args[0]
	if !provider.IsAzure(repo) {
		var err error
		if repo, err = resolveRepoArg(repo); err != nil {
			return nil, err
		}
	}
	return args[1:], cmd.Flags().Set("repo", repo)
}

// prAIFixArgs turns `pr status … --ai-fix` into `pr ai-fix …`. It works on the
// raw command line because --worktree takes a value on `pr status` and none on
// `pr ai-fix`.
func prAIFixArgs(args []string) ([]string, error) {
	at := slices.Index(args, "pr")
	if at < 0 || at+1 >= len(args) || args[at+1] != "status" {
		return args, nil
	}
	out := append(slices.Clone(args[:at+1]), "ai-fix")
	fix := false
	for i, arg := range args[at+2:] {
		if arg == "--" {
			out = append(out, args[at+2+i:]...)
			break
		}
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case name == "--ai-fix":
			fix = true
			if hasValue {
				var err error
				if fix, err = strconv.ParseBool(value); err != nil {
					return nil, fmt.Errorf("invalid --ai-fix value %q", value)
				}
			}
		case name == "--ai-fix-max-iterations":
			out = append(out, strings.Replace(arg, "--ai-fix-max-iterations", "--max-iterations", 1))
		default:
			out = append(out, arg)
		}
	}
	if fix {
		return out, nil
	}
	return slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return strings.HasPrefix(arg, "--ai-fix=") }), nil
}
