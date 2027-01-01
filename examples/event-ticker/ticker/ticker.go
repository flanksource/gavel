// Package ticker is an event source that counts.
package ticker

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/flanksource/commons-db/plugin/eventsource"
)

// Source emits {"n": 1}, {"n": 2}, … one every interval.
type Source struct{}

func (Source) Info() eventsource.Info {
	return eventsource.Info{Kind: "ticker", Label: "Ticker", Icon: "clock", Schema: json.RawMessage(`{
		"type": "object", "additionalProperties": false, "required": ["every"],
		"properties": {"every": {"type": "string", "title": "Interval", "description": "Time between events, such as 10s"}}}`)}
}

func (Source) Subscribe(ctx context.Context, request eventsource.SubscribeRequest, emit eventsource.Emit) error {
	var config struct{ Every string }
	if err := json.Unmarshal(request.Config, &config); err != nil {
		return err
	}
	every, err := time.ParseDuration(config.Every)
	if err != nil || every <= 0 {
		return fmt.Errorf("every %q must be a duration above 0, such as 10s", config.Every)
	}
	n := 0
	if request.Cursor != "" {
		if n, err = strconv.Atoi(request.Cursor); err != nil {
			return fmt.Errorf("cursor: %w", err)
		}
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case now := <-ticker.C:
			n++
			count := strconv.Itoa(n)
			// The cursor makes a restarted gavel continue the count.
			if err := emit(ctx, eventsource.Event{ID: count, Time: now, Data: json.RawMessage(`{"n":` + count + `}`), Cursor: count}); err != nil {
				return err
			}
		}
	}
}
