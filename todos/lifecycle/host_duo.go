// Approvals by phone: while an agent waits for a tool approval, the run also asks the person
// ~/.gavel.yaml names with a Duo Push. The dashboard can still answer; the first answer counts.
package lifecycle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/ai/approval"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/duo"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/verify"
)

// duoAsker is the part of duo.Approver a run uses.
type duoAsker interface {
	Ask(ctx context.Context, push duo.Push, pending func(context.Context) (bool, error)) (duo.Answer, string, error)
}

// loadDuo is the person this host asks by phone, or nil for none. A hosted repository's runs ask on
// the dashboard alone: ~/.gavel.yaml is the serve host's, not the organization's.
func (h *Host) loadDuo() (*verify.DuoConfig, error) {
	if h.hosted {
		return nil, nil
	}
	config, err := verify.LoadGlobalDuo()
	if err != nil {
		return nil, &ConfigurationError{Err: fmt.Errorf("load Duo approvals: %w", err)}
	}
	return config, nil
}

// askByPhone starts asking for ev's approval in the background, when it is one a phone can answer.
// It stops with the run.
func (in *stepInput) askByPhone(exec *todos.ExecutorContext, ev captainai.Event, workDir string) {
	if in.duo == nil || in.runCtx == nil || in.input.Record == nil {
		return
	}
	id, push, ok := duoPush(ev, workDir)
	if !ok {
		return
	}
	ctx, db, config := in.runCtx, in.input.Record.DB, in.duo
	go func() {
		approver, err := config.Approver(ctx)
		if err == nil {
			err = answerByPhone(ctx, db, approver, config.User, id, push)
		}
		switch {
		case err == nil, ctx.Err() != nil:
		case errors.Is(err, duo.ErrAnswered):
			exec.Logger.V(1).Infof("approval %s was answered before Duo was", id)
		default:
			exec.Logger.Warnf("approval %s still waits on the dashboard: %v", id, err)
		}
	}()
}

// answerByPhone asks approver about the pending request id, and records the answer of a person who
// gave one. With no answer the request stays pending.
func answerByPhone(ctx context.Context, db *captaindb.DB, approver duoAsker, user string, id uuid.UUID, push duo.Push) error {
	pending := func(ctx context.Context) (bool, error) {
		request, err := db.GetTurnRequest(ctx, id)
		if err != nil {
			return false, err
		}
		return request.State == captaindb.TurnRequestStatePending, nil
	}
	answer, reason, err := approver.Ask(ctx, push, pending)
	if err != nil {
		return err
	}
	if answer == duo.Unanswered {
		return fmt.Errorf("%s did not answer Duo: %s", user, firstNonEmpty(reason, "no reason given"))
	}
	resolution := approval.ResolveInput{RequestID: id, Approved: answer == duo.Approved, ResolvedBy: "duo:" + user}
	if !resolution.Approved {
		resolution.Reason = "Denied by " + user + " with Duo"
	}
	if _, err := approval.Resolve(ctx, db, resolution); err != nil {
		if waiting, pendingErr := pending(ctx); pendingErr == nil && !waiting {
			return duo.ErrAnswered
		}
		return fmt.Errorf("record %s's answer with Duo: %w", user, err)
	}
	return nil
}

// duoPush is ev as a phone shows it. It reports false for an event that isn't a new durable
// request, and for a request that approve or deny alone doesn't answer: a question, a form, a plan
// to read, or permissions to choose from.
func duoPush(ev captainai.Event, workDir string) (uuid.UUID, duo.Push, bool) {
	if ev.Kind != captainai.EventPermission || ev.Reason != "" || ev.Request == nil {
		return uuid.Nil, duo.Push{}, false
	}
	id, err := uuid.Parse(ev.ApprovalID)
	if err != nil {
		return uuid.Nil, duo.Push{}, false
	}
	var subject any
	switch request := ev.Request; request.Kind {
	case api.ApprovalKindTool:
	case api.ApprovalKindCommand:
		subject = request.Command
	case api.ApprovalKindFilesystem:
		subject = request.Filesystem
	case api.ApprovalKindNetwork:
		subject = request.Network
	default:
		return uuid.Nil, duo.Push{}, false
	}
	details := []duo.Field{{Name: "Tool", Value: ev.Tool}, {Name: "Project", Value: filepath.Base(workDir)}}
	if ev.Request.Reason != "" {
		details = append(details, duo.Field{Name: "Agent's reason", Value: ev.Request.Reason})
	}
	for _, part := range []struct {
		prefix string
		value  any
	}{{"", subject}, {"input.", ev.Input}} {
		fields, err := duoFields(part.prefix, part.value)
		if err != nil {
			return uuid.Nil, duo.Push{}, false
		}
		details = append(details, fields...)
	}
	return id, duo.Push{Title: "Gavel " + strings.Join(strings.Fields(toolSummary(ev)), " "), Details: details}, true
}

// duoFields lists value's JSON fields by name, each prefixed: a string as it is, anything else as JSON.
func duoFields(prefix string, value any) ([]duo.Field, error) {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("encode the request: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded.Bytes(), &fields); err != nil {
		return nil, fmt.Errorf("read the request's fields: %w", err)
	}
	result := make([]duo.Field, 0, len(fields))
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		text := string(fields[name])
		var plain string
		if json.Unmarshal(fields[name], &plain) == nil {
			text = plain
		}
		result = append(result, duo.Field{Name: prefix + name, Value: text})
	}
	return result, nil
}
