package resource

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/flanksource/clicky/cache/collection"
)

var errUnchangedSeed = errors.New("GitHub resource seed leaves the existing value unchanged")

// Seed creates a related record, or replaces its current value when replace allows it.
// The predicate may run again after a concurrent write.
func Seed[T any](ctx context.Context, req Request, value T, replace func(T) bool) error {
	if replace == nil {
		return fmt.Errorf("missing replacement predicate for %s seed", req.Name)
	}
	c, key, err := bind[T](ctx, req)
	if err != nil {
		return err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	candidate := req.newSnapshot(key, body)
	for {
		if created, err := c.Create(ctx, candidate); created || err != nil {
			return err
		}
		_, err := c.Update(ctx, key, func(row *snapshot) error {
			if bytes.Equal(row.Value, body) {
				return errUnchangedSeed
			}
			existing, err := decode[T](*row)
			if err != nil {
				return err
			}
			if !replace(existing) {
				return errUnchangedSeed
			}
			*row = candidate
			return nil
		})
		switch {
		case errors.Is(err, errUnchangedSeed):
			return nil
		case errors.Is(err, collection.ErrNotFound):
			continue
		default:
			return err
		}
	}
}
