package testui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/flanksource/gavel/fixtures"
)

// FixtureEditCEL is the POST /api/fixtures/cel body: an expression, and the
// variables of each sample to try it on.
type FixtureEditCEL struct {
	CEL  string            `json:"cel"`
	Rows []json.RawMessage `json:"rows"`
}

// FixtureEditCELResult is what the expression gave for the sample at Index.
type FixtureEditCELResult struct {
	Index int    `json:"index"`
	Value any    `json:"value,omitempty"`
	Type  string `json:"type,omitempty"`
	Error string `json:"error,omitempty"`
}

func (s *Server) handleFixtureCEL(w http.ResponseWriter, r *http.Request, _ *fixtureEdit) {
	var req FixtureEditCEL
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	results := make([]FixtureEditCELResult, 0, len(req.Rows))
	for i, row := range req.Rows {
		result := FixtureEditCELResult{Index: i}
		if value, err := evalFixtureCEL(req.CEL, row); err != nil {
			result.Error = err.Error()
		} else {
			result.Value, result.Type = value, celTypeName(value)
		}
		results = append(results, result)
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

// evalFixtureCEL runs expression over a sample as a step's own CEL would.
func evalFixtureCEL(expression string, row json.RawMessage) (any, error) {
	plain, err := fixtures.PlainJSON(row)
	if err != nil {
		return nil, fmt.Errorf("the sample is not JSON: %w", err)
	}
	vars, ok := plain.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the sample must be an object of variables, got %s", celTypeName(plain))
	}
	value, err := fixtures.EvalCELValue(expression, vars)
	if err != nil {
		if cause := errors.Unwrap(err); cause != nil {
			err = cause // without the `$cel <expression>` the editor already shows
		}
		return nil, err
	}
	return fixtures.PlainValue(value)
}

func celTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "bool"
	case int64:
		return "int"
	case float64:
		return "double"
	case []any:
		return "list"
	case map[string]any:
		return "map"
	}
	return fmt.Sprintf("%T", value)
}
