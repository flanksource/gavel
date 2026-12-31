package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	captainapi "github.com/flanksource/captain/pkg/api"
	flagmeta "github.com/flanksource/clicky/flags"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/pullrequest"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type fixtureSchemaProperty map[string]any
type fixtureJSONSchema map[string]any

func writeFixturesSchema(w io.Writer) error {
	doc, err := fixturesSchemaDocument()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

func fixturesSchemaDocument() (map[string]any, error) {
	fixturesCommand, err := schemaCommand("fixtures")
	if err != nil {
		return nil, err
	}
	testCommand, err := schemaCommand("test")
	if err != nil {
		return nil, err
	}
	lintCommand, err := schemaCommand("lint")
	if err != nil {
		return nil, err
	}

	testSchema := commandSchema(testCommand, "paths", commandSchemaOptions{
		Exclude: map[string]bool{
			"addr":         true,
			"auto-stop":    true,
			"detach":       true,
			"diagnostics":  true,
			"idle-timeout": true,
			"lint":         true,
			"lint-timeout": true,
			"ui":           true,
		},
	})
	lintSchema := commandSchema(lintCommand, "files", commandSchemaOptions{
		Exclude: map[string]bool{
			"addr":                  true,
			"ai-fix":                true,
			"ai-fix-max-iterations": true,
			"allowed-tools":         true,
			"api-key":               true,
			"backend":               true,
			"bare":                  true,
			"budget":                true,
			"debug":                 true,
			"disallowed-tools":      true,
			"edit":                  true,
			"effort":                true,
			"fix":                   true,
			"hooks":                 true,
			"max-tokens":            true,
			"max-turns":             true,
			"mcp":                   true,
			"memory":                true,
			"model":                 true,
			"no-cache":              true,
			"no-hooks":              true,
			"no-mcp":                true,
			"no-memory":             true,
			"no-project":            true,
			"no-skills":             true,
			"no-user":               true,
			"permission-mode":       true,
			"profile":               true,
			"project":               true,
			"resume":                true,
			"skill-dir":             true,
			"skills":                true,
			"summary":               true,
			"summary-limit":         true,
			"temperature":           true,
			"triage":                true,
			"ui":                    true,
			"user":                  true,
			"yes":                   true,
		},
	})
	addRunnerStepSchema(testSchema)
	addRunnerStepSchema(lintSchema)
	document, err := fixtureDocumentSchema(testSchema, lintSchema)
	if err != nil {
		return nil, err
	}

	prFence, err := fixtures.FenceSchema(pullrequest.Kind{})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"schemaVersion": 1,
		"outputs":       pullrequest.OutputSchemas(),
		"source":        "gavel fixtures --schema",
		"help":          fixturesSchemaHelpDocument(fixturesCommand),
		"frontmatter":   fixtureFrontmatterSchema(),
		"document":      document,
		"fences": map[string]any{
			"pull_request": map[string]any{
				"schema":  prFence,
				"aliases": []string{"yaml pull_request"},
				"help":    fixtureHelpBlock("Pull requests", "Read status, commit selected files, push a leased revision or resolve review threads.", "fixtures --help"),
			},
			"test": map[string]any{
				"schema":  testSchema,
				"aliases": []string{"yaml test"},
				"help":    fenceHelp("test"),
			},
			"lint": map[string]any{
				"schema":  lintSchema,
				"aliases": []string{"yaml lint"},
				"help":    fenceHelp("lint"),
			},
			"ai": map[string]any{
				"schema":  fixturePromptFenceSchema("Reviewer instructions passed to the AI verifier"),
				"aliases": []string{"prompt"},
				"help":    fenceHelp("ai"),
			},
			"exec": map[string]any{
				"schema":  fixtureExecFenceSchema(),
				"aliases": []string{"bash", "sh", "shell", "javascript", "js", "typescript", "ts", "python", "py", "go"},
				"help":    fenceHelp("exec"),
			},
		},
	}, nil
}

// fixtureDocumentSchema is the YAML/JSON fixture document schema: a step oneOf
// over every registered kind, with the test and lint steps taking the same
// option sets as their `yaml test` / `yaml lint` fences, and setup: the fields of
// the Markdown front matter's.
func fixtureDocumentSchema(testSchema, lintSchema fixtureJSONSchema) (map[string]any, error) {
	overrides := map[string]json.RawMessage{}
	for name, schema := range map[string]fixtureJSONSchema{"test": testSchema, "lint": lintSchema} {
		raw, err := withRuntimeEnv(schema)
		if err != nil {
			return nil, fmt.Errorf("encode %s step schema: %w", name, err)
		}
		overrides[name] = raw
	}
	document, err := fixtures.DocumentSchema(overrides)
	if err != nil {
		return nil, err
	}
	document["properties"].(map[string]any)["setup"] = fixtureSetupSchema()
	return document, nil
}

// withRuntimeEnv is a test or lint step's schema, whose `runtime.env` reads
// values from elsewhere as every step's `env:` does.
func withRuntimeEnv(schema fixtureJSONSchema) (json.RawMessage, error) {
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var step struct {
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(raw, &step); err != nil {
		return nil, err
	}
	runtime, ok := step.Properties["runtime"].(map[string]any)
	if !ok {
		return raw, nil
	}
	env := fixtures.EnvSchema()
	env["description"] = "Variables of the step's processes. Keys merge with those of .gavel.yaml; an empty value clears an inherited one."
	runtime["properties"].(map[string]any)["env"] = env
	var tree map[string]any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, err
	}
	tree["properties"] = step.Properties
	return json.Marshal(tree)
}

func schemaCommand(name string) (*cobra.Command, error) {
	cmd, _, err := rootCmd.Find([]string{name})
	if err != nil {
		return nil, fmt.Errorf("find gavel %s command: %w", name, err)
	}
	if cmd == nil || cmd.Name() != name {
		return nil, fmt.Errorf("find gavel %s command: got %v", name, cmd)
	}
	return cmd, nil
}

type commandSchemaOptions struct {
	Exclude map[string]bool
}

func commandSchema(cmd *cobra.Command, positionalName string, opts commandSchemaOptions) fixtureJSONSchema {
	properties := map[string]any{}
	order := []string{}

	if positionalName != "" {
		properties[positionalName] = fixtureSchemaProperty{
			"type":        "array",
			"title":       titleFromFlag(positionalName),
			"description": "Positional arguments for `gavel " + cmd.Name() + "`.",
			"items":       fixtureSchemaProperty{"type": "string"},
		}
		applyKnownFlagHints(positionalName, properties[positionalName].(fixtureSchemaProperty))
		order = append(order, positionalName)
	}

	flags := pflag.NewFlagSet(cmd.Name(), pflag.ContinueOnError)
	flags.AddFlagSet(cmd.Flags())
	for parent := cmd; parent != nil; parent = parent.Parent() {
		flags.AddFlagSet(parent.PersistentFlags())
	}
	flags.VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden || opts.Exclude[flag.Name] {
			return
		}
		prop := propertyFromFlag(flag)
		prop["x-cli-group"] = commandFlagCategory(cmd, flag)
		properties[flag.Name] = prop
		order = append(order, flag.Name)
	})

	return fixtureJSONSchema{
		"type":                 "object",
		"description":          commandSchemaDescription(cmd.Name()),
		"additionalProperties": false,
		"properties":           properties,
		"x-order":              order,
		"x-help":               commandSchemaHelp(cmd.Name()),
	}
}

func commandFlagCategory(cmd *cobra.Command, flag *pflag.Flag) string {
	if category := flagmeta.Category(flag); category != "" {
		return category
	}
	for parent := cmd; parent != nil; parent = parent.Parent() {
		if parent.PersistentFlags().Lookup(flag.Name) == flag {
			return "Global flags"
		}
	}
	return "Command flags"
}

func addRunnerStepSchema(schema fixtureJSONSchema) {
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		return
	}
	properties["cwd"] = fixtureSchemaProperty{
		"type":        "string",
		"title":       "Working directory",
		"description": "Directory the step runs in, relative to the fixture file or its prepared checkout. Defaults to the root of the git repository. Set this or work-dir, not both.",
		"x-cli-group": "Command flags",
	}
	properties["show-failed"] = fixtureSchemaProperty{
		"type":        "boolean",
		"title":       "Show failed",
		"description": "Show failing child nodes for this fixture runner step.",
		"default":     true,
		"x-help": fixtureHelpBlock(
			"Rendering",
			"`show-failed` adds failing tests or lint violations as child nodes. It defaults to true for fixture-editor steps.",
			"fixtures --help",
		),
	}
	// Runner steps decode onto testrunner.RunOptions / lint.Options, whose
	// `runtime` process options are YAML-only (no CLI flag), so commandSchema
	// never sees them.
	properties["runtime"] = verify.RuntimeSchema()
	if order, ok := schema["x-order"].([]string); ok {
		schema["x-order"] = append(order, "show-failed", "runtime")
	}
}

func propertyFromFlag(flag *pflag.Flag) fixtureSchemaProperty {
	prop := fixtureSchemaProperty{
		"title":       titleFromFlag(flag.Name),
		"description": flag.Usage,
	}

	switch flag.Value.Type() {
	case "bool":
		prop["type"] = "boolean"
		if flag.DefValue != "" {
			prop["default"] = flag.DefValue == "true"
		}
	case "int", "int8", "int16", "int32", "int64":
		prop["type"] = "integer"
		if parsed, err := strconv.Atoi(flag.DefValue); err == nil {
			prop["default"] = parsed
		}
	case "float32", "float64":
		prop["type"] = "number"
		if parsed, err := strconv.ParseFloat(flag.DefValue, 64); err == nil {
			prop["default"] = parsed
		}
	case "stringSlice", "stringArray", "intSlice":
		prop["type"] = "array"
		itemType := "string"
		if flag.Value.Type() == "intSlice" {
			itemType = "integer"
		}
		prop["items"] = fixtureSchemaProperty{"type": itemType}
	default:
		prop["type"] = "string"
		if flag.DefValue != "" && flag.DefValue != "[]" {
			prop["default"] = flag.DefValue
		}
	}

	applyKnownFlagHints(flag.Name, prop)
	return prop
}

func applyKnownFlagHints(name string, prop fixtureSchemaProperty) {
	switch name {
	case "paths":
		prop["description"] = "Package paths to test. Empty means discover all packages, matching the `gavel test` CLI positional arguments."
		prop["examples"] = []any{[]string{"./testrunner/..."}, []string{"./cmd/gavel"}}
		prop["x-help"] = fixtureHelpBlock("Common test keys", "Package paths to test (empty = discover all).", "fixtures --help")
	case "framework":
		prop["x-array-display"] = "filter-pills"
		prop["items"] = fixtureSchemaProperty{
			"type": "string",
			"enum": parsers.FrameworkNames(),
		}
		prop["description"] = "Restrict test discovery to selected frameworks. Leave empty to enable every detected framework."
		prop["x-help"] = fixtureHelpBlock("Common test keys", "Restrict to jest, vitest, playwright, go test, or ginkgo.", "fixtures --help")
	case "linters":
		prop["x-array-display"] = "filter-pills"
		prop["items"] = fixtureSchemaProperty{
			"type": "string",
			"enum": linterSchemaValues(),
		}
		prop["description"] = "Only run these linters. Leave empty to run every detected linter."
		prop["x-help"] = fixtureHelpBlock("Common lint keys", "Only run these linters (empty = every detected linter).", "fixtures --help")
	case "files":
		prop["description"] = "Target paths to lint, or a frontmatter glob that replicates fixture tests per matched file."
		prop["examples"] = []any{[]string{"cmd/gavel/fixtures.go"}, []string{"**/*.go"}}
		prop["x-help"] = fixtureHelpBlock("File expansion", "Set `files` in frontmatter to replicate each test per matching file; in lint steps it selects target paths.", "fixtures --help")
	case "changed", "since", "failed", "baseline":
		prop["x-help"] = fixtureHelpBlock("Common test/lint keys", "Narrow to changed files, prior failures, or new results compared with a baseline.", "fixtures --help")
	case "extra-args":
		prop["x-help"] = fixtureHelpBlock("Common test keys", "Arguments forwarded to the underlying test runner.", "fixtures --help")
	case "fix":
		prop["x-help"] = fixtureHelpBlock("Common lint keys", "Apply linter auto-fixes where the selected linter supports it.", "fixtures --help")
	case "group-by":
		prop["enum"] = []string{"file", "package", "message"}
	case "show-stdout", "show-stderr":
		prop["enum"] = []string{"Never", "OnFailure", "Always"}
		prop["x-help"] = fixtureHelpBlock("Output options", "Controls when command output is shown: Never, OnFailure, or Always.", "fixtures --help")
	case "show-passed":
		prop["x-help"] = fixtureHelpBlock("Rendering", "Add passing tests or clean linters as child nodes. The CLI also exposes this as `--show-passed`.", "fixtures --help")
	case "permission-mode":
		prop["enum"] = enumStrings(captainapi.AllPermissionModes())
	case "access":
		prop["enum"] = enumStrings(captainapi.AllAccessLevels())
	case "mode":
		prop["enum"] = enumStrings(captainapi.AllRuntimeModes())
	case "timeout", "test-timeout", "lint-timeout", "auto-stop", "idle-timeout":
		prop["format"] = "duration"
		prop["examples"] = []any{"30s", "2m", "5m"}
		prop["x-help"] = fixtureHelpBlock("Execution", "Duration string for per-step or whole-run deadlines.", "fixtures --help")
	}
}

func enumStrings[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}
	return out
}

func linterSchemaValues() []string {
	return []string{
		"golangci-lint",
		"ruff",
		"eslint",
		"oxlint",
		"react-doctor",
		"pyright",
		"tsc",
		"markdownlint",
		"vale",
		"jscpd",
		"betterleaks",
	}
}

func stringProp(title, description string) fixtureSchemaProperty {
	return fixtureSchemaProperty{"type": "string", "title": title, "description": description}
}

func stringArrayProp(title, description string) fixtureSchemaProperty {
	return fixtureSchemaProperty{
		"type":        "array",
		"title":       title,
		"description": description,
		"items":       fixtureSchemaProperty{"type": "string"},
	}
}

func envProp(title, description string) fixtureSchemaProperty {
	property := fixtureSchemaProperty(fixtures.EnvSchema())
	property["title"], property["description"] = title, description
	return property
}

func enumProp(title, description string, values []string) fixtureSchemaProperty {
	return fixtureSchemaProperty{
		"type":        "string",
		"title":       title,
		"description": description,
		"enum":        values,
	}
}

func numberProp(title, description string, min, max float64) fixtureSchemaProperty {
	prop := fixtureSchemaProperty{"type": "number", "title": title, "description": description}
	prop["minimum"] = min
	if max > min {
		prop["maximum"] = max
	}
	return prop
}

func integerProp(title, description string, min, max int) fixtureSchemaProperty {
	prop := fixtureSchemaProperty{
		"type":        "integer",
		"title":       title,
		"description": description,
		"minimum":     min,
		"multipleOf":  1,
	}
	if max > min {
		prop["maximum"] = max
	}
	return prop
}

func titleFromFlag(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func sortedSchemaPropertyNames(schema fixtureJSONSchema) []string {
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		return nil
	}
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
