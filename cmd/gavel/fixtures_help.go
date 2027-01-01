package main

import (
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/spf13/cobra"
)

func fixturesHelp(cmd *cobra.Command) api.Text {
	t := clicky.Text(cmd.Short, "font-bold").NewLine().
		Append("YAML and JSON define ordered steps. Markdown uses tables and code fences").NewLine().
		Append("with optional YAML frontmatter for file-wide defaults.").NewLine().
		Add(fixtureHelpHeading("USAGE")).
		Add(fixtureHelpCode("  gavel fixtures [flags] <fixture-file-or-glob> [fixture-file-or-glob...]")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --ui checks.fixture.md")).Add(fixtureHelpDim("  # stream the typed execution tree in the test UI")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --ui --edit fixtures")).Add(fixtureHelpDim("  # edit and run the fixtures under a directory in the browser")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --ui --addr localhost --port 9444 events.fixture.yaml")).Add(fixtureHelpDim("  # run a fixture that declares on: for the webhooks and other events it receives")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --from-step deploy checks.fixture.yaml")).Add(fixtureHelpDim("  # rerun from a step, reusing the newest run's earlier results")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --remote eks purge.fixture.yaml --param db=prod")).Add(fixtureHelpDim("  # run on a docker/kubernetes runner, detached; its UI forwarded here")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --remote eks --list | --attach[=<run-id>] | --stop <run-id>")).Add(fixtureHelpDim("  # manage detached runs (gavel remote stop|update kills them)")).NewLine().
		Add(fixtureHelpHeading("ARGUMENTS")).
		Add(fixtureHelpOption("fixture-files", "One or more YAML, JSON, or Markdown files or doublestar glob patterns.")).
		Append("    ").Add(fixtureHelpDim("Quote globs so Gavel expands them. --schema takes no fixture files.")).NewLine().
		Append("    ").Add(fixtureHelpDim("A fixture's params: are also flags (--<name> <value>); gavel fixtures <file> --help lists them.")).NewLine().
		Add(fixturesTypedHelp())
	t = fixturesWorkflowCommandsHelp(t)
	t = fixturesMarkdownFrontmatterHelp(t)
	t = fixturesMarkdownTablesHelp(t)
	t = fixturesCommandBlocksHelp(t)
	t = fixturesAIVerificationHelp(t)
	t = fixturesTestStepsHelp(t)
	t = fixturesFenceSyntaxHelp(t)
	t = fixturesCELHelp(t)
	t = fixturesTemplateHelp(t)
	t = fixturesSetupHelp(t)
	t = fixturesTracesHelp(t)
	t = fixturesProfilingHelp(t)
	t = fixturesExecutionHelp(t)
	t = fixturesExamplesHelp(t)
	return t.Add(renderHelpFlagGroups(cmd))
}

func fixtureHelpHeading(title string) api.Text {
	return clicky.Text("\n"+title, "font-bold text-cyan-400").NewLine()
}

func fixtureHelpSubheading(title string) api.Text {
	return clicky.Text("  "+title, "font-bold text-blue-400").NewLine()
}

func fixtureHelpCode(s string) api.Text { return clicky.Text(s, "text-green-400") }

func fixtureHelpDim(s string) api.Text { return clicky.Text(s, "text-muted") }

func fixtureHelpOption(k, v string) api.Text {
	return clicky.Text("    ").Append(k, "text-yellow-400").Append("  " + v).NewLine()
}

func fixturesWorkflowCommandsHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("WORKFLOW COMMANDS")).
		Append("  Print each marker at the start of its own line on stdout or stderr. Gavel reads it as the step runs.").NewLine().NewLine().
		Add(fixtureHelpOption("::progress::3/10", "Set the live progress bar to 3 of 10")).
		Add(fixtureHelpOption("::progress done=3,total=10::", "Set progress using done and total properties")).
		Add(fixtureHelpOption("::description::Applying migrations", "Set the live step description")).
		Add(fixtureHelpOption("::status::Migration 3 complete", "Set the live status line")).
		Add(fixtureHelpOption("::group::Name and ::endgroup::", "Open and close a collapsible log group")).
		Add(fixtureHelpOption("::notice::message", "Add an informational finding")).
		Add(fixtureHelpOption("::warning::message", "Add a warning and mark a passing step as warned")).
		Add(fixtureHelpOption("::error::message", "Add an error and fail the step even if the command exits 0")).
		Add(fixtureHelpOption("::debug::message", "Write a debug log entry")).
		Add(fixtureHelpOption("::stop-commands::token and ::token::", "Pause and resume marker parsing")).NewLine().
		Append("  Markers appear in the raw step log. Only group markers also appear in stdout and stderr assertions.").NewLine().
		Add(fixtureHelpCode(`  printf '%s\n' '::progress::3/10' >&2`)).NewLine()
}

func fixturesMarkdownFrontmatterHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("MARKDOWN FRONTMATTER")).
		Add(fixtureHelpCode(`  ---
  build: go build -o myapp`)).Add(fixtureHelpDim("           # Shell command run once before all tests")).NewLine().
		Add(fixtureHelpCode("  daemon: go run ./server --port {{.port}}")).Add(fixtureHelpDim("  # Background command run before tests; stopped after")).NewLine().
		Add(fixtureHelpCode("  exec: ./myapp")).Add(fixtureHelpDim("                      # Default executable (default: bash)")).NewLine().
		Add(fixtureHelpCode("  args: [--verbose]")).Add(fixtureHelpDim("                  # Default arguments for exec")).NewLine().
		Add(fixtureHelpCode("  env:")).Add(fixtureHelpDim("                               # Environment variables for all tests")).NewLine().
		Add(fixtureHelpCode("    LOG_LEVEL: debug")).NewLine().
		Add(fixtureHelpCode("  cwd: ./testdir")).Add(fixtureHelpDim("                     # Default working directory")).NewLine().
		Add(fixtureHelpCode("  terminal: pty")).Add(fixtureHelpDim("                      # Use pseudo-terminal (merges stdout/stderr)")).NewLine().
		Add(fixtureHelpCode("  setup:")).Add(fixtureHelpDim("                             # Environment prepared once per file (see SETUP)")).NewLine().
		Add(fixtureHelpCode("    dotenv: [.env.test]")).NewLine().
		Add(fixtureHelpCode("    checkout: {mode: local, worktree: {mode: new}}")).NewLine().
		Add(fixtureHelpCode("  traces: [http_proxy]")).Add(fixtureHelpDim("               # Arm trace kinds around each fixture (see TRACES)")).NewLine().
		Add(fixtureHelpCode("  files: \"**/*.go\"")).Add(fixtureHelpDim("                   # Glob pattern: replicate tests per matching file")).NewLine().
		Add(fixtureHelpCode("  codeBlocks: [bash, python]")).Add(fixtureHelpDim("         # Languages to execute (default: [bash])")).NewLine().
		Add(fixtureHelpCode("  timeout: 30s")).Add(fixtureHelpDim("                       # Total timeout for test execution")).NewLine().
		Add(fixtureHelpCode("  os: linux")).Add(fixtureHelpDim("                          # Skip on other OSes (prefix ! to negate: !darwin)")).NewLine().
		Add(fixtureHelpCode("  arch: amd64")).Add(fixtureHelpDim("                        # Skip on other architectures")).NewLine().
		Add(fixtureHelpCode("  skip: \"! command -v docker\"")).Add(fixtureHelpDim("        # Skip if command exits 0")).NewLine().
		Add(fixtureHelpCode("  ai:")).Add(fixtureHelpDim("                                # AI verification fixture config")).NewLine().
		Add(fixtureHelpCode("    model: \"provider/model\"")).NewLine().
		Add(fixtureHelpCode("    temperature: 0")).NewLine().
		Add(fixtureHelpCode("    maxTokens: 10000")).NewLine().
		Add(fixtureHelpCode("    maxConcurrent: 4")).NewLine().
		Add(fixtureHelpCode("    cacheTTL: 10m")).NewLine().
		Add(fixtureHelpCode("    noCache: false")).NewLine().
		Add(fixtureHelpCode("  verify:")).Add(fixtureHelpDim("                            # AI verification scoring options")).NewLine().
		Add(fixtureHelpCode("    scope: diff")).NewLine().
		Add(fixtureHelpCode("    threshold: 80")).NewLine().
		Add(fixtureHelpCode("    disabled: [style]")).NewLine().
		Add(fixtureHelpCode("  ---")).NewLine()
}

func fixturesMarkdownTablesHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("FORMAT 1: MARKDOWN TABLES")).
		Append("  Each row defines a test. Column headers map to fixture fields:").NewLine().NewLine().
		Add(fixtureHelpCode("  | Name | CLI        | Args     | Exit Code | CEL               |")).NewLine().
		Add(fixtureHelpCode("  |------|------------|----------|-----------|-------------------|")).NewLine().
		Add(fixtureHelpCode("  | test | ./myapp    | --help   | 0         | stdout.contains() |")).NewLine().NewLine().
		Add(fixtureHelpSubheading("Input columns")).
		Add(fixtureHelpOption("name, test name", "Test name (required)")).
		Add(fixtureHelpOption("cli, command, exec", "Executable to run")).
		Add(fixtureHelpOption("cli args, args, arguments", "Arguments (space-separated)")).
		Add(fixtureHelpOption("cwd, dir, working directory", "Working directory")).
		Add(fixtureHelpOption("terminal, term", "Terminal mode (\"pty\" for pseudo-terminal)")).
		Add(fixtureHelpOption("os", "OS constraint (e.g. \"linux\", \"!darwin\")")).
		Add(fixtureHelpOption("arch", "Architecture constraint (e.g. \"amd64\")")).
		Add(fixtureHelpOption("skip", "Bash command; exit 0 = skip test")).
		Add(fixtureHelpOption("traces, trace", "Trace kinds for this row (comma-separated), or none")).
		Add(fixtureHelpOption("query, connection, findings", "SQL/query text, named connection and CEL findings (see QUERY STEPS)")).NewLine().
		Add(fixtureHelpSubheading("Expectation columns")).
		Add(fixtureHelpOption("exit code, exitcode", "Expected exit code (default: 0, \"-\" to skip)")).
		Add(fixtureHelpOption("expected output, output, stdout", "Expected stdout (literal or @file reference)")).
		Add(fixtureHelpOption("stderr", "Expected stderr (literal or @file reference)")).
		Add(fixtureHelpOption("expected error, error", "Expected stderr substring (implies non-zero exit)")).
		Add(fixtureHelpOption("expected format, format", "Output format validation (json, yaml)")).
		Add(fixtureHelpOption("expected count, count", "Expected result count for fixture types that expose counts")).
		Add(fixtureHelpOption("expected matches, matches", "Expected output/result matcher value")).
		Add(fixtureHelpOption("expected results, results", "Expected structured result value")).
		Add(fixtureHelpOption("expected files, files", "Expected file result value")).
		Add(fixtureHelpOption("template output", "Expected templated output value")).
		Add(fixtureHelpOption("cel, validation, expr", "CEL validation expression")).NewLine().
		Append("  Unrecognized columns become Properties available in CEL.", "text-muted").NewLine()
}

func fixturesCommandBlocksHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("FORMAT 2: COMMAND BLOCKS")).
		Append("  Use heading ").Add(fixtureHelpCode("### command: <test name>")).Append(" followed by code blocks:").NewLine().NewLine().
		Add(fixtureHelpCode("  ### command: my test\n  ```yaml\n  cwd: ./testdir\n  exitCode: 0\n  terminal: pty\n  os: linux\n  env:\n    KEY: value\n  ```\n  ```bash\n  echo \"hello world\"\n  ```")).NewLine().NewLine().
		Append("  YAML fields: ", "text-muted").Add(fixtureHelpCode("cwd, exitCode, env, timeout, terminal, os, arch, skip, traces")).NewLine().NewLine().
		Add(fixtureHelpSubheading("Validations")).
		Append("    ").Add(fixtureHelpCode("* cel: stdout.contains(\"hello\")")).NewLine().
		Append("    ").Add(fixtureHelpCode("* contains: hello")).NewLine().
		Append("    ").Add(fixtureHelpCode("* regex: .*world.*")).NewLine().
		Append("    ").Add(fixtureHelpCode("* not: contains: error")).NewLine()
}

func fixturesAIVerificationHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("FORMAT 3: AI VERIFICATION FIXTURES")).
		Append("  Add ").Add(fixtureHelpCode("ai:")).Append(" front-matter to turn the markdown document into one AI verification step.").NewLine().
		Append("  The first ").Add(fixtureHelpCode("```prompt")).Append(" or ").Add(fixtureHelpCode("```ai")).Append(" block becomes reviewer instructions.").NewLine().
		Append("  GitHub task-list items become scored acceptance criteria.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Example")).
		Add(fixtureHelpCode("  ---\n  ai:\n    model: \"claude-code-sonnet\"\n  verify:\n    threshold: 80\n  ---\n\n  # Verify feature X\n\n  Some prose describing the expected change.\n\n  ```prompt\n  Focus on the new parser path and acceptance criteria.\n  ```\n\n  ## Acceptance Criteria\n  - [ ] Parser errors are actionable\n  - [ ] Existing fixture formats still pass\n\n  - cel: json.score >= 80")).NewLine().NewLine().
		Add(fixtureHelpSubheading("AI options")).
		Add(fixtureHelpOption("model", "Agent model name (falls back to the default model)")).
		Add(fixtureHelpOption("temperature", "Sampling temperature")).
		Add(fixtureHelpOption("maxTokens", "Maximum response tokens")).
		Add(fixtureHelpOption("maxConcurrent", "Maximum concurrent AI checks")).
		Add(fixtureHelpOption("cacheTTL", "Cache duration for AI calls")).
		Add(fixtureHelpOption("noCache", "Disable AI response cache")).NewLine().
		Add(fixtureHelpSubheading("Verify options")).
		Add(fixtureHelpOption("scope", "Review scope, defaulting to the working-tree diff")).
		Add(fixtureHelpOption("threshold", "Minimum passing score, defaulting to 80")).
		Add(fixtureHelpOption("disabled", "Check IDs to disable for this fixture")).NewLine()
}

func fixturesTestStepsHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("FORMAT 4: TEST / LINT STEPS")).
		Append("  A ").Add(fixtureHelpCode("```yaml test")).Append(" or ").Add(fixtureHelpCode("```yaml lint")).Append(" fence (bare ").Add(fixtureHelpCode("```test")).Append(" / ").Add(fixtureHelpCode("```lint")).Append(" also work; the").NewLine().
		Append("  leading ").Add(fixtureHelpCode("yaml")).Append(" is optional and only there for editor highlighting) runs the test / lint").NewLine().
		Append("  engine. The YAML body is unmarshalled directly onto the ").Add(fixtureHelpCode("gavel test")).Append(" / ").Add(fixtureHelpCode("gavel lint")).Append(" options, so").NewLine().
		Append("  every CLI flag is available as a key (kebab-case). Each test / violation becomes a child node.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Example")).
		Add(fixtureHelpCode("  ## Run the engine tests\n  ```yaml test\n  paths: [./testrunner/...]\n  framework: [go]\n  test-timeout: 2m\n  show-passed: true\n  ```\n\n  ## Lint the changed files\n  ```lint\n  linters: [golangci-lint, ruff]\n  changed: true\n  fix: false\n  ```")).NewLine().NewLine().
		Add(fixtureHelpSubheading("Common test keys")).Append("    ").Add(fixtureHelpDim("(full list: ")).Add(fixtureHelpCode("gavel test --help")).Add(fixtureHelpDim(")")).NewLine().
		Add(fixtureHelpOption("paths", "Package paths to test (empty = discover all)")).
		Add(fixtureHelpOption("framework", "Restrict to jest, vitest, playwright, go, ginkgo")).
		Add(fixtureHelpOption("changed, since, failed, baseline", "Narrow to changed / prior-failed / new-vs-baseline packages")).
		Add(fixtureHelpOption("extra-args", "Arguments forwarded to the underlying runner")).
		Add(fixtureHelpOption("test-timeout, timeout", "Per-package / whole-run deadline (e.g. 2m)")).
		Add(fixtureHelpOption("lint", "Also run linters in parallel with the tests")).NewLine().
		Add(fixtureHelpSubheading("Common lint keys")).Append("    ").Add(fixtureHelpDim("(full list: ")).Add(fixtureHelpCode("gavel lint --help")).Add(fixtureHelpDim(")")).NewLine().
		Add(fixtureHelpOption("linters", "Only run these linters (empty = every detected linter)")).
		Add(fixtureHelpOption("files", "Target paths to lint")).
		Add(fixtureHelpOption("ignore", "Glob patterns to exclude")).
		Add(fixtureHelpOption("fix", "Apply auto-fixes")).
		Add(fixtureHelpOption("changed, since, baseline, failed", "Only report new / prior violations")).
		Add(fixtureHelpOption("timeout", "Per-linter timeout (e.g. 5m)")).NewLine().
		Add(fixtureHelpSubheading("Rendering")).
		Add(fixtureHelpOption("show-passed", "Add passing tests / clean linters as child nodes (default: only failures)")).
		Add(fixtureHelpOption("show-failed", "Add failing tests / violations as child nodes (default: true)")).NewLine().
		Append("  UI / detach options (", "text-muted").Add(fixtureHelpCode("ui")).Append(", ", "text-muted").Add(fixtureHelpCode("addr")).Append(", ", "text-muted").Add(fixtureHelpCode("detach")).Append(") are ignored, and a test step never", "text-muted").NewLine().
		Append("  recurses into fixture discovery.", "text-muted").NewLine()
}

func fixturesFenceSyntaxHelp(t api.Text) api.Text {
	t = t.Add(fixtureHelpHeading("SUPPORTED LANGUAGES")).
		Add(fixtureHelpOption("bash, sh, shell", "bash -c <content>")).
		Add(fixtureHelpOption("python, py, python3", "python -c <content>")).
		Add(fixtureHelpOption("typescript, ts", "ts-node -e <content>")).
		Add(fixtureHelpOption("javascript, js", "node -e <content>")).
		Add(fixtureHelpOption("pwsh, powershell", "pwsh -Command <content>")).
		Add(fixtureHelpOption("go", "go <content>")).
		Add(fixtureHelpOption("test, lint (or yaml test/yaml lint)", "Run the test / lint engine (see FORMAT 4)")).NewLine().
		Add(fixtureHelpOption("yaml pull_request", "Read PR status. Commit, push and resolve require --allow-pr-mutations.")).NewLine().
		Append("  Non-executable labels (parsed as config): ", "text-muted").Add(fixtureHelpCode("yaml, frontmatter, json")).NewLine()

	// Inline code fence attributes
	t = t.Add(fixtureHelpHeading("INLINE CODE FENCE ATTRIBUTES")).
		Append("  Attributes on the opening fence override YAML block values:").NewLine().NewLine().
		Append("    ").Add(fixtureHelpCode("```bash exitCode=1 timeout=30")).NewLine().
		Append("    ").Add(fixtureHelpCode("exit 1")).NewLine().
		Append("    ").Add(fixtureHelpCode("```")).NewLine().NewLine().
		Append("  Supported: ", "text-muted").Add(fixtureHelpCode("exitCode=N")).Append(" (integer), ", "text-muted").Add(fixtureHelpCode("timeout=N")).Append(" (seconds).", "text-muted").NewLine()

	// Validation shorthand
	return t.Add(fixtureHelpHeading("VALIDATION SHORTHAND")).
		Append("  Bullet lists after a code block define validations (joined with &&):").NewLine().NewLine().
		Add(fixtureHelpOption("cel: <expr>", "Raw CEL expression")).
		Add(fixtureHelpOption("contains: <text>", "stdout.contains(\"<text>\")")).
		Add(fixtureHelpOption("regex: <pattern>", "stdout.matches(\"<pattern>\")")).
		Add(fixtureHelpOption("not: contains: <text>", "!stdout.contains(\"<text>\")")).
		Add(fixtureHelpOption("not: <expr>", "!(<expr>)")).NewLine()
}

func fixturesCELHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("CEL VALIDATION")).
		Append("  Assertions must evaluate to ").Add(fixtureHelpCode("true")).Append(". Use CEL for if, wait, and retry predicates.").NewLine().
		Append("  A {$cel: \"...\"} config value keeps the expression's result type.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Typed step scope")).
		Add(fixtureHelpOption("outputs, env, steps", "Current step outputs, fixture environment, and earlier outputs by id")).
		Append("    Current outputs and identifier-safe step ids also bind at the top level.").NewLine().
		Append("    For other ids, use steps['read-orders'].rowCount.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Command variables")).
		Add(fixtureHelpOption("stdout", "string    Process stdout")).
		Add(fixtureHelpOption("output", "string    Alias for process stdout")).
		Add(fixtureHelpOption("stderr", "string    Process stderr")).
		Add(fixtureHelpOption("exitCode", "int       Process exit code")).
		Add(fixtureHelpOption("json", "any       Auto-parsed JSON (when stdout starts with { or [)")).
		Add(fixtureHelpOption("name", "string    Test name")).
		Add(fixtureHelpOption("sourceDir", "string    Directory containing the fixture file")).
		Add(fixtureHelpOption("expectations", "object    Expected values and custom table properties")).
		Add(fixtureHelpOption("workDir", "string    Working directory")).
		Add(fixtureHelpOption("executablePath", "string    Path to the gavel binary")).NewLine().
		Add(fixtureHelpSubheading("Auto-injected variables (use as $VAR or {{.VAR}})")).
		Add(fixtureHelpOption("GIT_ROOT_DIR", "string    Nearest parent with .git")).
		Add(fixtureHelpOption("GO_ROOT_DIR", "string    Nearest parent with go.mod")).
		Add(fixtureHelpOption("ROOT_DIR", "string    GIT_ROOT_DIR > GO_ROOT_DIR > workDir")).
		Add(fixtureHelpOption("CWD", "string    Resolved working directory")).
		Add(fixtureHelpOption("GOOS", "string    Go runtime OS (linux, darwin, ...)")).
		Add(fixtureHelpOption("GOARCH", "string    Go runtime arch (amd64, arm64, ...)")).
		Add(fixtureHelpOption("GOPATH", "string    Go workspace path")).NewLine().
		Add(fixtureHelpSubheading("ANSI detection")).
		Add(fixtureHelpOption("ansi.has_color", "bool   Output contains ANSI color codes")).
		Add(fixtureHelpOption("ansi.has_any", "bool   Output contains any ANSI escape sequences")).
		Add(fixtureHelpOption("ansi.has_updates", "bool   Output contains cursor movement codes")).NewLine().
		Add(fixtureHelpOption("ansi.has_cursor_hide", "bool   Output hides the cursor")).
		Add(fixtureHelpOption("ansi.has_cursor_show", "bool   Output shows the cursor")).
		Add(fixtureHelpOption("ansi.has_reset", "bool   Output contains an SGR reset")).
		Add(fixtureHelpOption("ansi.alt_screen", "bool   Output switches the alternate screen buffer")).
		Add(fixtureHelpOption("ansi.stray_controls", "bool   Output contains unexpected control bytes")).
		Add(fixtureHelpOption("ansi.final_text", "string Final settled terminal text")).
		Add(fixtureHelpOption("ansi.duplicate_lines", "list   Duplicate settled terminal lines")).
		Add(fixtureHelpOption("ansi.has_duplicates", "bool   Duplicate settled terminal lines were found")).NewLine().
		Add(fixtureHelpSubheading("File expansion variables")).
		Add(fixtureHelpOption("file", "string    Relative path to matched file")).
		Add(fixtureHelpOption("filename", "string    Filename without extension")).
		Add(fixtureHelpOption("dir", "string    Directory containing the file")).
		Add(fixtureHelpOption("absfile", "string    Absolute file path")).
		Add(fixtureHelpOption("absdir", "string    Absolute directory")).
		Add(fixtureHelpOption("basename", "string    Full filename with extension")).
		Add(fixtureHelpOption("ext", "string    File extension")).NewLine().
		Add(fixtureHelpSubheading("Temp file variables")).
		Append("  ", "text-muted").Append("(when ", "text-muted").Add(fixtureHelpCode("temp_files")).Append(" configured)", "text-muted").NewLine().
		Add(fixtureHelpOption("<name>.path", "string    Path to temp file")).
		Add(fixtureHelpOption("<name>.content", "string    File content")).
		Add(fixtureHelpOption("<name>.ext", "string    File extension")).
		Add(fixtureHelpOption("<name>.detected", "string    Detected type (text, json, xml, yaml)")).
		Add(fixtureHelpOption("<name>.json", "any       Parsed JSON (if content is JSON)")).NewLine().
		Add(fixtureHelpSubheading("Built-in CEL functions")).
		Append("    ").Add(fixtureHelpCode("string.contains(s)  startsWith(s)  endsWith(s)  matches(regex)")).NewLine().
		Append("    ").Add(fixtureHelpCode("has(obj.key)  size(list)  int(value)  string(value)  duration(s)")).NewLine().
		Append("    ").Add(fixtureHelpCode("list.all(x, pred)  list.exists(x, pred)  list.exists_one(x, pred)")).NewLine().
		Append("    ").Add(fixtureHelpCode("list.filter(x, pred)  list.map(x, expr)")).NewLine().
		Add(fixtureHelpSubheading("ANSI functions")).
		Append("    ").Add(fixtureHelpCode("has_color(s)  has_ansi(s)  has_cursor_updates(s)  has_alt_screen(s)")).NewLine().
		Add(fixtureHelpSubheading("Extended gomplate functions")).
		Append("    ").Add(fixtureHelpCode("stdout.JSON()  stdout.JSONArray()  YAML(stdout)  YAMLArray(stdout)")).NewLine().
		Append("    ").Add(fixtureHelpCode("stdout.findAll(regex)  list.sortBy(x, key)  math.Abs(n)")).NewLine()
}

func fixturesTemplateHelp(t api.Text) api.Text {
	t = t.Add(fixtureHelpHeading("TEMPLATE VARIABLES")).
		Append("  The ").Add(fixtureHelpCode("exec")).Append(", ").Add(fixtureHelpCode("daemon")).Append(", ").Add(fixtureHelpCode("build")).Append(", ").Add(fixtureHelpCode("args")).Append(", and ").Add(fixtureHelpCode("cwd")).Append(" fields support shell-style $VAR and Go template syntax:").NewLine().NewLine().
		Add(fixtureHelpCode("    exec: $executablePath")).NewLine().
		Add(fixtureHelpCode("    daemon: go run ./server --port {{.port}}")).NewLine().
		Add(fixtureHelpCode("    args: [--file, \"$file\"]")).NewLine().
		Add(fixtureHelpCode("    build: go build -o $WorkDir/myapp")).NewLine().
		Add(fixtureHelpCode("    cwd: $GIT_ROOT_DIR/testdata")).NewLine().
		Add(fixtureHelpOption("port", "Free TCP port available to daemon commands and fixture templates")).NewLine().
		Append("  In text a shell runs, the shell expands $VAR from its environment, so a value never runs as code: quote it as \"$VAR\".").NewLine().
		Append("  Gavel expands $VAR in the arguments of a program it runs directly. {{ }} is always written into the text.").NewLine().NewLine()

	// File expansion
	return t.Add(fixtureHelpHeading("FILE EXPANSION")).
		Append("  Set ").Add(fixtureHelpCode("files")).Append(" in front-matter to replicate each test per matching file:").NewLine().NewLine().
		Add(fixtureHelpCode("  ---\n  files: \"**/*.go\"\n  exec: golint\n  args: [\"{{.file}}\"]\n  ---")).NewLine()
}

func fixturesSetupHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("SETUP")).
		Append("  ").Add(fixtureHelpCode("setup:")).Append(" declares the environment a file's tests need — dotenv files, environment").NewLine().
		Append("  variables, cloud/Kubernetes connections, and a git checkout or worktree to run in.").NewLine().NewLine().
		Append("  It is a ", "text-muted").Append("top-level fixture setting", "font-bold").Append(" (Markdown frontmatter or YAML/JSON document),", "text-muted").NewLine().
		Append("  prepared once, shared by every test or step in the file, and torn down after the", "text-muted").NewLine().
		Append("  last one finishes. A per-test ", "text-muted").Add(fixtureHelpCode("setup:")).Append(" is an error. The worktree is shared within the file.", "text-muted").NewLine().NewLine().
		Add(fixtureHelpSubheading("Example")).
		Add(fixtureHelpCode("  ---\n  setup:\n    dotenv: [.env.test]\n    envVars:\n      - name: LOG_LEVEL\n        value: debug\n    checkout:\n      mode: local          # none | local | remote\n      worktree:\n        mode: new          # none | new | existing\n        base: HEAD         # commit-ish to branch from\n        uncommitted: clone # clone | skip — staged + unstaged + untracked\n        ignored: clone     # clone | skip — gitignored content\n        keep: false\n    connections:\n      aws: {connection: \"connection://aws/sandbox\", region: us-east-1}\n  build: go build -o ./bin/app\n  exec: ./bin/app\n  ---")).NewLine().NewLine().
		Add(fixtureHelpSubheading("Options")).
		Add(fixtureHelpOption("cwd", "Where the file's commands run (default: the markdown file's directory)")).
		Add(fixtureHelpOption("baseDir", "Where clones and worktrees land (default: a per-file dir under the user cache)")).
		Add(fixtureHelpOption("dotenv", "Dotenv files to load, resolved relative to the markdown file")).
		Add(fixtureHelpOption("envVars", "Explicit name/value (or valueFrom) environment entries")).
		Add(fixtureHelpOption("checkout", "Git checkout: mode none|local|remote, url, ref, path, connection, since")).
		Add(fixtureHelpOption("checkout.worktree", "Disposable worktree: mode none|new|existing, base, uncommitted, ignored, prefix, keep")).
		Add(fixtureHelpOption("connections", "Connections every step is given: a list of them, or cloud/Kubernetes ones by kind")).NewLine().
		Add(fixtureHelpSubheading("Guarantees")).
		Append("    * ", "text-muted").Append("The source repository is never mutated — nothing is stashed, moved, or restored.").NewLine().
		Append("    * ", "text-muted").Append("Ordering is setup → build → daemon → tests → daemon stop → setup cleanup, so").NewLine().
		Append("      ", "text-muted").Add(fixtureHelpCode("build:")).Append(" compiles the same tree the tests exercise.").NewLine().
		Append("    * ", "text-muted").Add(fixtureHelpCode("worktree.uncommitted")).Append(" defaults to ").Add(fixtureHelpCode("clone")).Append(" only when ").Add(fixtureHelpCode("base")).Append(" is HEAD; branching").NewLine().
		Append("      ", "text-muted").Append("elsewhere degrades it to ").Add(fixtureHelpCode("skip")).Append(" with a warning, because uncommitted work is a diff").NewLine().
		Append("      ", "text-muted").Append("against your HEAD. ").Add(fixtureHelpCode("worktree.ignored")).Append(" defaults to ").Add(fixtureHelpCode("clone")).Append(" so node_modules, .env and").NewLine().
		Append("      ", "text-muted").Append("build caches come along; set ").Add(fixtureHelpCode("ignored: skip")).Append(" when that tree is large.").NewLine().
		Append("    * ", "text-muted").Add(fixtureHelpCode("$SETUP_DIR")).Append(" (template var and child env var) is the prepared directory, and").NewLine().
		Append("      ", "text-muted").Add(fixtureHelpCode("GIT_ROOT_DIR")).Append("/").Add(fixtureHelpCode("ROOT_DIR")).Append(" are re-rooted onto it. ").Add(fixtureHelpCode("{{.setup}}")).Append(" carries commit,").NewLine().
		Append("      ", "text-muted").Append("worktree, path and dirtyFiles.").NewLine().
		Append("    * ", "text-muted").Append("Golden ").Add(fixtureHelpCode("@file")).Append(" expectations still resolve next to the markdown, never inside the").NewLine().
		Append("      ", "text-muted").Append("worktree — the commands move, their expectations do not.").NewLine().
		Append("    * ", "text-muted").Append("Environment precedence, highest first: fixture ").Add(fixtureHelpCode("env:")).Append(" > setup env > injected roots >").NewLine().
		Append("      ", "text-muted").Append("the inherited process environment. Setup env is additive, not hermetic.").NewLine()
}

func fixturesTracesHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("TRACES")).
		Append("  ").Add(fixtureHelpCode("traces:")).Append(" arms commons-db trace kinds around a fixture and keeps their records in the").NewLine().
		Append("  run's store, ").Add(fixtureHelpCode(".gavel/traces/<run>")).Append(" (the newest 20 runs are kept). Each kind's summary of the").NewLine().
		Append("  fixture's window is the CEL root named by the kind. Nothing starts unless a fixture asks.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Surfaces")).
		Add(fixtureHelpCode("  traces: http_proxy")).Add(fixtureHelpDim("                  # one kind, default params, test scope")).NewLine().
		Add(fixtureHelpCode("  traces: [http_proxy, terminal]")).Add(fixtureHelpDim("      # several")).NewLine().
		Add(fixtureHelpCode("  traces: []")).Add(fixtureHelpDim("                          # opt out of a file-level or --traces default")).NewLine().
		Add(fixtureHelpCode("  traces:")).Add(fixtureHelpDim("                             # full form")).NewLine().
		Add(fixtureHelpCode("    - kind: http_proxy")).NewLine().
		Add(fixtureHelpCode("      params: {mode: mitm, hosts: [\"*.github.com\"]}")).NewLine().
		Add(fixtureHelpCode("      scope: test")).Add(fixtureHelpDim("                     # test (default) | file | run")).NewLine().
		Add(fixtureHelpCode("      require: count > 0")).Add(fixtureHelpDim("              # CEL over the summary; false fails a passing fixture")).NewLine().NewLine().
		Append("  Also settable per test (command-block YAML, a ", "text-muted").Add(fixtureHelpCode("Traces")).Append(" table column with the compact form or", "text-muted").NewLine().
		Append("  ", "text-muted").Add(fixtureHelpCode("none")).Append(", a fixture document or one of its steps) and run-wide with ", "text-muted").Add(fixtureHelpCode("--traces")).Append(". A per-test value", "text-muted").NewLine().
		Append("  replaces the file's outright. An unknown kind or params the kind refuses fail the parse.", "text-muted").NewLine().NewLine().
		Add(fixtureHelpSubheading("Kinds")).
		Add(fixtureHelpOption("http_proxy", "Recording proxy every child is pointed at (HTTP(S)_PROXY, CA trust vars under mitm)")).
		Add(fixtureHelpOption("pg_proxy", "Postgres wire proxy in front of dsn (DATABASE_URL, PG* rewritten for children)")).
		Add(fixtureHelpOption("terminal", "Runs the command under a PTY and records it; exports as an asciinema cast")).
		Add(fixtureHelpOption("http", "gavel's own outbound HTTP (feature gavel)")).
		Add(fixtureHelpOption("sql_statements", "gavel's own SQL (connections: [self])")).
		Add(fixtureHelpOption("process_tree, process_samples", "Processes under a root and their CPU/memory")).NewLine().
		Add(fixtureHelpSubheading("Scopes")).
		Append("    * ", "text-muted").Add(fixtureHelpCode("test")).Append(" starts a capture around the fixture; its window is the whole stream.").NewLine().
		Append("    * ", "text-muted").Add(fixtureHelpCode("file")).Append(" and ").Add(fixtureHelpCode("run")).Append(" share one capture across the file or run; each fixture's window is").NewLine().
		Append("      ", "text-muted").Append("marked before and after it, so overlapping rows of one file see each other's records.").NewLine().
		Append("    * ", "text-muted").Append("Every process a fixture starts — exec, services, browser — inherits the exports; a").NewLine().
		Append("      ", "text-muted").Append("variable the setup, front matter or a step sets itself wins.").NewLine().NewLine().
		Add(fixtureHelpSubheading("Asserting")).
		Add(fixtureHelpCode("  cel: http_proxy.entries == 2 && http_proxy.errors == 0")).NewLine().
		Add(fixtureHelpCode("  cel: http_proxy.requests.filter(r, r.host == \"api.github.com\").size() == 2")).NewLine().
		Add(fixtureHelpCode("  cel: terminal.exit_code == 0 && terminal.duplicates.size() == 0")).NewLine().
		Add(fixtureHelpCode("  cel: pg_proxy.by_op[\"INSERT\"] == 1 && pg_proxy.errors == 0")).NewLine().NewLine().
		Append("  A trace's root exists only when it was armed; its result (kind, stream, window, count,", "text-muted").NewLine().
		Append("  summary) rides on the fixture result under ", "text-muted").Add(fixtureHelpCode("traces")).Append(".", "text-muted").NewLine().NewLine().
		Append("  The store also holds kinds gavel fills itself, which a fixture does not arm: ", "text-muted").Add(fixtureHelpCode("stacks")).NewLine().
		Append("  (goroutine/native stack dumps) and ", "text-muted").Add(fixtureHelpCode("goprof")).Append(" (the ", "text-muted").Add(fixtureHelpCode("goProfiles:")).Append(" a command wrote under --profile,", "text-muted").NewLine().
		Append("  listed with the fixture's traces but not a CEL root).", "text-muted").NewLine()
}

func fixturesProfilingHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("PROFILING AND BENCHMARKS")).
		Add(fixtureHelpSubheading("--profile")).
		Append("  Reads the fixture process tree's CPU, memory and disk I/O from the run's ").Add(fixtureHelpCode("process_tree")).Append(" and").NewLine().
		Append("  ").Add(fixtureHelpCode("process_samples")).Append(": each step's peaks over its own time, its disk I/O as the delta of the counters.").NewLine().
		Append("  It also hands each command the destinations its ").Add(fixtureHelpCode("goProfiles:")).Append(" declare and ingests what it wrote:").NewLine().NewLine().
		Add(fixtureHelpCode("  goProfiles:")).NewLine().
		Add(fixtureHelpCode("    cpu:")).NewLine().
		Add(fixtureHelpCode("      file: cpu.pprof")).Add(fixtureHelpDim("                # or directory: — every file written under it")).NewLine().
		Add(fixtureHelpCode("      env: CPU_PROFILE")).Add(fixtureHelpDim("               # and/or args: [\"-cpuprofile={{.path}}\"]")).NewLine().NewLine().
		Append("    * ", "text-muted").Append("Paths are relative to a per-fixture dir under ").Add(fixtureHelpCode(".gavel/profiles/fixtures/")).Append(".").NewLine().
		Append("    * ", "text-muted").Append("The name (cpu, heap, allocs, mutex, block, goroutine) says which profile it is; any").NewLine().
		Append("      ", "text-muted").Append("other name is read from the profile's sample types. A file not written is logged and skipped;").NewLine().
		Append("      ", "text-muted").Append("one that is not a Go pprof profile fails the fixture.").NewLine().
		Append("    * ", "text-muted").Append("Each file is one ").Add(fixtureHelpCode("goprof")).Append(" window; download it as ").Add(fixtureHelpCode("pprof")).Append(" (.pb.gz) for ").Add(fixtureHelpCode("go tool pprof")).Append(".").NewLine().
		Append("    * ", "text-muted").Add(fixtureHelpCode("SQL_PROFILE_FILE")).Append(" (also set by any --max-sql-* limit) is passed to every command for").NewLine().
		Append("      ", "text-muted").Append("commons-db's GORM SQL logger to write one JSON line per statement.").NewLine().NewLine().
		Add(fixtureHelpSubheading("--benchmark")).
		Append("  Records each fixture's and prerequisite's (setup, build, daemon) duration, with its profile and").NewLine().
		Append("  SQL totals, into ").Add(fixtureHelpCode(".gavel/benchmarks/fixtures/run-<timestamp>.json")).Append(". Pass a saved report as").NewLine().
		Append("  ").Add(fixtureHelpCode("--baseline")).Append(" to compare against it. Limits fail individual fixtures:").NewLine().NewLine().
		Add(fixtureHelpOption("--max-time", "Duration")).
		Add(fixtureHelpOption("--max-memory", "Peak RSS byte size (512MiB)")).
		Add(fixtureHelpOption("--max-io-read, --max-io-write", "Observed disk byte sizes")).
		Add(fixtureHelpOption("--max-sql-time, --max-sql-query", "Total SQL time, slowest statement")).
		Add(fixtureHelpOption("--max-sql-queries, --max-slow-sql", "Statement counts (zero allowed)")).
		Add(fixtureHelpOption("--max-deviation-pct", "Regression vs --baseline: time, peak RSS, disk I/O, SQL")).NewLine()
}

func fixturesExecutionHelp(t api.Text) api.Text {
	t = t.Add(fixtureHelpHeading("CWD RESOLUTION")).
		Append("  Working directory is resolved with the following priority:").NewLine().NewLine().
		Append("    1. ", "text-yellow-400").Append("Test-level CWD").Append(" (per-test frontmatter or table column)", "text-muted").NewLine().
		Append("    2. ", "text-yellow-400").Append("File-level CWD").Append(" (YAML front-matter at top of file)", "text-muted").NewLine().
		Append("    3. ", "text-yellow-400").Append("Prepared setup").Append(" (the checkout or worktree from ", "text-muted").Add(fixtureHelpCode("setup:")).Append(")", "text-muted").NewLine().
		Append("    4. ", "text-yellow-400").Append("SourceDir").Append(" (directory containing the fixture file)", "text-muted").NewLine().
		Append("    5. ", "text-yellow-400").Add(fixtureHelpCode("--cwd")).Append(" flag or current working directory", "text-muted").NewLine().NewLine().
		Append("  Relative CWD paths are resolved from the prepared setup when the file declared one,", "text-muted").NewLine().
		Append("  otherwise from SourceDir.", "text-muted").NewLine()

	// Execution
	t = t.Add(fixtureHelpHeading("EXECUTION")).
		Append("  Typed steps run in order. Markdown tests can run in parallel.").NewLine().
		Append("  Gavel uses a 2-minute default timeout per test").NewLine().
		Append("  and 5-minute timeout for the build step. Each file's ").Add(fixtureHelpCode("setup:")).Append(" is prepared").NewLine().
		Append("  first, so the build command — which runs once before any tests —").NewLine().
		Append("  compiles inside the prepared tree. A daemon command, when configured,").NewLine().
		Append("  starts after build, waits for its free port to accept connections, and").NewLine().
		Append("  is stopped after all fixtures finish; setups are torn down last.").NewLine()

	return t.Add(fixtureHelpHeading("OUTPUT OPTIONS")).
		Add(fixtureHelpOption("-v", "Show passed fixture results")).
		Add(fixtureHelpOption("-vv", "Also show executed commands")).
		Add(fixtureHelpOption("-vvv", "Also show CEL variables and stdout/stderr by default")).
		Add(fixtureHelpOption("--show-passed", "Show passed fixture results without increasing log verbosity")).
		Add(fixtureHelpOption("--show-stdout", "When to show stdout: Never, OnFailure, Always")).
		Add(fixtureHelpOption("--show-stderr", "When to show stderr: Never, OnFailure, Always")).
		Add(fixtureHelpOption("--update-golden", "Rewrite mismatched @file stdout/stderr expectations")).NewLine()
}

func fixturesExamplesHelp(t api.Text) api.Text {
	return t.Add(fixtureHelpHeading("EXAMPLES")).
		Add(fixtureHelpCode("  gavel fixtures tests.md")).Add(fixtureHelpDim("                  # Run a single fixture file")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures 'fixtures/**/*.fixture.yaml'")).Add(fixtureHelpDim("  # Run with a quoted glob")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures -v tests.md")).Add(fixtureHelpDim("               # Show passed fixtures")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures -vv tests.md")).Add(fixtureHelpDim("              # Also show commands")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures -vvv tests.md")).Add(fixtureHelpDim("             # Also show stdout/stderr")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --benchmark tests.md")).Add(fixtureHelpDim("  # Save and show stage durations")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --benchmark --baseline .gavel/benchmarks/fixtures/run-...json tests.md")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --benchmark --max-time 2s --max-memory 512MiB tests.md")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --benchmark --baseline base.json --max-deviation-pct 15 tests.md")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --profile --ui tests.md")).Add(fixtureHelpDim("  # Process metrics and declared Go pprof files")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --traces http_proxy tests.md")).Add(fixtureHelpDim("  # Record every HTTP exchange; assert http_proxy.*")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --no-progress tests.md")).Add(fixtureHelpDim("    # Disable progress display")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures outline tests.md")).Add(fixtureHelpDim("          # Parse and outline without running fixtures")).NewLine().
		Add(fixtureHelpCode("  gavel fixtures --schema")).Add(fixtureHelpDim("                  # Print the fixture schema bundle and exit")).NewLine()
}
