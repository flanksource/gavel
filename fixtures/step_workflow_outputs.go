package fixtures

import (
	"fmt"
	"maps"
)

// MergeOutputsKey merges values into the map the outcome holds under key,
// creating it (empty included) when absent. A key holding anything but a map
// is an error.
func (o *StepOutcome) MergeOutputsKey(key string, values map[string]any) error {
	merged := map[string]any{}
	if existing, present := o.Outputs[key]; present {
		current, ok := existing.(map[string]any)
		if !ok {
			return fmt.Errorf("outputs.%s is a %T, not a map to merge workflow values into", key, existing)
		}
		maps.Copy(merged, current)
	}
	maps.Copy(merged, values)
	outputs := maps.Clone(o.Outputs)
	if outputs == nil {
		outputs = map[string]any{}
	}
	outputs[key] = merged
	o.Outputs = outputs
	return nil
}

// landWorkflowOutputs lands the step's `::set-output` / `::save-state` values
// as outputs.<name> / state.<name>, whatever the step's kind.
func (s *StepContext) landWorkflowOutputs(outcome StepOutcome) StepOutcome {
	outputs, state := s.WorkflowOutputs()
	for key, values := range map[string]map[string]string{"outputs": outputs, "state": state} {
		if len(values) == 0 {
			continue
		}
		plain := make(map[string]any, len(values))
		for name, value := range values {
			plain[name] = value
		}
		if err := outcome.MergeOutputsKey(key, plain); err != nil {
			outcome.Result = outcome.Result.Errorf(err, "workflow commands")
		}
	}
	return outcome
}
