package main

import (
	"context"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/procfile"
)

type ProcListOptions struct {
	Procfile string `json:"procfile,omitempty" flag:"procfile" help:"Path to the Procfile (default: nearest Procfile up to the git root)"`
}

func (ProcListOptions) Help() api.Textable {
	return clicky.Text(`List the processes defined in the Procfile and their commands, annotated
with each process's current status.`)
}

func init() {
	clicky.AddNamedCommandWithContext("list", procCmd, ProcListOptions{}, runProcList)
}

func runProcList(ctx context.Context, opts ProcListOptions) (any, error) {
	workDir, err := getWorkingDir(ctx)
	if err != nil {
		return nil, err
	}
	return procfile.List(workDir, opts.Procfile)
}
