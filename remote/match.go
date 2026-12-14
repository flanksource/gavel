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

// Plan assigns each framework and linter to the runner of the first rule that
// lists it and whose paths and when conditions pass. Anything no rule claims
// stays local and is absent from the result.
func Plan(cfg verify.RemoteConfig, in PlanInput) ([]Assignment, error) {
	if in.Force != "" {
		return forcedPlan(cfg, in)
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
	planned := map[string]*Assignment{}
	var order []string
	claimed := map[string]bool{}
	for _, rule := range rules {
		frameworks := unclaimed(in.Frameworks, rule.Frameworks, claimed, frameworkKeys)
		linters := unclaimed(in.Linters, rule.Linters, claimed, nil)
		if len(frameworks)+len(linters) == 0 {
			continue
		}
		ok, err := rule.matches(in.Changed, vars)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		claim(claimed, frameworks, frameworkKeys)
		claim(claimed, linters, nil)
		a, seen := planned[rule.Runner]
		if !seen {
			a = &Assignment{Runner: rule.Runner, Config: cfg.Runners[rule.Runner]}
			planned[rule.Runner] = a
			order = append(order, rule.Runner)
		}
		a.Frameworks = append(a.Frameworks, frameworks...)
		a.Linters = append(a.Linters, linters...)
	}
	var out []Assignment
	for _, runner := range order {
		out = append(out, *planned[runner])
	}
	return out, nil
}

func forcedPlan(cfg verify.RemoteConfig, in PlanInput) ([]Assignment, error) {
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
	runner, ok := cfg.Runners[in.Force]
	if !ok {
		return nil, fmt.Errorf("--remote %q: unknown runner (known: %s)", in.Force, knownRunners(cfg))
	}
	if len(in.Frameworks)+len(in.Linters) == 0 {
		return nil, nil
	}
	return []Assignment{{
		Runner:     in.Force,
		Config:     runner,
		Frameworks: slices.Clone(in.Frameworks),
		Linters:    slices.Clone(in.Linters),
	}}, nil
}

// unclaimed returns the items of input the rule lists that no earlier rule has
// claimed, in input order. keys, when set, maps each item to the canonical
// name rules are compared by.
func unclaimed(input, listed []string, claimed map[string]bool, keys map[string]string) []string {
	var out []string
	for _, item := range input {
		name, key := claimKey(item, keys)
		if verify.RemoteSelectionMatches(listed, name) && !claimed[key] {
			out = append(out, item)
		}
	}
	return out
}

func claim(claimed map[string]bool, items []string, keys map[string]string) {
	for _, item := range items {
		_, key := claimKey(item, keys)
		claimed[key] = true
	}
}

// claimKey returns the name rules list item under and its claim key, which
// keeps a framework and a linter of the same name apart. frameworkKeys is nil
// for linters.
func claimKey(item string, frameworkKeys map[string]string) (name, key string) {
	if frameworkKeys == nil {
		return item, "linter:" + item
	}
	return frameworkKeys[item], "framework:" + frameworkKeys[item]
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

// ValidateRules checks a draft against the runners visible to its layer.
func ValidateRules(cfg verify.RemoteConfig) error {
	_, err := compileRules(cfg)
	return err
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
	label := rule.Name
	if label == "" {
		label = fmt.Sprintf("#%d", index+1)
	}
	out := &compiledRule{RemoteRule: rule, label: label}
	if _, ok := cfg.Runners[rule.Runner]; !ok {
		return nil, fmt.Errorf("remote rule %q: unknown runner %q (known: %s)", label, rule.Runner, knownRunners(cfg))
	}
	// Detected frameworks arrive canonical ("go test"); rules may use any
	// spelling the --framework flag accepts ("go").
	out.Frameworks = make([]string, len(rule.Frameworks))
	for i, name := range rule.Frameworks {
		raw, exclude := strings.CutPrefix(name, "-")
		framework, err := parsers.ParseFramework(raw)
		if err != nil {
			return nil, fmt.Errorf("remote rule %q: %w", label, err)
		}
		out.Frameworks[i] = string(framework)
		if exclude {
			out.Frameworks[i] = "-" + out.Frameworks[i]
		}
	}
	for _, name := range rule.Linters {
		if strings.TrimSpace(strings.TrimPrefix(name, "-")) == "" {
			return nil, fmt.Errorf("remote rule %q: empty linter selection", label)
		}
	}
	for _, pattern := range rule.Paths {
		if !doublestar.ValidatePattern(pattern) {
			return nil, fmt.Errorf("remote rule %q: invalid paths glob %q", label, pattern)
		}
	}
	if rule.When == "" {
		return out, nil
	}
	program, err := compileWhen(env, rule.When)
	if err != nil {
		return nil, fmt.Errorf("remote rule %q: %w", label, err)
	}
	out.when = program
	return out, nil
}

func compileWhen(env *cel.Env, expression string, opts ...cel.ProgramOption) (cel.Program, error) {
	ast, issues := env.Compile(expression)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("when %q: %w", expression, issues.Err())
	}
	if ast.OutputType() != cel.BoolType {
		return nil, fmt.Errorf("when must be a bool, %q is %s", expression, ast.OutputType())
	}
	return env.Program(ast, opts...)
}

// PreviewWhen runs a routing condition with explicit sample data only.
func PreviewWhen(expression, sampleOS string, sample PlanInput) (bool, error) {
	if strings.TrimSpace(expression) == "" || strings.TrimSpace(sampleOS) == "" {
		return false, fmt.Errorf("expression and sample OS are required")
	}
	env, err := whenEnv()
	if err != nil {
		return false, err
	}
	program, err := compileWhen(env, expression, cel.CostLimit(100000))
	if err != nil {
		return false, err
	}
	vars := celVars(sample)
	vars["os"] = sampleOS
	rule := compiledRule{RemoteRule: verify.RemoteRule{When: expression}, when: program}
	return rule.evaluate(sample.Changed, vars)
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
	if r.when == nil {
		return true, nil
	}
	out, _, err := r.when.Eval(vars)
	if err != nil {
		return false, fmt.Errorf("when %q: %w", r.When, err)
	}
	value, ok := out.Value().(bool)
	if !ok {
		return false, fmt.Errorf("when must be a bool, %q returned %T", r.When, out.Value())
	}
	return value, nil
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
