package records

import (
	"fmt"
	"reflect"

	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/common/types/traits"
)

// Absent is a rows-mode step's `records`: the step kept its rows in memory,
// so it has no ref, and reading one fails naming the step and why rather
// than as a bare undeclared reference. It is never reported or serialized.
type Absent struct {
	Step      string
	RowCount  int
	Threshold int
}

var (
	_ traits.Indexer     = Absent{}
	_ traits.FieldTester = Absent{}
)

// Error is why the step has no records ref.
func (a Absent) Error() string {
	mode := fmt.Sprintf("fewer than its records threshold %d", a.Threshold)
	if a.Threshold == NeverRecord {
		mode = "its records threshold is -1"
	}
	return fmt.Sprintf("step %q kept its %d rows in memory (rows mode: %s), so it has no records ref: read %s.rows, or record it with records: {threshold: 0}",
		a.Step, a.RowCount, mode, a.Step)
}

// String keeps %v (a CEL trace) to the reason.
func (a Absent) String() string { return "no records (rows mode)" }

// MarshalJSON writes null: a rows-mode step has no ref to report.
func (a Absent) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

func (a Absent) Get(ref.Val) ref.Val { return types.NewErr("%s", a.Error()) }

func (a Absent) IsSet(ref.Val) ref.Val { return types.NewErr("%s", a.Error()) }

func (a Absent) ConvertToNative(reflect.Type) (any, error) { return nil, a }

func (a Absent) ConvertToType(ref.Type) ref.Val { return types.NewErr("%s", a.Error()) }

func (a Absent) Equal(other ref.Val) ref.Val { return types.Bool(other == types.NullValue) }

func (a Absent) Type() ref.Type { return types.MapType }

func (a Absent) Value() any { return nil }
