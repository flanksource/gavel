// Package fixtureargs reads a `gavel fixtures` command line before cobra parses
// it: which arguments are fixture files and which partials --include names, so
// the files can be loaded (their params become flags) the way the run will.
package fixtureargs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/spf13/pflag"

	"github.com/flanksource/gavel/fixtures"
)

// IncludeFlag is the repeatable flag naming caller partials.
const IncludeFlag = "include"

// CommandLine is what a `gavel fixtures` command line names.
type CommandLine struct {
	// Files are the existing fixture files the positional arguments name,
	// directly or as a doublestar glob.
	Files []string
	// Parse carries the --include partials, relative ones resolved against the
	// directory the fixture paths are relative to.
	Parse fixtures.ParseOptions
}

// Read splits args against the command's flag sets and resolves its fixture
// files and includes against cwd, the base of the positional paths.
func Read(args []string, cwd string, sets ...*pflag.FlagSet) (CommandLine, error) {
	positional, values, err := Split(args, sets...)
	if err != nil {
		return CommandLine{}, err
	}
	files, err := Files(positional)
	if err != nil {
		return CommandLine{}, err
	}
	includes := AbsoluteIncludes(values[IncludeFlag], cwd)
	return CommandLine{Files: files, Parse: fixtures.ParseOptions{Includes: includes, BaseDir: cwd, Origin: "--" + IncludeFlag}}, nil
}

// Split parses args against the flag sets' names, shorthands and arities
// without setting any of their values, returning the positional arguments and
// every value each flag was given. A value-taking flag's value is never
// positional. A flag none of the sets declares (a fixture's --<param>, which
// exists only once its file is loaded) is skipped together with the argument
// after it unless that argument is itself a flag.
func Split(args []string, sets ...*pflag.FlagSet) ([]string, map[string][]string, error) {
	scratch := pflag.NewFlagSet("fixtures", pflag.ContinueOnError)
	scratch.ParseErrorsAllowlist.UnknownFlags = true
	scratch.SetOutput(io.Discard)
	values := map[string][]string{}
	for _, set := range sets {
		set.VisitAll(func(flag *pflag.Flag) { mirror(scratch, flag, values) })
	}
	if err := scratch.Parse(args); err != nil {
		return nil, nil, err
	}
	return scratch.Args(), values, nil
}

// mirror declares flag on scratch with a recorder for its value; the first set
// to declare a name or shorthand owns it, as cobra's local flags shadow
// inherited ones.
func mirror(scratch *pflag.FlagSet, flag *pflag.Flag, values map[string][]string) {
	if scratch.Lookup(flag.Name) != nil {
		return
	}
	shorthand := flag.Shorthand
	if shorthand != "" && scratch.ShorthandLookup(shorthand) != nil {
		shorthand = ""
	}
	scratch.VarPF(recorder{name: flag.Name, values: values}, flag.Name, shorthand, "").NoOptDefVal = flag.NoOptDefVal
}

// recorder collects a mirrored flag's values instead of the real flag's.
type recorder struct {
	name   string
	values map[string][]string
}

func (r recorder) Set(value string) error {
	r.values[r.name] = append(r.values[r.name], value)
	return nil
}

func (r recorder) String() string { return "" }
func (r recorder) Type() string   { return "string" }

// Files are the existing fixture files positional arguments name, directly or
// as a doublestar glob, each once.
func Files(positional []string) ([]string, error) {
	var paths []string
	for _, arg := range positional {
		matches, err := doublestar.FilepathGlob(arg)
		if err != nil {
			return nil, fmt.Errorf("fixture path %q: %w", arg, err)
		}
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && !info.IsDir() && IsFixtureFile(match) && !slices.Contains(paths, match) {
				paths = append(paths, match)
			}
		}
	}
	return paths, nil
}

// IsFixtureFile reports whether path is a structured fixture or a markdown
// file.
func IsFixtureFile(path string) bool {
	return fixtures.IsStructuredFixtureFile(path) || strings.EqualFold(filepath.Ext(path), ".md")
}

// AbsoluteIncludes resolves relative include paths against base, leaving
// absolute paths and gavel:<name> references as they are.
func AbsoluteIncludes(refs []string, base string) []string {
	out := make([]string, len(refs))
	for i, ref := range refs {
		out[i] = ref
		if ref != "" && !strings.HasPrefix(ref, fixtures.PartialRefPrefix) && !filepath.IsAbs(ref) {
			out[i] = filepath.Join(base, ref)
		}
	}
	return out
}
