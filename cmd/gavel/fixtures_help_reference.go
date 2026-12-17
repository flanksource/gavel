package main

import (
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/fixtures"
)

const fixtureQueryHelpExample = `kind: Fixture
steps:
  - id: ready
    kind: query
    connection: {type: sqlite, url: "file::memory:"}
    query: SELECT 1 AS n WHERE 1 = {{.params.expected}}
    params: {expected: 1}
    cel: rowCount == 1 && row.n == 1`

const fixtureQuerySchemaCommand = `gavel fixtures --schema | jq '.document.properties.steps.items.oneOf[] | select(.properties.kind.const == "query")'`

func fixturesTypedHelp() api.Text {
	return clicky.Text(`
TYPED FIXTURES`, "font-bold text-cyan-400").NewLine().
		Append(`  YAML and JSON files declare kind: Fixture and a nonempty steps list. Gavel
  runs those steps in author order. Each step selects its kind with kind:.
  A step declaring exec: can omit kind: exec. An eval: expression implies kind: eval.`).NewLine().
		Append("  Registered kinds").NewLine().
		Append("    "+strings.Join(fixtures.DefaultKinds.Names(), ", ")).NewLine().
		Append("  Common step fields include id, if, cel, wait, retry, timeout, and export.").NewLine().
		Append("  A top-level params: JSON Schema collects input for the fixture.").NewLine().
		Append("  Use gavel fixtures outline <file> to inspect the parsed steps and kinds.").NewLine().NewLine().
		Append("FIXTURE SCHEMA", "font-bold text-cyan-400").NewLine().
		Append(`  --schema prints the JSON schema bundle without a fixture path and exits.
  Extract .document for a YAML/JSON fixture, .frontmatter for a Markdown YAML
  header, or .fences.<kind>.schema for a supported Markdown fence.
  Each registered step kind has a branch in .document.properties.steps.items.oneOf.`).NewLine().
		Append("    gavel fixtures --schema | jq '.document' > fixture-document.schema.json", "text-green-400").NewLine().
		Append("    "+fixtureQuerySchemaCommand, "text-green-400").NewLine().NewLine().
		Append("MONITORS", "font-bold text-cyan-400").NewLine().
		Append(`  Add a monitors list to a fixture or step. Each entry is an exec, query
  or eval step with an id. wait.until gates admission, cel guards the workload
  and finishWhen stops it successfully. Use continueOnError for diagnostics.
  Read monitors.db.row and monitors.db.samples in CEL.

  monitors:
    - id: db
      kind: query
      connection: lab
      query: {$file: pressure.sql}
      interval: 5s
      wait: {until: row.cpu < 60, interval: 15s, attempts: 4}
      cel: row.cpu < 60`).NewLine().NewLine().
		Append("EVAL STEPS", "font-bold text-cyan-400").NewLine().
		Append(`  Use eval: for CEL or CEL Script and kind: eval with value: for typed data.
  Read files relative to the fixture with {$file: path, format: text|json|yaml}.
  Text is the default. Paths can contain templates such as {{.params.name}}.
  A list of objects also exposes rows, rowCount and truncated. records.threshold
  controls recording (0 always, -1 never). Use records.kind to share a table.

  - id: samples
    kind: eval
    value: {$file: samples.json, format: json}
  - id: summary
    eval: samples.value.map(r, r.ms).stats()
    cel: value.p95 < 100`).NewLine().NewLine().
		Append("QUERY STEPS", "font-bold text-cyan-400").NewLine().
		Append(`  Set kind: query in YAML or JSON. The query field accepts text, an inline
  commons-db profile, or {profile: <name>, params: {...}} for a stored profile.
  Use connection: for a name, connection:// reference or inline connection.
  A provider that needs a connection can use the fixture's single default.
  The provider binds step params at {{.params.<name>}} or $(.params.<name>).
  Step params override values on a stored profile reference.

  A nonempty columns list replaces the profile's columns. filters replaces
  filter settings by declared column name. A filter.<column> param selects
  against the provider. Use filter.field (or filters.<column>.field) to bind a
  computed column to its backend field.

  Assert on rowCount, rows, row (the first row when present), columns and
  truncated. findings can produce lint violations from rows. At the
  records.threshold (default 100), Gavel records the rows and exposes a
  records reference and lazy rows. Use 0 to always record and -1 to keep rows.
  Set records.kind to share a table across steps or foreach iterations. Filter
  that table by stream_id using each step or iteration's records.stream.

  A Markdown row with a nonempty Query cell runs the same kind. Add an optional
  Connection cell, Findings CEL expression and CEL assertion.`).NewLine().NewLine().
		Append("    "+strings.ReplaceAll(fixtureQueryHelpExample, "\n", "\n    "), "text-green-400").NewLine()
}
