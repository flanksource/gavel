package fixtures

// StepFailure is the first typed step of a fixture that failed, which
// `{{.fixture.failed.step}}` and `{{.fixture.failed.error}}` read.
type StepFailure struct {
	Step  string `json:"step"`
	Error string `json:"error,omitempty"`
}

// templateValue is the failure as templates read it, nil while nothing failed.
func (f *StepFailure) templateValue() any {
	if f == nil {
		return nil
	}
	return map[string]any{"step": f.Step, "error": f.Error}
}

// MarkFailed records the first typed step that failed; later steps are
// skipped, but for those whose `if:` is status-aware.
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
