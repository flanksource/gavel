package fixtures

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/flanksource/commons-db/recordstore"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/traces"
)

// Traces of a remote step: a capture on the host cannot see a process on the
// runner (a proxy on the host's loopback, a sampler of the host's processes,
// a PTY the host feeds), so the worker arms the step's test-scope traces on a
// trace host of its own in the runner's work dir. Once the step ran it reads
// every window's rows and returns them; the parent appends them to its own
// store under the same streams, so the step's traces read, summarize and
// download as if they had been recorded on the host.

// remoteTraceRequest is what the parent armed for a remote step: the rendered
// test-scope specs, the run id its store is named by, and the exports the
// fixture's setup and front matter set, which a trace never overrides.
type remoteTraceRequest struct {
	RunID    string      `json:"run_id"`
	Specs    []TraceSpec `json:"specs,omitempty"`
	Excluded []string    `json:"excluded,omitempty"`
}

// remoteTraceHarvest is the worker's harvest: one trace per armed spec, in
// order, then one per ingested Go profile, each with its window's rows.
type remoteTraceHarvest struct {
	Traces []remoteTrace `json:"traces,omitempty"`
}

type remoteTrace struct {
	Result parsers.TraceResult `json:"result"`
	Rows   []recordstore.Row   `json:"rows,omitempty"`
}

// remoteRequest is the traces the fixture armed as the runner's worker arms
// them; nil when it traces nothing. A file- or run-scope trace is one capture
// on the host shared with other fixtures, which cannot record a step on a
// runner, so it is refused.
func (t *FixtureTraces) remoteRequest(runner string) (*remoteTraceRequest, error) {
	if t == nil {
		return nil, nil
	}
	request := &remoteTraceRequest{RunID: t.host.RunID()}
	for _, armed := range t.armed {
		if armed.spec.Scope != TraceScopeTest {
			return nil, fmt.Errorf("trace %s has %s scope: its one capture runs on the host and cannot record a step on runner %s; give the step's trace scope: test",
				armed.spec.Kind, armed.spec.Scope, runner)
		}
		request.Specs = append(request.Specs, armed.spec)
		for key := range armed.capture.Exports() {
			if _, kept := t.env[key]; !kept && !slices.Contains(request.Excluded, key) {
				request.Excluded = append(request.Excluded, key)
			}
		}
	}
	slices.Sort(request.Excluded)
	return request, nil
}

// armRemoteTraces arms request on a trace host the worker opens in workDir;
// nil when the parent armed nothing.
func armRemoteTraces(ctx context.Context, request *remoteTraceRequest, workDir string) (*FixtureTraces, error) {
	if request == nil {
		return nil, nil
	}
	host, err := traces.Open(workDir, request.RunID)
	if err != nil {
		return nil, fmt.Errorf("remote traces: %w", err)
	}
	armed := &FixtureTraces{host: host, remoteRoot: workDir, env: map[string]string{}}
	for _, spec := range request.Specs {
		if err := armed.arm(ctx, spec, nil); err != nil {
			return nil, errors.Join(fmt.Errorf("remote traces: %w", err), armed.abort(), armed.closeRemoteHost(ctx))
		}
	}
	for _, key := range request.Excluded {
		delete(armed.env, key)
	}
	return armed, nil
}

// exportRemote collects the worker's traces and reads each window's rows for
// the parent, then closes and removes the worker's store. A trace that failed
// (its require:, its summary) is its result's Error, not an export error.
func (t *FixtureTraces) exportRemote(ctx context.Context) (*remoteTraceHarvest, error) {
	if t == nil {
		return nil, nil
	}
	harvest := &remoteTraceHarvest{}
	var errs []error
	for _, result := range t.Collect(ctx).Results {
		rows, err := traceRows(ctx, t.host, result)
		errs = append(errs, err)
		harvest.Traces = append(harvest.Traces, remoteTrace{Result: result, Rows: rows})
	}
	return harvest, errors.Join(append(errs, t.closeRemoteHost(ctx))...)
}

func (t *FixtureTraces) closeRemoteHost(ctx context.Context) error {
	return errors.Join(t.host.Close(ctx), safefs.SafeRemove(t.host.Dir(), safefs.RemoveContext{AllowedRoot: t.remoteRoot}))
}

var errTraceWindowEnd = errors.New("end of trace window")

// traceRows are the rows of result's window, none when it has no stream.
func traceRows(ctx context.Context, host *traces.Host, result parsers.TraceResult) ([]recordstore.Row, error) {
	if result.Stream == "" || result.ToSeq <= result.AfterSeq {
		return nil, nil
	}
	var rows []recordstore.Row
	err := host.Runtime().Results.Backend.Scan(ctx, result.Stream, result.AfterSeq, func(seq int64, row recordstore.Row) error {
		if seq > result.ToSeq {
			return errTraceWindowEnd
		}
		rows = append(rows, row)
		return nil
	})
	if err != nil && !errors.Is(err, errTraceWindowEnd) {
		return nil, fmt.Errorf("read %s trace rows of stream %s: %w", result.Kind, result.Stream, err)
	}
	return rows, nil
}

// adoptRemote lands a remote step's traces as this fixture's harvest: the
// host's own captures for it saw nothing of the step and are stopped, and each
// remote window is imported into the host's store (importTrace).
func (t *FixtureTraces) adoptRemote(ctx context.Context, remote *remoteTraceHarvest) error {
	switch {
	case t == nil && remote == nil:
		return nil
	case t == nil:
		return fmt.Errorf("the remote worker returned traces the host never armed")
	case remote == nil || len(remote.Traces) < len(t.armed):
		return fmt.Errorf("the remote worker returned fewer traces than the %d armed", len(t.armed))
	}
	var errs, failed []error
	for _, armed := range t.armed {
		_, err := armed.capture.Stop(ctx)
		errs = append(errs, err)
	}
	harvest := TraceHarvest{CELVars: map[string]any{}}
	for i, trace := range remote.Traces {
		result, err := t.importTrace(ctx, trace)
		errs = append(errs, err)
		harvest.Results = append(harvest.Results, result)
		if i >= len(t.armed) {
			continue
		}
		kind := t.armed[i].spec.Kind
		if result.Summary != nil {
			harvest.CELVars[kind] = result.Summary
		}
		if result.Error != "" {
			failed = append(failed, fmt.Errorf("trace %s: %s", kind, result.Error))
		}
	}
	harvest.Err = errors.Join(failed...)
	t.collected, t.harvest = true, harvest
	return errors.Join(errs...)
}

// importTrace appends a remote window's rows to a sealed stream of the host's
// store, named as on the runner, and points the result at it.
func (t *FixtureTraces) importTrace(ctx context.Context, trace remoteTrace) (parsers.TraceResult, error) {
	result := trace.Result
	result.RunID = t.host.RunID()
	if result.Summary != nil {
		summary, err := plainSummary(result.Summary)
		if err != nil {
			return result, fmt.Errorf("import %s trace: %w", result.Kind, err)
		}
		result.Summary = summary
	}
	if result.Stream == "" {
		return result, nil
	}
	backend := t.host.Runtime().Results.Backend
	appended, err := backend.Append(ctx, result.Stream, result.Kind, trace.Rows)
	if err != nil {
		return result, fmt.Errorf("import %s trace stream %s: %w", result.Kind, result.Stream, err)
	}
	if err := backend.Seal(ctx, result.Stream); err != nil {
		return result, fmt.Errorf("import %s trace stream %s: %w", result.Kind, result.Stream, err)
	}
	result.AfterSeq, result.ToSeq = appended.Window.From-1, appended.Window.To
	return result, nil
}
