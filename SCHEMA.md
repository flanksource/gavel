# `.gavel.yaml` Configuration Schema

This document is the complete reference for Gavel's project/user configuration file,
`.gavel.yaml` (also accepted as `.gavel.yml`).

A machine-readable JSON Schema lives alongside this file at
[`gavel.schema.json`](./gavel.schema.json). It is generated from the Go config
types (`verify.GavelConfig`) — the source of truth — so the two never drift. An
annotated example is in [`gavel.yaml.example`](./gavel.yaml.example).

## File locations & merge order

Gavel looks for `.gavel.yaml` in three places and merges them, with later layers
overriding earlier ones:

1. `~/.gavel.yaml` — personal defaults
2. `<git-root>/.gavel.yaml` — repository config
3. `<target-dir>/.gavel.yaml` — directory config, when the target differs from the git root

Inspect the merged result for any path with:

```bash
gavel config [path]
gavel config --resolve [path] # include resolved prompt specs and effective models
```

The merge is **not** a blind overwrite. Scalars are last-write-wins, lists are
usually appended, a couple of booleans are "sticky", and `fixtures.files`
replaces rather than appends. The exact behavior per field is in the tables
below.

## Editor integration

Point your editor's YAML language server at the schema by adding a modeline to
the top of any `.gavel.yaml`:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/flanksource/gavel/main/gavel.schema.json
```

This enables inline completion, hover docs, and validation. Every object in the
schema sets `additionalProperties: false`, so an unknown or misspelled key is
flagged rather than silently ignored.

## Regenerating the schema

`gavel.schema.json` is generated; do not hand-edit it. After changing the config
types, regenerate it:

```bash
go generate .
```

A test (`verify.TestConfigSchema_GoldenMatchesCommitted`) fails if the committed
file is stale, and `verify.TestConfigJSONSchema_CoversStruct` fails if any config
field is left undocumented.

---

## Machine-wide slots

`slots` limits concurrently running test, lint and fixture command subprocesses across Gavel processes on the machine. Each command needs capacity in both its configured global pool and its configured project pool. A project is identified by the absolute git common directory, so branches and linked worktrees share one pool. A project pool requires a Git repository.

| Key | Source | Meaning |
| --- | --- | --- |
| `slots.global` | `~/.gavel.yaml` only | Maximum number of subprocesses across all projects. Project files cannot change this limit. |
| `slots.projectDefault` | `~/.gavel.yaml` only | Default maximum number of subprocesses for each repository. |
| `slots.project` | Layered project `.gavel.yaml` | Overrides `projectDefault` for this repository. The global limit still applies. |

Values are positive integers such as `8`, or percentages such as `50%` of CPU cores, rounded down with a minimum of 1. Zero, negative numbers, percentages above 100%, and other values are errors naming the configuration key. Omit a limit to leave its pool unlimited. With no slots configured anywhere, commands take no locks and retain their existing execution behavior.

For example, set machine defaults in `~/.gavel.yaml`:

```yaml
slots:
  global: 8
  projectDefault: 50%
```

Then override a repository's share in its `.gavel.yaml`:

```yaml
slots:
  project: 2
```

Exclusive OS file locks live under the user cache directory at `gavel/slots/global/` and `gavel/slots/projects/<repo-id>/`, where `repo-id` is the SHA-256 hash of the canonical git common directory. On macOS the cache is `~/Library/Caches/gavel`. Lock files record the holder PID and command. Exits, crashes and timeouts release the locks automatically; stale PID records are overwritten when the slot is next acquired. Waiting logs name the pool and its holders, and waiting time is excluded from the command's execution timeout. A caller's whole-run deadline and cancellation remain active while waiting. Configured Go runs start one package per admitted command.

## Shared process runtime

`runtime` configures every linter and test type, including fixtures. Put defaults in `~/.gavel.yaml`, then override them in a repository or invocation directory. Each file applies root `runtime`, category `lint.runtime` or `test.runtime`, then the type's runtime. Later files win even when an earlier file has a more specific override; explicit CLI/caller settings win last. `gavel config --runtime --json` shows the effective settings for each type with environment names only.

| Field | Meaning |
| --- | --- |
| `env` | Child environment map, merged by key. Empty values clear inherited values. |
| `nice` | Child priority adjustment from -20 to 19. Positive values lower priority; negative values require OS permission. The parent keeps its priority. |
| `cpu` | Aggregate sustained CPU percentage across the process tree; 100 means one core. Zero disables the cap. Sampling runs every 2 seconds and terminates after 18 consecutive high samples. |
| `mem` | Aggregate resident-memory cap, such as `2GiB` or `512MB`. Empty disables it. Memory is sampled immediately and every 2 seconds. |
| `timeout` | Positive Go duration such as `5m` for each invocation. Empty disables the inherited invocation deadline. The whole-run `test.timeout`/`--timeout` remains separate. |

Type settings live in `lint.linters.<name>` and `test.frameworks.<name>`. Test names are `go`, `ginkgo`, `jest`, `vitest`, `playwright`, and `fixture`. Each accepts `args` and `runtime`; nonempty argument lists replace inherited lists. Native arguments control tool concurrency and soft budgets, while runtime CPU/memory/deadline settings terminate processes that exceed caps. Sampling can permit short bursts beyond a cap.

Each type also accepts `prepare`: a list of `{name, run}` shell steps that `--prepare` (passed by every remote runner) runs in the work directory after `deps use` has provisioned the toolchains. A list replaces the type's built-in steps: `go generate ./...` in modules that declare `//go:generate` (go, ginkgo, golangci-lint, uir), frozen-lockfile node installs (vitest, jest, playwright, eslint, oxlint, react-doctor, tsc), and `playwright install`. `prepare: []` runs none. Unset keeps the built-in steps.

Fixtures run in process unless an explicit CPU, memory, or timeout cap is active. Capped invocations run in a supervised worker, including their setup, build, daemons, traces, and profiling. With slots enabled, timeout budgets apply to commands, while CPU and memory caps still use the worker. Environment and niceness settings alone apply to child commands without changing the parent. Fixture native arguments append to each exec step's argv. Built-in per-test deadlines alone do not trigger worker isolation.

```yaml
runtime:
  nice: 10
  mem: 2GiB
  timeout: 5m
lint:
  linters:
    golangci-lint:
      args: [--concurrency=2]
      runtime:
        env: {GOMAXPROCS: "2", GOMEMLIMIT: 1536MiB}
test:
  frameworks:
    go:
      args: [-p=2]
    vitest:
      args: [--maxWorkers=2]
    fixture:
      runtime: {timeout: 2m}
```

Run `gavel lint --dry-run` or `gavel test --dry-run` to inspect resolved commands and runtime settings. Dry-run output prints environment names, without values. Go and Ginkgo retain a native timeout with headroom for failure diagnostics. Defaults are five minutes per linter and ten minutes per test subprocess when no runtime deadline is authored.

## `ai`

The base Captain spec every AI operation inherits and overrides field-wise:
model, prompt, workspace, permissions, environment, and runtime defaults. There
is no built-in default model — set `ai.model` here, or `ai.defaultModel` in
`~/.captain.yaml`. A run that finds neither stops and tells you to run
`gavel configure`.

```yaml
ai:
  model: claude-sonnet-5
  effort: high
```

## Prompt overrides

Every registered AI prompt accepts a bare string, an `inline` value, or a `file`
reference. A string is complete dotprompt `.prompt` source. `inline` may also be
a structured Captain `api.Spec`; in that form `prompt.user` becomes the template
body and the remaining fields become prompt frontmatter. Relative files resolve
against the `.gavel.yaml` layer that declared them, and a missing or malformed
file is an error.

```yaml
todos:
  plan:
    prompt:
      system: You produce implementation plans.
      user: Plan this work: {{{body}}}
    model: claude-sonnet-5
    effort: high

commit:
  message:
    file: .gavel/prompts/commit-message.prompt
```

The prompt override paths are `commit.message`, `commit.summary`,
`commit.grouping`, `lint.fix`, `pr.content`, `pr.fix`, `todos.run`,
`todos.plan`, `todos.triage`, `todos.triageNew`, `todos.merge`, `status.summary`, and
`test.outlineSummary`.
Use `gavel config --resolve` (`-r`) to see each
prompt's built-in/inline/file source, complete body, declared Captain spec, and
effective model/backend. Structured `--json`/`--yaml` output has the shape
`{config, prompts}`.

## `lint`

Settings for `gavel lint`.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `lint.ignore` | object[] | `[]` | appended | Rules that suppress matching violations (see below). |
| `lint.ignore[].rule` | string | — | — | Match the violation's rule ID. Accepts literals, `*` globs (`"acme-*"`), and `!`-prefixed negations. |
| `lint.ignore[].source` | string | — | — | Match the emitting linter (`golangci-lint`, `eslint`, `betterleaks`, …). Same matcher syntax as `rule`. |
| `lint.ignore[].file` | string | — | — | Match the violation's file path using doublestar globs (`"pkg/**/*.go"`). |
| `lint.linters.<name>.enabled` | bool | linter default | later layer wins per linter | Force a linter on/off. Omit to use the linter's built-in default. |

An ignore rule matches only when **every** populated field matches; an empty
rule (no `rule`/`source`/`file`) never matches.

## `commit`

Settings for `gavel commit`.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `commit.message` | prompt override | built-in | field-wise over `ai` | AI spec for commit-message generation. |
| `commit.grouping` | prompt override | built-in | field-wise over `ai` | AI spec for AI commit grouping (`gavel commit -G`). |
| `commit.summary` | prompt override | built-in | field-wise over `ai` | AI spec for naming and summarising a group of commits. |
| `commit.maxCommits` | int | `0` | last non-zero wins | Cap on how many commits AI grouping may produce. `0` uses the built-in default. |
| `commit.types` | string[] | `[]` | replaces | Conventional-commit types AI message generation may choose from. Empty allows every type. |
| `commit.hooks` | object[] | `[]` | appended | Hooks run before the commit is written (see below). |
| `commit.hooks[].name` | string | — | — | Display name for the hook. |
| `commit.hooks[].run` | string | — | — | Shell command to execute. |
| `commit.hooks[].files` | string[] | — | — | Glob filter; the hook runs only if a staged file matches. Runs unconditionally when omitted. |
| `commit.gitignore` | string[] | `[]` | appended + deduped | Extra ignore globs applied when selecting files to commit. |
| `commit.allow` | string[] | `[]` | appended + deduped | Paths allowed through even when a broader `commit.gitignore` glob matches (e.g. generated artifacts you intentionally commit). |
| `commit.precommit.mode` | mode | `prompt` | last non-empty wins | Gate for `commit.gitignore` prompts and linked-dependency checks (`package.json` `file:`/`link:` refs and `go.mod` replace directives pointing outside the repo). |
| `commit.lint.enabled` | bool | `false` | later layer wins | Run every non-secrets linter over the staged file set before committing. Overridden per run by `--lint`. |
| `commit.lint.secrets` | bool | `true` | later layer wins | Run the betterleaks/secrets linter before committing. Overridden per run by `--lint-secrets`. |
| `commit.tidy.enabled` | bool | unset (on only with `-p`) | later layer wins | Run `go mod tidy` in every Go module whose go.mod is staged and stage the resulting `go.mod`/`go.sum` changes. When unset, tidy runs only for `gavel commit -p`. Overridden per run by `--tidy`. |

### `mode` values

`commit.precommit` takes a `mode`:

| Value | Behavior |
| --- | --- |
| `prompt` | Ask before committing (the default). |
| `fail` | Hard-fail the commit when the check triggers. |
| `skip` | Bypass the check. |
| `false` | Alias for `skip`. |

## `fixtures`

Fixture-test discovery for `gavel test`.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `fixtures.enabled` | bool | `false` | sticky — once true in any layer, stays true | Auto-discover fixture files when running `gavel test`. |
| `fixtures.files` | string[] | `["**/*.fixture.md"]` | later non-empty list **replaces** earlier list | Globs used to discover fixtures. |

## `checks`

Post-completion check loop inside `gavel todo run`: after an agent reports
done, gavel runs the configured tests/lint and feeds any failures back to the
same agent session, re-running until they pass or `todos.run.workflow.verify.maxIterations` is reached.
Opt-in — runs only when enabled here or by a TODO's frontmatter `checks` block;
there is no per-run flag. Frontmatter overrides these project defaults. Omit `test`
to skip tests and `lint` to skip linting; when enabled with neither set, both run
against changed files.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `checks.enabled` | bool | unset (off) | later set value wins | Append the check steps to every todo's definition of done. A TODO's frontmatter `checks` block can force them on for that todo. |
| `checks.test` | object | — | later non-nil replaces | `gavel test` options for the check run. Omit to skip tests. |
| `checks.test.paths` | string[] | — | — | Package paths to test. Empty discovers all. |
| `checks.test.changed` | bool | `false` | — | Only test packages affected by the agent's changes. |
| `checks.test.timeout` | string | — | — | Global wall-clock deadline (e.g. `5m`). |
| `checks.lint` | object | — | later non-nil replaces | `gavel lint` options for the check run. Omit to skip linting. |
| `checks.lint.linters` | string[] | — | — | Linters to run. Empty runs every detected linter. |
| `checks.lint.changed` | bool | `false` | — | Only report new violations versus the base ref. |
| `checks.lint.timeout` | string | — | — | Per-linter deadline (e.g. `5m`). |

### Who grades the definition of done

A TODO's acceptance criteria are marked by an LLM checklist step, and the spec it
runs as is resolved separately from the agent that did the work — a run never
grades itself. The chain, highest first:

```
request (a `gavel todo check` flag or the dashboard's verification payload)
  → .gavel.yaml todos.verify
  → .gavel.yaml ai:
  → captain
```

`todos.verify` is a Captain `api.Spec` (model, budget, permissions — no prompt:
the checklist is generated from the criteria). The built-in default names **no
model**: it only pins the run mode to agentic (`api.ModeAgent`), because the
grader is told to inspect the change with its own tools and a mode that cannot
read the diff would still return confident-looking verdicts. Which model runs
under that mode comes from configuration like every other operation — first
`.gavel.yaml`, then `~/.captain.yaml` — and a repo that configures neither fails
loudly, telling you to run `gavel configure` or `captain configure`, rather than
silently seeding a specific model.

```yaml
ai:
  model: claude-haiku-4-5   # every other AI operation
todos:
  verify:
    model: claude-code-opus  # …but grade the definition of done with this
    budget:
      maxTurns: 20
```

## `todos`

Settings for `gavel todo run`, `gavel todo check`, and the todo lifecycle.
See [MANUAL.md](MANUAL.md#gavel-todos) for the lifecycle model itself (steps,
`when` predicates, `outcomes`) and the CLI flags that drive it.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `todos.run` | prompt spec | see below | field-wise override | AI spec for the `run` (implement) step. Overrides the `ai:` base field-wise. |
| `todos.plan` | prompt spec | see below | field-wise override | AI spec for the `plan` step (read-only investigation that produces a reviewable plan). |
| `todos.triage` | prompt spec | see below | field-wise override | AI spec for the `triage` step: a read-only pass that compacts a TODO's description and reviews its verification fixture. Auxiliary — never picked automatically, only run with `--step triage`. |
| `todos.triageNew` | prompt spec | `api:luna:high` | field-wise override | AI spec for `triage.new` after creation. Gives the new TODO a specific title and taxonomy labels through the todo tools and searches the workspace for duplicates; closing it as a duplicate or merging it (`todo_close`, `todo_merge`) asks for approval, while relabelling, linking and parenting do not. |
| `todos.merge` | prompt spec | see below | field-wise override | AI spec for the merge prompt behind `gavel todo merge`: a one-shot pass that folds several TODOs into one title, body, verification fixture and plan. It records no run, so it is not a lifecycle step. |
| `todos.verify` | Captain `api.Spec` | `{model: {mode: agent}}`, no model name | field-wise override | Spec the `verify` step (and `gavel todo check`) grades the definition of done as. No `prompt:` field — the checklist is generated from the TODO's acceptance criteria, not a template. |
| `todos.checkConcurrency` | int | `4` | last non-zero wins | How many TODOs `gavel todo check` (and the verification phase after a bulk triage) checks at once. |
| `todos.timeout` | string (Go duration) | unset | last non-empty wins | Wall-clock deadline for a lifecycle step run. A context constraint, not an ordinary spec field — it can only ever lower a budget a step or prompt asked for, never raise one. When nothing in the resolved spec sets a budget timeout at all (this key included), the host stamps its own `30m` ceiling as a last resort. |
| `todos.baseUrl` | string | `""` | last non-empty wins | Absolute origin this gavel dashboard is reachable at (e.g. `https://gavel.example.com`). TODO bodies store attachments as server-relative links; pushing a TODO to an external tracker rewrites them against this origin. |
| `todos.lifecycle` | object | the embedded lifecycle | merged by step name over the built-in lifecycle | Overrides the built-in todo lifecycle. See below. |
| `todos.steps.<name>` | Captain `api.Spec` | unset | field-wise override | Project-level spec layer for a custom lifecycle step (one declared under `todos.lifecycle.steps`), sitting exactly where `todos.run` sits for the built-in run step: above the step's own `spec:` declaration, below the todo's `llm:` block. Naming a built-in step here (`run`, `plan`, `triage`, `verify`) is an error — those keep their typed blocks above. |

`todos.run`, `todos.plan`, `todos.triage`, and `todos.merge` are prompt specs (bare string,
`inline`, or `file`, same as the other prompt-override fields — see [Prompt
overrides](#prompt-overrides) above). `todos.verify` is a plain Captain spec: it
has no prompt template to override, so a `file:` form here would be a silent
no-op.

### `todos.lifecycle`

Overrides the built-in todo lifecycle (`todos/lifecycle/todos.yaml`): which
prompt runs when, and which status its result lands the todo in. Either a
`file:` path (a lifecycle YAML document, relative to the project root) **or**
an inline `name`/`subject`/`steps` — the two forms are mutually exclusive, and
a config that sets both fails to load rather than silently dropping the inline
definition. A step named like a built-in step (`plan`,
`verify`, `run`, `triage`) replaces it wholesale; a new name is appended. A
`verify` step must survive the merge — every lifecycle must declare one.

| Key | Type | Description |
| --- | --- | --- |
| `todos.lifecycle.file` | string | Path to a lifecycle YAML document, relative to the project root. |
| `todos.lifecycle.name` | string | Name of the lifecycle; defaults to the built-in `todos`. |
| `todos.lifecycle.subject` | map[string]string | Extra subject declarations a custom step's predicates may read, field → CEL type (`string`, `bool`, `int`, `double`, `dyn`, `list<string>`, `list<dyn>`, `map<string,dyn>`). |
| `todos.lifecycle.steps` | object[] | Steps to replace or add: `{name, prompt, events, tools, when, inputs, spec, outcomes, auxiliary}`. `events` is the non-empty, unique vocabulary of the step's result event (`verify` must declare exactly `[passed, failed]`); `tools` names the todo tool sets the step runs with (`todos`, `ask`, `pr`; `verify` takes none). `outcomes` is a list of `{status, when}` pairs evaluated in order — first true wins, none true is an error. |

A custom step carries its own run configuration inline under its `spec:` field
in `todos.lifecycle.steps`; `todos.steps.<name>` (above) is the per-project
layer on top of that declaration, so a lifecycle file can be shared while each
project picks the model, budget or permissions its custom steps run with.

See [`gavel.yaml.example`](./gavel.yaml.example) for a worked `todos.lifecycle`
example with a custom step.

### Retired keys

A `.gavel.yaml` still declaring one of these loads, warns, and ignores the
value — the setting is silently inert, so the warning names where it went:

```
.gavel.yaml: unknown field commit.summaryPrompt (renamed to commit.summary)
```

The table lives in `verify.LegacyConfigFields`, and every replacement in it is
checked against the live config structs by
`TestGavelConfigDecoding`, so it cannot drift from the code.

| Retired key | Replacement |
| --- | --- |
| `verify` | the top-level `ai:` spec and `todos.verify` |
| `commit.messagePrompt` | `commit.message` |
| `commit.groupingPrompt` | `commit.grouping` |
| `commit.summaryPrompt` | `commit.summary` |
| `commit.prContentPrompt` | `pr.content` |
| `commit.linkedDeps` | `commit.precommit` |
| `commit.model` | `ai.model` |
| `commit.groupModel` | `commit.grouping.model` |
| `commit.compatibility`, `commit.compatibilityPrompt`, `commit.functionalityRemovedPrompt` | nothing — compatibility analysis no longer runs |
| `status.summaryPrompt` | `status.summary` |
| `test.outlineSummaryPrompt` | `test.outlineSummary` |
| `todos.runPrompt` | `todos.run` |
| `todos.planPrompt` | `todos.plan` |
| `todos.driver` | `ai.model` with the compact `mode:model:effort` form, e.g. `ai.model: "cli:opus:high"` |
| `todos.prompts` | a lifecycle step under `todos.<step>` |
| `todos.groupBy` | nothing — grouping was removed; runs dispatch per todo |
| `todos.approvals` | `permissions.mode: default` on the step (the dashboard brokers each tool call) |
| `checks.maxIterations` | `todos.run.workflow.verify.maxIterations` |

## `ssh`

SSH post-receive hook / push backend.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `ssh.cmd` | string | `gavel test --lint` | last non-empty wins | Command run by the push hook in place of the push's test and lint jobs. It takes no push options: a push that sets `gavel.*` selectors against it is refused. An empty override inherits the parent value. |
| `ssh.test` | string | `gavel test` | last non-empty wins | Shell command template run for a push's test job, e.g. `oipa-cli test --deploy-tree {{.Dir}} {{with .Tags}}--labels {{.}}{{end}}`. Fields `Dir`, `Kind`, `Frameworks`, `Linters`, `Tags`, `ChangedFiles`, `Paths`, `Focus`, `Timeout` are shell-quoted, and empty when the push did not set them. |
| `ssh.lint` | string | `gavel lint` | last non-empty wins | Shell command template run for a push's lint job; same fields as `ssh.test`. |

## `remote`

Offload test frameworks and linters to remote `gavel ssh serve` runners. Rules are evaluated in order: each framework or linter goes to the runner of the first rule that lists it and whose `paths` and `when` pass; anything no rule claims runs locally. `--remote <runner>` sends everything to one runner. An unknown runner, an invalid glob, or a `when` that fails to compile, evaluate, or yield a bool fails the run.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `remote.runners.<name>.url` | string | — | runner replaced wholesale per name | `ssh://host[:port]`, optionally with a `/<repo>` or `/<owner>/<repo>` path that names the repository only for a checkout without a git `origin`; port defaults to 22. |
| `remote.runners.<name>.identity` | string | ssh-agent | runner replaced wholesale per name | Private key path used to authenticate. |
| `remote.runners.<name>.knownHosts` | string | `~/.ssh/known_hosts` | runner replaced wholesale per name | known_hosts file used to verify the host key. |
| `remote.rules[]` | list | `[]` | appended | Each rule: `name`, `runner` (required), `frameworks`, `linters`, `paths` (doublestar globs; at least one changed file must match, so a rule with paths never matches a run with no changed files), `when` (CEL bool over `changed`, `frameworks`, `linters`, `os`, `ci`, `env`). |

## `pre` / `post`

Top-level hook steps. `pre` runs before the main test/lint pipeline (in
declaration order); `post` runs after as non-blocking cleanup/reporting whose
failures are logged but do not replace the main result.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `pre` / `post` | object[] | `[]` | appended in load order (home → repo → cwd) | List of hook steps. |
| `pre[].name` / `post[].name` | string | — | — | Optional display name for the step. |
| `pre[].run` / `post[].run` | string | — | — | Shell command to execute. |

## `secrets`

betterleaks / gitleaks secret-scanning orchestration. Rule authoring lives in
the TOML files themselves; Gavel only discovers and merges them.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `secrets.disabled` | bool | `false` | sticky OR — once true in any layer, stays true | Disable the betterleaks linter even when the binary is on `PATH`. |
| `secrets.configs` | string[] | `[]` | appended + deduped | Additional `.betterleaks.toml` / `.gitleaks.toml` paths to merge in, beyond those discovered in the home dir, git root, and cwd. Relative paths resolve against the `.gavel.yaml` directory. |

## `storage`

Where `gavel serve` keeps run results, attachments, trace stores and logs. It is
read from `~/.gavel.yaml` only: a repository's `.gavel.yaml` can't redirect
storage. Unset, each kind of data stays in its usual local directory.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `storage.type` | `local` \| `s3` \| `gcs` | `local` | home config only | Local disk, an S3 or S3-compatible bucket, or GCS. |
| `storage.path` | string | — | home config only | Directory for local storage. Required when `type` is `local`. |
| `storage.bucket` | string | — | home config only | Bucket name. Required for `s3` and `gcs`. |
| `storage.prefix` | string | — | home config only | Prefix for every key, e.g. `gavel/`. A trailing slash is implied. |
| `storage.s3.region` | string | — | home config only | AWS region. |
| `storage.s3.endpoint` | string | — | home config only | Endpoint of an S3-compatible server; empty means AWS. |
| `storage.s3.usePathStyle` | bool | `false` | home config only | Address the bucket in the path, as most S3-compatible servers need. |
| `storage.s3.accessKey` / `secretKey` | EnvVar | — | home config only | Keys. Without them, the AWS default credential chain applies. |
| `storage.gcs.endpoint` | string | — | home config only | Endpoint of a GCS emulator; empty means Google Cloud Storage. |
| `storage.gcs.credentials` | EnvVar | — | home config only | Service-account key file contents (JSON). Required: the bucket is private. |

An EnvVar is either `{value: ...}` or `{valueFrom: ...}` naming a Kubernetes
`secretKeyRef` / `configMapKeyRef` (`name`, `key`), a `helmRef`, a
`serviceAccount`, or a 1Password `onePassword` reference (`op://vault/item/field`).

```yaml
storage:
  type: s3
  bucket: gavel-blobs
  prefix: gavel/
  s3:
    region: us-east-1
    accessKey: {valueFrom: {secretKeyRef: {name: gavel-s3, key: access-key}}}
    secretKey: {valueFrom: {secretKeyRef: {name: gavel-s3, key: secret-key}}}
```

## `approvals`

Where, besides the dashboard, a person may answer an agent that waits for
approval. It is read from `~/.gavel.yaml` only: a repository's `.gavel.yaml`
can't choose who approves.

| Key | Type | Default | Merge | Description |
| --- | --- | --- | --- | --- |
| `approvals.duo.host` | string | — | home config only | API hostname of a Duo Auth API application. Required. |
| `approvals.duo.integrationKey` | string | — | home config only | Integration key of the application. Required. |
| `approvals.duo.secretKey` | EnvVar | — | home config only | Secret key of the application. Required. |
| `approvals.duo.user` | string | — | home config only | Duo username of the person to ask. Required. |

---

## Minimal example

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/flanksource/gavel/main/gavel.schema.json
ai:
  model: claude-sonnet-5

commit:
  hooks:
    - name: gofmt
      run: gofmt -w ./...
      files:
        - "**/*.go"
  precommit:
    mode: prompt

fixtures:
  enabled: true

secrets:
  disabled: false
```

See [`gavel.yaml.example`](./gavel.yaml.example) for a fully annotated example
covering every section.
