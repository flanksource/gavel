# @flanksource/gavel

React components and hooks for consuming [gavel](https://github.com/flanksource/gavel)'s
testrunner UI from your own React apps, fed by gavel's HTTP handlers for real-time test
execution progress.

This is the same UI gavel embeds in its binary (`gavel test --ui`), published as a library so you
can render the test tree, summary, and detail panel — and subscribe to live progress over
Server-Sent Events — inside any React application. It follows the same model as
[`@flanksource/clicky-ui`](https://www.npmjs.com/package/@flanksource/clicky-ui)'s `useTaskRun`
hook and `TaskProgress` component.

## Install

```sh
npm install @flanksource/gavel
```

`react`, `react-dom`, and `@flanksource/clicky-ui` are peer dependencies — install them in your
app if they aren't already present:

```sh
npm install react react-dom @flanksource/clicky-ui
```

## `useTestRun` — live test progress

The centerpiece is the `useTestRun` hook. Point it at a running gavel server and it subscribes to
`/api/tests/stream` (SSE), falling back to polling `/api/tests` where `EventSource` is
unavailable. It returns the latest full snapshot plus derived fields and the rerun/stop actions.

```tsx
import { useTestRun } from '@flanksource/gavel/testrunner/hooks';

function TestProgress() {
  const { tests, status, statusText, done, error, rerun, stop } = useTestRun({
    baseUrl: 'http://localhost:8080', // your gavel server origin (or '' if same-origin)
  });

  if (error) return <p>{error}</p>;
  return (
    <div>
      <p>{statusText}</p>
      <ul>{tests.map(t => <li key={t.name}>{t.name}</li>)}</ul>
      {status.running && <button onClick={() => stop()}>Stop</button>}
      {done && <button onClick={() => rerun()}>Rerun all</button>}
    </div>
  );
}
```

### Options

| Option | Default | Description |
| --- | --- | --- |
| `baseUrl` | `window.__gavelBasePath ?? ''` | API prefix, e.g. `''`, `'https://host'`, or `'/results/{repo}/{id}'`. |
| `basePath` | — | Alias for `baseUrl` (parity with `useTaskRun`). |
| `enabled` | `true` | Disable the subscription (e.g. before a target is known). |
| `pollMs` | `2000` | Polling-fallback interval in ms. |
| `forcePoll` | `false` | Force the polling transport even when `EventSource` exists. |

### Result

`{ snapshot, tests, lint, bench, status, statusText, runMeta, done, error, rerun, stop, refetch }`.
`rerun(body?)` POSTs to `/api/rerun`; `stop(taskId?)` POSTs to `/api/stop` (omit `taskId` for a
global stop).

## Run-scoped preparation tasks in Go

An embedded server can display preparation as a virtual test group by calling `server.SetTaskSource(source)` after `BeginRun`. `source` is a non-nil function returning independent `[]task.TaskSnapshot` values for that run, without I/O. Include group snapshots and their task snapshots; task `GroupID` values must match the group's `GroupID`, and every `DependencyIDs` entry must identify a task in the returned slice. Pending tasks show the names of unfinished prerequisites.

Use `group.PlanStep(name, options...)` to register a pending phase without scheduling a worker, then call `step.Start()` before doing the work and `step.Finish(err)` with its outcome. `Start` rejects unfinished prerequisites, canceled contexts, and repeated starts. Call `SetTaskSource` before preparation begins so its initial state can stream immediately.

The server freezes the task source when the run finishes and includes these virtual nodes in `Snapshot()` for persistence and replay. Their summary contributes zero authored tests. An explicit source returning an empty slice disables process-global CLI task groups for the server. Existing CLI callers that omit a source keep their normal task groups.

For concurrent plans within one server, use `testui.TaskTests(snapshots)` to project each plan's preparation snapshots into its own result subtree. Keep the execution tree's authored indices unchanged and decorate copies for streaming and persistence. Each projected group contributes zero authored tests, and the snapshots retain phase dependencies and errors.

```go
server := testui.NewServer()
server.BeginRun("example-run")
group := clicky.StartGroup[struct{}]("Before", task.WithGroupID("example-run-before"))
phase := group.Group.PlanStep("Load configuration", task.WithContext(ctx))
server.SetTaskSource(func() []task.TaskSnapshot {
    return []task.TaskSnapshot{task.SnapshotGroup(group.Group), task.SnapshotTask(phase.Task(), group.Group)}
})
if err := phase.Start(); err != nil {
    phase.Finish(err)
    server.MarkDone()
    return err
}
err := loadConfiguration(ctx)
phase.Finish(err)
server.MarkDone()
return err
```

The example uses `testui` from `github.com/flanksource/gavel/testrunner/ui`, `clicky` from `github.com/flanksource/clicky`, and `task` from `github.com/flanksource/clicky/task`. Serve `server.Handler()` under your API prefix and save `server.Snapshot()` when execution ends. When streaming authored results, `server.StreamFrom(updates)` returns a channel that closes after the final update is consumed; wait for it before saving the snapshot.

## Components

The full UI is exported from `@flanksource/gavel/testrunner`:

```tsx
import { App } from '@flanksource/gavel/testrunner';
import '@flanksource/clicky-ui/styles.css';

// Mount the complete testrunner UI; it reads window.__gavelBasePath for its API origin.
export default function Page() {
  return <App />;
}
```

The tree, detail panel, lint view and process tree are clicky-ui's `TestRunner`; gavel plugs its
domain rendering in through node adapters. To compose your own layout, render clicky-ui's
`TestRunner` with `gavelRegistry({ traces, processes, onOpenProcess, actions })` (or pick from
`gavelAdapters`, `detailAdapter`, `tracesAdapter`, `processesAdapter`, `resourcesAdapter`,
`nodeActionsAdapter`). Components gavel adds on top: `RunProcesses`, `TracesPanel`,
`StepProcesses`, `ResourcesPanel`, `BenchView`, `FixtureBenchView`, `RerunDialog`, `RunActions`,
`TimeoutPills`, `DownloadMenu`, `CopyAIPromptButton`.

## Traces

Gavel embeds the Clicky UI explorer in the test UI. Each run has its own mount at `status.traces.runs[runID].mount` (normally `/query/<runID>`). Use the supplied mount so links also work under a proxy or a multi-run report. The explorer reads the commons-db profile, export and session APIs under that mount. Serving a report requires no separate query frontend or npm registry access.

- `useProcessTrace({ traces: status.traces, done, selectedKey })` reads the process tree, samples
  and stacks streams named by `status.traces.process` from the store's NDJSON export, plus the
  selected process's stack dumps and Go profiles. `RunProcesses` renders it.
  `checkpointSession` checkpoints `status.traces.sessions.stacks` to collect a stack
  (`sessions.samples` to refresh a process's facets) while the run is live.
- `TracesPanel` (the fixture node's *Traces* tab via `tracesAdapter`) renders a fixture's
  `context.traces` (`TraceResult[]`: kind, stream, seq window, count, summary, error) with an
  *Open in query* deep link (`openInQueryUrl`), a download per export format (`traceExportUrl`),
  and an inline clicky-ui `TraceView`.
- `fetchProcessMetricsFromSamples` reads a live attempt's CPU and RSS from `process_samples`.

## Types

All result and progress types (`Test`, `Snapshot`, `SnapshotStatus`, `TracesStatus`, `TraceResult`,
`LinterResult`, `Violation`, `RunMeta`, `BenchComparison`, `ProcessTraceNode`, `ProcessSample`,
`RerunRequest`, …) are exported from `@flanksource/gavel/testrunner/types`. They mirror the JSON
gavel's handlers emit.

## Styling

The components are styled with Tailwind utility classes on clicky-ui's theme tokens. Import
`@flanksource/clicky-ui/styles.css` in your host page, as gavel's embedded page does.
