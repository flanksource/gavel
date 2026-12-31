package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// MonitorSpec uses the authored step envelope with a sampling schedule.
type MonitorSpec struct {
	StepSpec
	Interval     *Duration `json:"interval,omitempty"`
	InitialDelay *Duration `json:"initialDelay,omitempty"`
	Fresh        bool      `json:"fresh,omitempty"`
	FinishWhen   string    `json:"finishWhen,omitempty"`
	Records      *struct {
		Kind string `json:"kind"`
	} `json:"records,omitempty"`
}

// MarshalJSON keeps kind-specific fields inline when a worker receives a parsed fixture.
func (m MonitorSpec) MarshalJSON() ([]byte, error) {
	type plain MonitorSpec
	config := m.Config
	m.Config = nil
	raw, err := json.Marshal(plain(m))
	if err != nil || len(config) == 0 {
		return raw, err
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(config, &envelope); err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

func (m *MonitorSpec) UnmarshalJSON(data []byte) error {
	tree, err := decodeOrderedJSON(data)
	if err != nil {
		return err
	}
	fields, ok := tree.(orderedObject)
	if !ok {
		return fmt.Errorf("monitor must be a step mapping")
	}
	var probe, options orderedObject
	for _, field := range fields {
		switch field.Key {
		case "interval", "initialDelay", "fresh", "finishWhen", "records":
			options = append(options, field)
		case "monitors", "background", "export", "override", "foreach", "concurrency", "traces":
			return fmt.Errorf("monitor cannot declare %s", field.Key)
		default:
			probe = append(probe, field)
		}
	}
	raw, err := encodeOrderedJSON(probe)
	if err != nil {
		return err
	}
	spec, err := splitStep(raw)
	if err != nil {
		return err
	}
	type plain MonitorSpec
	if len(options) > 0 {
		raw, err = encodeOrderedJSON(options)
		if err != nil {
			return err
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode((*plain)(m)); err != nil {
			return err
		}
	}
	m.StepSpec = spec
	return m.validate()
}

func monitorKind(kind string) bool { return kind == "exec" || kind == "query" || kind == "eval" }

func (m MonitorSpec) validate() error {
	if m.ID == "" {
		return fmt.Errorf("monitor requires id")
	}
	if !monitorKind(m.Kind) {
		return fmt.Errorf("monitor %s: unsupported kind %q", m.ID, m.Kind)
	}
	if m.Interval != nil && m.Interval.Std() <= 0 || m.InitialDelay != nil && m.InitialDelay.Std() < 0 || m.Timeout != nil && m.Timeout.Std() <= 0 {
		return fmt.Errorf("monitor %s: invalid timing", m.ID)
	}
	if m.Records != nil && m.Records.Kind == "" {
		return fmt.Errorf("monitor %s: records.kind is required", m.ID)
	}
	if m.Wait != nil {
		if err := validateWait(m.admission()); err != nil {
			return fmt.Errorf("monitor %s: %w", m.ID, err)
		}
	}
	kind, err := DefaultKinds.Lookup(m.Kind)
	if err != nil {
		return err
	}
	return ValidateKindConfig(kind, m.Config)
}

func (m MonitorSpec) admission() WaitPolicy {
	timing := builtinWait(nil)
	timing.Backoff = nil
	return *mergeWait(m.Wait, nil, timing)
}

func validateMonitors(spec StepSpec) error {
	seen := map[string]bool{}
	for _, list := range [][]MonitorSpec{spec.FixtureMonitors, spec.Monitors} {
		for _, m := range list {
			if seen[m.ID] {
				return fmt.Errorf("duplicate monitor id %q", m.ID)
			}
			seen[m.ID] = true
		}
	}
	return nil
}

func (m MonitorSpec) probeSpec() StepSpec {
	spec := m.StepSpec
	spec.If, spec.CEL, spec.Wait = "", "", nil
	if spec.Timeout == nil {
		timeout := Duration(10 * time.Second)
		spec.Timeout = &timeout
	}
	return spec
}
