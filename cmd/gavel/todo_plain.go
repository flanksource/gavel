package main

import (
	"github.com/flanksource/clicky"
	"github.com/spf13/cobra"
)

// plainSubCommand adds a typed plain command under an entity command without
// making it an entity operation, so it stays off /api/v1 and the tool catalog.
//
// WORKAROUND(clicky-addnamed-annotates): clicky.AddNamedCommand annotates a command as an entity action whenever its parent carries entity OpenAPI metadata (clicky entity/command.go, AddNamedCommand → annotateEntityOperationCommand), so a RegisterSubCommandFn builder that uses it under `todo` would be served over HTTP; building it under a detached parent and then mounting it skips that.
// Correct fix: clicky lets a RegisterSubCommandFn builder (or AddNamedCommand) add a plain command under an entity parent without annotating it.
// Ref: Phase 2 slice "fold gavel todos into the todo entity", reported to the caller 2026-12-11.
func plainSubCommand[T any, R any](parent *cobra.Command, name string, opts T, fn func(T) (R, error)) *cobra.Command {
	detached := &cobra.Command{}
	cmd := clicky.AddNamedCommand(name, detached, opts, fn)
	detached.RemoveCommand(cmd)
	parent.AddCommand(cmd)
	return cmd
}
