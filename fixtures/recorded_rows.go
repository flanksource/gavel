package fixtures

import (
	"errors"
	"maps"
	"strings"

	"github.com/flanksource/clicky/task"

	"github.com/flanksource/gavel/fixtures/records"
)

// recordedRowsDepth is how deep vars hold a recorded step's rows:
// <id>.rows, outputs.rows and steps.<id>.rows.
const recordedRowsDepth = 3

// recordedRowsIn are the recorded steps' lazy rows vars reach, each once.
func recordedRowsIn(vars map[string]any) []*records.Rows {
	seen := map[*records.Rows]bool{}
	var found []*records.Rows
	var walk func(value any, depth int)
	walk = func(value any, depth int) {
		switch v := value.(type) {
		case *records.Rows:
			if !seen[v] {
				seen[v] = true
				found = append(found, v)
			}
		case map[string]any:
			if depth < recordedRowsDepth {
				for _, nested := range v {
					walk(nested, depth+1)
				}
			}
		}
	}
	walk(vars, 0)
	return found
}

// WatchRecordedReads counts the recorded rows expression reads of what vars
// hold, from now until the returned done: past records.WarnRows, each warns
// once per expression (records.Rows.NoteReads), and the step that evaluated
// it carries the warning (StepScope.takeRecordWarnings). done returns the
// error a read ended on, or that rows too many to become a value did
// (records.Rows.Err): the evaluation fails with it.
func WatchRecordedReads(vars map[string]any, expression string) (done func() error) {
	return watchRows(recordedRowsIn(vars), expression)
}

func watchRows(rows []*records.Rows, expression string) func() error {
	if len(rows) == 0 {
		return func() error { return nil }
	}
	before := make([]int64, len(rows))
	for i, r := range rows {
		before[i] = r.Reads()
	}
	return func() error {
		limit := records.WarnRows()
		for i, r := range rows {
			r.NoteReads(expression, r.Reads()-before[i], limit)
		}
		return readErrors(rows)
	}
}

// templateRows is vars with every recorded step's rows swapped for what a Go
// template ranges over (records.Rows.TemplateValue), and those rows. Only the
// maps on the way to one are copied.
func templateRows(vars map[string]any) (map[string]any, []*records.Rows) {
	var found []*records.Rows
	var swap func(value any, depth int) (any, bool)
	swap = func(value any, depth int) (any, bool) {
		switch v := value.(type) {
		case *records.Rows:
			found = append(found, v)
			return v.TemplateValue(), true
		case map[string]any:
			if depth >= recordedRowsDepth {
				return v, false
			}
			var copied map[string]any
			for key, nested := range v {
				if swapped, changed := swap(nested, depth+1); changed {
					if copied == nil {
						copied = maps.Clone(v)
					}
					copied[key] = swapped
				}
			}
			if copied == nil {
				return v, false
			}
			return copied, true
		}
		return value, false
	}
	swapped, _ := swap(vars, 0)
	return swapped.(map[string]any), found
}

// absentRecordsIn explains every `<step>.records` text names whose step kept
// its rows in memory and so has no records ref.
func absentRecordsIn(vars map[string]any, text string) error {
	var errs []error
	var walk func(value any, depth int)
	walk = func(value any, depth int) {
		switch v := value.(type) {
		case records.Absent:
			if strings.Contains(text, v.Step+".records") {
				errs = append(errs, v)
			}
		case map[string]any:
			if depth < recordedRowsDepth {
				for _, nested := range v {
					walk(nested, depth+1)
				}
			}
		}
	}
	walk(vars, 0)
	return errors.Join(errs...)
}

// readErrors is the error a template's ranges over rows ended on.
func readErrors(rows []*records.Rows) error {
	var errs []error
	for _, r := range rows {
		errs = append(errs, r.Err())
	}
	return errors.Join(errs...)
}

// takeRecordWarnings are the warnings the expressions evaluated since the
// last take left on the recorded rows of the scope's steps.
func (s *StepScope) takeRecordWarnings() []string {
	s.mu.Lock()
	outputs := make([]map[string]any, 0, len(s.outputs))
	for _, o := range s.outputs {
		outputs = append(outputs, o)
	}
	s.mu.Unlock()
	var warnings []string
	for _, o := range outputs {
		if rows, ok := o["rows"].(*records.Rows); ok {
			warnings = append(warnings, rows.TakeWarnings()...)
		}
	}
	return warnings
}

// withRecordWarnings adds warnings to result as warning children, warning a
// passing step.
func withRecordWarnings(result FixtureResult, warnings []string) FixtureResult {
	if len(warnings) == 0 {
		return result
	}
	for _, warning := range warnings {
		result.Children = append(result.Children, WarningNode(warning))
	}
	if isPassingStatus(result.Status) {
		result.Status = task.StatusWarning
		result.Error = strings.Join(warnings, "; ")
	}
	return result
}
