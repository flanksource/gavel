// Package remote offloads test frameworks and linters to `gavel ssh serve`
// runners selected by the remote: section of .gavel.yaml.
package remote

import (
	"fmt"
	"runtime"
	"slices"
	"sort"
	"strings"

	"cel.dev/cel-go/cel"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// PlanInput is what one test/lint run would execute locally.
type PlanInput struct {
	Frameworks []string // detected/selected frameworks for this run
	Linters    []string // detected/selected linters for this run
	Changed    []string // repo-relative changed/selected files (may be empty)
	Env        map[string]string
	CI         bool
	Force      string // --remote=<runner>: assign everything to it; AnyRunner picks the only configured one
}

// AnyRunner is a bare --remote: the only configured runner takes everything.
const AnyRunner = "*"

// Assignment is the work one runner takes over.
type Assignment struct {
	Runner     string
	Config     verify.RemoteRunner
	Frameworks []string
	Linters    []string
}

// Placement is where one framework or linter may run.
type Placement struct {
	Kind string // job.KindTest or job.KindLint
	Name string // the framework or linter, as PlanInput spells it
	// Candidates are runner names and verify.LocalRunner. One is an assignment;
	// several are the router's to choose from.
	Candidates []string
	// Ruled is set when a rule or --remote chose the candidates.
	Ruled bool
}

// Place gives each framework, then each linter, its candidates: those of the
// first rule that lists it and whose paths and when conditions pass, else this
// machine and, while routing is on, the router's pool. With routing off a rule
// that lists several runners assigns its first.
func Place(cfg verify.RemoteConfig, in PlanInput) ([]Placement, error) {
	if in.Force != "" {
		return forcedPlacements(cfg, in)
	}
	rules, err := compileRules(cfg)
	if err != nil {
		return nil, err
	}
	frameworkKeys, err := canonicalFrameworks(in.Frameworks)
	if err != nil {
		return nil, err
	}
	vars := celVars(in)
	pool, routing, err := routerPool(cfg, vars)
	if err != nil {
		return nil, err
	}
	placements := make([]Placement, 0, len(in.Frameworks)+len(in.Linters))
	for _, item := range workItems(in) {
		placement := Placement{Kind: item.Kind, Name: item.Name, Candidates: append([]string{verify.LocalRunner}, pool...)}
		for _, rule := range rules {
			listed := slices.Contains(rule.Linters, item.Name)
			if item.Kind == job.KindTest {
				listed = slices.Contains(rule.Frameworks, frameworkKeys[item.Name])
			}
			if !listed {
				continue
			}
			ok, err := rule.matches(in.Changed, vars)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			placement.Candidates, placement.Ruled = rule.Targets(), true
			if !routing {
				placement.Candidates = placement.Candidates[:1]
			}
			break
		}
		placements = append(placements, placement)
	}
	return placements, nil
}

// workItems are the run's frameworks, then its linters.
func workItems(in PlanInput) []Placement {
	var items []Placement
	for _, name := range in.Frameworks {
		items = append(items, Placement{Kind: job.KindTest, Name: name})
	}
	for _, name := range in.Linters {
		items = append(items, Placement{Kind: job.KindLint, Name: name})
	}
	return items
}

// routerPool is the router's runners, and whether it routes this run: there is
// a router with a pool, and its when holds.
func routerPool(cfg verify.RemoteConfig, vars map[string]any) (pool []string, routing bool, err error) {
	if pool, err = cfg.RouterPool(); err != nil || len(pool) == 0 {
		return nil, false, err
	}
	env, err := whenEnv()
	if err != nil {
		return nil, false, err
	}
	when, err := compileWhen(env, cfg.Router.When)
	if err == nil {
		routing, err = evaluateWhen(when, cfg.Router.When, vars)
	}
	if err != nil {
		return nil, false, fmt.Errorf("remote.router: %w", err)
	}
	if !routing {
		return nil, false, nil
	}
	return pool, true, nil
}

// Assignments gathers the work placed on one runner alone into an assignment
// per runner. Work placed on this machine, or left to the router, is absent.
func Assignments(cfg verify.RemoteConfig, placements []Placement) []Assignment {
	var out []Assignment
	for _, p := range placements {
		if len(p.Candidates) != 1 || p.Candidates[0] == verify.LocalRunner {
			continue
		}
		runner := p.Candidates[0]
		i := slices.IndexFunc(out, func(a Assignment) bool { return a.Runner == runner })
		if i < 0 {
			i = len(out)
			out = append(out, Assignment{Runner: runner, Config: cfg.Runners[runner]})
		}
		if p.Kind == job.KindTest {
			out[i].Frameworks = append(out[i].Frameworks, p.Name)
		} else {
			out[i].Linters = append(out[i].Linters, p.Name)
		}
	}
	return out
}

func forcedPlacements(cfg verify.RemoteConfig, in PlanInput) ([]Placement, error) {
	flag := fmt.Sprintf("--remote %q", in.Force)
	if in.Force == AnyRunner {
		flag = "--remote"
	}
	switch {
	case len(cfg.Runners) == 0:
		return nil, fmt.Errorf("%s: no remote.runners are configured in .gavel.yaml (add one with gavel remote add)", flag)
	case in.Force == AnyRunner && len(cfg.Runners) > 1:
		return nil, fmt.Errorf("--remote: %d runners are configured (%s): name one with --remote=<runner>", len(cfg.Runners), knownRunners(cfg))
	case in.Force == AnyRunner:
		for name := range cfg.Runners {
			in.Force = name
		}
	}
	if _, ok := cfg.Runners[in.Force]; !ok {
		return nil, fmt.Errorf("--remote %q: unknown runner (known: %s)", in.Force, knownRunners(cfg))
	}
	placements := workItems(in)
	for i := range placements {
		placements[i].Candidates, placements[i].Ruled = []string{in.Force}, true
	}
	return placements, nil
}

// canonicalFrameworks maps each input framework to its canonical name, the
// form compiled rules hold.
func canonicalFrameworks(names []string) (map[string]string, error) {
	keys := make(map[string]string, len(names))
	for _, name := range names {
		framework, err := parsers.ParseFramework(name)
		if err != nil {
			return nil, fmt.Errorf("plan remote frameworks: %w", err)
		}
		keys[name] = string(framework)
	}
	return keys, nil
}

func knownRunners(cfg verify.RemoteConfig) string {
	names := make([]string, 0, len(cfg.Runners))
	for name := range cfg.Runners {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

type compiledRule struct {
	verify.RemoteRule
	label string
	when  cel.Program
	match *bool
}

// compileRules validates every rule up front — runner names, globs and when
// expressions — so a broken rule fails the run even when no input reaches it.
func compileRules(cfg verify.RemoteConfig) ([]*compiledRule, error) {
	env, err := whenEnv()
	if err != nil {
		return nil, err
	}
	rules := make([]*compiledRule, 0, len(cfg.Rules))
	for i, rule := range cfg.Rules {
		compiled, err := compileRule(env, cfg, i, rule)
		if err != nil {
			return nil, err
		}
		rules = append(rules, compiled)
	}
	return rules, nil
}

func compileRule(env *cel.Env, cfg verify.RemoteConfig, index int, rule verify.RemoteRule) (*compiledRule, error) {
	label := rule.Label(index)
	out := &compiledRule{RemoteRule: rule, label: label}
	for _, name := range rule.Targets() {
		if name == verify.LocalRunner {
			continue
		}
		runner, ok := cfg.Runners[name]
		if !ok {
			return nil, fmt.Errorf("remote rule %q: unknown runner %q (known: %s)", label, name, knownRunners(cfg))
		}
		if len(rule.Targets()) > 1 {
			if err := runner.Routable(); err != nil {
				return nil, fmt.Errorf("remote rule %q: runners: %s: %w", label, name, err)
			}
		}
	}
	// Detected frameworks arrive canonical ("go test"); rules may use any
	// spelling the --framework flag accepts ("go").
	out.Frameworks = make([]string, len(rule.Frameworks))
	for i, name := range rule.Frameworks {
		framework, err := parsers.ParseFramework(name)
		if err != nil {
			return nil, fmt.Errorf("remote rule %q: %w", label, err)
		}
		out.Frameworks[i] = string(framework)
	}
	for _, pattern := range rule.Paths {
		if !doublestar.ValidatePattern(pattern) {
			return nil, fmt.Errorf("remote rule %q: invalid paths glob %q", label, pattern)
		}
	}
	var err error
	if out.when, err = compileWhen(env, rule.When); err != nil {
		return nil, fmt.Errorf("remote rule %q: %w", label, err)
	}
	return out, nil
}

// compileWhen is a when expression's program, nil for an empty one.
func compileWhen(env *cel.Env, when string) (cel.Program, error) {
	if when == "" {
		return nil, nil
	}
	ast, issues := env.Compile(when)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("when %q: %w", when, issues.Err())
	}
	if ast.OutputType() != cel.BoolType {
		return nil, fmt.Errorf("when must be a bool, %q is %s", when, ast.OutputType())
	}
	program, err := env.Program(ast)
	if err != nil {
		return nil, fmt.Errorf("when %q: %w", when, err)
	}
	return program, nil
}

// evaluateWhen is whether program, compiled from when, holds; nil always does.
func evaluateWhen(program cel.Program, when string, vars map[string]any) (bool, error) {
	if program == nil {
		return true, nil
	}
	out, _, err := program.Eval(vars)
	if err != nil {
		return false, fmt.Errorf("when %q: %w", when, err)
	}
	value, ok := out.Value().(bool)
	if !ok {
		return false, fmt.Errorf("when must be a bool, %q returned %T", when, out.Value())
	}
	return value, nil
}

// matches evaluates the rule's paths and when conditions once per Plan; the
// result does not depend on which framework or linter asked.
func (r *compiledRule) matches(changed []string, vars map[string]any) (bool, error) {
	if r.match != nil {
		return *r.match, nil
	}
	ok, err := r.evaluate(changed, vars)
	if err != nil {
		return false, fmt.Errorf("remote rule %q: %w", r.label, err)
	}
	r.match = &ok
	return ok, nil
}

func (r *compiledRule) evaluate(changed []string, vars map[string]any) (bool, error) {
	if len(r.Paths) > 0 && !anyPathMatches(r.Paths, changed) {
		return false, nil
	}
	return evaluateWhen(r.when, r.When, vars)
}

// anyPathMatches reports whether any changed file matches any pattern. The
// patterns were validated at compile time, so Match cannot fail here.
func anyPathMatches(patterns, changed []string) bool {
	for _, file := range changed {
		for _, pattern := range patterns {
			if doublestar.MatchUnvalidated(pattern, file) {
				return true
			}
		}
	}
	return false
}

func whenEnv() (*cel.Env, error) {
	env, err := cel.NewEnv(
		cel.Variable("changed", cel.ListType(cel.StringType)),
		cel.Variable("frameworks", cel.ListType(cel.StringType)),
		cel.Variable("linters", cel.ListType(cel.StringType)),
		cel.Variable("os", cel.StringType),
		cel.Variable("ci", cel.BoolType),
		cel.Variable("env", cel.MapType(cel.StringType, cel.StringType)),
	)
	if err != nil {
		return nil, fmt.Errorf("remote rule when env: %w", err)
	}
	return env, nil
}

func celVars(in PlanInput) map[string]any {
	env := in.Env
	if env == nil {
		env = map[string]string{}
	}
	return map[string]any{
		"changed":    nonNil(in.Changed),
		"frameworks": nonNil(in.Frameworks),
		"linters":    nonNil(in.Linters),
		"os":         runtime.GOOS,
		"ci":         in.CI,
		"env":        env,
	}
}

func nonNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
