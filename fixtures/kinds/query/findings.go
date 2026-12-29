package query

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/findings"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gomplate/v4"
)

// findingsSource is Violation.Source and the fingerprint's linter name.
const findingsSource = "query"

// findingsSpec is a step's `findings:`: a CEL expression returning a list of
// violation maps, or a per-row mapper.
type findingsSpec struct {
	expression string
	mapper     *rowMapper
}

// rowMapper maps each row where When holds to one violation. String fields
// are Go templates over .row (and the step's CEL roots); Severity is a
// literal severity or a CEL expression returning one.
type rowMapper struct {
	When      string `json:"when,omitempty"`
	Severity  string `json:"severity"`
	Rule      string `json:"rule,omitempty"`
	Message   string `json:"message"`
	Code      string `json:"code,omitempty"`
	Locations []any  `json:"locations,omitempty"`
}

func parseFindings(raw json.RawMessage) (*findingsSpec, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var expression string
	if err := json.Unmarshal(raw, &expression); err == nil {
		if strings.TrimSpace(expression) == "" {
			return nil, errors.New("findings expression is empty")
		}
		return &findingsSpec{expression: expression}, nil
	}
	mapper := &rowMapper{}
	if err := decodeStrict(raw, mapper); err != nil {
		return nil, fmt.Errorf("findings must be a CEL expression or a row mapper: %w", err)
	}
	if mapper.Severity == "" || mapper.Message == "" {
		return nil, errors.New("findings row mapper needs severity and message")
	}
	return &findingsSpec{mapper: mapper}, nil
}

// evaluate is the step's violations, fingerprinted; nil without findings.
func (f *findingsSpec) evaluate(step *fixtures.StepContext, outputs map[string]any) ([]models.Violation, error) {
	if f == nil {
		return nil, nil
	}
	var elements []map[string]any
	var err error
	if f.mapper != nil {
		elements, err = f.mapper.apply(step, outputs)
	} else {
		elements, err = findings.Evaluate(step, f.expression, outputs)
	}
	if err != nil {
		return nil, err
	}
	return findings.Violations(elements, findings.Options{Source: findingsSource, Rule: stepRef(step), WorkDir: step.WorkDir})
}

// apply renders one violation map per row where When holds, over the rows of
// every result set in order (eachRow); resultSet is the 0-based index of a
// row's set.
func (m *rowMapper) apply(step *fixtures.StepContext, outputs map[string]any) ([]map[string]any, error) {
	var elements []map[string]any
	err := eachRow(outputs, func(set, index int, row any) error {
		vars := step.CELVars(outputs)
		vars["row"], vars["resultSet"] = row, set
		element, keep, err := m.applyRow(step, vars)
		if err != nil {
			return fmt.Errorf("findings result set %d row %d: %w", set, index, err)
		}
		if keep {
			elements = append(elements, element)
		}
		return nil
	})
	return elements, err
}

func (m *rowMapper) applyRow(step *fixtures.StepContext, vars map[string]any) (map[string]any, bool, error) {
	if m.When != "" {
		keep, err := evalBool(m.When, vars)
		if err != nil || !keep {
			return nil, false, err
		}
	}
	severity, err := m.severity(vars)
	if err != nil {
		return nil, false, err
	}
	render := func(text string) (string, error) { return step.Scope.Render(text, vars) }
	element := map[string]any{"severity": severity}
	for key, text := range map[string]string{"rule": m.Rule, "message": m.Message, "code": m.Code} {
		if text == "" {
			continue
		}
		if element[key], err = render(text); err != nil {
			return nil, false, fmt.Errorf("%s: %w", key, err)
		}
	}
	locations, err := renderLeaves(m.Locations, render)
	if err != nil {
		return nil, false, fmt.Errorf("locations: %w", err)
	}
	if locations != nil {
		element["locations"] = locations
	}
	return element, true, nil
}

// severity is the literal severity, else the CEL expression's result.
func (m *rowMapper) severity(vars map[string]any) (string, error) {
	switch models.ViolationSeverity(m.Severity) {
	case models.SeverityError, models.SeverityWarning, models.SeverityInfo:
		return m.Severity, nil
	}
	output, err := gomplate.RunExpression(vars, gomplate.Template{Expression: m.Severity, CelEnvs: fixtures.ANSICelFunctions()})
	if err != nil {
		return "", fmt.Errorf("severity %s: %w", m.Severity, err)
	}
	severity, ok := output.(string)
	if !ok {
		return "", fmt.Errorf("severity %s returned %T, want error, warning or info", m.Severity, output)
	}
	return severity, nil
}

// renderLeaves renders every string inside value, keeping its shape.
func renderLeaves(value any, render func(string) (string, error)) (any, error) {
	switch v := value.(type) {
	case string:
		return render(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			rendered, err := renderLeaves(item, render)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}
			out[i] = rendered
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			rendered, err := renderLeaves(item, render)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			out[key] = rendered
		}
		return out, nil
	}
	return value, nil
}

func evalBool(expression string, vars map[string]any) (bool, error) {
	done := fixtures.WatchRecordedReads(vars, expression)
	output, err := gomplate.RunExpression(vars, gomplate.Template{Expression: expression, CelEnvs: fixtures.ANSICelFunctions()})
	err = errors.Join(err, done())
	if err != nil {
		return false, fmt.Errorf("%s: %w", expression, err)
	}
	value, ok := output.(bool)
	if !ok {
		return false, fmt.Errorf("%s returned %T(%v), want a boolean", expression, output, output)
	}
	return value, nil
}
