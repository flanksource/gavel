package types

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/query"
	"github.com/flanksource/commons-db/recordstore/recordresults"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

type execRecords struct {
	Format  string            `json:"format"`
	Kind    string            `json:"kind"`
	Columns []query.ColumnDef `json:"columns"`
}

func runRecordedExec(ctx context.Context, step *fixtures.StepContext, test fixtures.FixtureTest, opts fixtures.RunOptions, cfg execStepConfig) (fixtures.StepOutcome, error) {
	if cfg.Records.Format != "ndjson" || cfg.Stdout != "" {
		return fixtures.StepOutcome{}, errors.New("exec records require format ndjson and row assertions through CEL instead of expected stdout")
	}
	destination, err := step.NextRecording(cfg.Records.Kind, step.Spec.ID)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	store, err := step.Records()
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	sink, err := store.Sink(destination)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if err := sink.Open(ctx, cfg.Records.Columns); err != nil {
		return fixtures.StepOutcome{}, err
	}
	result, columns, readErr := collectExecRecords(ctx, step, test, opts, cfg.Records.Columns, sink)
	truncated := readErr != nil || result.Status == task.StatusERR || result.ExitCode != 0
	err = errors.Join(readErr, sink.Close(context.WithoutCancel(ctx), truncated))
	if err != nil {
		if result.Error != "" {
			err = errors.Join(errors.New(result.Error), err)
		}
		result = result.Errorf(err, "record exec stdout")
	}
	record := sink.Recorded()
	ref := records.Ref{Store: store.Location().StoreName(), Path: store.Path(), Kind: record.Kind, Stream: record.Stream,
		RowCount: record.Rows, Columns: columns, Truncated: record.Truncated, Presentation: recordresults.PresentedColumns(cfg.Records.Columns)}
	outputs, err := fixtures.RecordOutputs(store, step.Spec.ID, ref)
	if err != nil {
		return fixtures.StepOutcome{Result: result}, err
	}
	maps.Copy(outputs, execOutputs(result))
	return fixtures.StepOutcome{Result: result, Outputs: outputs}, nil
}

type execRecordRead struct {
	columns []string
	err     error
}

func collectExecRecords(ctx context.Context, step *fixtures.StepContext, test fixtures.FixtureTest, opts fixtures.RunOptions, columns []query.ColumnDef, sink query.RowSink) (fixtures.FixtureResult, []string, error) {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	reader, writer := io.Pipe()
	done := make(chan execRecordRead, 1)
	go func() {
		read := readExecRecords(ctx, reader, columns, sink)
		_ = reader.CloseWithError(read.err)
		if read.err != nil {
			cancel()
		}
		done <- read
	}()
	result := (&ExecFixture{Stdout: writer, Stderr: step.Stderr(), RecordStdout: true}).Run(child, test, opts)
	_ = writer.Close()
	read := <-done
	return result, read.columns, read.err
}

const execRecoveryTimeout = 30 * time.Second

func sinkWriteContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx.Err() == nil {
		return ctx, func() {}
	}
	return context.WithTimeout(context.WithoutCancel(ctx), execRecoveryTimeout)
}

func readExecRecords(ctx context.Context, reader io.Reader, columns []query.ColumnDef, sink query.RowSink) execRecordRead {
	var result execRecordRead
	for _, column := range columns {
		result.columns = append(result.columns, column.Name)
	}
	// The pages are read without the step's cancellation so rows the process
	// wrote before a timeout still arrive; sink writes keep the step's context
	// while it is live and fall back to a bounded one only to flush those rows.
	for page, err := range query.NDJSONPages(context.WithoutCancel(ctx), reader, 50, nil) {
		if err != nil {
			result.err = err
			break
		}
		if len(result.columns) == 0 && len(page.Rows) > 0 {
			result.columns = slices.Sorted(maps.Keys(page.Rows[0]))
		}
		writeCtx, cancel := sinkWriteContext(ctx)
		err = sink.Write(writeCtx, page.Rows)
		cancel()
		if err != nil {
			result.err = fmt.Errorf("append exec rows: %w", err)
			break
		}
	}
	return result
}
