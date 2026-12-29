package types

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/findings"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/processruntime"
	ghodss "github.com/ghodss/yaml"
)

// The kinds this package owns: every markdown fence/row lowers to one of them,
// and a YAML/JSON step selects one with `kind:`.
func init() {
	fixtures.RegisterKind(execKind{})
	fixtures.RegisterKind(runnerKind{name: fixtures.RunnerKindTest, icon: "beaker", run: RunTestStep})
	fixtures.RegisterKind(runnerKind{name: fixtures.RunnerKindLint, icon: "list-checks", run: RunLintStep})
	fixtures.RegisterKind(NewAIKind(RunAIStep))
}

// execKind runs a command: a markdown fence or row as parsed, or a YAML/JSON
// step whose config names a script or an executable.
type execKind struct{}

func (execKind) Name() string { return "exec" }

func (execKind) Icon() string { return "terminal" }

func (execKind) Schema() json.RawMessage { return execSchema }

// RawConfigKeys keeps goProfiles args unrendered: their `{{.path}}` is the
// profile destination, known only once the command is about to run. findings is
// evaluated over the command's outputs.
func (execKind) RawConfigKeys() []string { return []string{"goProfiles", "findings"} }

func (k execKind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	return k.run(ctx, step)
}

func (execKind) ReportOutputs(outputs map[string]any) map[string]any {
	return fixtures.ReportRecordOutputs(outputs)
}

func (execKind) RestoreOutputs(step *fixtures.StepContext, outputs map[string]any) (map[string]any, error) {
	return fixtures.RestoreRecordOutputs(step, outputs)
}

// execCleanup runs the step's cleanup script at teardown with the step's env
// and cwd, and connections of its own; a non-zero exit is the teardown's error, naming its output.
func execCleanup(step *fixtures.StepContext, cfg execStepConfig) func(context.Context) error {
	return func(ctx context.Context) error {
		test, err := execStepConfig{Script: cfg.Cleanup, Env: cfg.Env, CWD: cfg.CWD}.apply(step.Test)
		if err != nil {
			return fmt.Errorf("exec step %q cleanup: %w", step.Spec.ID, err)
		}
		opts, release, err := step.Reconnected(ctx)
		if err != nil {
			return fmt.Errorf("exec step %q cleanup: %w", step.Spec.ID, err)
		}
		result := (&ExecFixture{}).Run(ctx, test, opts)
		if err := release(ctx); err != nil {
			return fmt.Errorf("exec step %q cleanup: release connections: %w", step.Spec.ID, err)
		}
		if result.Status != task.StatusPASS {
			return fmt.Errorf("exec step %q cleanup exited %d: %s\n%s%s", step.Spec.ID, result.ExitCode, result.Error, result.Stdout, result.Stderr)
		}
		return nil
	}
}

// Observe re-runs the command, so `wait.until` polls over fresh
// stdout/stderr/exitCode. A non-zero exit is an observation; a command that
// could not be launched is an observation error.
func (k execKind) Observe(ctx context.Context, step *fixtures.StepContext, _ any) (map[string]any, error) {
	outcome, err := k.run(ctx, step)
	if err != nil {
		return nil, err
	}
	if outcome.Result.Status == task.StatusERR {
		return outcome.Outputs, fmt.Errorf("%s", outcome.Result.Error)
	}
	return outcome.Outputs, nil
}

func (execKind) run(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	test := step.Test
	var cfg execStepConfig
	if test.Step != nil {
		var err error
		cfg, err = fixtures.KindConfig[execStepConfig](step)
		if err != nil {
			return fixtures.StepOutcome{}, err
		}
		if test, err = cfg.apply(test); err != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("exec step %q: %w", step.Spec.ID, err)
		}
		if cfg.Findings != "" && step.Spec.Wait != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("exec step %q: findings cannot be combined with wait, which judges a later run: use retry", step.Spec.ID)
		}
	}
	opts := step.Opts
	if test.DeclaredTimeout() != nil {
		// runKind enforces the declared timeout on ctx; the configured one
		// (test.testTimeout) only limits a command that declares none.
		opts.ProcessRuntime = opts.ProcessRuntime.Merge(processruntime.Options{Timeout: new("")})
	}
	var outcome fixtures.StepOutcome
	if cfg.Records != nil {
		var err error
		outcome, err = runRecordedExec(ctx, step, test, opts, cfg)
		if err != nil {
			return outcome, err
		}
	} else {
		result := (&ExecFixture{Stdout: step.Stdout(), Stderr: step.Stderr()}).Run(ctx, test, opts)
		outcome = fixtures.StepOutcome{Result: result, Outputs: execOutputs(result)}
	}
	if cfg.Findings != "" {
		outcome.Result = applyFindings(step, cfg.Findings, outcome)
	}
	if cfg.Cleanup != "" {
		outcome.Cleanup, outcome.Reconnects = execCleanup(step, cfg), true
	}
	return outcome, nil
}

// applyFindings evaluates the step's `findings:` once its command ran, whatever
// its exit code. They explain a failed command, and never turn it into a pass.
func applyFindings(step *fixtures.StepContext, expression string, outcome fixtures.StepOutcome) fixtures.FixtureResult {
	result := outcome.Result
	if result.Status == task.StatusERR {
		return result
	}
	elements, err := findings.Evaluate(step, expression, outcome.Outputs)
	if err == nil {
		var violations []models.Violation
		violations, err = findings.Violations(elements, findings.Options{Source: "exec", Rule: step.Spec.ID, WorkDir: step.WorkDir})
		if err == nil {
			err = findings.Record(outcome.Outputs, violations)
			result = findings.Apply(result, violations)
		}
	}
	switch {
	case err != nil && result.Status == task.StatusFAIL:
		result.Error += "; " + err.Error()
	case err != nil:
		return result.Errorf(err, "exec step %q", step.Spec.ID)
	}
	return result
}

// execStepConfig is a YAML/JSON exec step. `script` runs under bash -c (or
// the named `exec`); otherwise `exec` + `args` run directly. exitCode, stdout
// and stderr are the same expectations a markdown fence declares; exitCode
// defaults to 0.
type execStepConfig struct {
	Script   string              `json:"script,omitempty"`
	Cleanup  string              `json:"cleanup,omitempty"`
	Exec     string              `json:"exec,omitempty"`
	Args     []string            `json:"args,omitempty"`
	Env      map[string]any      `json:"env,omitempty"`
	CWD      string              `json:"cwd,omitempty"`
	Terminal string              `json:"terminal,omitempty"`
	Input    []fixtures.PTYInput `json:"input,omitempty"`
	Stdin    string              `json:"stdin,omitempty"`
	ExitCode *int                `json:"exitCode,omitempty"`
	Stdout   string              `json:"stdout,omitempty"`
	Stderr   string              `json:"stderr,omitempty"`
	Records  *execRecords        `json:"records,omitempty"`
	// Findings is CEL over the command's outputs that returns a list of violation maps.
	Findings string `json:"findings,omitempty"`

	GoProfiles map[string]fixtures.GoProfileOutput `json:"goProfiles,omitempty"`
}

func (c execStepConfig) apply(test fixtures.FixtureTest) (fixtures.FixtureTest, error) {
	base := fixtures.ExecFixtureBase{Exec: c.Exec, Args: c.Args, Env: c.Env, CWD: c.CWD, Terminal: c.Terminal, Input: c.Input, Stdin: c.Stdin, GoProfiles: c.GoProfiles}
	if len(c.Input) > 0 && c.Terminal != "pty" {
		return test, fmt.Errorf("input needs terminal: pty")
	}
	if c.Stdin != "" && c.Terminal == "pty" {
		return test, fmt.Errorf("stdin cannot be combined with terminal: pty")
	}
	if err := fixtures.ValidatePTYInput(c.Input); err != nil {
		return test, err
	}
	switch {
	case c.Script != "":
		if base.Exec == "" {
			base.Exec = "bash"
		}
		base.Args = append([]string{"-c", c.Script}, c.Args...)
	case c.Exec == "":
		return test, fmt.Errorf("declares neither script nor exec")
	}
	if len(test.LiteralArgs) > 0 && len(c.Args) > 0 {
		base.LiteralArgs = make(map[int]bool, len(test.LiteralArgs))
		for i := range test.LiteralArgs {
			base.LiteralArgs[i+len(base.Args)-len(c.Args)] = true
		}
	}
	test.ExecFixtureBase = base
	test.Expected.ExitCode = c.ExitCode
	test.Expected.Stdout = c.Stdout
	test.Expected.Stderr = c.Stderr
	return test, nil
}

// execOutputs are an exec step's CEL roots and export sources: stdout,
// stderr, exitCode, and json when stdout parses as a JSON document.
func execOutputs(result fixtures.FixtureResult) map[string]any {
	outputs := map[string]any{"stdout": result.Stdout, "stderr": result.Stderr, "exitCode": result.ExitCode}
	trimmed := strings.TrimSpace(result.Stdout)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if parsed, err := fixtures.PlainJSON([]byte(trimmed)); err == nil {
			outputs["json"] = parsed
		}
	}
	return outputs
}

const execTextInputs = `[
        {"type": "string"},
        {"type": "object", "additionalProperties": false, "required": ["$cel"], "properties": {"$cel": {"type": "string"}}},
        {"type": "object", "additionalProperties": false, "required": ["$file"], "properties": {"$file": {"type": "string", "minLength": 1}, "format": {"enum": ["text", "json", "yaml"]}}}
      ]`

var execSchema = json.RawMessage(`{
  "type": "object",
  "description": "Run a command. ` + "`script`" + ` runs under bash -c (or the named exec); otherwise exec + args run directly.",
  "additionalProperties": false,
  "anyOf": [{"required": ["script"]}, {"required": ["exec"]}],
  "properties": {
    "script": {"type": "string", "description": "Shell script run with bash -c (or exec -c)."},
    "cleanup": {"type": "string", "description": "Shell script run with bash -c at fixture teardown, on every exit path once this step ran (passed or failed), with the step's env and cwd. A non-zero exit fails the teardown."},
    "exec": {"type": "string", "description": "Executable to run."},
    "args": {"type": "array", "items": {"oneOf": ` + execTextInputs + `}},
    "env": ` + fixtures.EnvSchemaJSON + `,
    "cwd": {"type": "string"},
    "terminal": {"type": "string", "enum": ["", "pty"], "description": "pty runs the command in a pseudo-terminal, as a person would, for programs that draw or prompt. Its stdout and stderr become one stream, and stdin cannot be set: script what is typed with input."},
    "input": {
      "type": "array",
      "description": "Script a terminal: pty session. Each item waits until expect appears in the output (ANSI stripped, after the previous match), then types send followed by keys.",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["expect"],
        "properties": {
          "expect": {"type": "string"},
          "send": {"type": "string", "description": "Literal text to type."},
          "keys": {"type": "array", "items": {"type": "string", "enum": ["enter", "tab", "space", "esc", "backspace", "up", "down", "right", "left", "ctrl-c", "ctrl-d"]}}
        }
      }
    },
    "stdin": {
      "description": "Text piped to the command's standard input, for script and exec alike; not available with terminal: pty. Large data is fine: it never goes through argv or the environment. Use {$cel: expr} to compute it, which must yield a string, for example {'a': 1}.toJSON()",
      "oneOf": ` + execTextInputs + `
    },
    "exitCode": {"type": "integer", "description": "Expected exit code (default 0)."},
    "stdout": {"type": "string", "description": "Expected stdout, or @file for a golden file."},
    "stderr": {"type": "string", "description": "Expected stderr, or @file for a golden file."},
    "findings": {"type": "string", "minLength": 1, "description": "A CEL expression over the command's outputs (stdout, stderr, exitCode, json) returning a list of violation maps {severity, message, rule, code, locations}. Error findings fail the step; warning and info findings warn it. A command that fails its exit code still fails the step. Not available with wait."},
    "records": {
      "type": "object",
      "description": "Record stdout as NDJSON rows. Stderr keeps its live workflow commands and diagnostics.",
      "additionalProperties": false,
      "required": ["format"],
      "properties": {
        "format": {"const": "ndjson"},
        "kind": {"type": "string", "pattern": "^[A-Za-z][A-Za-z0-9_]{0,62}$"},
        "columns": {"type": "array", "items": {"type": "object", "required": ["name"], "properties": {
          "name": {"type": "string"}, "type": {"type": "string"}, "label": {"type": "string"},
          "width": {"type": "integer"}, "hidden": {"type": "boolean"}
        }}}
      }
    },
    "goProfiles": {
      "type": "object",
      "description": "Named Go pprof outputs the command writes, ingested into the run's goprof trace under --profile. The name (cpu, heap, allocs, mutex, block, goroutine) says which profile it is.",
      "additionalProperties": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "file": {"type": "string", "description": "Relative pprof filename under the step's artifact directory."},
          "directory": {"type": "string", "description": "Relative directory whose emitted files are Go pprof profiles."},
          "args": {"type": "array", "items": {"type": "string"}, "description": "Arguments appended to the command only with --profile; {{.path}} is the absolute destination."},
          "env": {"type": "string", "description": "Variable set to the absolute destination only with --profile."}
        }
      }
    }
  }
}`)

// runnerKind runs the test or lint engine. A markdown fence carries its YAML
// body; a YAML/JSON step's config is the same option set (JSON is YAML).
type runnerKind struct {
	name string
	icon string
	run  func(fixtures.FixtureTest, fixtures.RunOptions) fixtures.FixtureResult
}

func (k runnerKind) Name() string { return k.name }

func (k runnerKind) Icon() string { return k.icon }

func (k runnerKind) Schema() json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"type": "object", "description": "Options of `+"`gavel %s`"+`, as the YAML keys of a `+"`yaml %s`"+` fence; see gavel fixtures --schema for the full option set."}`, k.name, k.name))
}

// runnerConfig is a runner step's options without what its runtime.env reads
// from elsewhere, which its processes get from the step.
func runnerConfig(config string) (string, error) {
	if !strings.Contains(config, "valueFrom") {
		return config, nil
	}
	encoded, err := ghodss.YAMLToJSON([]byte(config))
	if err != nil {
		return "", err
	}
	literal, err := fixtures.WithoutEnvReferences(encoded)
	return string(literal), err
}

func (k runnerKind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	test := step.Test
	if test.RunnerStep == nil {
		test.RunnerStep = &fixtures.RunnerStepSpec{Kind: k.name, Config: string(step.Spec.Config)}
	}
	config, err := runnerConfig(test.RunnerStep.Config)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("%s step %q: %w", k.name, step.Spec.ID, err)
	}
	test.RunnerStep = &fixtures.RunnerStepSpec{Kind: test.RunnerStep.Kind, Config: config}
	opts := step.Opts
	opts.Context = ctx
	opts.Progress = step.Progress
	result := k.run(test, opts)
	outputs := map[string]any{}
	if result.Run != nil {
		outputs = map[string]any{"total": result.Run.Total, "passed": result.Run.Passed, "failed": result.Run.Failed,
			"warned": result.Run.Warned, "skipped": result.Run.Skipped, "lintViolations": result.Run.LintViolations}
	}
	return fixtures.StepOutcome{Result: result, Outputs: outputs}, nil
}
