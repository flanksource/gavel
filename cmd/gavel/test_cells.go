package main

import (
	"context"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/gavel/workspace"
)

type testCellsOptions struct{}

func (testCellsOptions) Help() api.Textable {
	return clicky.Text(`List the cells of test.matrix, test.partitions and test.shards in .gavel.yaml.

Each name is one share of the suite that "gavel test --cell <name>" runs by
itself, so a CI matrix can give every cell a job:

  gavel test cells --format json`)
}

// testCell is one row of `gavel test cells`.
type testCell struct {
	Name string            `json:"name"`
	Env  map[string]string `json:"env,omitempty"`
}

func runTestCells(ctx context.Context, _ testCellsOptions) (any, error) {
	dirs, err := workspace.From(ctx)
	if err != nil {
		return nil, err
	}
	config, err := verify.LoadGavelConfig(dirs.Invocation)
	if err != nil {
		return nil, err
	}
	cells, err := config.Test.Cells()
	if err != nil {
		return nil, err
	}
	rows := make([]testCell, 0, len(cells))
	for _, cell := range cells {
		rows = append(rows, testCell{Name: cell.Name, Env: cell.Env()})
	}
	return rows, nil
}

func init() {
	cmd := clicky.AddNamedCommandWithContext("cells", testCmd, testCellsOptions{}, runTestCells)
	cmd.Short = "List the test cells .gavel.yaml configures"
	cmd.Example = "  gavel test cells\n  gavel test cells --format json"
}
