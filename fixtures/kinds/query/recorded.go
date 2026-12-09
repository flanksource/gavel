package query

import (
	gocontext "context"
	"crypto/sha256"
	"errors"
	"fmt"

	cdbquery "github.com/flanksource/commons-db/query"
	"github.com/flanksource/commons-db/recordstore/recordresults"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// stepRecords is a step's `records:`.
type stepRecords struct {
	Threshold *int   `json:"threshold,omitempty"`
	Kind      string `json:"kind,omitempty"`
}

// storeSink is the row sink a step's result records into once it reaches the
// threshold. It opens the fixture's record store only then, so a result that
// stays rows creates no store, stream or table.
type storeSink struct {
	step        *fixtures.StepContext
	id          string
	destination records.SinkOptions
	store       *records.Store
	sink        *recordresults.RecordSink
}

var _ cdbquery.RowSink = (*storeSink)(nil)

func newStoreSink(step *fixtures.StepContext, sharedKind string, perAttempt bool) (*storeSink, error) {
	id := step.Spec.ID
	if id == "" {
		id = stepName(step)
	}
	if perAttempt && step.Spec.ID != "" {
		destination, err := step.NextRecording(sharedKind)
		if err != nil {
			return nil, err
		}
		return &storeSink{step: step, id: id, destination: destination}, nil
	}
	if sharedKind != "" {
		execution := "step/" + id
		if step.Iteration != nil {
			execution = fmt.Sprintf("foreach/%d/%s", step.Iteration.Index, id)
		}
		destination := records.SinkOptions{Step: execution, Kind: sharedKind, Shared: true}
		return &storeSink{step: step, id: id, destination: destination}, nil
	}
	if step.Iteration != nil {
		digest := sha256.Sum256([]byte(id))
		id = fmt.Sprintf("foreach_%x_%d", digest[:12], step.Iteration.Index)
	}
	kind, err := records.KindFor(id)
	if err != nil {
		return nil, err
	}
	return &storeSink{step: step, id: id, destination: records.SinkOptions{Step: id, Kind: kind}}, nil
}

func (s *storeSink) Open(ctx gocontext.Context, columns []cdbquery.ColumnDef) error {
	if s.sink == nil {
		store, err := s.step.Records()
		if err != nil {
			return err
		}
		sink, err := store.Sink(s.destination)
		if err != nil {
			return err
		}
		s.store, s.sink = store, sink
	}
	return s.sink.Open(ctx, columns)
}

func (s *storeSink) Write(ctx gocontext.Context, rows []cdbquery.Row) error {
	return s.sink.Write(ctx, rows)
}

func (s *storeSink) Close(ctx gocontext.Context, truncated bool) error {
	return s.sink.Close(ctx, truncated)
}

// ref is where a recorded result's rows are.
func (s *storeSink) ref(result *cdbquery.Result) (records.Ref, error) {
	if s.sink == nil {
		return records.Ref{}, errors.New("the result was recorded, but its sink never opened")
	}
	recorded := s.sink.Recorded()
	if recorded.Rows != result.RowCount {
		return records.Ref{}, fmt.Errorf("the store holds %d rows of the %d the query recorded", recorded.Rows, result.RowCount)
	}
	return records.Ref{Store: s.store.Location().StoreName(), Path: s.store.Path(), Kind: recorded.Kind, Stream: recorded.Stream,
		RowCount: recorded.Rows, Columns: result.Columns, Truncated: recorded.Truncated}, nil
}

// recordedOutputs are a recorded step's outputs: the ref, its row count and
// columns, and `.rows` read lazily from the store — never a row, result set or
// batch, which the store holds.
func (r *run) recordedOutputs(sink *storeSink, result *cdbquery.Result) (map[string]any, error) {
	ref, err := sink.ref(result)
	if err != nil {
		return nil, err
	}
	ref.Presentation = recordresults.PresentedColumns(r.profile.Columns)
	outputs, err := fixtures.RecordOutputs(sink.store, sink.id, ref)
	if err != nil {
		return nil, err
	}
	outputs["connection"] = r.connectionOutput()
	return outputs, nil
}

// RestoreOutputs gives a resumed recorded step its lazy `.rows` back from the
// ref its report kept, refusing a ref into another store than this run's.
func (Kind) RestoreOutputs(step *fixtures.StepContext, outputs map[string]any) (map[string]any, error) {
	return fixtures.RestoreRecordOutputs(step, outputs)
}
