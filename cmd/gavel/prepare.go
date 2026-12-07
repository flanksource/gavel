package main

import (
	"io"

	"github.com/flanksource/gavel/prepare"
)

func preparationSession() *prepare.Session {
	return prepare.NewSession(func(step prepare.Step, run func(io.Writer) error) error {
		return reportStep("prepare", step.Name, step.Command, run)
	})
}
