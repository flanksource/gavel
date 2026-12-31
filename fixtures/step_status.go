package fixtures

import (
	"context"
	"errors"
)

// StepFailure is the first typed step of a fixture that failed: what
// `failure()` is true for, and `{{.fixture.failed.step}}` and
// `{{.fixture.failed.error}}` read.
type StepFailure struct {
	Step  string `json:"step"`
	Error string `json:"error,omitempty"`
	// Setup reports that the file's setup failed: no later step runs, always()
	// or not, since it would run without its directory and environment.
	Setup bool `json:"setup,omitempty"`
}

// templateValue is the failure as templates read it, nil while nothing failed.
func (f *StepFailure) templateValue() any {
	if f == nil {
		return nil
	}
	return map[string]any{"step": f.Step, "error": f.Error}
}

// MarkFailed records the first typed step that failed; later steps are
// skipped, but for those whose `if:` asks to run after a failure.
func (s *StepScope) MarkFailed(failure StepFailure) {
	failure.Error = s.Scrub(failure.Error)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed == nil {
		s.failed = &failure
	}
}

// Failure is the first typed step that failed, nil while all passed.
func (s *StepScope) Failure() *StepFailure {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}

// FailedStep names the first typed step that failed, empty while all passed.
func (s *StepScope) FailedStep() string {
	if failure := s.Failure(); failure != nil {
		return failure.Step
	}
	return ""
}

// failTripped marks the scope failed by a fixture monitor that tripped since
// the last step ended.
func (s *StepScope) failTripped() {
	for _, m := range s.monitors {
		if cause := context.Cause(m.ctx); cause != nil && !errors.Is(cause, context.Canceled) && !errors.Is(cause, errMonitorFinished) {
			s.MarkFailed(StepFailure{Step: m.spec.ID, Error: cause.Error()})
		}
	}
}

// handler prepares a step whose `if:` runs it after a failure. The fixture's
// monitors guard the work, not what reports on it or cleans up after it.
func (s *StepContext) handler() {
	s.Scope.failTripped()
	s.unguarded = true
	s.Spec.FixtureMonitors = nil
	if s.Test.Step != nil {
		s.Test.Step = &s.Spec
	}
}
