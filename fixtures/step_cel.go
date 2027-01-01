package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"cel.dev/cel-go/cel"
	"github.com/flanksource/gomplate/v4"
)

// PlainValue converts a typed value to the maps and slices CEL navigates. Step
// outputs must hold only such plain values: a struct left in them is rewritten
// by CEL evaluation, dropping its own JSON encoding (durations become integers).
// A whole number stays an int64 and a decimal a float64 (PlainJSON).
func PlainValue(value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode %T for CEL: %w", value, err)
	}
	plain, err := PlainJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("decode %T for CEL: %w", value, err)
	}
	return plain, nil
}

// PlainJSON decodes a JSON document into maps, slices and scalars, keeping a
// whole number as an int64 rather than a float64, so a bigint column prints as
// 10946006, not 1.0946006e+07, and compares exactly. A whole number beyond
// int64 is an error rather than a silently rounded float.
func PlainJSON(raw []byte) (any, error) {
	tree, err := decodeOrderedJSON(raw)
	if err != nil {
		return nil, err
	}
	return nativeConfig(tree)
}

// evalStepCEL evaluates a boolean CEL expression of a step — its `cel:`, a
// wait's until/failWhen, a retry's when — through the same gomplate CEL
// environment an exec expectation uses. A false or failed evaluation carries
// the rendered trace of the values the expression saw.
func evalStepCEL(expression string, vars map[string]any) (bool, string, error) {
	return evalStepCELEnv(expression, vars, nil)
}

// evalStepCELEnv is evalStepCEL with extra CEL functions: an if:'s status
// functions.
func evalStepCELEnv(expression string, vars map[string]any, envs []cel.EnvOption) (bool, string, error) {
	template := gomplate.Template{Expression: expression, CelEnvs: append(ANSICelFunctions(), envs...)}
	done := WatchRecordedReads(vars, expression)
	output, err := gomplate.RunExpression(vars, template)
	err = errors.Join(err, done())
	if err != nil {
		return false, traceCELFailure(expression, vars, template, celFailureError), err
	}
	switch v := output.(type) {
	case bool:
		if !v {
			return false, traceCELFailure(expression, vars, template, celFailureFalse), nil
		}
		return true, "", nil
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true":
			return true, "", nil
		case "false":
			return false, "", nil
		}
	}
	return false, "", fmt.Errorf("%s did not return a boolean: got %T(%v)", expression, output, output)
}

// CELVars is the CEL environment this step's own expressions evaluate against,
// given its outputs: what `cel:`, `if:` and a kind's own expressions (a query's
// `findings:`) all see.
func (s *StepContext) CELVars(outputs map[string]any) map[string]any {
	return s.Iteration.addTo(stepCELVars(outputs, s.Scope))
}

// ReservedRoots are the CEL and template roots a step id may not take: a step
// with one of these ids is a load error. item and index are a foreach item's.
var ReservedRoots = []string{"monitors", "outputs", "env", "steps", "needs", "fixture", "tmp", "item", "index"}

// rootIdentifier is what a step id must look like to be bound as a root: a
// CEL identifier, which is also a Go template field name.
var rootIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// celKeywords cannot name a CEL root even though they match rootIdentifier.
var celKeywords = []string{"true", "false", "null", "in", "as", "break", "const", "continue", "else", "for",
	"function", "if", "import", "let", "loop", "package", "namespace", "return", "var", "void", "while"}

// IsRootID reports whether a step id is bound as a CEL and template root.
func IsRootID(id string) bool {
	return rootIdentifier.MatchString(id) && !slices.Contains(celKeywords, id) && !slices.Contains(ReservedRoots, id)
}

// stepIDRoots binds every completed step's outputs under its id, for ids that
// can be a root (IsRootID); the rest stay reachable through steps.<id>. The
// events that started the run are roots beside them.
func stepIDRoots(scope *StepScope) map[string]any {
	roots := map[string]any{}
	maps.Copy(roots, scope.events)
	if monitors := scope.monitorSnapshot(); len(monitors) > 0 {
		roots["monitors"] = monitors
	}
	for id, outputs := range scope.StepOutputs() {
		if IsRootID(id) {
			roots[id] = outputs
		}
	}
	return roots
}

// stepCELVars is the environment a step's own expressions see: every earlier
// step's outputs under its id, its own outputs as top-level roots over them,
// then the reserved roots `outputs`, `env` and `steps`, which win over both
// (reach a shadowed output through `outputs.<name>`).
func stepCELVars(outputs map[string]any, scope *StepScope) map[string]any {
	vars := stepIDRoots(scope)
	for k, v := range outputs {
		vars[k] = v
	}
	if outputs == nil {
		outputs = map[string]any{}
	}
	vars["outputs"] = outputs
	vars["env"] = scope.Env.Map()
	vars["steps"] = scope.StepOutputs()
	if needs := scope.Needs(); needs != nil {
		vars["needs"] = needs
	}
	return vars
}
