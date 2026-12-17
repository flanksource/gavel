---
name: gavel-todos
description: >-
  Create, inspect, review, verify, and maintain PostgreSQL-backed Gavel TODOs without starting implementation runs. Use for creating or syncing TODOs,
  attaching durable plans, authoring fixture-backed executable definitions of done, reviewing plans, running gavel todo check, inspecting history, or
  importing and exporting portable .todos Markdown.
allowed-tools: [Bash, Read, Write, Edit, Glob, Grep, AskUserQuestion]
---

# Gavel TODOs

Manage Gavel's issue lifecycle without starting coding-agent execution. Treat a TODO as a native PostgreSQL issue with durable body, plan, executable
definition of done, status, and history.

Never invoke `gavel todo run --follow`, including indirectly through `gavel todo plan approve --run`. An external orchestrator owns planning, implementation, and
committing. This skill prepares work for that orchestrator, manages plan review, and executes the definition of done with `gavel todo check`.

Use CLI help as the flag-level source of truth:

```bash
gavel todo --help
gavel todo create --help
gavel todo check --help
gavel todo plan --help
gavel todo steps --help
```

Every todo moves through a lifecycle: an ordered set of steps, each a captain
prompt plus a CEL `when` predicate (deciding whether the step applies now) and
ordered `outcomes` (deciding which status a finished run lands the todo in).
`gavel todo steps` lists the lifecycle's steps, or — given a todo — which
steps apply to it now and which one `gavel todo run --follow` would pick next; this
skill never invokes `run`, but `steps` is safe to use for inspection.

## Inspect and select work

```bash
gavel todo list                         # pending work in this workspace
gavel todo list --done                  # include verified and completed work
gavel todo list --all                   # aggregate registered projects
gavel todo get 3f2a1b                   # short ID, full ID, title, or alias
gavel todo steps 3f2a1b                 # where this todo stands in the lifecycle
```

Runtime TODOs live only in PostgreSQL. `.todos` Markdown is a portable
interchange format used by explicit `todo import` and `todo export` commands;
it is not an alternate runtime provider.

Do not hard-wrap TODO, plan, or verification Markdown at 80 columns. Use 160 characters as the line-length limit.

## Create a TODO

Create simple work directly, or attach body, plan, and verification Markdown:

```bash
gavel todo create --title "Fix flaky parser"
gavel todo create --title "Fix parser" --body @description.md
gavel todo create --title "Fix parser" --plan @plan.md
gavel todo create --title "Fix parser" --plan @plan.md --status approved
gavel todo create --title "Fix parser" --verification @verification.md
```

Apply these input rules:

- Pass `--body`, `--plan`, and `--verification` as inline text or `@path`.
- Resolve relative file references from `--cwd`; use `\@text` for a literal
  leading `@`.
- Omit an outer `## Verification` heading from `--verification` content.
- Move top-level H1/H2 Verification sections out of `--body` into the dedicated
  verification fixture.
- When both inputs are present, keep explicit `--verification` first and append
  the fixture extracted from `--body`.
- Do not use the retired `--body-file` flag for create, edit, or comment; use
  `--body @path`. `todo reopen --comment-file` remains supported.

A supplied plan is persisted as an immutable Captain revision selected on the
TODO. Without `--status approved`, it awaits review and the TODO appears in
`review`. Use `--status approved` only with `--plan` when the supplied plan has
already been reviewed; the TODO remains `pending` and is ready for the external
executor.

## Author the executable definition of done

The persisted Verification content is the TODO's **executable definition of done**. Before authoring or changing it, read and follow
[`gavel-fixture-tester`](../gavel-fixture-tester/SKILL.md); that skill owns the fixture format, test/lint fences, command blocks, tables, CEL assertions, and
acceptance-checklist guidance. Do not duplicate its fixture specification here.

- When passing a standalone file with `--verification @verification.md`, omit the outer `## Verification` heading.
- When embedding the fixture in `--body` or portable `.todos` Markdown, keep it under `## Verification`.
- Author and inspect the standalone file with `gavel fixtures outline .tmp/verification.md`, then execute it with
  `gavel fixtures .tmp/verification.md` before attaching it to the TODO.
- Keep acceptance criteria observable and encode executable evidence in the fixture rather than relying on prose-only claims.

## Review externally produced plans

- Use `gavel todo plan approve <todo>` to approve a reviewed plan without starting implementation. Never add `--run`.
- Use `gavel todo plan reject <todo>` to clear a reviewed plan and return the
  TODO to pending.
- Use `gavel todo plan revise <todo> --feedback "..."` to resume the plan
  session, incorporate feedback, and return the revision to review.
- Hand pending or approved work back to the external orchestrator; do not start implementation from this skill.
- Use [`gavel-runner`](../gavel-runner/SKILL.md) for focused test/lint iteration
  outside the TODO lifecycle.

## Execute the definition of done

Use `check` when implementation exists or the gate must be rerun:

```bash
gavel todo check 3f2a1b
gavel todo check 3f2a1b --timeout 10m
```

`check` executes configured test/lint steps, the persisted executable definition of done, and the acceptance-criteria checklist through one fixture/CEL
pipeline. Passing work becomes `verified`; failing work becomes `unverified`, with evidence recorded on the issue and dashboard.

The gavel fixture attached to a TODO is the **only** verifier — there is no
separate scoring or review pass. `check` is that fixture's document run
standalone (it is the lifecycle's `verify` step, dispatched by name instead of
picked automatically); an implementation run performs the same fixture in-loop.
Author the definition of done as executable fixture content, not prose the
agent is trusted to self-report against.

## Maintain and exchange TODOs

| Command | Purpose |
| --- | --- |
| `gavel todo sync [--path p ...]` | Import source `TODO`/`FIXME` comments |
| `gavel todo edit <todo> --body @body.md` | Replace issue content |
| `gavel todo comment <todo> --body @comment.md` | Add a comment |
| `gavel todo reopen <todo>` | Reopen completed work |
| `gavel todo transfer <todo> --to <project>` | Move work to another project |
| `gavel todo merge <id> <id>... [--into <id>] [--dry-run]` | Fold overlapping TODOs into one: AI writes the merged body, fixture and plan onto the survivor; the rest are commented, linked and soft-deleted. `--dry-run` previews it |
| `gavel todo import [--file f ...]` | Import portable `.todos` Markdown |
| `gavel todo export [ids...]` | Export native TODOs as portable Markdown |

There is no `gavel todo criteria` subcommand. Keep acceptance criteria under `## Acceptance Criteria` in the body and update them with
`gavel todo edit <todo> --body @body.md`.

Use [`gavel-git`](../gavel-git/SKILL.md) when TODO work continues into pull
request creation, CI inspection, or an explicitly requested commit workflow.

## Safety rules

- Inspect the selected TODO and its executable definition of done before editing or checking it.
- Never start planning or implementation execution; hand ready work to the external orchestrator.
- Never use `gavel todo plan approve --run`.
- Use `todo check`, not the removed score-based `todo verify` workflow.
