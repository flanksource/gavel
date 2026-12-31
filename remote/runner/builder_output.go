package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
)

// jobOutput passes on what a builder's job writes.
type jobOutput struct {
	// stdout may be closed, once nobody reads it anymore.
	stdout, stderr io.Writer
	phases         *builderPhases
	// report is told of each state of the job, the last one included.
	report func(client.Job)
	// hint is said once the job runs.
	hint string
}

func (o *jobOutput) relay(event client.Event) error {
	switch event.Name {
	case client.EventStdout:
		if _, err := o.stdout.Write(append(bytes.Clone(event.Data), '\n')); !errors.Is(err, io.ErrClosedPipe) {
			return err
		}
		return nil
	case client.EventStderr:
		if o.phases.notice(string(event.Data)) {
			return nil
		}
		return o.log("%s\n", event.Data)
	case client.EventState:
		var now client.Job
		if err := json.Unmarshal(event.Data, &now); err != nil {
			return fmt.Errorf("decode the job's state: %w", err)
		}
		o.phases.state(now)
		o.tell(now)
		return o.runs(now)
	case client.EventTruncated:
		var dropped client.Truncated
		if err := json.Unmarshal(event.Data, &dropped); err != nil {
			return fmt.Errorf("decode what the builder dropped: %w", err)
		}
		return o.log("the builder dropped %d lines of the job's output here\n", dropped.Events)
	case client.EventDone:
		var last client.Job
		if err := json.Unmarshal(event.Data, &last); err != nil {
			return fmt.Errorf("decode how the job ended: %w", err)
		}
		o.tell(last)
		return nil
	}
	return fmt.Errorf("unknown builder event %q", event.Name)
}

func (o *jobOutput) tell(now client.Job) {
	if o.report != nil {
		o.report(now)
	}
}

func (o *jobOutput) log(format string, args ...any) error {
	_, err := fmt.Fprintf(o.stderr, format, args...)
	return err
}

func (o *jobOutput) runs(now client.Job) error {
	if now.State != client.StateRunning || o.hint == "" {
		return nil
	}
	hint := o.hint
	o.hint = ""
	return o.log("%s\n", hint)
}

const prepareStepStart, prepareStepEnd = "===== prepare: ", " ====="

// PrepareStepLine is what PrepareCommand prints before a step, which names the
// step that failed.
func PrepareStepLine(step string) string { return prepareStepStart + step + prepareStepEnd }

// maxOutputTail is how much of a command's output an error repeats.
const maxOutputTail = 4 << 10

// outputTail logs a builder command's output and keeps the end of it, which
// it prints below an error.
type outputTail struct {
	prefix string
	mu     sync.Mutex
	kept   []byte
	step   string // the last one that PrepareStepLine named
}

func (o *outputTail) Write(data []byte) (int, error) {
	logger.V(1).Infof("%s: %s", o.prefix, bytes.TrimRight(data, "\n"))
	o.mu.Lock()
	defer o.mu.Unlock()
	if _, line, ok := strings.Cut(string(data), prepareStepStart); ok {
		o.step, _, _ = strings.Cut(line, prepareStepEnd)
	}
	o.kept = append(o.kept, data...)
	o.kept = o.kept[max(0, len(o.kept)-maxOutputTail):]
	return len(data), nil
}

// inStep names the step that a preparation was in, if it had begun one.
func (o *outputTail) inStep() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.step == "" {
		return ""
	}
	return " in the step " + o.step
}

func (o *outputTail) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if text := strings.TrimSpace(string(o.kept)); text != "" {
		return ":\n" + text
	}
	return ""
}
