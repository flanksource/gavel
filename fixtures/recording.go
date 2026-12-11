package fixtures

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"

	"github.com/flanksource/gavel/fixtures/records"
)

// NextRecording identifies one execution or observation of the typed step
// named id, which must be non-empty so two steps never share a recording.
func (s *StepContext) NextRecording(kind, id string) (records.SinkOptions, error) {
	if id == "" {
		return records.SinkOptions{}, errors.New("a recorded step needs an id or a name to key its recording")
	}
	shared := kind != ""
	if !shared {
		if s.Iteration != nil {
			digest := sha256.Sum256([]byte(id))
			id = fmt.Sprintf("foreach_%x_%d", digest[:12], s.Iteration.Index)
		}
		var err error
		kind, err = records.KindFor(id)
		if err != nil {
			return records.SinkOptions{}, err
		}
	}
	s.recordingAttempt++
	execution := "step/" + id
	if s.Iteration != nil {
		execution = fmt.Sprintf("foreach/%d/%s", s.Iteration.Index, execution)
	}
	return records.SinkOptions{Step: execution, Kind: kind, Shared: shared, Attempt: s.recordingAttempt}, nil
}

func RecordOutputs(store *records.Store, stepID string, ref records.Ref) (map[string]any, error) {
	rows, err := store.Rows(stepID, ref)
	if err != nil {
		return nil, err
	}
	held, err := ref.Map()
	if err != nil {
		return nil, err
	}
	columns := make([]any, len(ref.Columns))
	for i, column := range ref.Columns {
		columns[i] = column
	}
	return map[string]any{
		"records": held, "rowCount": ref.RowCount, "columns": columns, "truncated": ref.Truncated, "rows": rows,
	}, nil
}

func ReportRecordOutputs(outputs map[string]any) map[string]any {
	reported := maps.Clone(outputs)
	if _, ok := outputs["rows"].(*records.Rows); ok {
		delete(reported, "rows")
	} else if _, absent := outputs["records"].(records.Absent); absent {
		delete(reported, "records")
	}
	return reported
}

func RestoreRecordOutputs(step *StepContext, outputs map[string]any) (map[string]any, error) {
	if items, ok := outputs["items"].([]any); step.Spec.Foreach != "" && ok {
		restored := maps.Clone(outputs)
		rows := make([]any, len(items))
		for i, item := range items {
			if item == nil {
				continue
			}
			entry, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("foreach item %d outputs must be an object", i)
			}
			output, err := RestoreRecordOutputs(step, entry)
			if err != nil {
				return nil, err
			}
			rows[i] = output
		}
		restored["items"] = rows
		return restored, nil
	}
	held, ok := outputs["records"]
	if !ok || held == nil {
		return outputs, nil
	}
	ref, err := records.RefFrom(held)
	if err != nil {
		return nil, err
	}
	store, err := step.Records()
	if err != nil {
		return nil, err
	}
	rows, err := store.Rows(step.Spec.ID, ref)
	if err != nil {
		return nil, err
	}
	restored := maps.Clone(outputs)
	restored["rows"] = rows
	return restored, nil
}
