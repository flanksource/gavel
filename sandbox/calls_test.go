// A call an agent run makes of serve is answered once and kept, even as serve detaches from the
// run, unless it failed because serve detached mid-call: then it is made again when the run
// replays it.
package sandbox

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACallCutShortIsMadeAgainWhenTheRunReplaysIt(t *testing.T) {
	_, db, _, org := newDispatcher(t, &memoryExecutor{})
	calls := answeredCalls{db: db, run: insertSandboxRun(t, db, org, "running")}
	detaching, detach := context.WithCancel(promptrun.WithCallID(t.Context(), "call-1"))

	_, err := calls.answer(detaching, func(ctx context.Context) (json.RawMessage, error) {
		detach()
		return nil, ctx.Err()
	})
	require.ErrorIs(t, err, context.Canceled)

	made := 0
	output, err := calls.answer(promptrun.WithCallID(t.Context(), "call-1"), func(context.Context) (json.RawMessage, error) {
		made++
		return json.RawMessage(`{"comment":1}`), nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, made, "the call cut short is made again")
	assert.JSONEq(t, `{"comment":1}`, string(output))
}

func TestACallAnsweredAsServeDetachesIsAnsweredAsItWas(t *testing.T) {
	_, db, _, org := newDispatcher(t, &memoryExecutor{})
	calls := answeredCalls{db: db, run: insertSandboxRun(t, db, org, "running")}
	detaching, detach := context.WithCancel(promptrun.WithCallID(t.Context(), "call-1"))

	_, err := calls.answer(detaching, func(context.Context) (json.RawMessage, error) {
		detach()
		return json.RawMessage(`{"comment":1}`), nil
	})
	require.NoError(t, err)

	output, err := calls.answer(promptrun.WithCallID(t.Context(), "call-1"), func(context.Context) (json.RawMessage, error) {
		t.Error("the call answered is made again")
		return nil, nil
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"comment":1}`, string(output))
}
