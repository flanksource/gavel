//go:build ignore

// gen_schema.go writes change-report.schema.json: go generate ./changereport.
package main

import (
	"fmt"
	"os"

	"github.com/flanksource/gavel/changereport"
)

func main() {
	schema, err := changereport.GenerateSchema()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile("change-report.schema.json", schema, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
