package fixtures

import (
	"slices"

	"cel.dev/cel-go/cel"
	celast "cel.dev/cel-go/common/ast"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
)

// statusFunctions are the gate functions that read the run's status. An if:
// calling any of them is status-aware: it is evaluated even after an earlier
// step failed or the document was cancelled. Any other if: carries an implicit
// success(), as on GitHub Actions.
var statusFunctions = []string{"success", "failure", "always", "cancelled"}

// statusAwareIf reports whether a CEL if: calls a status function as a global
// function, or, wrapped in ${{ }}, whether its language says it does. An
// expression that does not parse is not status-aware; evaluating it reports
// the parse error.
func statusAwareIf(expression string) bool {
	if expression == "" {
		return false
	}
	if inner, ok := wrappedExpression(expression); ok {
		lang, err := DefaultExpressions.Wrapped(expression)
		return err == nil && lang.StatusAware(inner)
	}
	return callsAny(expression, statusFunctions)
}

// runsAfterFailure reports whether an if: asks for more than success(): its
// step reports on a failure or cleans up after one.
func runsAfterFailure(expression string) bool {
	if _, ok := wrappedExpression(expression); ok {
		return statusAwareIf(expression)
	}
	return callsAny(expression, []string{"failure", "always", "cancelled"})
}

func callsAny(expression string, functions []string) bool {
	env, err := cel.NewEnv()
	if err != nil {
		return false
	}
	parsed, issues := env.Parse(expression)
	if issues.Err() != nil {
		return false
	}
	aware := false
	celast.PreOrderVisit(parsed.NativeRep().Expr(), celast.NewExprVisitor(func(expr celast.Expr) {
		if expr.Kind() != celast.CallKind {
			return
		}
		call := expr.AsCall()
		aware = aware || (!call.IsMemberFunction() && slices.Contains(functions, call.FunctionName()))
	}))
	return aware
}

// evalGate evaluates an if: — a step's or a document's — over vars and the
// run's status: wrapped in ${{ }} through the registered expression language,
// otherwise as CEL with the status functions bound.
func evalGate(expression string, vars map[string]any, status RunStatus) (bool, string, error) {
	if inner, ok := wrappedExpression(expression); ok {
		run, err := evalWrappedGate(inner, ExpressionContext{Vars: vars, Status: status})
		return run, "", err
	}
	return evalStepCELEnv(expression, vars, statusCELFunctions(status))
}

// RunStatus is the state status functions read: whether a step before this one
// failed, and whether the document was cancelled.
type RunStatus struct {
	Failed    bool
	Cancelled bool
	Skipped   bool
}

// Result is the status as GitHub names a job's or step's outcome so far.
func (s RunStatus) Result() string {
	switch {
	case s.Cancelled:
		return "cancelled"
	case s.Failed:
		return "failure"
	case s.Skipped:
		return "skipped"
	}
	return "success"
}

// statusCELFunctions binds success(), failure(), always() and cancelled() to
// status for one evaluation.
func statusCELFunctions(status RunStatus) []cel.EnvOption {
	values := map[string]bool{
		"success":   status.Result() == "success",
		"failure":   status.Failed && !status.Cancelled,
		"always":    true,
		"cancelled": status.Cancelled,
	}
	options := make([]cel.EnvOption, 0, len(values))
	for _, name := range statusFunctions {
		value := types.Bool(values[name])
		options = append(options, cel.Function(name, cel.Overload(name+"_status", []*cel.Type{}, cel.BoolType,
			cel.FunctionBinding(func(...ref.Val) ref.Val { return value }))))
	}
	return options
}
