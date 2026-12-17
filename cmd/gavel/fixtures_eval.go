package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func init() { fixturesCmd.AddCommand(newFixturesEvalCmd()) }

func newFixturesEvalCmd() *cobra.Command {
	var file, data string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "eval [expression]",
		Short: "Evaluate fixture CEL or CEL Script without running a fixture",
		Long: `Evaluate the same typed value as a fixture $cel field. Supply one quoted
expression or --file PATH. Use - for stdin on either --data or --file.
The keys of the input object become variables such as rows, stdout or params.
Provide earlier step outputs explicitly. No fixture or shell environment is loaded.
A false result succeeds. Invalid expressions and invalid inputs fail.

CEL syntax
  rows.filter(r, r.ok).map(r, r.ms).stats()
  rows.groupBy(r, r.name)    rows.one()    values.percentile(95)
  stdout.JSON()    YAML(stdout)    xpath('//@id', xml)    has_ansi(stdout)

CEL Script supports let, assignment, if/else, for, break, continue and return.
  let total = 0
  for row in rows {
    total += row.ms
  }
  return total

Upstream
  https://github.com/flanksource/gomplate/blob/v4.0.13/docs/content/cel-script.md
  https://github.com/flanksource/gomplate/blob/v4.0.13/docs/content/cel-collections.md
  https://github.com/google/cel-spec/blob/master/doc/langdef.md`,
		Example: `  gavel fixtures eval '[3, 7, 9].stats()' --json
  gavel fixtures eval 'rows.map(r, r.ms).sum()' --data samples.yaml
  gavel fixtures eval --file summary.cel --data - --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (len(args) == 1) == (file != "") {
				return errors.New("provide one CEL expression or --file")
			}
			if file == "-" && data == "-" {
				return errors.New("--file and --data cannot both read stdin")
			}
			expr := strings.Join(args, "")
			if file != "" {
				raw, err := readEvalInput(cmd, file)
				if err != nil {
					return err
				}
				expr = string(raw)
			}
			if strings.TrimSpace(expr) == "" {
				return errors.New("empty CEL expression")
			}
			vars, err := evalData(cmd, data)
			if err != nil {
				return err
			}
			value, err := fixtures.EvalCELValue(expr, vars)
			if err != nil {
				return err
			}
			if s, ok := value.(string); ok && !asJSON {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), s)
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(value)
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "Read CEL or CEL Script from a file or - for stdin")
	cmd.Flags().StringVarP(&data, "data", "d", "", "Read variables from a JSON or YAML object file or - for stdin")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit JSON for all results, including strings")
	return cmd
}

func readEvalInput(cmd *cobra.Command, path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(cmd.InOrStdin())
	}
	return os.ReadFile(path)
}

func evalData(cmd *cobra.Command, path string) (map[string]any, error) {
	if path == "" {
		return map[string]any{}, nil
	}
	raw, err := readEvalInput(cmd, path)
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	var vars map[string]any
	if err := decoder.Decode(&vars); err != nil {
		return nil, fmt.Errorf("--data %s: expected a JSON or YAML object: %w", path, err)
	}
	if vars == nil {
		return nil, fmt.Errorf("--data %s: expected an object, got null", path)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("--data %s: expected a single document", path)
	}
	return vars, nil
}
