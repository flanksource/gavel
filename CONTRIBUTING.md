# Contributing to Gavel

Gavel's user documentation and website live in [docs](docs/README.md). Agent-specific rules live in [AGENTS.md](AGENTS.md).

## Development commands

```bash
task build       # build binary (also: make build)
task test        # run all tests
task test:unit   # run unit tests only
task lint        # run linters
task fmt         # format code
task ci          # fmt + lint + test + build
```

## macOS menu bar

The Wails application is a separate Go module in `gavel-menu-bar/`. Use `make menu-bar` on macOS with Xcode command line tools to build `.bin/gavel-menu-bar`. The target uses CGO and resolves dependencies from the companion's own module. `make build` builds the CLI independently. `task build:prod` builds both programs on macOS, and `make install` installs both together.

Run `.bin/gavel serve --menu-bar` to start both processes or `.bin/gavel-menu-bar --url http://localhost:9092` to attach to a running dashboard.

## Local editor frontend

The editor uses `@flanksource/clicky-ui` from the sibling `../clicky-ui/packages/ui` checkout through a `workspace:*` dependency. Vite and TypeScript resolve the package's built exports. Build Clicky UI after changing its source.

Use `make build` for the Go binary. Run `go run ./cmd/gavel serve --dev` or `go run ./cmd/gavel edit --dev` to start a frontend from source. Deps prepares the Node and pnpm workspace when it starts Vite.

Use `task ui:bundle` to build or refresh the local static assets. A plain `make build` binary automatically serves `.bin/web-assets/dist` from the Gavel checkout when present. If the directory is absent, Gavel resolves the checkout’s release bundle. Set `GAVEL_WEB_ASSET_DIR` to select another directory, such as `.bin/web-assets-debug/dist` after running `task ui:bundle UI_PROFILE=debug`.

For frontend-only checks after Clicky UI has been built:

```sh
corepack pnpm --dir editor/ui install --frozen-lockfile
corepack pnpm --dir editor/ui run check
corepack pnpm --dir editor/ui test
corepack pnpm --dir editor/ui run build
```

## Documentation application

```bash
cd docs
pnpm install --frozen-lockfile
pnpm run dev         # http://localhost:5190
pnpm run build       # type-check + production build into dist/
pnpm run preview     # serve static pages at http://localhost:5190
pnpm run test        # vitest unit tests
pnpm run lint        # TypeScript checks
```

The documentation application uses Rspress 2 and requires Node.js 22.12 or newer. `docs/rspress.config.ts` owns site configuration, search, and routing. Documentation lives in `docs/content/docs/**/*.mdx`; frontmatter `parent` creates the sidebar hierarchy and `order` sorts siblings. Service guides retain filename-based `/docs/service-*` URLs despite their nested source directory. Parents must name an existing doc slug; missing parents, duplicates, and cycles fail validation. Parent pages list their children through Rspress page metadata. Dedicated pages cover every framework, linter, and registered fixture kind. The configuration reference imports the canonical root `gavel.schema.json`, and fixture references use `docs/src/data/fixtures.schema.json`; service-entry definitions are included in the generated fixture bundle. Rspress emits schema downloads from the same imports. `SchemaViewer` from `@flanksource/clicky-ui/data` renders expandable objects, array items, maps, variants, constraints, and referenced types.

When fixture kinds or command options change, regenerate the fixture bundle from the checked-out source. From the repository root:

```bash
go run ./cmd/gavel fixtures --schema > docs/src/data/fixtures.schema.json
```

Regenerate `gavel.schema.json` using the repository's existing `go generate .` workflow when its configuration schema changes. Do not hand-edit either generated JSON artifact.

The downloadable Markdown, YAML, and JSON smoke fixtures under `docs/content/public/examples/` are runnable without a database, AI runtime, or network service. From the repository root:

```bash
gavel fixtures docs/content/public/examples/smoke.fixture.md docs/content/public/examples/smoke.fixture.yaml docs/content/public/examples/smoke.fixture.json
```

From `docs/`, run `pnpm run test` and `pnpm run build` to validate the documentation loader, schema rendering, TypeScript, and MDX compilation. Use `agent-browser` against the local development or preview server to check navigation, schema links/downloads, and table layout.

Documentation screenshots and screencasts live in `docs/content/public/media/`. Capture browser UI with `agent-browser`, use a replayed run for stable examples, and inspect the output for machine-specific paths or credentials before linking it from MDX.

## Website environment and deployment

Create `docs/.env.local` (git-ignored) for local development, and set the same keys in Vercel project settings for deploys:

| Variable             | Required | Purpose                                              |
|----------------------|----------|------------------------------------------------------|
| `RESEND_API_KEY`     | yes      | Resend API key — waitlist confirmation email + audience subscribe |
| `RESEND_AUDIENCE_ID` | yes      | Resend audience (mailing list) id for waitlist       |
| `KV_REST_API_URL`    | yes      | Vercel KV URL — waitlist source-of-truth             |
| `KV_REST_API_TOKEN`  | yes      | Vercel KV read/write token                           |

Client code never reads these — they are accessed only from `api/waitlist.ts`.

1. Create a Vercel project; set **Root Directory** to `docs`.
2. Add the env vars above under Project Settings → Environment Variables.
3. Point `gavel.flanksource.com` at the Vercel project via DNS CNAME.
4. Push to the default branch — Vercel builds and deploys automatically.

## PostgreSQL integration testing

Gavel integration tests use `github.com/flanksource/commons-db/dbtest`. With `COMMONS_DB_URL` unset, dbtest starts or reuses a non-durable local PostgreSQL test server on port 7432 under `os.TempDir()/commons-db`. Its process and extracted binaries survive individual tests and subsequent test runs. The normal Go and operating-system temporary-directory configuration determines this location.

Each test leases an empty, isolated database. `Options.Name` labels the lease; omit `Options.DataDir` to share the default server. Open Gavel and Captain through their existing migration entry points using the leased `DSN()`. Migration tests still apply migrations themselves rather than cloning an already migrated schema.

Use `dbtest.ForT(t, dbtest.Options{Name: "gavel_example"})` for standard Go tests, or `dbtest.ForGinkgo(dbtest.Options{Name: "gavel_example"})` in a Ginkgo spec or setup node. Acquire the lease before opening consumer pools and register pool cleanup afterward, so pools close before the lease is released. A Ginkgo lease acquired in `BeforeAll` lasts for its ordered container. Both adapters release their test database automatically; they leave the shared server running. `dbtest.Open` returns a cleanup function for explicitly owned leases.

Run the database integration packages from the Gavel root:

```bash
env -u COMMONS_DB_URL -u COMMONS_DB_CREATE go test -count=1 ./internal/database ./internal/database/todoprojection ./internal/taskhistory ./todos/native ./todos/runtime ./todos/portable
```

Run only the shared-server regressions:

```bash
env -u COMMONS_DB_URL -u COMMONS_DB_CREATE go test ./todos/native -run '^TestNativePlanCreation$' -ginkgo.focus 'shared PostgreSQL test server' -count=1 -v
```

For an external disposable test server, set `COMMONS_DB_URL` to its PostgreSQL connection URL and leave `COMMONS_DB_CREATE` unset or set it to `true`. The account must be able to create and drop test databases. Never use `COMMONS_DB_CREATE=false` for this suite: its migration tests intentionally alter schemas, and that setting uses the supplied database directly. The server must contain only disposable test data.

Each migration also compares functions, views and triggers in a temporary shadow PostgreSQL. By default it downloads and starts one, which is slow and fails as root. To speed up a test run, or to run as root, set `SHADOW_SERVER_URL` to a server with the same PostgreSQL major version as the test server (17 for the default one), as a `postgres://` URL without a database, and run the tests with `GOFLAGS=-exec=$PWD/.github/scripts/go-test-shadow.sh`. The script gives each test binary its own shadow database. It needs `psql` on the `PATH`, a URL without a query string, and a server that accepts connections without TLS. As root, also set `COMMONS_DB_URL` to an external test server, because the embedded one does not start as root either. CI runs this way.

A migration takes seconds, so a test that only needs the schema should not run one. Pass `databasetest.Migrated(name)` (`internal/database/databasetest`) instead of `dbtest.Options` to get a copy of a database that is already migrated, and open it without `database.WithMigrations`.

Application-owned embedded PostgreSQL startup is separate from these leases. Test cleanup releases only its database; it must never stop the shared server or change its configuration.

## Database schema

Gavel's schema is in `internal/database/schema`. `tables/` (HCL) and `definitions/` (functions, views and triggers, one per file) say what the database should hold: edit them in place and a migration works out the change. `scripts/` holds SQL that runs once, such as backfills. A script is recorded by file name and content, so renaming or editing one runs it, and every script that depends on it, again on existing databases.

A migration drops any function, view or trigger in the `public` schema that is not declared, including ones created by hand. Keep your own in another schema.

## Schema generation

`gavel.schema.json` is generated; do not hand-edit it. After changing the config
types, regenerate it:

```bash
go generate .
```

A test (`verify.TestConfigSchema_GoldenMatchesCommitted`) fails if the committed
file is stale, and `verify.TestConfigJSONSchema_CoversStruct` fails if any config
field is left undocumented.

---

## Architecture

- `testrunner/` — the engine. `runner.go`/`streamer.go` drive runs; `parsers/` defines the result
  model (`Test`, `TestSummary`) and rendering; `runners/` are per-tool adapters; `registry.go`,
  `selector.go`, `outline/`, `history/` handle discovery/replay; `tree_builder.go` rolls child status
  up to parents.
- `testrunner/ui/` — the React/Vite test-runner dashboard, published as `@flanksource/gavel` (subpath
  export `./testrunner`). It produces **two** build outputs: `dist/testui.js` (the `//go:embed`-ed
  single bundle) and `dist/lib/*` (the consumable library: `index.js`, `testrunner.js`, `.d.ts`).
- `fixtures/` — the fixture runner; `fixtures/kinds/*` and `fixtures/types/` are the step kinds. A kind records what its run produced on its `*fixtures.StepContext` as it goes: `Stdout()`/`Stderr()` for output (a process's pipes, a SQL program's PRINT messages), `SetDetail(key, value)` for structured detail the UI renders (a query step's `query` record), `SetCommand(command, cwd)` and `Progress(done, total)`. Each call is kept for the result, streamed to the live progress node, and mirrored onto the step's clicky task when it runs as one (the Runner's per-fixture tasks; `RunNodes` has none). The runner folds the record into every attempt's result, whether `Execute` returned an error or not, filling only what the kind left empty — so a kind does not rebuild its evidence on an error path.
- `models/`, `linters/`, `service/`, `serve/`, `status/`, `cmd/`, `ai/`, `docs/` — data model, lint
  adapters, server, status reporting, CLI, AI helpers, and the landing site.

### GitHub collections

Use `github/resource.Read` for GitHub data and keep transport calls inside the loader. Resolve the caller's current repository grant and credential before looking up a record. Use `Options.ForInstallation` for installation-scoped reads so token renewal preserves the cache. A forced read revalidates upstream, while a cold read may use an authorized durable record. Use `resource.Peek` to check for an existing snapshot without triggering a load. The dashboard registry reports per-organization tier statistics and keeps GitHub payloads and keys private.

The dashboard shares its Clicky store with the GitHub loaders. Set `GAVEL_CACHE_URL` to a Valkey URL to share records between processes. With no URL, records live in the process. PR activity refreshes every 30 seconds while active and every 5 seconds while viewed. The ten-day PR watch window and 30-minute detail residency window control separate collections. GitHub reads take a `resource.LoadContext`, which only a collection hands its loader, so a read cannot bypass the cache. `github/limits.go` classifies every request by route and checks it against rate limits kept in the same store: GitHub counts several budgets under the name `core`, so the route decides what stops together. Scheduled refreshes stop at 20% of a budget and other reads at 2%. Run several local servers with one `GAVEL_CACHE_URL`, or each spends the budget without knowing what the others used.

### GitHub Actions artifacts and job logs

`github.DownloadArtifact` opens a Clicky blob cache under the Gavel cache directory at `github/artifacts`. Set `Options.ArtifactCacheDir` to isolate a local cache. Keys include the organization, API endpoint, installation identity or credential digest, repository and artifact ID. A local hit needs no provider content read.

With a configured database, run `gavel serve` to apply the artifact schema. A local miss checks `commons-db/artifact` before downloading from GitHub. PostgreSQL holds metadata and checksums. The ZIP streams to the global `storage` backend from `~/.gavel.yaml` or the Gavel cache directory under `blobs/artifacts/<tenant>/`. An artifact store attached to the request context takes precedence. With no attached store, `GAVEL_DB=off` selects local caching only.

A validated download must finish provider writeback before Clicky publishes the local file. Confirmed corruption triggers one new download. Other provider errors reach the caller. `GAVEL_GITHUB_CACHE_RETENTION` accepts a Go duration and defaults to 30 days. Clicky prunes local files separately from the server's retention pass for the `github-actions-zip` and `github-actions-job-log` artifact kinds. Running jobs stream fresh logs. Completed jobs reuse the immutable log and apply each requested tail when reading it.

Todo attachments use the same store under the `todo-attachment` kind, through the store `gavel serve` attaches to each request's context. A todo form's upload expires after a day unless a saved todo body or comment links it, which claims it in the same transaction. Uploads through `/api/todos/attachments` never expire. Storing attachments needs a configured database.

Run the disposable PostgreSQL and local HTTP server test from the Gavel checkout.

```sh
gavel test --skip-hooks --framework ginkgo github/resource -- -race
gavel test --skip-hooks --framework ginkgo github/artifact_provider_ginkgo_test.go github/job_logs_ginkgo_test.go pr/ui/job_logs_ginkgo_test.go
```

## Test result model

`parsers.Test` carries independent state flags, **not** a single enum — get the precedence right:

- **Pending** = queued / not yet started → static hollow `codicon:circle-large-outline` (gray).
- **Running** = started, unfinished → blue `svg-spinners:ring-resize` spinner. Distinct from Pending
  (before the flag existed the two states read inverted). `Test.Sum()` and the TS
  `sum()`/`sumNonTaskTests()` count Running separately, and `TestSummary` carries it.
- **Warned** (amber) = a soft failure that **never** flips a parent to Failed (a failed child still
  does). In `Test.Sum()` the order is Failed → Warned → Skipped; `tree_builder.go`
  `propagateFailureStatusRecursive` raises `Warned` only under `!Failed`, so amber never masks red. TS
  mirrors this: `statusIcon`/`statusColor`/`testStatus` put the `warned` branch *after* `failed`.
- Prefer the `StatusCounts` helpers (`emptyCounts`/`addCounts`/`countsFromSummary`/`countsFromLeaf`)
  in `testrunner/ui/src/utils.ts` over re-inlining count literals.

## Web assets and Go consumers

Release CI builds changed frontends, publishes one package to GitHub Packages, and stages the verified files before compiling official binaries with `gavel_embed_assets`. A release tag stores the package pin and input fingerprints in `internal/webassets/assets-release.json`.

From a source checkout, Gavel uses Deps to select the latest asset release from the checkout's Git history. Set `GAVEL_WEB_ASSET_PIN` to a specific pin file, or to a local bundle directory (a checkout's `.bin/web-assets` or its `dist`) to serve it from any directory, or set `GAVEL_WEB_ASSET_TAG=bundle` to resolve the current registry tag. Asset loading reports the version used.

When the local build tree is no longer needed, remove `.bin/web-assets`. Deps keeps resolved packages under `deps-assets` next to the pnpm store. Remove unused unpacked entries there independently of `pnpm store prune`. Keep versions referenced by supported release tags available for reinstall and rollback. To roll back a release's assets, publish a release manifest that uses the earlier verified pin.
- **The frontend has two builds — `build` ≠ `build:lib`.** `pnpm run build` emits only the embed
  bundle (`dist/testui.js`); the consumable library (`dist/lib/testrunner.{js,cjs,d.ts}`, used via the
  `./testrunner` subpath) comes from `pnpm run build:lib` (`vite -c vite.lib.config.ts`, ESM +
  `--mode cjs`). A consumer that links `testrunner/ui` via a `file:` dep and runs its own
  `pnpm install` re-copies the package from *current source state* — if `dist/lib/` is missing the
  store copy ends up dist-less and the consumer's `tsc -b` fails with `Cannot find module
  '@flanksource/gavel/testrunner'`. Always `build:lib` before reinstalling downstream.
- **Multi-run servers compose; `Server` stays single-run.** Concurrent runs are served by
  `testrunner/ui/multiserver.go` `MultiServer`, which holds one ordinary `*Server` per runID:
  `BeginRun(runID, kind) *Server` returns it and `Handler()` strips the leading path segment as the
  runID before delegating to `srv.Handler()`. `Server.Done()` lets a MultiServer evict only finished
  runs (cap + idle-TTL, done-runs only, never a live run). The React `useTestRun` hook takes an
  optional `runId` that scopes every request URL to `${base}/${runId}/api/...`. Keep `Server`
  single-run — don't make it run-keyed.

## Captain lifecycle ownership

The following is the implementation record dated 2026-09-28. Historical verification results describe that checkout; they are not claims about today's build.

Status: implemented in the local Captain and Gavel checkouts, updated 2026-09-28. Focused tests, Captain race tests, both builds, Captain lint, and a read-only dashboard smoke check pass. Broader Gavel tests and lint have failures outside this approval seam; an interactive approval was not created against the existing local TODO database.

### Problem and owner boundary

An attended TODO run previously asked Gavel's dashboard to construct an approval broker before `promptrun.Run` admitted the Captain prompt run. The broker read that run back from Captain's store to recover its approval timeout. When the row had not been admitted yet, dispatch failed with `step run: run <id> was not admitted: captain prompt run not found: <id>`.

The broker has no independent process to start. It is a per-run callback backed by Captain's durable approval rows. Captain already owns run admission, run state, resolved permissions, provider construction, and the run deadline, so Captain should bind this callback after admission. Gavel should opt an attended run into approvals and keep the dashboard's approval list and answer endpoints.

### Implemented API and lifecycle

1. Add `promptrun.Input.Approvals *ApprovalOptions` with `RequestedBy`. `nil` means no Captain approval broker. `Preflight` validates the requester, event sink, provider ownership, and conflicting callback; it permits a missing recording because Gavel previews before admission. `Run` additionally requires `Input.Record` before admitting anything. Invalid combinations fail without creating a prompt run.
2. In `promptrun.Run`, admit the run first. In execution, after the effective run timeout is installed and before building the provider, construct `approval.Broker` with the admitted run's session ID and run ID, recording database, requester, and event notification through `Input.OnEvent`. Parse `Resolved.Spec.Permissions.ApprovalTimeout`; use Captain's existing provider timeout when unspecified. Set the broker's absolute deadline from the effective run context. Install `broker.CanUseTool` in `Input.Config`.
3. Keep the callback bound to this run's broker. Do not add a global callback or use Gavel's `ExecutorContext` to recover identities. The run-level binding propagates cancellation into each callback context and preserves the broker's concurrent request, hold/release, answer, and expiry semantics.
4. Keep Codex's authenticated MCP endpoint alive across turns, but resolve each tool call's context from the active Codex turn through `callertools.Options.ContextForCall`. Permission callbacks and tool handlers receive that turn's values, deadline, and cancellation. A call without an active turn fails explicitly; ending one turn does not cancel the endpoint needed by the next turn. The provider-owned background context controls only the endpoint lifetime.
5. Make Gavel's attended dashboard entry points set the opt-in on the run input. Remove `todos.ApprovalBroker`, the `RunOptions.Broker` and downstream factory plumbing, `stepInput.brokerFactory`, `stepInput.canUseTool`, and the dashboard's `todoApprovalBroker`, `approvalWindow`, `runDeadline`, and `notifyApproval`. Keep the dashboard's durable listing, resolve action, and notification rendering. Route Captain's `EventPermission` fields, including approval ID, tool input, and terminal reason, into the existing transcript and notification seam.
6. In Gavel's recording callback, call `promptrun.DefaultOutcome(result, runErr, stopped)` first. Preserve its cancelled, failed, waiting, and verifier verdict classifications. Apply Gavel's envelope and definition-of-done mapping only after a completed run. Take usage and cost from Captain's final `Result`, avoiding event-sum drift. Keep Gavel's own TODO linking, comments, commit workflow, and envelope rendering.
7. Update the TODO preflight documentation to state that preview validates the approval opt-in but neither admits a run nor constructs its broker. Dispatch binds the broker after admission.

### Verification and order of work

1. Preserve current work in both dirty checkouts. Read scoped diffs before each edit. Add focused failing Ginkgo coverage first. The missing-run path is covered by a Captain test that admits a run, binds approvals, and resolves a fresh-context caller tool against its durable row.
2. Implement Captain's opt-in and test validation before admission, broker identity and timeout, Claude and cmux provider paths, concurrent approvals, deadline, cancellation, and event delivery. Fix Codex caller tools at the shared MCP runtime seam so each call uses the active turn context while the endpoint persists across turns; test callback values, deadline, cancellation, and context resolution when no turn is active.
3. Switch Gavel's attended paths to the opt-in and remove the broker factory. Test attended versus unattended execution, approval notifications and answers, and the reported missing-run failure.
4. Update Gavel's recorded outcome classification. Test cancellation, run errors, questions, failed verification, failed envelope and definition of done, successful completion, and final usage/cost.
5. Run focused Go tests, then `make lint` and `make build` in each changed repository. Check local dashboard rendering with agent-browser. Use an isolated scripted provider for a full interactive approval smoke, since the available local dashboard uses an existing TODO database. Report unrelated gate failures separately from the changed seams.

### Historical verification recorded

- Captain `go test ./pkg/promptrun ./pkg/ai/approval -count=1`, `make lint`, and `make build` passed. The new binding test admits a run, resolves an approval raised with `context.Background()`, then cancels a second approval through the run context.
- The Codex context follow-up passed `go test ./pkg/ai/callertools ./pkg/ai/provider`, `go test -race ./pkg/ai/callertools ./pkg/ai/provider`, `make lint`, and `make build` in Captain. Focused Ginkgo tests verify per-turn values and deadlines, approval cancellation, and that Codex supplies no call context when no turn is active.
- Gavel focused lifecycle, entity, and dashboard approval tests passed, and `make build` passed. The new lifecycle test checks approval ID, input, and expiry reason in the transcript; the outcome tests cover cancellation, waiting, and final usage/cost.
- A newly built Gavel dashboard served `/todos/f1e27b11?project=gavel&tab=session` in agent-browser. Its session tab rendered successfully. No run or approval was started against the existing local database.
- Broader Gavel tests still fail in runtime-default composition, API-mode sandbox preflight, and unrelated entity catalog routes. `make lint` reports unused declarations in untouched `pr/ui/chat.go` and `pr/ui/entity_routes.go`, then `go mod tidy` cannot find `captain/pkg/plans` and `captain/pkg/sessiontree` in the published Captain version.

No schema or HTTP API change was made. The new Captain opt-in is a typed Go API used by recorded, attended runs.

## Azure provider implementation record

Historical completion record; current user behavior is documented in the [Azure guide](docs/content/docs/azure-devops-pr-support.mdx). Later PR dashboard capabilities may extend the original implementation scope.

- Move shared result types into `pr/model` and creation orchestration into `pr/create`; update existing callers without compatibility aliases.
- Introduce a shared provider seam for repository resolution, PR lookup, status, open-PR lookup, default branch, and creation.
- Keep GitHub behavior, artifact enrichment, polling, filters, rendering, and creation base precedence. Preserve native Azure timeline UUIDs and explicit build/check associations.
- Scope Azure builds to the PR repository and current revision; select the latest attempt per pipeline. Fetch failed timeline logs only when requested.
- Derive Azure merge readiness from merge status and blocking policy evaluations. Distinguish ready, conflicting, blocked, pending, and unknown; surface reasons.
- Reuse isolated worktrees, ordered cherry-picks, AI-generated content, draft/base options, and conflict recovery across CLI, commit-push, and project branch-PR creation.
- Fail unsupported Azure review, AI-repair, and auto-merge flags before side effects. Dashboard listing, close/merge actions, and self-hosted Server are excluded.

### Historical verification

Focused Ginkgo coverage includes URL/remote parsing, authentication precedence/refresh, current-build selection, UUID filters, timeline ordering, log tails, merge policies, API errors, and polling. Creation tests use local HTTP and bare Git servers. The verifier runs affected GitHub, watcher, commit, creation, and project API tests, followed by `make lint` and `make build`.

The executable verifier is [fixtures/azure-devops-pr.fixture.md](fixtures/azure-devops-pr.fixture.md). Run it with `gavel fixtures fixtures/azure-devops-pr.fixture.md`. It exercises the provider with local HTTP services and bare Git repositories; it does not create a live PR.

TODO `1c5fa474-edda-4a3c-b40b-ec51e6e86015` passed `gavel todo check`: all eight definition-of-done checks passed, including `make lint` and `make build`.

The full commit suite has four unrelated model-alias expectation failures. Concurrent external Git operations left unresolved conflicts in `go.work.sum` and `pr/ui/dist/prui.js`; these are preserved outside the Azure changes.

## Session architecture snapshot

The following planning snapshot predates session unification. Defects, source line numbers, and proposed work describe that snapshot and require source verification before implementation. See the [rendered diagram](docs/content/public/diagrams/SessionDataModel.html) and [diagram source](docs/diagrams/SessionDataModel.tsx).

How a session travels from an agent process to the gavel Session tab, across captain's storage and projection layers.

Written while planning the session unification (todos P0 `6a897b78`, P1 `ff383651`, P2 `8f1fb6e9`, P3 `03394394`, P5 `b20f56f5`). Two defects marked below are not yet covered by any of them.

### Entities

```mermaid
erDiagram
    captain_sessions ||--o{ captain_messages : "session_id"
    captain_sessions ||--o{ captain_turns : "session_id"
    captain_sessions ||--o{ captain_session_agents : "session_id"
    captain_sessions ||--o{ captain_session_costs : "session_id"
    captain_sessions ||--o{ captain_sessions : "parent_session_id"
    captain_turns ||--o{ captain_model_calls : "turn_id"
    captain_messages }o--|| captain_model_calls : "model_call_id (NEVER WRITTEN)"

    captain_sessions {
        uuid id PK
        string provider_session_id "claude/codex session uuid"
        uuid parent_session_id FK "sub-agent tree"
        uuid root_session_id FK "thread root"
        string source "claude | codex"
        string path "transcript file"
        string cwd
        string lifecycle_status
        string health
    }

    captain_messages {
        uuid id PK "random uuid from insertMessages"
        uuid session_id FK
        bigint sequence "= SourceLine, per-session NOT thread-monotonic"
        string provider_message_id "the entry UUID from the file"
        string role
        jsonb parts
        jsonb raw
        uuid turn_id FK
        timestamptz occurred_at
        uuid model_call_id "DEFECT B - never populated"
        timestamptz updated_at "MISSING - added by P1"
    }

    captain_turns {
        uuid id PK
        string status "MUTABLE - upsertTurns DoUpdates"
        string stop_reason
    }
```

`captain_messages` is append-only (`insertMessages` uses `OnConflict{DoNothing}`), while `captain_turns` is upserted in place. That asymmetry is why turn enrichment has to travel on its own frame rather than resending messages — and why P1 adds `updated_at` before anything trusts a cursor.

### Paths

```mermaid
flowchart LR
    subgraph producers["Producers"]
        claude["claude CLI<br/>~/.claude/projects/&lt;slug&gt;/&lt;uuid&gt;.jsonl"]
        codex["codex<br/>~/.codex/sessions rollout"]
        run["in-process run<br/>runBroker (this process only)"]
    end

    subgraph storage["Postgres"]
        tables[("captain_sessions<br/>captain_messages<br/>captain_turns<br/>agents / costs")]
        views[["captain_session_overview<br/>captain_session_transcript"]]
    end

    subgraph goside["Go aggregate"]
        thread["pkg/session/thread (P0)<br/>Build / Message / Status"]
        model["session.Session<br/>session.Message"]
    end

    subgraph consumers["Consumers"]
        webapp["captain webapp<br/>SessionInspector"]
        gavel["gavel pr/ui<br/>Session tab"]
        clicky["clicky-ui<br/>SessionViewer"]
    end

    claude --> ingest["monitor.ingestFile<br/>re-parses WHOLE file per fsnotify event"]
    codex --> ingest
    ingest --> tables
    tables --> views
    views --> thread
    thread --> model
    model --> webapp
    model --> gavel
    model --> clicky
    run -.live frames.-> webapp

    claude -.->|"file path bypasses the DB<br/>kept by P2 for sessions captain never ingested"| filepath["session.MessageFromEntry<br/>ID = entry.UUID"]
    filepath -.-> gavel

    style ingest fill:#dbeafe,stroke:#2d7de4
    style filepath fill:#f1f5f9,stroke:#62758a,stroke-dasharray: 4 4
```

The solid path is what P0–P2 unify. The dashed path is the raw JSONL tail that P2 deliberately keeps in gavel (`streamSessionLog`) for sessions captain never ingested — so both branches stay live, which is exactly why message identity has to agree across them.

### Defect A — message identity splits by path

The same logical message carries two different IDs depending on which path served it:

| Path | `Message.ID` source | Where |
|---|---|---|
| File | `entry.UUID` | `pkg/session/build_messages.go:116` |
| Ingest | stores that same UUID as `provider_message_id` | `pkg/monitor/ingest.go:232` |
| DB (gavel today) | `row.id` — the random `uuid.New()` from `insertMessages` | `pr/ui/todo_session.go:~525` |

P0 introduces `thread.Message(row, owner)` to replace `captainTranscriptMessage` but does not specify which ID it emits. If it copies today's behavior, **P2's `id:` = cursor SSE resume is built on an identity that changes when the backend changes**, so client dedupe breaks precisely on reconnect.

Fix: `Message.ID` should come from `provider_message_id`, falling back to the row UUID only when NULL — and the fallback reported rather than silent.

### Defect B — three permanently-null columns

`messageRecord` (`pkg/database/session_ingest_store.go:96-108`) has no `ModelCallID` field, and `model_call_id` has zero writes anywhere in `pkg/`. But `migrations/61_view_session_transcript.sql:27` joins `captain_model_calls ON c.id = m.model_call_id`, so `model`, `backend` and `effort` are permanently NULL on the transcript projection.

P0's collection endpoint would ship three fields that can never be populated, and P5's drift tests would then lock them in. Either wire `ModelCallID` at ingest or drop them from the projection.

### Ordering and cursors

`captain_session_transcript` orders by `occurred_at NULLS LAST, session_id, sequence`. Two consequences:

- `sequence` is per-session `SourceLine` (`pkg/monitor/ingest.go:180`), **not** thread-monotonic, so it cannot serve as a cursor alone. P1's cursor is `base64("<occurred_at RFC3339Nano>|<session_id>|<sequence>")`.
- `occurred_at` may be NULL, and a late-arriving sub-agent message can interleave *before* rows already delivered — which is why exactly-once resume needs the full tuple rather than a single high-water mark.

### Role coverage

The two read paths do not agree on which roles they return:

- **DB projection** — role-complete (user, assistant, tool_result).
- **File tail** — assistant-only. `history.SessionEntry.Events()` (`pkg/ai/history/session_stream.go:54-57`) hard-returns nil for `Type != "assistant"`, with no opt-out.

That filter is correct for its one caller — cmux's `sessionTailer` uses it as a turn-completion detector, where user rows are noise. The fix is for the unified read path to use `session.MessageFromEntry` instead of `ParseSessionEvents`, so file-tail and file-batch produce identical messages by construction. Until then, one endpoint returns different content depending on which backend answered.

## Embedded UI development servers

The Chrome extension is `@flanksource/gavel-extension` in `extension/`, registered in the `pr/ui` pnpm workspace. It connects directly to Gavel and persists offline TODO captures and catalogs in IndexedDB. Run `pnpm --dir pr/ui install`, then `make extension`, and load `extension/dist` unpacked in Chrome. See [extension/README.md](extension/README.md) for settings, queue recovery, dependency release requirements and explicit sibling development builds. The extension has no playground backend and is built separately from the Go binary's embedded dashboards.

The dashboard initializes its TODO workspace catalog before opening HTTP. Local project changes are written atomically and reloaded through directory watches; hosted organization servers refresh from committed repository changes and release their listeners on eviction. Routine TODO reads create request-local providers over prepared workspace identities, preserving per-user visibility without workspace initialization or answer reconciliation.

`GET /api/todos/changes` publishes workspace IDs and separate TODO, label and configuration generations through the existing `/api/events` hub. PostgreSQL notifications arrive after commit. The service fingerprints displayed state, coalesces bursts and changes the epoch after a listener reconnect, allowing clients to catch up without a polling fallback. Stream failures are visible errors. The heartbeat reads only the in-memory generation snapshot.

React Query caches the todo list with indefinite freshness as a single query, `GET /api/todos?exclude=hidden-projects`, which returns one flat, database-only list across every workspace except those in the user's `hidden-projects` filter; the client groups it by each item's `dir`. A generation change invalidates the affected resource (the flat list is invalidated by any workspace's change) and waits for any in-flight read before scheduling another read. Configuration generations invalidate the scoped run catalog independently of session usage. Account or organization switches cancel and discard their QueryClient. List clocks tick locally; transcript streaming remains independent.

The focused startup and query-bound regression is `go test -race ./pr/ui -run '^TestUI$' -ginkgo.focus='workspace startup and invalidation|workspace change API schema|todo org list API'`. It checks committed changes, rollback, catalog/config reloads, and the bounded, read-only queries of the flat `GET /api/todos?exclude=hidden-projects` list against disposable PostgreSQL.

- `--dev` serves a UI from its Vite dev server instead of the bundle embedded in the binary, so source edits show up on a browser refresh. `gavel test --ui --dev`, `gavel fixtures --ui --dev` and `gavel ui serve --dev` start `pnpm dev` in `testrunner/ui` on port 5275, and `gavel pr list --ui --dev` / `gavel serve --dev` do the same in `pr/ui` on port 5273. A dev server already running on the port is reused. The Go server keeps every `/api/*` route and proxies everything else to Vite. It needs a source checkout of gavel, run from inside it, with the UI's `pnpm install` done.
- In dev mode, `@flanksource/clicky-ui` resolves from the sibling checkout's source (`../clicky-ui/packages/ui/src`) when that checkout exists, so clicky-ui edits show up on a refresh too. The aliases follow the sibling's `package.json` exports. Its stylesheets come from the sibling's `dist/`, so build it once (`task clicky-ui:build`). `GAVEL_UI_WATCH_CLICKY=0` keeps resolving the sibling's source but stops watching it.
- `gavel edit --dev` only serves the editor UI from Vite (`editor/ui`, port 5276); previews always run on an installed Facet runtime. To preview against Facet and Clicky UI checkout source, run `facet runtime install <facet-checkout> --link`, then pick `facet-link@<version>` (marked *linked*, with the checkout's commit) in `gavel edit`'s preview menu. The runtime origin serves each linked checkout at `/links/<id>/`, and the editor re-lists installed runtimes on each request, so a reinstall is picked up on reload.
