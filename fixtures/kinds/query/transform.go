package query

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"github.com/flanksource/gomplate/v4"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// applyTransform evaluates the step's transform once per row of its result —
// read through eachRow, so a recorded result streams from the store a page at
// a time — and returns the outputs that replace the query's: the per-row
// results as rows-mode rows, with the query's connection and truncated kept,
// since they describe the read. `write(path, content)` is bound only here, so
// the step's cel:, findings and {$cel:} values stay side-effect free.
func applyTransform(step *fixtures.StepContext, expression string, outputs map[string]any) (map[string]any, error) {
	vars := step.CELVars(outputs)
	vars["row"], vars["resultSet"] = nil, 0
	// Strict: a nil-safe evaluation would turn a missing column or a failed
	// write into a null row instead of failing the step.
	template := gomplate.Template{Expression: expression, Strict: true, CelEnvs: fixtures.ANSICelFunctions(),
		CelFunctions: []gomplate.CelFunction{writeFunction(step.WorkDir)}, CacheKey: transformCacheKey(expression, vars)}
	rows := []any{}
	err := eachRow(outputs, func(set, index int, row any) error {
		vars["row"], vars["resultSet"] = row, set
		output, err := gomplate.RunExpression(vars, template)
		if err != nil {
			return fmt.Errorf("transform row %d: %w", index, err)
		}
		plain, err := fixtures.PlainValue(output)
		if err != nil {
			return fmt.Errorf("transform row %d: %w", index, err)
		}
		if plain == nil {
			return fmt.Errorf("transform row %d: %s returned null", index, expression)
		}
		rows = append(rows, plain)
		return nil
	})
	if err != nil {
		return nil, err
	}
	transformed := map[string]any{
		"rows": rows, "rowCount": len(rows), "columns": transformedColumns(rows), "resultSets": []any{rows},
		"truncated": outputs["truncated"], "connection": outputs["connection"],
		"records": records.Absent{Step: stepRef(step), RowCount: len(rows), Threshold: records.NeverRecord},
	}
	if len(rows) > 0 {
		transformed["row"] = rows[0]
	}
	return transformed, nil
}

// transformCacheKey keys the compiled transform on its expression and the
// roots it is declared over, as gomplate's own key does: CelEnvs would stop
// the program being cached, but ANSICelFunctions bind no state and write is a
// late-bound CelFunction, so one compile serves every row.
func transformCacheKey(expression string, vars map[string]any) string {
	names := make([]string, 0, len(vars))
	for name := range vars {
		names = append(names, name)
	}
	sort.Strings(names)
	return "gavel/query/transform\x00" + strings.Join(names, "-") + "\x00" + expression
}

// transformedColumns are the first row's keys, sorted, when the rows are
// maps; a list of scalars has none.
func transformedColumns(rows []any) []any {
	columns := []any{}
	if len(rows) == 0 {
		return columns
	}
	first, ok := rows[0].(map[string]any)
	if !ok {
		return columns
	}
	keys := make([]string, 0, len(first))
	for key := range first {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		columns = append(columns, key)
	}
	return columns
}

// writeFunction is `write(path, content)`: it writes content (a string or
// bytes) to path — relative to dir, the step's working directory — creating
// its parent directories and overwriting the file, and returns the absolute
// path it wrote.
func writeFunction(dir string) gomplate.CelFunction {
	return gomplate.CelFunction{
		Name:      "write",
		Overloads: []gomplate.CelOverload{{ID: "write_string_dyn", Args: []*cel.Type{cel.StringType, cel.DynType}, Result: cel.StringType}},
		Impl: func(_ string, args ...ref.Val) ref.Val {
			path, ok := args[0].(types.String)
			if !ok {
				return types.NewErr("write: path must be a string, got %s", args[0].Type().TypeName())
			}
			written, err := writeFile(dir, string(path), args[1])
			if err != nil {
				return types.WrapErr(err)
			}
			return types.String(written)
		},
	}
}

func writeFile(dir, path string, content ref.Val) (string, error) {
	if path == "" {
		return "", errors.New("write: path is empty")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	var body []byte
	switch value := content.(type) {
	case types.String:
		body = []byte(value)
	case types.Bytes:
		body = []byte(value)
	case types.Null:
		return "", fmt.Errorf("write %s: content is null", path)
	default:
		return "", fmt.Errorf("write %s: content must be a string or bytes, got %s", path, content.Type().TypeName())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
