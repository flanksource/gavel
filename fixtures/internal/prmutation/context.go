// Package prmutation carries host authorization across local fixture execution.
package prmutation

import "context"

type key struct{}

func Authorize(ctx context.Context) context.Context {
	return context.WithValue(ctx, key{}, true)
}

func Allowed(ctx context.Context) bool {
	return ctx.Value(key{}) == true
}
