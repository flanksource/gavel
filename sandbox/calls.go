// Answers each call an agent run makes of serve once, keeping what it was answered, so a serve that
// takes the run over answers a call the run replays as it was answered rather than calling again.
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// answeredCalls keeps what serve answered each call of run.
type answeredCalls struct {
	db  *gorm.DB
	run uuid.UUID
}

// answer is the answer to the call ctx carries the ID of: what it was answered before, when it was,
// or else call's own, which it keeps, even as ctx ends, since the run may have heard it. A call with
// no ID, which no run replays, is answered by call alone, and one that failed as ctx ended was cut
// short rather than answered, so it isn't kept and is made again.
func (a answeredCalls) answer(ctx context.Context, call func(context.Context) (json.RawMessage, error)) (json.RawMessage, error) {
	id := promptrun.CallID(ctx)
	if id == "" {
		return call(ctx)
	}
	var kept []struct{ Output, Error *string }
	if err := a.db.WithContext(ctx).Raw(`SELECT output::text AS output, error FROM sandbox_run_calls WHERE run_id = ? AND call_id = ?`,
		a.run, id).Scan(&kept).Error; err != nil {
		return nil, fmt.Errorf("look up what call %s of sandbox run %s was answered: %w", id, a.run, err)
	}
	if len(kept) > 0 {
		if kept[0].Error != nil {
			return nil, errors.New(*kept[0].Error)
		}
		if kept[0].Output == nil {
			return nil, nil
		}
		return json.RawMessage(*kept[0].Output), nil
	}
	output, callErr := call(ctx)
	if callErr != nil && ctx.Err() != nil {
		return output, callErr
	}
	var stored, failed *string
	if callErr != nil {
		message := callErr.Error()
		failed = &message
	} else if output != nil {
		answer := string(output)
		stored = &answer
	}
	if err := a.db.WithContext(context.WithoutCancel(ctx)).Exec(`INSERT INTO sandbox_run_calls (run_id, call_id, output, error) VALUES (?, ?, ?::jsonb, ?)
		ON CONFLICT DO NOTHING`, a.run, id, stored, failed).Error; err != nil {
		logger.Warnf("keep what call %s of sandbox run %s was answered: %v", id, a.run, err)
	}
	return output, callErr
}

// ToolsAnsweredOnce are tools whose handlers answer each of the run's calls once: a call the run
// replays, as a run taken over does, is answered as it was.
func (r *RecordedRun) ToolsAnsweredOnce(tools []api.ToolDefinition) []api.ToolDefinition {
	once := slices.Clone(tools)
	for i, tool := range once {
		if tool.Handler == nil {
			continue
		}
		handler := tool.Handler
		once[i].Handler = func(ctx context.Context, input map[string]any) (any, error) {
			output, err := r.calls.answer(ctx, func(ctx context.Context) (json.RawMessage, error) {
				output, err := handler(ctx, input)
				if err != nil {
					return nil, err
				}
				return json.Marshal(output)
			})
			if err != nil {
				return nil, err
			}
			return output, nil
		}
	}
	return once
}

// HostCallsAnsweredOnce are calls that answer each of the run's calls once: a call the run
// replays, as a run taken over does, is answered as it was.
func (r *RecordedRun) HostCallsAnsweredOnce(calls map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)) map[string]func(context.Context, json.RawMessage) (json.RawMessage, error) {
	return r.calls.hostCalls(calls)
}

// hostCalls are calls that answer each of the run's calls once; with no database to keep answers
// in, calls themselves.
func (a answeredCalls) hostCalls(calls map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)) map[string]func(context.Context, json.RawMessage) (json.RawMessage, error) {
	if calls == nil || a.db == nil {
		return calls
	}
	once := make(map[string]func(context.Context, json.RawMessage) (json.RawMessage, error), len(calls))
	for name, call := range calls {
		once[name] = func(ctx context.Context, request json.RawMessage) (json.RawMessage, error) {
			return a.answer(ctx, func(ctx context.Context) (json.RawMessage, error) { return call(ctx, request) })
		}
	}
	return once
}
