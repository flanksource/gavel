package fixtures

import (
	"errors"
	"fmt"
	"maps"

	"github.com/flanksource/gavel/models"
)

// bindScope gives the record the fixture scope whose masks it applies; a
// record without one masks nothing.
func (e *stepEvidence) bindScope(scope *StepScope) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.scope == nil {
		e.scope = scope
	}
}

// preprocessLocked registers the mask an `::add-mask::` line declares, then
// masks everything the line carries, so a value is hidden from the line that
// registers it on.
func (e *stepEvidence) preprocessLocked(parsed workflowLine) workflowLine {
	if parsed.Command != nil && parsed.Command.Name == "add-mask" {
		if err := e.registerMaskLocked(parsed.Command.Message); err != nil {
			parsed.Err = err
		}
	}
	if !e.scope.hasMasks() {
		return parsed
	}
	parsed.Text = e.scope.Mask(parsed.Text)
	// A step output keeps its real value, as on GitHub: masks hide log text.
	if parsed.Command != nil && parsed.Command.Name != "set-output" && parsed.Command.Name != "save-state" {
		cmd := *parsed.Command
		cmd.Message = e.scope.Mask(cmd.Message)
		if cmd.Properties != nil {
			cmd.Properties = maps.Clone(cmd.Properties)
			for key, value := range cmd.Properties {
				cmd.Properties[key] = e.scope.Mask(value)
			}
		}
		parsed.Command = &cmd
	}
	return parsed
}

func (e *stepEvidence) registerMaskLocked(value string) error {
	if value == "" {
		return errors.New("::add-mask needs a value: ::add-mask::<value>")
	}
	if e.scope == nil {
		return errors.New("::add-mask has no fixture scope to mask in")
	}
	e.scope.AddMask(value)
	return nil
}

// recordLegacyLocked records `::set-output name=X::v` and `::save-state
// name=X::v`, deprecated on GitHub, as step output X or state X, with a
// warning finding saying so.
func (e *stepEvidence) recordLegacyLocked(cmd workflowCommand) {
	name := cmd.Properties["name"]
	if name == "" {
		e.findings = append(e.findings, invalidWorkflowCommand(fmt.Errorf("::%s needs a name: ::%s name=<name>::<value>", cmd.Name, cmd.Name)))
		return
	}
	target, replacement := &e.outputs, "$GITHUB_OUTPUT"
	if cmd.Name == "save-state" {
		target, replacement = &e.state, "$GITHUB_STATE"
	}
	if *target == nil {
		*target = map[string]string{}
	}
	(*target)[name] = cmd.Message
	message := fmt.Sprintf("::%s is deprecated; write %s=<value> to %s instead", cmd.Name, name, replacement)
	e.findings = append(e.findings, models.Violation{Severity: models.SeverityWarning, Message: models.StringPtr(message),
		Source: WorkflowCommandSource, Rule: &models.Rule{Method: "::" + cmd.Name}})
}

// WorkflowOutputs are the outputs and state the step's `::set-output` and
// `::save-state` commands reported so far, ending any unfinished last line.
func (s *StepContext) WorkflowOutputs() (outputs, state map[string]string) {
	e := s.recorder()
	e.consume(false, nil, true)
	e.consume(true, nil, true)
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.realValuesLocked("set-output", e.outputs), e.realValuesLocked("save-state", e.state)
}

// ExportEnv exports name=value into the fixture Env on behalf of this step.
func (s *StepContext) ExportEnv(name, value string, override bool) error {
	return s.Scope.Env.Export(stepLabel(s), name, value, override)
}

// UpdateEnv exports name as update makes it from its current fixture Env value,
// atomically (Env.Update), on behalf of this step.
func (s *StepContext) UpdateEnv(name string, override bool, update func(current string, set bool) string) error {
	return s.Scope.Env.Update(stepLabel(s), name, override, update)
}

// maskResult hides every registered value in the text fields of result.
func (e *stepEvidence) maskResult(result FixtureResult) FixtureResult {
	if !e.scope.hasMasks() {
		return result
	}
	for _, field := range []*string{&result.Stdout, &result.Stderr, &result.Log, &result.Error, &result.Command} {
		*field = e.scope.Mask(*field)
	}
	return result
}

func maskedLines(scope *StepScope, b []byte) []byte {
	if !scope.hasMasks() {
		return b
	}
	return []byte(scope.Mask(string(b)))
}
