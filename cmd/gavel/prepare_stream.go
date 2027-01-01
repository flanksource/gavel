package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
)

const preparationPrefix = "::gavel-prepare::"

type preparationEvent struct {
	Event string             `json:"event"`
	Name  string             `json:"name,omitempty"`
	Steps []preparationLabel `json:"steps,omitempty"`
	Error string             `json:"error,omitempty"`
}

// The runner uses --no-progress. Send just the ordered boundaries on its
// stderr pipe, keeping the command output and UI snapshots human-readable.
func streamPreparation(out io.Writer) func(context.Context, []prepare.Step, prepare.Execute) error {
	send := func(event preparationEvent) error {
		data, err := json.Marshal(event)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s%s\n", preparationPrefix, data)
		return err
	}
	return func(ctx context.Context, steps []prepare.Step, execute prepare.Execute) error {
		if err := send(preparationEvent{Event: "plan", Steps: preparationLabels(steps)}); err != nil {
			return err
		}
		return execute(ctx, func(step prepare.Step, run func(io.Writer) error) error {
			if err := send(preparationEvent{Event: "start", Name: step.Name}); err != nil {
				return err
			}
			output := &stepOutput{Writer: out}
			err := reportStep("prepare", step.Name, step.Command, output, run)
			if output.partial {
				if _, e := io.WriteString(out, "\n"); e != nil {
					return errors.Join(err, e)
				}
			}
			event := preparationEvent{Event: "finish"}
			if err != nil {
				event.Error = err.Error()
			}
			if e := send(event); e != nil {
				return errors.Join(err, e)
			}
			return err
		})
	}
}

type stepOutput struct {
	io.Writer
	partial bool
}

func (o *stepOutput) Write(b []byte) (int, error) {
	n, err := o.Writer.Write(b)
	if n > 0 {
		o.partial = b[n-1] != '\n' && b[n-1] != '\r'
	}
	return n, err
}

func (p *jobProgress) runnerLog() *remote.LineWriter {
	ordinary := newRemoteLog(p.task, p.job.runner)
	return &remote.LineWriter{Emit: func(line string) {
		// HTTPS runners deliver the same stderr stream via Git's sideband.
		line = strings.TrimPrefix(line, "remote: ")
		if data, ok := strings.CutPrefix(line, preparationPrefix); ok {
			var event preparationEvent
			if json.Unmarshal([]byte(data), &event) == nil && p.preparationEvent(event) {
				return
			}
		}
		if p.preparing != nil && p.preparing.active != nil {
			p.preparing.log(line)
			return
		}
		ordinary.Emit(line)
	}}
}

func (p *jobProgress) preparationEvent(event preparationEvent) bool {
	switch event.Event {
	case "plan":
		if len(event.Steps) == 0 || p.preparing != nil {
			return false
		}
		for _, step := range event.Steps {
			if step.Project == "" || step.Name == "" {
				return false
			}
		}
		if clicky.Flags.NoProgress {
			return true
		}
		name := "Prepare · " + p.job.runner
		group := clicky.StartGroup[struct{}](name, task.WithParentGroup(p.group), task.WithKind("prepare"))
		p.prepareTotal = group.StartStep(name)
		p.preparing = planPreparation(group.Group, p.prepareTotal.Task(), event.Steps)
	case "start":
		if clicky.Flags.NoProgress {
			writeRunnerLog(p.job.runner, "===== prepare: "+event.Name+" =====")
			return true
		}
		if p.preparing == nil || p.preparing.start() != nil {
			return false
		}
	case "finish":
		if clicky.Flags.NoProgress {
			return true
		}
		t := p.preparing
		if t == nil || t.active == nil {
			return false
		}
		var err error
		if event.Error != "" {
			err = errors.New(event.Error)
		}
		t.finish(err)
		if err != nil || t.next == len(t.steps) {
			p.finishPreparation(err)
		}
	default:
		return false
	}
	return true
}

func (p *jobProgress) finishPreparation(err error) {
	if p.preparing != nil {
		p.preparing.cancelPending()
		p.prepareTotal.Finish(err)
		p.preparing, p.prepareTotal = nil, nil
	}
}
