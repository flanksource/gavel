// Package findings turns what a fixture step reports into lint violations: the `findings:` that the
// query and exec kinds share.
package findings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	captainapi "github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gomplate/v4"
)

// maxReported bounds the findings a step's report carries — as children and
// under its `findings` output — whatever the number it produced.
const maxReported = 100

// finding is the violation shape a findings element decodes from.
type finding struct {
	Severity  models.ViolationSeverity   `json:"severity"`
	Rule      string                     `json:"rule,omitempty"`
	Message   string                     `json:"message"`
	Code      string                     `json:"code,omitempty"`
	Locations []models.ViolationLocation `json:"locations,omitempty"`
}

// Evaluate runs a CEL expression over a step's outputs. It must return a list
// of violation maps.
func Evaluate(step *fixtures.StepContext, expression string, outputs map[string]any) ([]map[string]any, error) {
	vars := step.CELVars(outputs)
	done := fixtures.WatchRecordedReads(vars, expression)
	output, err := gomplate.RunExpression(vars, gomplate.Template{Expression: expression, CelEnvs: fixtures.ANSICelFunctions()})
	err = errors.Join(err, done())
	if err != nil {
		return nil, fmt.Errorf("findings %s: %w", expression, err)
	}
	plain, err := fixtures.PlainValue(output)
	if err != nil {
		return nil, err
	}
	list, ok := plain.([]any)
	if !ok {
		return nil, fmt.Errorf("findings %s returned %T, want a list of maps", expression, plain)
	}
	elements := make([]map[string]any, len(list))
	for i, item := range list {
		if elements[i], ok = item.(map[string]any); !ok {
			return nil, fmt.Errorf("findings[%d] is %T, want a map", i, item)
		}
	}
	return elements, nil
}

// Options name what found the violations.
type Options struct {
	Source  string // Violation.Source and the fingerprint's linter name
	Rule    string // for elements that name none
	WorkDir string
}

// Violations decodes and fingerprints violation maps.
func Violations(elements []map[string]any, opts Options) ([]models.Violation, error) {
	violations := make([]models.Violation, 0, len(elements))
	for i, element := range elements {
		violation, err := decode(element, opts)
		if err != nil {
			return nil, fmt.Errorf("findings[%d]: %w", i, err)
		}
		violations = append(violations, violation)
	}
	linters.AssignFingerprints(&linters.LinterResult{Linter: opts.Source, WorkDir: opts.WorkDir, Violations: violations})
	return violations, nil
}

func decode(element map[string]any, opts Options) (models.Violation, error) {
	raw, err := json.Marshal(element)
	if err != nil {
		return models.Violation{}, err
	}
	var f finding
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&f); err != nil {
		return models.Violation{}, err
	}
	switch f.Severity {
	case models.SeverityError, models.SeverityWarning, models.SeverityInfo:
	default:
		return models.Violation{}, fmt.Errorf("unknown severity %q: want error, warning or info", f.Severity)
	}
	if strings.TrimSpace(f.Message) == "" {
		return models.Violation{}, errors.New("message is required")
	}
	for i, location := range f.Locations {
		if err := location.Validate(); err != nil {
			return models.Violation{}, fmt.Errorf("locations[%d]: %w", i, err)
		}
	}
	return f.violation(opts), nil
}

func (f finding) violation(opts Options) models.Violation {
	rule := f.Rule
	if rule == "" {
		rule = opts.Rule
	}
	v := models.Violation{
		Severity: f.Severity, Message: models.StringPtr(f.Message), Source: opts.Source,
		Rule: &models.Rule{Method: rule}, Locations: f.Locations,
	}
	if f.Code != "" {
		v.Code = models.StringPtr(f.Code)
	}
	for _, location := range f.Locations {
		if location.File != "" {
			v.File, v.Line, v.Column, v.EndLine = location.File, location.Line, location.Column, location.EndLine
			break
		}
	}
	return v
}

// Record keeps the first maxReported violations under `findings` and their
// number under `findingCount`.
func Record(outputs map[string]any, violations []models.Violation) error {
	plain, err := fixtures.PlainValue(violations[:min(len(violations), maxReported)])
	if err != nil {
		return err
	}
	outputs["findings"], outputs["findingCount"] = plain, len(violations)
	return nil
}

// Apply adds each of the first maxReported violations to result as a child,
// with a Summary over all of them past that. An error fails the step and a
// warning or info warns it, but no finding improves its status.
func Apply(result fixtures.FixtureResult, violations []models.Violation) fixtures.FixtureResult {
	var errorCount, warnCount, infoCount int
	for i, v := range violations {
		switch v.Severity {
		case models.SeverityError:
			errorCount++
		case models.SeverityInfo:
			infoCount++
			warnCount++
		default:
			warnCount++
		}
		if i < maxReported {
			result.Children = append(result.Children, fixtures.ViolationNode(v))
		}
	}
	if len(violations) > maxReported {
		result.Summary = &captainapi.VerifySummary{Total: len(violations), Failed: errorCount, Warned: warnCount - infoCount, Passed: infoCount}
	}
	failed := result.Status == task.StatusFAIL || result.Status == task.StatusERR
	switch fixtures.FindingsStatus(errorCount, warnCount) {
	case task.StatusFAIL:
		message := fmt.Sprintf("%d error finding(s), %d other", errorCount, warnCount)
		if failed {
			message += "; " + result.Error
		} else {
			result.Status = task.StatusFAIL
		}
		result.Error = message
	case task.StatusWarning:
		if !failed {
			result.Status, result.Error = task.StatusWarning, fmt.Sprintf("%d warning/info finding(s)", warnCount)
		}
	}
	return result
}
