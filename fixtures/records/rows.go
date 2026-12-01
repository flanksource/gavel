package records

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"reflect"
	"sync"
	"sync/atomic"

	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/common/types/traits"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gomplate/v4/celvalues"

	"github.com/flanksource/commons-db/query"
	"github.com/flanksource/commons-db/recordstore"
)

// Ref is where a recorded step's rows are: the store (its name and absolute
// path), the kind and stream they were recorded as, how many and which
// columns, and whether the provider capped its own read. It is all a recorded
// step's outputs serialize of its rows.
type Ref struct {
	Store     string   `json:"store"`
	Path      string   `json:"path"`
	Kind      string   `json:"kind"`
	Stream    string   `json:"stream"`
	RowCount  int64    `json:"rowCount"`
	Columns   []string `json:"columns"`
	Truncated bool     `json:"truncated"`
	// Presentation is how the step's profile presented its columns — labels,
	// formats, filter controls (recordresults.PresentedColumns) — which a
	// store reopened elsewhere serves its rows with (Registry.PresentKind).
	Presentation []query.ColumnDef `json:"presentation,omitempty"`
}

// Map is the ref as the plain map CEL and templates navigate.
func (r Ref) Map() (map[string]any, error) {
	columns := make([]any, len(r.Columns))
	for i, column := range r.Columns {
		columns[i] = column
	}
	ref := map[string]any{"store": r.Store, "path": r.Path, "kind": r.Kind, "stream": r.Stream,
		"rowCount": r.RowCount, "columns": columns, "truncated": r.Truncated}
	if len(r.Presentation) == 0 {
		return ref, nil
	}
	raw, err := json.Marshal(r.Presentation)
	if err != nil {
		return nil, fmt.Errorf("record ref %s presentation: %w", r.Stream, err)
	}
	var presentation []any
	if err := json.Unmarshal(raw, &presentation); err != nil {
		return nil, fmt.Errorf("record ref %s presentation: %w", r.Stream, err)
	}
	ref["presentation"] = presentation
	return ref, nil
}

// RefFrom reads a ref back from its plain map (a resumed run's outputs).
func RefFrom(value any) (Ref, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return Ref{}, fmt.Errorf("record ref: %w", err)
	}
	var ref Ref
	if err := json.Unmarshal(raw, &ref); err != nil {
		return Ref{}, fmt.Errorf("record ref: %w", err)
	}
	if ref.Path == "" || ref.Kind == "" || ref.Stream == "" {
		return Ref{}, fmt.Errorf("record ref %s names no store path, kind and stream", raw)
	}
	return ref, nil
}

// rowsPage is how many rows one read of a recorded stream takes.
const rowsPage = 500

// errStopScan stops a Scan once a read has the rows it asked for.
var errStopScan = errors.New("stop scan")

var celAdapter = celvalues.NewAdapter(types.DefaultTypeAdapter)

// Rows is a recorded step's `.rows`: a lazy, store-backed list read page by
// page in seq order, never materialized and never serialized — it marshals as
// its Ref. CEL reads it as a list whose size() is the recorded row count, an
// index reads one row, and filter/map/exists/all read the stream; a Go
// template ranges over it (TemplateValue). Every row read is counted, so an
// expression reading more than a step should can be warned about (NoteReads).
type Rows struct {
	ref     Ref
	backend recordstore.Backend
	// step names the step that recorded the rows, for warnings.
	step string

	reads atomic.Int64

	mu       sync.Mutex
	lowSeq   *int64
	warned   map[string]bool
	warnings []string
	failed   error
	// materialized is set once Iterator turned the rows into a value.
	materialized bool
}

var (
	_ traits.Lister   = (*Rows)(nil)
	_ traits.Foldable = (*Rows)(nil)
	_ json.Marshaler  = (*Rows)(nil)
)

// NewRows is the lazy rows of ref, read from backend, recorded by step.
func NewRows(step string, ref Ref, backend recordstore.Backend) *Rows {
	return &Rows{ref: ref, backend: backend, step: step, warned: map[string]bool{}}
}

// Ref is where the rows are.
func (r *Rows) Ref() Ref { return r.ref }

// Reads is how many rows have been read so far.
func (r *Rows) Reads() int64 { return r.reads.Load() }

// MarshalJSON is the ref: the rows are never serialized.
func (r *Rows) MarshalJSON() ([]byte, error) {
	ref, err := r.ref.Map()
	if err != nil {
		return nil, err
	}
	return json.Marshal(ref)
}

// String keeps %v of the rows to their ref.
func (r *Rows) String() string {
	return fmt.Sprintf("records(%s, %d rows)", r.ref.Kind, r.ref.RowCount)
}

// All reads every row in seq order, a page at a time. A read that fails ends
// the sequence and is kept for Err: a range has no error of its own.
func (r *Rows) All() iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		if err := r.each(yield); err != nil {
			r.mu.Lock()
			r.failed = errors.Join(r.failed, err)
			r.mu.Unlock()
		}
	}
}

// Err returns and clears the error a read through All ended on.
func (r *Rows) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.failed
	r.failed = nil
	return err
}

// each calls yield with every row until it returns false.
func (r *Rows) each(yield func(map[string]any) bool) error {
	after := int64(0)
	for {
		page, last, err := r.page(after, rowsPage)
		if err != nil {
			return err
		}
		for _, row := range page {
			if !yield(row) {
				return nil
			}
		}
		if len(page) < rowsPage {
			return nil
		}
		after = last
	}
}

// TemplateValue is what a Go template ranges over: the rows as an iter.Seq.
func (r *Rows) TemplateValue() any { return r.All() }

// NoteReads records that expression read read rows of these, warning once
// per expression past limit: it names the recorded step and the expression,
// logs, and keeps the warning for the reading step (TakeWarnings).
func (r *Rows) NoteReads(expression string, read, limit int64) {
	if limit <= 0 || read <= limit {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.warned[expression] {
		return
	}
	r.warned[expression] = true
	message := fmt.Sprintf("%q read %d recorded rows of step %q (more than records.warnRows %d): compute it in a SQL step on connection: records over stream %s instead",
		expression, read, r.step, limit, r.ref.Stream)
	logger.Warnf("%s", message)
	r.warnings = append(r.warnings, message)
}

// TakeWarnings returns and clears the warnings NoteReads kept.
func (r *Rows) TakeWarnings() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	warnings := r.warnings
	r.warnings = nil
	return warnings
}

// page reads up to limit rows after seq after, returning them and the seq of
// the last one.
func (r *Rows) page(after int64, limit int) ([]map[string]any, int64, error) {
	var rows []map[string]any
	last := after
	err := r.backend.Scan(context.Background(), r.ref.Stream, after, func(seq int64, row recordstore.Row) error {
		plain, err := plainRow(row)
		if err != nil {
			return err
		}
		rows = append(rows, plain)
		last = seq
		if len(rows) >= limit {
			return errStopScan
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStopScan) {
		return nil, 0, fmt.Errorf("read recorded rows of step %q (stream %s): %w", r.step, r.ref.Stream, err)
	}
	r.reads.Add(int64(len(rows)))
	return rows, last, nil
}

// plainRow is a stored row as the plain values a rows-mode step's rows hold
// (fixtures.PlainValue): numbers as float64, nested values as maps and lists.
func plainRow(row recordstore.Row) (map[string]any, error) {
	raw, err := json.Marshal(row)
	if err != nil {
		return nil, fmt.Errorf("encode recorded row: %w", err)
	}
	var plain map[string]any
	if err := json.Unmarshal(raw, &plain); err != nil {
		return nil, fmt.Errorf("decode recorded row: %w", err)
	}
	return plain, nil
}

// at reads the row at index, by its seq: the stream's rows are numbered from
// its low seq without gaps, as a RecordSink appends them.
func (r *Rows) at(index int64) (map[string]any, error) {
	if index < 0 || index >= r.ref.RowCount {
		return nil, fmt.Errorf("index %d out of range of the %d recorded rows of step %q", index, r.ref.RowCount, r.step)
	}
	low, err := r.low()
	if err != nil {
		return nil, err
	}
	rows, _, err := r.page(low+index-1, 1)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("recorded rows of step %q (stream %s) hold no row %d", r.step, r.ref.Stream, index)
	}
	return rows[0], nil
}

func (r *Rows) low() (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lowSeq != nil {
		return *r.lowSeq, nil
	}
	meta, err := r.backend.Meta(context.Background(), r.ref.Stream)
	if err != nil {
		return 0, fmt.Errorf("recorded rows of step %q (stream %s): %w", r.step, r.ref.Stream, err)
	}
	r.lowSeq = &meta.LowSeq
	return meta.LowSeq, nil
}

// ConvertToNative refuses: converting the rows would materialize them.
func (r *Rows) ConvertToNative(typeDesc reflect.Type) (any, error) {
	return nil, fmt.Errorf("the %d recorded rows of step %q are read lazily and cannot become a %v: compute the value in a SQL step on connection: records",
		r.ref.RowCount, r.step, typeDesc)
}

// ConvertToType keeps a list a list.
func (r *Rows) ConvertToType(typeValue ref.Type) ref.Val {
	switch typeValue {
	case types.ListType:
		return r
	case types.TypeType:
		return types.ListType
	}
	return types.NewErr("type conversion error from recorded rows to '%s'", typeValue)
}

// Equal holds only for the same recorded rows.
func (r *Rows) Equal(other ref.Val) ref.Val {
	same, ok := other.(*Rows)
	return types.Bool(ok && same.ref.Stream == r.ref.Stream && same.ref.Path == r.ref.Path)
}

func (r *Rows) Type() ref.Type { return types.ListType }

// Value is the rows themselves, never their ref: an expression whose result
// is the rows becomes a value only through Iterator, which bounds it.
func (r *Rows) Value() any { return r }

// Add refuses: concatenating the rows would materialize them.
func (r *Rows) Add(ref.Val) ref.Val {
	return types.NewErr("the recorded rows of step %q cannot be concatenated: compute it in a SQL step on connection: records", r.step)
}

// Contains reads the stream until it finds value.
func (r *Rows) Contains(value ref.Val) ref.Val {
	found := false
	err := r.each(func(row map[string]any) bool {
		found = celAdapter.NativeToValue(row).Equal(value) == types.True
		return !found
	})
	if err != nil {
		return types.WrapErr(err)
	}
	return types.Bool(found)
}

// Get reads the one row at index.
func (r *Rows) Get(index ref.Val) ref.Val {
	i, ok := index.(types.Int)
	if !ok {
		return types.NewErr("recorded rows of step %q are indexed by int, got %s", r.step, index.Type().TypeName())
	}
	row, err := r.at(int64(i))
	if err != nil {
		return types.WrapErr(err)
	}
	return celAdapter.NativeToValue(row)
}

// Size is the recorded row count: no row is read.
func (r *Rows) Size() ref.Val { return types.Int(r.ref.RowCount) }

// Fold is how CEL's comprehensions — filter, map, exists, all — read the
// rows: the stream a page at a time, stopping once the folder has its answer.
// Without it CEL would read each row by its own index.
func (r *Rows) Fold(folder traits.Folder) {
	index := 0
	err := r.each(func(row map[string]any) bool {
		next := folder.FoldEntry(types.Int(index), celAdapter.NativeToValue(row))
		index++
		return next
	})
	if err != nil {
		folder.FoldEntry(types.Int(index), types.WrapErr(err))
	}
}

// Iterator is how the rows become a value — an expression whose result is the
// rows, such as a form default `{$cel: "x.rows"}` — read a page at a time.
// Comprehensions fold instead (Fold). Up to records.warnRows rows are
// materialized, with a warning; more fail the evaluation through Err, naming
// the step, and the iterator yields nothing.
func (r *Rows) Iterator() traits.Iterator {
	limit := WarnRows()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ref.RowCount > limit {
		r.failed = errors.Join(r.failed, fmt.Errorf("the %d recorded rows of step %q cannot become a value: more than records.warnRows %d — bound the step with limit:, or read a rows-mode SQL step on connection: records instead",
			r.ref.RowCount, r.step, limit))
		return &rowsIterator{rows: r, done: true}
	}
	if !r.materialized {
		r.materialized = true
		message := fmt.Sprintf("the %d recorded rows of step %q were materialized into a value: bound the step with limit:, or read a rows-mode SQL step on connection: records instead",
			r.ref.RowCount, r.step)
		logger.Warnf("%s", message)
		r.warnings = append(r.warnings, message)
	}
	return &rowsIterator{rows: r}
}

type rowsIterator struct {
	rows  *Rows
	page  []map[string]any
	after int64
	done  bool
	err   error
}

func (it *rowsIterator) fill() {
	if len(it.page) > 0 || it.done || it.err != nil {
		return
	}
	page, last, err := it.rows.page(it.after, rowsPage)
	if err != nil {
		it.err = err
		return
	}
	it.page, it.after = page, last
	it.done = len(page) < rowsPage
}

func (it *rowsIterator) HasNext() ref.Val {
	it.fill()
	if it.err != nil {
		return types.WrapErr(it.err)
	}
	return types.Bool(len(it.page) > 0)
}

func (it *rowsIterator) Next() ref.Val {
	it.fill()
	if it.err != nil {
		return types.WrapErr(it.err)
	}
	if len(it.page) == 0 {
		return types.NewErr("no more recorded rows of step %q", it.rows.step)
	}
	row := it.page[0]
	it.page = it.page[1:]
	return celAdapter.NativeToValue(row)
}

func (it *rowsIterator) ConvertToNative(reflect.Type) (any, error) {
	return nil, errors.New("a recorded rows iterator has no native form")
}
func (it *rowsIterator) ConvertToType(ref.Type) ref.Val {
	return types.NewErr("a recorded rows iterator cannot be converted")
}
func (it *rowsIterator) Equal(ref.Val) ref.Val { return types.False }
func (it *rowsIterator) Type() ref.Type        { return types.IteratorType }
func (it *rowsIterator) Value() any            { return nil }
