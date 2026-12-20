package fixtures

import (
	"fmt"
	"strings"
	"sync"
)

// ExpressionLanguage evaluates the expressions a fixture wraps in `${{ … }}`:
// a step's `if:`, a document's `if:` and `outputs:`, and any string a kind
// interpolates with StepContext.Interpolate. CEL stays the language of every
// unwrapped expression; a wrapped one is never translated into CEL, because a
// language such as GitHub Actions' has semantics CEL does not share (`||`
// returning an operand, loose coercion between strings and numbers).
//
// Languages register from init() in their own package (RegisterExpressionLanguage),
// like heavy kinds do.
type ExpressionLanguage interface {
	// Name is the language's name, used in errors.
	Name() string
	// Evaluate evaluates one expression, without its `${{ }}`, against ctx.
	Evaluate(expression string, ctx ExpressionContext) (any, error)
	// Truthy is how the language reads a value as an if: verdict.
	Truthy(value any) bool
	// String is how the language prints a value interpolated into a string.
	String(value any) string
	// StatusAware reports whether an if: reads the run's status (its own
	// always(), failure(), …), and so is evaluated after an earlier failure.
	StatusAware(expression string) bool
}

// ExpressionContext is what a wrapped expression sees: the roots a CEL
// expression of the same step would see (steps, env, needs, outputs and every
// step-id root) and the run's status.
type ExpressionContext struct {
	Vars   map[string]any
	Status RunStatus
}

// ExpressionRegistry holds the language `${{ … }}` dispatches to.
type ExpressionRegistry struct {
	mu      sync.RWMutex
	wrapped ExpressionLanguage
}

// DefaultExpressions is the registry every step evaluates through.
var DefaultExpressions = &ExpressionRegistry{}

// RegisterExpressionLanguage makes lang the language of `${{ … }}`. A second
// registration panics: two packages claiming the syntax is a wiring bug.
func RegisterExpressionLanguage(lang ExpressionLanguage) {
	DefaultExpressions.mu.Lock()
	defer DefaultExpressions.mu.Unlock()
	if DefaultExpressions.wrapped != nil {
		panic(fmt.Sprintf("fixtures: ${{ }} is already the %s expression language, cannot register %s", DefaultExpressions.wrapped.Name(), lang.Name()))
	}
	DefaultExpressions.wrapped = lang
}

// Replace swaps the registered language and returns the function restoring
// the previous one: the seam tests stand a language in with.
func (r *ExpressionRegistry) Replace(lang ExpressionLanguage) (restore func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	previous := r.wrapped
	r.wrapped = lang
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.wrapped = previous
	}
}

// Wrapped is the language of `${{ … }}`, or an error naming the expression
// when none is registered.
func (r *ExpressionRegistry) Wrapped(expression string) (ExpressionLanguage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.wrapped == nil {
		return nil, fmt.Errorf("%q uses ${{ }}, but no expression language is registered for it; import the package that registers one (e.g. the GitHub Actions emulator)", expression)
	}
	return r.wrapped, nil
}

// wrappedExpression is text's expression when the whole of text is one
// `${{ … }}`; ok is false for anything else, CEL included.
func wrappedExpression(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "${{") || !strings.HasSuffix(trimmed, "}}") {
		return "", false
	}
	inner := trimmed[3 : len(trimmed)-2]
	if strings.Contains(inner, "${{") {
		return "", false
	}
	return strings.TrimSpace(inner), true
}

// protectWrappedExpressions swaps every `${{ … }}` in text for a placeholder
// a Go template leaves alone, returning the function that swaps them back:
// `${{ }}` belongs to the expression language, which evaluates it at run time,
// so a Go template rendering the same string must not read it as an action.
func protectWrappedExpressions(text string) (string, func(string) string) {
	if !strings.Contains(text, "${{") {
		return text, func(s string) string { return s }
	}
	var out strings.Builder
	var saved []string
	rest := text
	for {
		start := strings.Index(rest, "${{")
		end := -1
		if start >= 0 {
			end = strings.Index(rest[start:], "}}")
		}
		if start < 0 || end < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:start])
		fmt.Fprintf(&out, "\x00gavel-expression-%d\x00", len(saved))
		saved = append(saved, rest[start:start+end+2])
		rest = rest[start+end+2:]
	}
	return out.String(), func(rendered string) string {
		for i, expression := range saved {
			rendered = strings.Replace(rendered, fmt.Sprintf("\x00gavel-expression-%d\x00", i), expression, 1)
		}
		return rendered
	}
}

// evalWrappedGate evaluates a wrapped if: through the registered language.
func evalWrappedGate(expression string, ctx ExpressionContext) (bool, error) {
	lang, err := DefaultExpressions.Wrapped(expression)
	if err != nil {
		return false, err
	}
	value, err := lang.Evaluate(expression, ctx)
	if err != nil {
		return false, fmt.Errorf("%s: %w", lang.Name(), err)
	}
	return lang.Truthy(value), nil
}

// interpolate replaces every `${{ … }}` in text with its value, printed by the
// registered language. Text without one is returned as is, with no language
// needed.
func interpolate(text string, ctx ExpressionContext) (string, error) {
	if !strings.Contains(text, "${{") {
		return text, nil
	}
	lang, err := DefaultExpressions.Wrapped(text)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	rest := text
	for {
		start := strings.Index(rest, "${{")
		if start < 0 {
			out.WriteString(rest)
			return out.String(), nil
		}
		end := strings.Index(rest[start:], "}}")
		if end < 0 {
			return "", fmt.Errorf("unterminated ${{ in %q", text)
		}
		value, err := lang.Evaluate(strings.TrimSpace(rest[start+3:start+end]), ctx)
		if err != nil {
			return "", fmt.Errorf("%s: %q: %w", lang.Name(), rest[start:start+end+2], err)
		}
		out.WriteString(rest[:start])
		out.WriteString(lang.String(value))
		rest = rest[start+end+2:]
	}
}

// Interpolate replaces every `${{ … }}` in text with its value in the
// registered expression language, against this step's roots and the run's
// status: the seam a kind uses for strings it evaluates at run time (a
// script's `${{ steps.build.outputs.version }}`).
func (s *StepContext) Interpolate(text string) (string, error) {
	return interpolate(text, ExpressionContext{Vars: s.CELVars(nil), Status: s.Scope.RunStatus()})
}
