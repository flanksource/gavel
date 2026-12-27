package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures/records"
)

type evalKind struct{}

func init()                          { RegisterKind(evalKind{}) }
func (evalKind) Name() string        { return "eval" }
func (evalKind) Icon() string        { return "function" }
func (evalKind) RunsOnHost()         {}
func (evalKind) TemplatesOwnConfig() {}
func (evalKind) Schema() json.RawMessage {
	return json.RawMessage(`{
  "type":"object", "additionalProperties":false,
  "oneOf":[{"required":["eval"]},{"required":["value"]}],
  "properties":{
   "eval":{"type":"string","format":"cel","minLength":1,"description":"CEL expression or CEL Script. Exposes its typed result as value."},
   "value":{"description":"Literal or template tree with {$cel: expression} or {$file: path, format: text|json|yaml} values."},
   "records":{"type":"object","additionalProperties":false,"properties":{
     "kind":{"type":"string","minLength":1},
     "threshold":{"type":"integer","minimum":-1}
   }}
  }
 }`)
}

type evalConfig struct {
	Eval    string          `json:"eval"`
	Value   json.RawMessage `json:"value"`
	Records struct {
		Threshold *int   `json:"threshold"`
		Kind      string `json:"kind"`
	} `json:"records"`
}

func (cfg evalConfig) evaluate(vars map[string]any) (any, error) {
	if len(cfg.Value) == 0 {
		if strings.TrimSpace(cfg.Eval) == "" {
			return nil, errors.New("eval needs a nonempty expression")
		}
		return EvalCELValue(cfg.Eval, vars)
	}
	tree, err := decodeOrderedJSON(cfg.Value)
	if err != nil {
		return nil, err
	}
	rendered, err := renderValue(tree, vars)
	if err != nil {
		return nil, err
	}
	return nativeConfig(rendered)
}

func (evalKind) Execute(ctx context.Context, step *StepContext) (StepOutcome, error) {
	cfg, err := KindConfig[evalConfig](step)
	if err != nil {
		return StepOutcome{}, err
	}
	value, err := cfg.evaluate(step.vars())
	if err != nil {
		return StepOutcome{}, err
	}
	outputs := map[string]any{"value": value}
	if rows, ok := asEvalRows(value); ok {
		threshold, err := records.Threshold(cfg.Records.Threshold, step.Test.Records.Threshold)
		if err != nil {
			return StepOutcome{}, err
		}
		if threshold != records.NeverRecord && len(rows) >= threshold {
			outputs, err = recordEvalRows(ctx, step, rows, cfg.Records.Kind)
			if err != nil {
				return StepOutcome{}, err
			}
			outputs["value"] = outputs["rows"]
		} else {
			outputs["rows"] = value
			outputs["rowCount"] = len(rows)
			outputs["truncated"] = false
		}
	}
	return StepOutcome{Outputs: outputs, Result: FixtureResult{Status: task.StatusPASS}}, nil
}

func asEvalRows(value any) ([]map[string]any, bool) {
	if rows, ok := value.([]map[string]any); ok {
		return rows, true
	}
	values, ok := value.([]any)
	if !ok {
		return nil, false
	}
	rows := make([]map[string]any, len(values))
	for i, v := range values {
		row, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		rows[i] = row
	}
	return rows, true
}

func recordEvalRows(ctx context.Context, step *StepContext, rows []map[string]any, kind string) (map[string]any, error) {
	destination, err := step.NextRecording(kind, step.Spec.ID)
	if err != nil {
		return nil, err
	}
	store, err := step.Records()
	if err != nil {
		return nil, err
	}
	sink, err := store.Sink(destination)
	if err != nil {
		return nil, err
	}
	if err = sink.Open(ctx, nil); err != nil {
		return nil, err
	}
	err = sink.Write(ctx, rows)
	if err = errors.Join(err, sink.Close(context.WithoutCancel(ctx), err != nil)); err != nil {
		return nil, err
	}
	rec := sink.Recorded()
	if rec.Rows != int64(len(rows)) {
		return nil, fmt.Errorf("eval recorded %d of %d rows", rec.Rows, len(rows))
	}
	columns := map[string]bool{}
	for _, row := range rows {
		for key := range row {
			columns[key] = true
		}
	}
	return RecordOutputs(store, step.Spec.ID, records.Ref{
		Store: store.Location().StoreName(), Path: store.Path(), Kind: rec.Kind, Stream: rec.Stream,
		RowCount: rec.Rows, Columns: slices.Sorted(maps.Keys(columns)), Truncated: rec.Truncated,
	})
}

func (evalKind) ReportOutputs(outputs map[string]any) map[string]any {
	report := ReportRecordOutputs(outputs)
	if _, ok := outputs["rows"].(*records.Rows); ok {
		delete(report, "value")
	}
	return report
}

func (evalKind) RestoreOutputs(step *StepContext, outputs map[string]any) (map[string]any, error) {
	restored, err := RestoreRecordOutputs(step, outputs)
	if err != nil {
		return nil, err
	}
	restoreEvalValue(restored)
	return restored, nil
}

func restoreEvalValue(out map[string]any) {
	if _, ok := out["rows"].(*records.Rows); ok {
		out["value"] = out["rows"]
	}
	if items, ok := out["items"].([]any); ok {
		for _, v := range items {
			if child, ok := v.(map[string]any); ok {
				restoreEvalValue(child)
			}
		}
	}
}
