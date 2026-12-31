package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
)

// queuedNotice is how long a job waits for a slot before its log says so: every
// job is queued for a moment.
const queuedNotice = 3 * time.Second

// jobOutput passes on what a builder's job writes.
type jobOutput struct {
	// stdout may be closed, once nobody reads it anymore.
	stdout, stderr io.Writer
	mu             sync.Mutex // of stderr
	queued         *time.Timer
}

func (o *jobOutput) relay(event client.Event) error {
	switch event.Name {
	case client.EventStdout:
		if _, err := o.stdout.Write(append(bytes.Clone(event.Data), '\n')); !errors.Is(err, io.ErrClosedPipe) {
			return err
		}
		return nil
	case client.EventStderr:
		return o.log("%s\n", event.Data)
	case client.EventState:
		var now client.Job
		if err := json.Unmarshal(event.Data, &now); err != nil {
			return fmt.Errorf("decode the job's state: %w", err)
		}
		o.wait(now.State == client.StateQueued)
		return nil
	case client.EventTruncated:
		var dropped client.Truncated
		if err := json.Unmarshal(event.Data, &dropped); err != nil {
			return fmt.Errorf("decode what the builder dropped: %w", err)
		}
		return o.log("the builder dropped %d lines of the job's output here\n", dropped.Events)
	case client.EventDone:
		o.wait(false)
		return nil
	}
	return fmt.Errorf("unknown builder event %q", event.Name)
}

func (o *jobOutput) log(format string, args ...any) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, err := fmt.Fprintf(o.stderr, format, args...)
	return err
}

// wait says that the job is queued if it still is after queuedNotice.
func (o *jobOutput) wait(queued bool) {
	if o.queued != nil {
		o.queued.Stop()
		o.queued = nil
	}
	if queued {
		o.queued = time.AfterFunc(queuedNotice, func() {
			if err := o.log("waiting for a free job slot on the builder\n"); err != nil {
				logger.V(1).Infof("report a queued job: %v", err)
			}
		})
	}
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
