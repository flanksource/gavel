package verify

import (
	"maps"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/prompts"
	"github.com/flanksource/gavel/runconfig"
)

func lintSchema() map[string]any {
	schema := object(
		"Settings for `gavel lint`.",
		map[string]any{
			"options": runconfig.Schema(runconfig.Lint{}, false),
			"runtime": RuntimeSchema(),
			"fix": promptSpecSchema(prompts.LintFix,
				"AI spec for repairing lint violations from `gavel lint --ai-fix` and the `gavel commit` lint gate. "+
					"This is independent of commit.message because fixing source requires an editing-capable agent."),
			"ignore": arrayOf(
				"Rules that suppress matching lint violations. Each rule matches when every populated "+
					"field matches; an empty rule never matches. Appended across layers.",
				object(
					"A single lint-ignore rule. At least one of rule/source/file/fingerprint must be set.",
					map[string]any{
						"rule": stringProp(
							"Match the violation's rule ID. Accepts literals, `*` globs (\"acme-*\"), and " +
								"`!`-prefixed negations."),
						"source": stringProp(
							"Match the emitting linter (e.g. golangci-lint, eslint, betterleaks). Accepts " +
								"literals, `*` globs, and `!`-prefixed negations."),
						"file": stringProp(
							"Match the violation's file path using doublestar globs (e.g. \"pkg/**/*.go\")."),
						"line": intProp(
							"Match only the violation reported on this 1-based line, ignoring one occurrence. " +
								"Requires file; the rule stops matching once the code moves."),
						"fingerprint": stringProp(
							"Match one occurrence by the fingerprint gavel reports for it (linter, rule, anchor and " +
								"message, without the line), so the rule survives code shifting. line is then only a hint."),
					},
				),
			),
			"schemas": mapObject(
				"JSON Schemas keyed by doublestar file glob, for JSON/YAML files and Markdown frontmatter that "+
					"declare no `$schema`. Globs and relative schema paths resolve against this .gavel.yaml's "+
					"directory; entries merge across layers. A file matching several globs is an error.",
				stringProp("JSON Schema path, or an HTTP(S) URL."),
			),
			"linters": mapObject(
				"Per-linter overrides keyed by linter name. Useful for opt-in linters like jscpd or "+
					"disabling a single tool.",
				object(
					"Override for one linter.",
					map[string]any{
						"options": runconfig.Schema(runconfig.Lint{}, true),
						"runtime": RuntimeSchema(),
						"config":  map[string]any{"type": "object", "description": "Native linter configuration. UIR accepts its native document; github has typed repository-selection settings.", "additionalProperties": true},
						"args":    stringArray("Native linter arguments. Nonempty lists replace inherited arguments."),
						"enabled": boolProp(
							"Force the linter on (true) or off (false). Omit to keep the linter's built-in " +
								"default."),
						"command": stringArray("Declares an external linter under this name, which must not be a built-in's: " +
							"the argv of a command printing one gavel LinterResult as a JSON array, run with --format json " +
							"and the files to lint appended, exiting 0 without failures and 1 with them."),
						"includes": stringArray("Globs of the files a command linter lints. Empty lints every file."),
						"prepare":  prepareStepsSchema("linter"),
					},
				),
			),
		},
	)
	linters := schema["properties"].(map[string]any)["linters"].(map[string]any)
	base := linters["additionalProperties"].(map[string]any)
	tsc := maps.Clone(base)
	properties := maps.Clone(base["properties"].(map[string]any))
	properties["engine"] = map[string]any{
		"type":        "string",
		"description": "Compiler for TypeScript linting. `auto` prefers tsrs when available. `typescript` uses the project's TypeScript package through Node.",
		"enum":        []TSCEngine{TSCEngineAuto, TSCEngineTypeScript},
		"default":     TSCEngineAuto,
	}
	tsc["properties"] = properties
	linters["properties"] = map[string]any{"github": githubLinterSchema(base), "tsc": tsc}
	return schema
}

// commitTypeNames is the vocabulary offered for commit.types, read from the same
// source as the prompt's enum so the two cannot drift apart.
func commitTypeNames() []string {
	types := models.SelectableCommitTypes()
	out := make([]string, len(types))
	for i, t := range types {
		out[i] = string(t)
	}
	return out
}

func commitSchema() map[string]any {
	return object(
		"Settings for `gavel commit`.",
		map[string]any{
			"message": promptSpecSchema(prompts.CommitMessage,
				"AI spec for commit-message generation. Model/prompt/budget/effort override the base "+
					"ai: spec field-wise."),
			"squash": promptSpecSchema(prompts.CommitSquash, "AI spec for consolidating commit messages with gavel commit --since."),
			"fix":    promptSpecSchema(prompts.CommitFix, "AI repair settings for commit lint findings. Inherits ai and lint.fix, independently of commit.message."),
			"grouping": promptSpecSchema(prompts.CommitGrouping,
				"AI spec for AI commit grouping (`gavel commit -G`) that sorts uncommitted changes into "+
					"logical commits. The output schema (groups[]+ignore[]) is fixed; the prompt changes "+
					"only the instructions."),
			"summary": promptSpecSchema(prompts.CommitSummary,
				"AI spec for naming and summarising a group of commits (`gavel git analyze --summary`)."),
			"maxCommits": intProp(
				"Maximum number of commits AI grouping may produce. 0 uses the built-in default."),
			"types": enumStringArray(
				"Conventional-commit types AI message generation may choose from; they become the "+
					"generated message's type enum. Replaces the built-in list rather than adding to it. "+
					"Empty allows every type below.",
				commitTypeNames()),
			"hooks": arrayOf(
				"Hooks run during `gavel commit` before the final commit is written. Appended across "+
					"layers in declaration order.",
				object(
					"A commit hook.",
					map[string]any{
						"name": stringProp("Display name for the hook."),
						"run":  stringProp("Shell command to execute."),
						"files": stringArray(
							"Glob patterns; the hook runs only when staged files match one of them. Runs " +
								"unconditionally when omitted."),
					},
				),
			),
			"gitignore": stringArray(
				"Extra ignore globs applied when selecting files to commit. Appended and deduped across layers."),
			"allow": stringArray(
				"Paths allowed through even when a broader commit.gitignore glob matches. Useful for " +
					"generated artifacts you intentionally commit. Appended and deduped across layers."),
			"precommit": checkModeObject(
				"Gate for commit.gitignore prompts and linked-dependency checks (package.json file:/link: "+
					"refs and go.mod replace directives pointing outside the repo).", "prompt"),
			"lint": object(
				"Gates that run linters over the staged file set before the commit is created. CLI flags "+
					"--lint and --lint-secrets override these per invocation.",
				map[string]any{
					"aiFix":              boolProp("Automatically repair lint findings when true; false disables repair, including the implicit -y trigger. Omit to retain interactive/-y behavior."),
					"aiFixMaxIterations": intWithDefault("Positive maximum number of commit AI repair iterations.", 3),
					"enabled": boolWithDefault(
						"Toggle every non-secrets linter. Omit to keep off.", false),
					"secrets": boolWithDefault(
						"Toggle the betterleaks/secrets linter. Omit to keep on (the highest-value "+
							"pre-commit check).", true),
				},
			),
			"tidy": object(
				"Controls whether `gavel commit` runs `go mod tidy` in every Go module whose go.mod is staged and stages the "+
					"resulting go.mod/go.sum changes. CLI flag --tidy overrides per invocation.",
				map[string]any{
					"enabled": boolProp(
						"Toggle the tidy step. Omit to run it only when pushing (`gavel commit -p`)."),
				},
			),
		},
	)
}

func prSchema() map[string]any {
	return object(
		"Settings for `gavel pr`.",
		map[string]any{
			"lifecycle": lifecycleSchema(),
			"steps":     mapObject("Captain spec overrides for named PR lifecycle steps.", promptSpecSchema("", "Spec overrides for this PR lifecycle step.")),
			"review":    promptSpecSchema("pr.review", "Read-only review of a PR creation or update."),
			"content": promptSpecSchema(prompts.PRContent,
				"AI spec for generating the PR title, body, and branch name."),
			"fix": promptSpecSchema(prompts.PRFix,
				"AI spec for `gavel pr status --ai-fix`: the agent that repairs failing checks and "+
					"unresolved review comments. Its workflow.verify.commands are the loop's definition of "+
					"done (re-polling `gavel pr status`) and workflow.commits the per-turn commit policy."),
			"base": stringProp(
				"Base branch for the pull request (e.g. origin/main). Last-write-wins across layers."),
			"draft": boolProp("Open the pull request as a draft."),
		},
	)
}

func todosSchema(specSchema map[string]any) map[string]any {
	return object(
		"Settings for `gavel todos run`.",
		map[string]any{
			"presets": stringArray(
				"Ordered runtime preset catalog IDs or names used by default for TODO lifecycle steps. A prompt pin or request selection overrides them."),
			"runtimeProfile": deprecatedRuntimeProfileSchema(
				"Deprecated and ignored. Use presets."),
			"run": withRuntimePresetSchema(promptSpecSchema(prompts.TodosRun,
				"AI spec for the todo run prompt: the framing, the TODO items injected as {{{body}}}, "+
					"and the instructions.")),
			"plan": withRuntimePresetSchema(promptSpecSchema(prompts.TodosPlan,
				"AI spec for the plan-mode prompt: the read-only investigation framing that produces a "+
					"reviewable implementation plan.")),
			"triageNew": withRuntimePresetSchema(promptSpecSchema(prompts.TodosTriageNew, "New TODO triage with required title and labels and reviewed relationships.")),
			"triage": withRuntimePresetSchema(promptSpecSchema(prompts.TodosTriage,
				"AI spec for the triage prompt: a read-only pass that compacts the TODO's description and "+
					"reviews its verification fixture, reporting the edits for gavel to apply.")),
			"merge": promptSpecSchema(prompts.TodosMerge,
				"AI spec for the merge prompt: the one-shot pass behind `gavel todos merge` that folds "+
					"several TODOs into one title, body, verification fixture and plan. It records no run, "+
					"so it is not a lifecycle step."),
			"checkConcurrency": intProp(
				"How many definition-of-done checks run at once (`gavel todos check`, and the verification " +
					"phase after a bulk triage). Each check runs the TODO's fixture, so an unbounded fan-out " +
					"over a large selection thrashes the machine. Defaults to 4."),
			"verify": withRuntimePresetSchema(promptSpecSchema(prompts.TodosVerify, "Acceptance-checklist instructions and grader runtime. Criteria and the native verdict schema are fixed.")),
			"steps": mapObject(
				"Spec layer for lifecycle steps that are not built in, keyed by step name: a `handoff` step "+
					"added under todos.lifecycle reads its project configuration from todos.steps.handoff, "+
					"exactly where todos.run sits for the built-in run step. The built-in steps (run, plan, "+
					"triage, verify) keep their own blocks and are rejected here.",
				withRuntimePresetSchema(specNodeSchema(specSchema,
					"Spec one custom lifecycle step runs as. It overrides the step's prompt frontmatter and "+
						"its lifecycle declaration, and is overridden by the todo's llm: and the request.",
					"",
					"Catalog model slug this step runs as (e.g. agent:sonnet). Overrides the base ai.model."))),
			"timeout": stringProp(
				"Wall-clock timeout for a run (e.g. 30m). Last-write-wins across layers."),
			"lifecycle": lifecycleSchema(),
			"baseUrl": stringProp(
				"Absolute origin this gavel dashboard is reachable at (e.g. https://gavel.example.com). " +
					"Todo bodies store attachments as server-relative links, so pushing a todo to an " +
					"external tracker rewrites them against this origin. A loopback origin only renders " +
					"for viewers on the same machine."),
		},
	)
}

func lifecycleSchema() map[string]any {
	return object(
		"Overrides the built-in lifecycle: ordered steps with a Captain prompt reference, a CEL "+
			"`when` over subject/event/runs/last, and ordered `outcomes` mapping the finished run onto a status. "+
			"Either `file` (a lifecycle YAML relative to the project) or an inline `name`/`subject`/`steps`. "+
			"A step named like an inherited step replaces it wholesale; a new name is appended. TODO verification must remain enabled.",
		map[string]any{
			"order":    stringArray("Step names in priority order. Unlisted steps retain their inherited relative order."),
			"disabled": stringArray("Inherited step names to disable. An explicit empty list re-enables inherited steps. TODO verification cannot be disabled."),
			"file": stringProp(
				"Path to a lifecycle YAML document, relative to the project root. Mutually exclusive with the inline form."),
			"name": stringProp("Name of the lifecycle; inherits the built-in name."),
			"subject": map[string]any{
				"type": "object",
				"description": "Extra subject declarations a custom step's predicates may read, field → CEL type " +
					"(string, bool, int, double, dyn, list<string>, list<dyn>, map<string,dyn>).",
				"additionalProperties": map[string]any{"type": "string"},
			},
			"steps": map[string]any{
				"type": "array",
				"description": "Steps to replace or add: {name, prompt, events, when, inputs, spec, outcomes, auxiliary}. " +
					"Outcomes are `{status, when}` pairs evaluated in order; the first true wins and none true is an error.",
				"items": lifecycleStepSchema(),
			},
		},
	)
}

func lifecycleStepSchema() map[string]any {
	step := object("One lifecycle step.", map[string]any{
		"name":      stringProp("Unique lower-case step name."),
		"prompt":    stringProp("Built-in prompt ID or file:<project prompt path>."),
		"when":      stringProp("CEL applicability over subject, event, runs and last."),
		"events":    stringArray("Allowed events in the prompt's result envelope."),
		"tools":     stringArray("Tool sets available to this step."),
		"auxiliary": boolProp("Offer for explicit selection without making it the default next step."),
		"inputs":    mapObject("Prompt inputs, mapped to CEL expressions.", stringProp("CEL expression.")),
		"spec":      specNodeSchema(captainSpecSchema(), "Captain execution settings for this step.", "", ""),
		"outcomes": map[string]any{"type": "array", "items": object("First matching outcome wins.", map[string]any{
			"status": stringProp("Outcome name; TODO workflows require a supported TODO status."),
			"when":   stringProp("CEL predicate over the completed run."),
		})},
	})
	step["required"] = []string{"name", "prompt", "events", "outcomes"}
	return step
}

func editSchema() map[string]any {
	return object(
		"Which files `gavel edit` lists beneath this directory; the `--ext` and `--include-ignored` flags override it.",
		map[string]any{
			"extensions": stringArray("File extensions to list, e.g. [.md, .go]. Empty lists the built-in editable documents " +
				"(.md .mdx .tsx .jsx .json .yaml .yml) and images; other extensions open as plain source."),
			"includeIgnored": stringArray("Folder-relative doublestar patterns listed even though .gitignore excludes them, " +
				"e.g. [.tmp, dist/**/*.md]; a bare directory includes everything below it."),
		},
	)
}

func statusSchema() map[string]any {
	return object(
		"Settings for `gavel status`.",
		map[string]any{
			"summary": promptSpecSchema(prompts.StatusSummary,
				"AI spec for the per-file summary prompt (`gavel status --ai`). Variable: {{details}} "+
					"(staged/unstaged diff or file contents). The output schema ({summary}) is fixed."),
		},
	)
}

func testSchema() map[string]any {
	return object(
		"Settings for `gavel test`.",
		map[string]any{
			"options": runconfig.Schema(runconfig.Test{}, false),
			"runtime": RuntimeSchema(),
			"frameworks": mapObject("Per-framework settings: go, ginkgo, jest, vitest, playwright, or fixture.", object("Runtime and native arguments for one test type.", map[string]any{
				"enabled": boolProp("Enable or disable this framework within the configured directory."),
				"options": runconfig.Schema(runconfig.Test{}, true),
				"runtime": RuntimeSchema(),
				"args":    stringArray("Native runner arguments. Nonempty lists replace inherited arguments. Fixture arguments are passed to exec steps."),
				"prepare": prepareStepsSchema("framework"),
			})),
			"outlineSummary": promptSpecSchema(prompts.TestOutlineSummary,
				"AI spec for the per-test summary prompt (`gavel test outline --ai-summary`). Variables: "+
					"{{ids}} (the test ids), {{file}}, {{source}}. The output schema (tests[]) is fixed."),
			"timeout": stringWithDefault(
				"Wall-clock deadline for the whole test+lint run, as a Go duration. On timeout "+
					"diagnostics are captured and every subprocess is killed. Overridden by --timeout.", "10m"),
			"testTimeout": stringWithDefault(
				"Deadline for each test-package subprocess (one go test / ginkgo / vitest invocation), "+
					"as a Go duration. A suite that exceeds it is killed and reported as a timeout. "+
					"Overridden by --test-timeout.", "5m"),
			"lintTimeout": stringWithDefault(
				"Deadline for each linter subprocess when --lint is set, as a Go duration. "+
					"Overridden by --lint-timeout.", "5m"),
		},
	)
}

// promptSpecSchema models a PromptSpec: one AI operation's captain api.Spec
// (model + fallbacks, budget, effort, prompt) plus an optional .prompt file. A
// bare string is shorthand for prompt.user, so the union `type` keeps both
// hand-written forms valid. desc documents the operation; promptID is stamped as
// x-prompt-id so the settings UI links this field to its prompts.Prompt
// descriptor (default + metadata).
func promptSpecSchema(promptID, desc string) map[string]any {
	return map[string]any{
		"description":          desc,
		"type":                 []any{"string", "object"},
		"additionalProperties": false,
		"x-prompt-id":          promptID,
		"properties": map[string]any{
			"model": stringProp(
				"Catalog model slug for this operation (e.g. claude-haiku-4-5). Overrides the base " +
					"ai.model."),
			"fallbacks": modelFallbacksSchema(),
			"effort":    effortSchema(),
			"budget":    budgetSchema(),
			"prompt":    promptBodySchema(),
			"workflow": map[string]any{
				"$ref": "#/$defs/Workflow",
				"description": "Loop shape for operations that run one: verify commands (the definition of " +
					"done, whose exit code gates a re-run and whose output tail becomes the feedback) and " +
					"the commit policy. Overriding it replaces the operation's declared workflow field-wise.",
			},
			"file": stringProp(
				"Path to a .prompt file whose frontmatter/body supply this operation's spec. Relative " +
					"paths resolve against the .gavel.yaml directory."),
		},
	}
}

func withRuntimePresetSchema(node map[string]any) map[string]any {
	properties, ok := node["properties"].(map[string]any)
	if !ok {
		panic("runtime preset schema requires object properties")
	}
	properties["presets"] = stringArray(
		"Ordered runtime preset catalog IDs or names pinned by this operation. Omitted inherits the configured default.")
	properties["runtimeProfile"] = deprecatedRuntimeProfileSchema("Deprecated and ignored. Use presets.")
	return node
}

func deprecatedRuntimeProfileSchema(description string) map[string]any {
	property := stringProp(description)
	property["deprecated"] = true
	return property
}

// modelFallbacksSchema documents Model.Fallbacks: alternative model slugs tried
// in order when the primary is unavailable.
func modelFallbacksSchema() map[string]any {
	return stringArray(
		"Alternative model slugs tried in order when the primary is unavailable or its provider " +
			"cannot be constructed.")
}

// effortSchema documents Model.Effort (reasoning effort for thinking-capable models).
func effortSchema() map[string]any {
	return map[string]any{
		"type":        "string",
		"description": "Reasoning effort for thinking-capable models.",
		"enum":        []any{"", "low", "medium", "high", "xhigh", "max", "ultra"},
	}
}

// budgetSchema documents api.Budget: the per-operation resource ceilings.
func budgetSchema() map[string]any {
	return object(
		"Resource ceilings for the run. Zero/unset means unbounded.",
		map[string]any{
			"cost":      numberProp("Maximum spend in USD; 0 = no ceiling."),
			"maxTokens": intProp("Cap on output tokens per model call; 0 = backend default."),
			"maxTurns":  intProp("Cap on agent turns; 0 = backend default."),
		},
	)
}

// promptBodySchema documents api.Prompt's user/system fields. A bare string on
// the parent PromptSpec is shorthand for prompt.user.
func promptBodySchema() map[string]any {
	return object(
		"The prompt body. A bare string in place of the whole spec is shorthand for prompt.user.",
		map[string]any{
			"user":   stringProp("The user prompt / template body (Handlebars)."),
			"system": stringProp("Optional system-prompt framing."),
		},
	)
}

func checksSchema() map[string]any {
	return object(
		"Tests and lint appended to every todo's definition of done as `yaml test`/`yaml lint` fixture "+
			"steps: after an agent reports done, the run step's verify loop runs them and feeds failures "+
			"back to the agent until they pass or `todos.run.workflow.verify.maxIterations` is reached. "+
			"Opt-in — runs only when enabled here or by a TODO's frontmatter `checks`. Frontmatter "+
			"overrides these project defaults.",
		map[string]any{
			"enabled": boolProp(
				"Append the check steps. Omitted leaves them off unless a TODO's frontmatter enables them."),
			"retry": stringProp(
				"CEL definition-of-done predicate: while it is true the agent re-runs with the failing " +
					"nodes as feedback. It reads the verification report under the variable `verify` " +
					"(verify.state, verify.summary.{total,passed,failed,warned,skipped,timedout}, " +
					"verify.tests, verify.checklist[].{item,passed,message}) and can only add reasons to " +
					"re-run — a failing run is never talked into passing. Default: " + fixtures.DefaultRetryExpr),
			"test": object(
				"gavel test options for the check run. Omit to skip tests.",
				map[string]any{
					"paths":   stringArray("Package paths to test. Empty discovers all."),
					"changed": boolProp("Only test packages affected by the agent's changes."),
					"timeout": stringProp("Global wall-clock deadline (e.g. 5m)."),
				},
			),
			"lint": object(
				"gavel lint options for the check run. Omit to skip linting.",
				map[string]any{
					"linters": stringArray("Linters to run. Empty runs every detected linter."),
					"changed": boolProp("Only report new violations versus the base ref."),
					"timeout": stringProp("Per-linter deadline (e.g. 5m)."),
				},
			),
		},
	)
}

func fixturesSchema() map[string]any {
	return object(
		"Fixture-test discovery for `gavel test`.",
		map[string]any{
			"enabled": boolWithDefault(
				"Auto-discover fixture files when running `gavel test`. Sticky: once true in any layer it "+
					"stays true.", false),
			"files": stringArrayWithDefault(
				"Globs used to discover fixtures. Replaces (does not append to) the parent layer.",
				[]string{DefaultFixturesGlob}),
		},
	)
}

func sshSchema() map[string]any {
	return object(
		"SSH post-receive hook / push backend.",
		map[string]any{
			"cmd": stringWithDefault(
				"Command executed by the SSH post-receive hook in place of the push's test and lint jobs; "+
					"a push that sets gavel.* selector options to it is refused. Last-write-wins; an empty "+
					"override inherits the parent value.", "gavel test --lint"),
			"test": stringProp("Shell command template run for a push's test job in place of `gavel test`, e.g. " +
				"`oipa-cli test --deploy-tree {{.Dir}} {{with .Tags}}--labels {{.}}{{end}} {{.Paths}}`. Fields: Dir, Kind, " +
				"Frameworks, Linters, Tags, ChangedFiles (comma-joined), Paths (space-separated), Focus, Timeout; " +
				"every value is shell-quoted and empty when the push did not set it. Last-write-wins."),
			"lint": stringProp("Shell command template run for a push's lint job in place of `gavel lint`; " +
				"same fields as ssh.test. Last-write-wins."),
		},
	)
}

func remoteEnvSchema(desc string) map[string]any {
	return object(desc+" Sent to the runner as one compact JSON git push option on the offload push. "+
		"PATH, HOME, XDG_CACHE_HOME, USER, SHELL, CI, GAVEL_SLOT_HELD, GAVEL_UI_TOKEN, GAVEL_PUSH_*, GAVEL_HTTP_PUSH_*, GAVEL_RESULT_FILE and LD_*, DYLD_*, GIT_*, SSH_* are reserved by the runner.", map[string]any{
		"forward": stringArray("Client environment variables forwarded by name. A trailing '*' forwards every " +
			"variable with that prefix; an exact name must be set on the client. Appended and deduped across layers."),
		"set": mapObject("Variables set to literal values on the runner. A name may not be both forwarded and set; "+
			"merged by key across layers.", map[string]any{"type": "string"}),
	})
}

func remoteSchema() map[string]any {
	runner := object("A `gavel ssh serve` endpoint that runs offloaded frameworks and linters.", map[string]any{
		"url": stringProp("ssh://host[:port]/<repo> or ssh://host[:port]/<owner>/<repo>. The port defaults to 22."),
		"identity": stringProp("Private key path used to authenticate. Defaults to the keys offered by " +
			"ssh-agent."),
		"knownHosts": stringWithDefault("known_hosts file used to verify the runner's host key.",
			"~/.ssh/known_hosts"),
		"uiHost": stringProp("Host used to build the remote run's UI URL. Defaults to the ssh host."),
		"env":    remoteEnvSchema("Environment for this runner's jobs, added to remote.env; its set values win."),
	})
	runner["required"] = []any{"url"}
	rule := object("Assigns the frameworks and linters it lists to a runner when its paths and when "+
		"conditions pass. Rules are evaluated in order; the first matching rule wins.", map[string]any{
		"name":       stringProp("Label used in errors and run output."),
		"runner":     stringProp("Name of a runner under remote.runners."),
		"frameworks": stringArray("Test frameworks this rule offloads (e.g. go, vitest)."),
		"linters":    stringArray("Linters this rule offloads (e.g. golangci-lint, eslint)."),
		"paths": stringArray("Doublestar globs; at least one changed file must match. A rule with paths " +
			"never matches a run with no changed files."),
		"when": stringProp("CEL boolean over changed (list<string>), frameworks (list<string>), " +
			"linters (list<string>), os (string), ci (bool) and env (map<string,string>)."),
	})
	rule["required"] = []any{"runner"}
	return object("Offload test frameworks and linters to remote `gavel ssh serve` runners, and run fixture steps on remote targets.", map[string]any{
		"runners": mapObject("Runners by name. A later layer naming a runner replaces it wholesale.", runner),
		"rules":   arrayOf("Offload rules, appended across layers in layer order.", rule),
		"env":     remoteEnvSchema("Environment for every runner's offloaded jobs and every target's steps."),
		"targets": mapObject("Long-lived docker containers or kubernetes pods that fixture steps run on with "+
			"`runsOn: <name>`. A later layer naming a target replaces it wholesale.", remoteTargetSchema()),
	})
}

func remoteTargetSchema() map[string]any {
	docker := object("Run the target as a docker or podman container.", map[string]any{
		"image":   stringProp("Container image. Its entrypoint is replaced with `sleep infinity`."),
		"binary":  map[string]any{"type": "string", "enum": []any{"docker", "podman"}, "default": "docker", "description": "Container CLI."},
		"network": stringProp("Network the container joins (docker run --network)."),
		"volumes": stringArray("Volume mounts (docker run -v)."),
	})
	docker["required"] = []any{"image"}
	kubernetes := object("Run the target as a bare kubernetes pod.", map[string]any{
		"connection":     stringProp("connection:// ref to a kubernetes connection. Defaults to the local kubeconfig."),
		"context":        stringProp("Context of the local kubeconfig. Defaults to its current context; cannot be set with connection."),
		"namespace":      stringProp("Pod namespace. Defaults to the kubeconfig context's namespace."),
		"image":          stringProp("Container image. Its command is replaced with `sleep infinity`."),
		"serviceAccount": stringProp("Service account the pod runs as."),
		"resources": object("CPU and memory requested, and used as limits.", map[string]any{
			"cpu":    stringProp("CPU quantity, e.g. \"2\" or \"500m\"."),
			"memory": stringProp("Memory quantity, e.g. \"4Gi\"."),
		}),
		"nodeSelector": mapObject("Node labels the pod must schedule on.", map[string]any{"type": "string"}),
	})
	kubernetes["required"] = []any{"image"}
	sync := object("How the workspace reaches the target and what comes back after each step.", map[string]any{
		"mode": map[string]any{"type": "string", "enum": []any{"auto", "git", "rsync"}, "default": "auto",
			"description": "auto uses rsync when both ends have it, else git when the target has git and the workspace is a git repository."},
		"exclude": stringArray("Extra rsync excludes, on top of .gitignore filtering."),
		"down":    stringArrayWithDefault("Source-relative paths copied back after each step.", []string{".gavel/"}),
	})
	return object("A remote target: set exactly one of docker or kubernetes.", map[string]any{
		"docker":     docker,
		"kubernetes": kubernetes,
		"workdir":    stringWithDefault("Absolute remote root; the workspace syncs to <workdir>/src.", "/workspace"),
		"sync":       sync,
		"env":        remoteEnvSchema("Environment for this target's steps, added to remote.env; its set values win."),
	})
}

func secretsSchema() map[string]any {
	return object(
		"betterleaks / gitleaks secret-scanning orchestration. Rule authoring lives in the TOML files "+
			"themselves; Gavel only discovers and merges them.",
		map[string]any{
			"disabled": boolWithDefault(
				"Disable the betterleaks linter even when the binary is on PATH. Sticky: once true in any "+
					"layer it stays true.", false),
			"configs": stringArray(
				"Additional .betterleaks.toml / .gitleaks.toml paths to merge in, beyond those discovered " +
					"in the home dir, git root, and cwd. Relative paths resolve against the .gavel.yaml " +
					"directory. Appended and deduped across layers."),
		},
	)
}

func procfileSchema() map[string]any {
	autoRestart := map[string]any{
		"description": "Default restart policy for every process. Accepts a bool " +
			"(true=on-failure, false=no) or an enum: no (never restart), on-failure " +
			"(restart only on a non-zero exit), or always (restart on any exit).",
		"default": "no",
		"oneOf": []any{
			map[string]any{"type": "boolean"},
			map[string]any{"type": "string", "enum": []any{"no", "on-failure", "always"}},
		},
	}
	return object(
		"Global defaults for `gavel proc`. Per-process settings live in the Procfile, whose "+
			"entries are either `name: command` or `name:` with command/default/autoRestart/cpu/mem/"+
			"profiles/env/maxRestarts. This section holds only defaults + the active profile.",
		map[string]any{
			"profile": stringProp(
				"Default active profile. A Procfile entry with `profiles` auto-starts only when one of " +
					"them is the active profile; `gavel proc --profile <name>` overrides this."),
			"autoRestart": autoRestart,
			"maxRestarts": intWithDefault(
				"Cap on automatic restarts per process. 0 means unlimited.", 0),
			"env": mapObject(
				"Environment injected into every process, on top of the parent environment and any sibling "+
					".env file. Merged key-by-key across layers.",
				map[string]any{"type": "string"}),
			"mem": stringProp(
				"Default resident-memory cap per process (e.g. \"512Mi\", \"2g\"). Empty disables it. " +
					"A process whose group exceeds it is killed."),
			"cpu": numberProp(
				"Default sustained CPU cap per process, as a percentage (100 = one full core). " +
					"0 disables it. A process that stays above it is killed."),
		},
	)
}

func hookStepsSchema(desc string) map[string]any {
	return arrayOf(desc, object(
		"A hook step.",
		map[string]any{
			"name": stringProp("Optional display name for the step."),
			"run":  stringProp("Shell command to execute."),
		},
	))
}

func prepareStepsSchema(kind string) map[string]any {
	return arrayOf("Shell steps for the selected "+kind+" after toolchain provisioning. These replace the default build steps. An empty list disables those steps.",
		object("A preparation command.", map[string]any{
			"name":    stringProp("Optional display name for the step."),
			"run":     stringProp("Shell command to execute in the selected project."),
			"inputs":  arrayOf("Project-relative globs covering the inputs to the command. Declare with outputs to enable reuse.", map[string]any{"type": "string"}),
			"outputs": arrayOf("Project-relative files or directories the command produces. Declared outputs must be portable between checkouts on the same host.", map[string]any{"type": "string"}),
			"env":     arrayOf("Names of environment variables that affect the prepared output.", map[string]any{"type": "string"}),
		}))
}

func storageSchema() map[string]any {
	storageType := stringWithDefault("Where gavel serve stores blobs: local disk, an S3 or S3-compatible bucket, or GCS.", "local")
	storageType["enum"] = []any{"local", "s3", "gcs"}
	return object(
		"Where gavel serve keeps run results, attachments, trace stores and logs. Read from ~/.gavel.yaml "+
			"only: a repository's .gavel.yaml can't redirect storage. Unset, each kind of data stays in "+
			"its usual local directory.",
		map[string]any{
			"type":   storageType,
			"path":   stringProp("Directory for local storage. Required when type is local."),
			"bucket": stringProp("Bucket name. Required for s3 and gcs."),
			"prefix": stringProp("Prefix for every key, e.g. gavel/. A trailing slash is implied."),
			"s3": object("S3 or S3-compatible bucket. Without keys, the AWS default credential chain applies.",
				map[string]any{
					"region":       stringProp("AWS region, e.g. us-east-1."),
					"endpoint":     stringProp("Endpoint of an S3-compatible server; empty means AWS."),
					"usePathStyle": boolWithDefault("Address the bucket in the path (http://host/bucket/key), as most S3-compatible servers need.", false),
					"accessKey":    envVarSchema("Access key ID."),
					"secretKey":    envVarSchema("Secret access key."),
				}),
			"gcs": object("GCS bucket. The bucket is private, so credentials are required.",
				map[string]any{
					"endpoint":    stringProp("Endpoint of a GCS emulator; empty means Google Cloud Storage."),
					"credentials": envVarSchema("Service-account key file contents (JSON). Required."),
				}),
		},
	)
}

// envVarSchema documents a commons-db EnvVar: a literal value, or a reference resolved at startup.
func envVarSchema(desc string) map[string]any {
	keyRef := func(desc string) map[string]any {
		return object(desc, map[string]any{
			"name": stringProp("Name of the object."),
			"key":  stringProp("Key within it."),
		})
	}
	return object(desc+" Give the value directly, or where to read it from.",
		map[string]any{
			"name":  stringProp("Optional name of the variable."),
			"value": stringProp("The value itself."),
			"valueFrom": object("Where to read the value from.", map[string]any{
				"secretKeyRef":    keyRef("A key of a Kubernetes secret in gavel's namespace."),
				"configMapKeyRef": keyRef("A key of a Kubernetes config map in gavel's namespace."),
				"helmRef":         keyRef("A JSONPath key of a deployed Helm release's values."),
				"serviceAccount":  stringProp("A Kubernetes service account whose token is the value."),
				"onePassword":     stringProp("A 1Password reference, op://<vault>/<item>/<field>."),
			}),
		},
	)
}
