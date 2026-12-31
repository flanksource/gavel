// Package query implements the `kind: query` fixture step: it runs a
// commons-db query profile against a resolved connection, exposes the rows as
// step outputs and maps them to findings — gavel lint violations — that fail
// (error) or warn (warning, info) the step.
//
// The SQL provider binds every `{{.params.<name>}}` / `$(.params.<name>)`
// reference as a driver argument. A single SELECT is read as a page; anything
// else — EXEC, DML, several statements, a GO-separated script (inline, or an
// inline profile's `queryFile` relative to the fixture) — runs as a SQL
// program, batch by batch on one session, reported under `batches`.
package query

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/formatters"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	cdbmodels "github.com/flanksource/commons-db/models"
	cdbquery "github.com/flanksource/commons-db/query"
	"github.com/flanksource/commons-db/query/datasources"
	_ "github.com/flanksource/commons-db/query/providers"
	cdbexec "github.com/flanksource/commons-db/query/providers/exec"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/findings"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/models"
)

//go:embed schema.json
var baseSchema []byte

// schema is the step's config schema: schema.json with commons-db's profile
// column and filter definitions spliced in (stepSchema).
var schema = mustStepSchema()

// gavel trusts its fixtures and the stored profiles they read, so it opts in
// to the exec provider; -P query.exec.enabled=false opts back out.
func init() {
	cdbexec.Enable()
	fixtures.RegisterKind(Kind{})
}

// Kind is the `query` fixture step kind.
type Kind struct{}

var (
	_ fixtures.OutputReporter = Kind{}
	_ fixtures.OutputRestorer = Kind{}
)

func (Kind) Name() string { return "query" }

func (Kind) Icon() string { return "database" }

func (Kind) Schema() json.RawMessage { return schema }

// RawConfigKeys leaves the query text to the SQL provider, which binds its
// params references, and the findings and transform to Execute, which
// evaluates them per row.
func (Kind) RawConfigKeys() []string { return []string{"query", "findings", "transform"} }

// Config is a query step's kind-specific config.
type Config struct {
	Connection any             `json:"connection,omitempty"`
	Database   string          `json:"database,omitempty"`
	Query      json.RawMessage `json:"query"`
	Params     map[string]any  `json:"params,omitempty"`
	Findings   json.RawMessage `json:"findings,omitempty"`
	// Transform is CEL evaluated once per row (`row`), whose results replace
	// the step's outputs as its rows (applyTransform); `write(path, content)`
	// is bound in it.
	Transform string `json:"transform,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	// Columns replaces the profile's declared columns, as an importing
	// profile's do: their order, labels, types, formats and filters.
	Columns []cdbquery.ColumnDef `json:"columns,omitempty"`
	// Filters binds how each named column is filtered at the backend — the
	// field a filter.<column> param selects, and its control — onto the
	// profile's declared columns (after Columns).
	Filters map[string]cdbquery.ColumnFilterDef `json:"filters,omitempty"`
	// Records sets the threshold and optional shared kind for recorded rows.
	Records *stepRecords `json:"records,omitempty"`
	// AutoDiagnose is how long a statement runs before its server session is
	// sampled for CPU, IO, waits and blocking — an OpenSearch search for its
	// task, cluster health, node pressure and progress; nil is
	// defaultAutoDiagnose, 0 off, -1 from the start.
	AutoDiagnose *autoDiagnose `json:"autoDiagnose,omitempty"`
}

// defaultAutoDiagnose is when an unset autoDiagnose starts sampling.
const defaultAutoDiagnose = 10 * time.Second

// autoDiagnose is a duration string ("10s", "0s"), or -1 (number or string)
// for sampling from the start, which commons-db reads as a negative delay.
type autoDiagnose time.Duration

func (a *autoDiagnose) UnmarshalJSON(b []byte) error {
	text := strings.Trim(string(b), `"`)
	if text == "-1" {
		*a = autoDiagnose(-1)
		return nil
	}
	parsed, err := time.ParseDuration(text)
	if err != nil {
		return fmt.Errorf(`autoDiagnose must be a duration such as "10s", "0s" to turn it off, or -1 to sample from the start: %w`, err)
	}
	if parsed < 0 {
		return fmt.Errorf("autoDiagnose %s is negative: use -1 to sample from the start", text)
	}
	*a = autoDiagnose(parsed)
	return nil
}

// databaseOption is the SQL provider option that switches the connection to
// another database on the same server (commons-db SQLConnection.UseDatabase).
const databaseOption = "database"

// run is the Handle Observe re-runs.
type run struct {
	profile  cdbquery.Profile
	params   map[string]any
	resolved *dbconn.Resolved
	findings *findingsSpec
	// target is where a SQL connection points; zero for a non-SQL connection.
	target connection.SQLTarget
	// autoDiagnose is when the server session starts being sampled; 0 never.
	autoDiagnose time.Duration
	// threshold is how many rows a result reaches before it is recorded into
	// the fixture's record store; records.NeverRecord keeps every one as rows.
	threshold  int
	recordKind string
	// limit is the step's `limit:`, the most rows it reads, held or recorded.
	limit int
	// transform is the step's `transform:`; empty keeps the query's outputs.
	transform string
	live      *liveQuery
}

// Execute records the query on the step as it runs — the record under
// QueryMetadataKey, the server's messages as stdout/stderr, the query as the
// command — so a run that fails keeps the same detail one that passes does.
func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	r, err := prepare(ctx, step)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("query step %s: %w", stepName(step), err)
	}
	command := r.profile.Query
	if r.profile.QueryFile != "" {
		command = r.profile.QueryFile
	}
	step.SetCommand(command, "")
	live := r.startLive(step)
	r.live = live
	diagnostics := cdbquery.NewDiagnostics(cdbquery.DiagnosticOptions{Provider: r.profile.Provider.Type, Walk: true, OnRequest: live.issued,
		AutoDiagnose: r.autoDiagnose, OnSession: live.session, OnSample: live.sample, OnSampleError: live.sampleError})
	outputs, violations, response, err := r.execute(cdbquery.WithDiagnosticSink(cdbquery.WithBatchObserver(r.resolved.Context, live.batch), diagnostics), step)
	record, finalErr := live.final(diagnostics)
	result := findings.Apply(fixtures.FixtureResult{Name: stepName(step), Type: "query", Status: task.StatusPASS}, violations)
	result.Metadata = map[string]any{}
	if response != nil && !response.Recorded {
		result.Metadata[fixtures.ViewMetadataKey] = formatters.NewClickyDocument(responseView(r.profile, response))
	}
	if err = errors.Join(err, finalErr); err != nil {
		return fixtures.StepOutcome{Result: result, Outputs: outputs}, fmt.Errorf("query step %s: %w", stepName(step), err)
	}
	if session, ok := record["session"]; ok {
		if outputs["session"], err = fixtures.PlainValue(session); err != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("query step %s: %w", stepName(step), err)
		}
	}
	if step.Test.Step == nil && step.Test.Expected.CEL != "" && result.Status != task.StatusFAIL {
		result = applyRowCEL(result, step, outputs)
	}
	return fixtures.StepOutcome{Result: result, Outputs: outputs, Handle: r}, nil
}

// ReportOutputs keeps a recorded step's lazy `.rows` out of its report: the
// report carries the ref under records, which the UI pages the store by, and
// rowCount and columns. CEL and templates still read `.rows`. A rows-mode
// step reports its rows and no records.
func (Kind) ReportOutputs(outputs map[string]any) map[string]any {
	return fixtures.ReportRecordOutputs(outputs)
}

// stepRef is how a step is named to an expression: its id, else its name.
func stepRef(step *fixtures.StepContext) string {
	if step.Spec.ID != "" {
		return step.Spec.ID
	}
	return stepName(step)
}

// Observe re-runs the query, so `wait.until` polls the state it reads. A poll
// does not stream its batches: Execute's run already did, and a wait polling
// every interval would repeat the same lines for as long as it waits.
func (Kind) Observe(ctx context.Context, step *fixtures.StepContext, handle any) (map[string]any, error) {
	r, ok := handle.(*run)
	if !ok {
		return nil, fmt.Errorf("query: Observe got a %T handle, want the one Execute returned", handle)
	}
	observe, cancel := context.WithCancel(r.resolved.Context)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	outputs, _, _, err := r.execute(r.resolved.Context.Wrap(observe), step)
	return outputs, err
}

// DataSources makes the data source plugins on this host providers, the first
// time a query step runs; nil when there are none to use.
var DataSources func() error

func prepare(ctx context.Context, step *fixtures.StepContext) (*run, error) {
	if DataSources != nil {
		if err := DataSources(); err != nil {
			return nil, err
		}
	}
	cfg, err := loadConfig(step)
	if err != nil {
		return nil, err
	}
	spec, err := parseFindings(cfg.Findings)
	if err != nil {
		return nil, err
	}
	profile, params, err := buildProfile(ctx, step, cfg)
	if err != nil {
		return nil, err
	}
	resolved, err := resolveConnection(ctx, step, cfg, profile)
	if err != nil {
		return nil, err
	}
	if cfg.Database != "" {
		if profile.Provider.Options == nil {
			profile.Provider.Options = map[string]any{}
		}
		profile.Provider.Options[databaseOption] = cfg.Database
	}
	if err := UseConnection(&profile, resolved); err != nil {
		return nil, err
	}
	if step.Spec.Connections != nil && profile.Provider.Type != "exec" {
		return nil, fmt.Errorf("connections: a %s query runs no command to give them to: name the one it reads as connection", profile.Provider.Type)
	}
	target, err := sqlTarget(resolved.Connection, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("connection %q: %w", resolved.Connection.Name, err)
	}
	autoDiagnose := defaultAutoDiagnose
	if cfg.AutoDiagnose != nil {
		autoDiagnose = time.Duration(*cfg.AutoDiagnose)
	}
	var stepThreshold *int
	var recordKind string
	if cfg.Records != nil {
		stepThreshold = cfg.Records.Threshold
		recordKind = cfg.Records.Kind
	}
	threshold, err := records.Threshold(stepThreshold, step.Test.Records.Threshold)
	if err != nil {
		return nil, err
	}
	return &run{profile: profile, params: params, resolved: resolved, findings: spec, target: target, autoDiagnose: autoDiagnose,
		threshold: threshold, recordKind: recordKind, limit: cfg.Limit, transform: cfg.Transform}, nil
}

// resolveConnection is the step's connection, else the profile's
// provider.connection. A step connection that is an empty string (an optional
// connection param left empty) names none. With neither it is the one declared
// connection of a type the profile's provider reads; a profile that can do
// without one (runsConnectionless) then runs on the fixture connections'
// context alone.
func resolveConnection(ctx context.Context, step *fixtures.StepContext, cfg Config, profile cdbquery.Profile) (*dbconn.Resolved, error) {
	conns, err := dbconn.StepConnections(ctx, step, dbconn.Options{})
	if err != nil {
		return nil, err
	}
	switch {
	case cfg.Connection != nil && cfg.Connection != "":
		return conns.Resolve(cfg.Connection)
	case profile.Provider.Connection != "":
		return conns.Resolve(profile.Provider.Connection)
	}
	types, plugged, err := datasources.ConnectionTypes(ctx, profile.Provider.Type)
	if err != nil {
		return nil, err
	}
	if !plugged {
		types = connectionTypes(profile)
	}
	if len(types) == 0 {
		return conns.Unbound(), nil
	}
	resolved, err := conns.SingleDefault(types...)
	if errors.Is(err, dbconn.ErrNoDefault) && runsConnectionless(profile) {
		return conns.Unbound(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("no connection on the step (or a Connection column) or provider.connection on the profile: %w", err)
	}
	return resolved, nil
}

// sqlTarget is the host, port, user and database a SQL connection opens —
// database being the step's `database:` when it switches to another one.
func sqlTarget(c *cdbmodels.Connection, database string) (connection.SQLTarget, error) {
	if c == nil {
		return connection.SQLTarget{}, nil
	}
	if _, ok := providerForConnection[c.Type]; !ok {
		return connection.SQLTarget{}, nil
	}
	var sql connection.SQLConnection
	if err := sql.FromModel(*c); err != nil {
		return connection.SQLTarget{}, err
	}
	target, err := sql.Target()
	if database != "" {
		target.Database = database
	}
	return target, err
}

// loadConfig is a YAML step's config, or a markdown row's: its Query column,
// a Connection column (else the fixture's default connection) and a Findings
// column, which is the CEL form.
func loadConfig(step *fixtures.StepContext) (Config, error) {
	if step.Test.Step != nil {
		cfg, err := fixtures.KindConfig[Config](step)
		if err == nil && len(cfg.Query) == 0 {
			err = errors.New("query is required")
		}
		return cfg, err
	}
	query, err := json.Marshal(step.Test.Query)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{Query: query, Connection: step.Test.Expected.Properties["connection"]}
	if findings, ok := step.Test.Expected.Properties["findings"]; ok {
		if cfg.Findings, err = json.Marshal(findings); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

// execute runs the profile and builds the step outputs, findings included,
// returning the response it read.
//
// A result reaching the step's threshold is recorded into the fixture's
// record store through commons-db's row sink, page by page, replacing what
// this run recorded for the step before: its outputs are then the ref and a
// lazy `.rows` over the store (recordedOutputs), and no row stays in memory.
// A smaller one stays rows, and opens no store.
func (r *run) execute(ctx dbcontext.Context, step *fixtures.StepContext) (map[string]any, []models.Violation, *cdbquery.Result, error) {
	execProvider := r.profile.Provider.Type == "exec"
	if execProvider {
		env, secrets := step.CommandConnections()
		ctx = cdbexec.WithEnvironment(cdbexec.WithStderr(ctx, step.Stderr()), cdbexec.Environment{Vars: env, Sensitive: secrets})
	}
	var sink *storeSink
	if r.threshold != records.NeverRecord {
		var err error
		perAttempt := execProvider && r.profile.Provider.Options["format"] == "ndjson"
		if sink, err = newStoreSink(step, r.recordKind, perAttempt); err != nil {
			return nil, nil, nil, err
		}
		ctx = cdbquery.WithRowSink(ctx, sink, cdbquery.RowSinkOptions{Threshold: r.threshold, Limit: r.limit})
	}
	result, err := cdbquery.Execute(ctx, r.profile, r.params)
	if err != nil {
		if result == nil || !result.Recorded {
			return nil, nil, nil, err
		}
		outputs, outputErr := r.recordedOutputs(sink, result)
		var transformErr error
		if outputErr == nil && r.transform != "" {
			if r.live != nil {
				r.live.sourceRecords(outputs, result.Recorded)
			}
			outputs, transformErr = applyTransform(step, r.transform, outputs)
		}
		return outputs, nil, result, errors.Join(err, outputErr, transformErr)
	}
	var outputs map[string]any
	if result.Recorded {
		outputs, err = r.recordedOutputs(sink, result)
	} else {
		outputs, err = r.outputs(result)
		if err == nil {
			outputs["records"] = records.Absent{Step: stepRef(step), RowCount: len(result.Rows), Threshold: r.threshold}
		}
	}
	if err != nil {
		return nil, nil, nil, err
	}
	if result.Metrics != nil {
		if outputs["metrics"], err = fixtures.PlainValue(result.Metrics); err != nil {
			return nil, nil, result, err
		}
	}
	if r.transform != "" {
		if r.live != nil {
			r.live.sourceRecords(outputs, result.Recorded)
		}
		if outputs, err = applyTransform(step, r.transform, outputs); err != nil {
			return nil, nil, result, err
		}
	}
	violations, err := r.addFindings(step, outputs, result.Warnings)
	if err != nil {
		return nil, nil, nil, err
	}
	return outputs, violations, result, nil
}

// responseView is the query's response through commons-db's own clicky table
// (Result.Table over the profile's declared columns), the same rendering the
// CLI and a profile's /api/v1/profile/<key> give. A SQL program shows every
// result set of every batch, under the batch it came from; its server
// messages are the step's stdout and stderr (liveQuery.batch), not the response.
func responseView(profile cdbquery.Profile, result *cdbquery.Result) api.Textable {
	if len(result.Batches) == 0 {
		return result.Table(profile.Columns)
	}
	view := api.Text{}
	for _, batch := range result.Batches {
		heading := fmt.Sprintf("batch %d (lines %d-%d)", batch.Index, batch.StartLine, batch.EndLine)
		if batch.Run > 1 {
			heading += fmt.Sprintf(" run %d", batch.Run)
		}
		if batch.RowsAffected != nil {
			heading += fmt.Sprintf(" · %d row(s) affected", *batch.RowsAffected)
		}
		body := api.Text{}
		for _, set := range batch.ResultSets {
			body = body.Add((&cdbquery.Result{Profile: result.Profile, Rows: set}).Table(nil)).NewLine()
		}
		view = view.Add(api.Collapsed{Label: heading, Content: body}).NewLine()
	}
	return view
}

// outputs are a rows-mode step's CEL/template variables built from the result.
func (r *run) outputs(result *cdbquery.Result) (map[string]any, error) {
	rows, err := fixtures.PlainValue(result.Rows)
	if err != nil {
		return nil, err
	}
	list, _ := rows.([]any)
	if list == nil {
		list = []any{}
	}
	sets, err := resultSetsOf(list, result.Batches)
	if err != nil {
		return nil, err
	}
	outputs := map[string]any{
		"rows": list, "rowCount": len(list), "columns": columnsOf(r.profile, result.Rows),
		"resultSets": sets,
		"truncated":  result.Truncated,
		"connection": r.connectionOutput(),
	}
	if len(list) > 0 {
		outputs["row"] = list[0]
	}
	return outputs, addBatches(outputs, result.Batches)
}

// addFindings evaluates the step's findings over its outputs and records them
// there. What the provider warned of is a warning finding too, or rows it left
// out would go unseen.
func (r *run) addFindings(step *fixtures.StepContext, outputs map[string]any, warnings []cdbquery.Warning) ([]models.Violation, error) {
	violations, err := r.findings.evaluate(step, outputs)
	if err != nil {
		return nil, err
	}
	for _, warning := range warnings {
		violations = append(violations, models.Violation{Message: &warning.Message, Source: warning.Source,
			Rule: &models.Rule{Method: r.profile.Provider.Type}, Severity: models.SeverityWarning})
	}
	return violations, findings.Record(outputs, violations)
}

// connectionOutput names the connection and where it points — host, port,
// user and the database queried — never its secrets. A run with no connection
// has an empty one.
func (r *run) connectionOutput() map[string]any {
	if r.resolved.Connection == nil {
		return map[string]any{}
	}
	out := map[string]any{"name": r.resolved.Connection.Name, "type": r.resolved.Connection.Type}
	for key, value := range map[string]string{"host": r.target.Host, "port": r.target.Port, "user": r.target.User, databaseOption: r.target.Database} {
		if value != "" {
			out[key] = value
		}
	}
	return out
}

// resultSetsOf is every result set the query returned, in the order the server
// sent them across batches and runs. A SELECT read as a page has no batches:
// its rows are its one result set. A program's rows are its last set.
func resultSetsOf(rows []any, batches []cdbquery.BatchResult) ([]any, error) {
	if len(batches) == 0 {
		return []any{rows}, nil
	}
	sets := []any{}
	for _, batch := range batches {
		for _, set := range batch.ResultSets {
			plain, err := fixtures.PlainValue(set)
			if err != nil {
				return nil, err
			}
			if plain == nil {
				plain = []any{}
			}
			sets = append(sets, plain)
		}
	}
	return sets, nil
}

// addBatches exposes a SQL program's per-batch results as `batches`, and the
// rows its batches report changing as `rowsAffected`. A SELECT read as a page
// has no batches and gets neither.
func addBatches(outputs map[string]any, batches []cdbquery.BatchResult) error {
	if len(batches) == 0 {
		return nil
	}
	plain, err := fixtures.PlainValue(batches)
	if err != nil {
		return err
	}
	outputs["batches"] = plain
	var affected int64
	for _, batch := range batches {
		if batch.RowsAffected != nil {
			affected += *batch.RowsAffected
		}
	}
	outputs["rowsAffected"] = affected
	return nil
}

// columnsOf is the profile's declared column order, else the first row's
// keys sorted (a provider row carries no order of its own).
func columnsOf(profile cdbquery.Profile, rows []cdbquery.Row) []any {
	columns := []any{}
	for _, column := range profile.Columns {
		columns = append(columns, column.Name)
	}
	if len(columns) > 0 || len(rows) == 0 {
		return columns
	}
	keys := make([]string, 0, len(rows[0]))
	for key := range rows[0] {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		columns = append(columns, key)
	}
	return columns
}

// applyRowCEL evaluates a markdown row's CEL Validation over the outputs.
func applyRowCEL(result fixtures.FixtureResult, step *fixtures.StepContext, outputs map[string]any) fixtures.FixtureResult {
	expression := step.Test.Expected.CEL
	result.CELExpression = expression
	ok, err := evalBool(expression, step.CELVars(outputs))
	switch {
	case err != nil:
		return result.Errorf(err, "evaluate cel %s", expression)
	case !ok:
		return result.Failf("%s is false", expression)
	}
	result.CELResult = true
	return result
}

func stepName(step *fixtures.StepContext) string {
	for _, name := range []string{step.Spec.Name, step.Spec.ID, step.Test.Name} {
		if name != "" {
			return name
		}
	}
	return "query"
}
