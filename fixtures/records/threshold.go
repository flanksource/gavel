package records

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/flanksource/commons/properties"
)

const (
	// DefaultThreshold is how many rows a query step's result reaches before
	// it is recorded into the store rather than kept as rows.
	DefaultThreshold = 100
	// NeverRecord keeps every result as rows; 0 records every result.
	NeverRecord = -1
	// ThresholdProperty overrides DefaultThreshold for every step and fixture
	// that sets none (-P records.threshold=…).
	ThresholdProperty = "records.threshold"
	// WarnRowsProperty is how many recorded rows one expression may read
	// before it is warned about (-P records.warnRows=…).
	WarnRowsProperty = "records.warnRows"
)

// Spec is a fixture's `records:` — the store its query steps record into and
// the threshold they record at. It reads `records: <name>` as well as
// `records: {name, threshold}`.
type Spec struct {
	Name      string `json:"name,omitempty" yaml:"name,omitempty"`
	Threshold *int   `json:"threshold,omitempty" yaml:"threshold,omitempty"`
}

// UnmarshalJSON reads a name or {name, threshold}.
func (s *Spec) UnmarshalJSON(raw []byte) error {
	var name string
	if err := json.Unmarshal(raw, &name); err == nil {
		*s = Spec{Name: name}
		return nil
	}
	type plain Spec
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var spec plain
	if err := decoder.Decode(&spec); err != nil {
		return fmt.Errorf("records must be a store name or {name, threshold}: %w", err)
	}
	*s = Spec(spec)
	return s.Validate()
}

// UnmarshalYAML reads a markdown fixture's front matter `records:`.
func (s *Spec) UnmarshalYAML(unmarshal func(any) error) error {
	var value any
	if err := unmarshal(&value); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.UnmarshalJSON(raw)
}

// Validate refuses a threshold below NeverRecord.
func (s Spec) Validate() error {
	return ValidateThreshold(s.Threshold)
}

// ValidateThreshold refuses a threshold below NeverRecord.
func ValidateThreshold(threshold *int) error {
	if threshold != nil && *threshold < NeverRecord {
		return fmt.Errorf("records threshold %d: use -1 never to record, 0 always to record, or a row count", *threshold)
	}
	return nil
}

// Threshold is the threshold a step records at: its own, else the fixture's,
// else -P records.threshold, else DefaultThreshold.
func Threshold(step, fixture *int) (int, error) {
	for _, set := range []*int{step, fixture} {
		if set != nil {
			return *set, ValidateThreshold(set)
		}
	}
	threshold := properties.Int(DefaultThreshold, ThresholdProperty)
	return threshold, ValidateThreshold(&threshold)
}

// WarnRows is how many recorded rows one expression may read before it is
// warned about: -P records.warnRows, else DefaultThreshold × 100.
func WarnRows() int64 {
	return int64(properties.Int(DefaultThreshold*100, WarnRowsProperty))
}
