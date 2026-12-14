---
name: gavel-ship
description: Ship the current branch (the default branch included) end to end with gavel only — commit session work, rebase onto origin/<default>, gate with gavel test --lint on a remote runner, push and open an auto-merge PR, check verification fixtures with gavel pr status, then watch and fix CI failures, review threads and conflicts until the PR merges or closes. Use when the user types /gavel-ship or says "ship this", "ship it with gavel", "push and land this branch".
allowed-tools: [Bash, Read, Edit, Write, Glob, Grep, AskUserQuestion]
disable-model-invocation: true
---

# Gavel Ship

Take the work in the current checkout from local edits to a merged pull request using **only gavel** — `gavel commit` for commits, `gavel commit -p` for pushes and PRs, `gavel pr status` / `gavel pr logs` for CI, `gavel pr resolve` for review threads. Never call `gh`, and never push to the remote default branch — shipping *from* the local default branch is fine, because gavel pushes it to a generated topic branch.

The PR is opened with **auto-merge**: the provider merges it once required checks and approvals pass. This skill's job is to get it there — a green gate before the first push (run on a remote runner, which is faster than this machine), verification fixtures confirmed after it, and a fix loop for whatever CI, reviewers or conflicts turn up.

`--help` is the source of truth for flags (`gavel commit --help`, `gavel pr status --help`, `gavel test --help`). For the command cheatsheet see [`gavel-git`](../gavel-git/SKILL.md); for the test/lint loop see [`gavel-runner`](../gavel-runner/SKILL.md); for TODO definitions of done see [`gavel-todos`](../gavel-todos/SKILL.md).

## Arguments

- none — ship the current branch, the default branch included
- a PR number — ship onto that existing PR (its branch must be checked out)
- free text — extra instructions for this run (e.g. "squash merge", "skip the rebase")

## Phase 0 — Preflight

```bash
git status --short
git branch --show-current
git symbolic-ref --short refs/remotes/origin/HEAD   # e.g. origin/main → DEFAULT=main
gavel pr status                                     # existing PR for this branch, if any
captain ps --project "$(git rev-parse --show-toplevel)"   # live claude/codex sessions in this repo
```

`captain ps` reads the process table, which the sandbox hides — run it outside the sandbox. **Active editors** are live agent sessions in this repo other than your own (match your session via `CLAUDE_CODE_SESSION_ID` / `CODEX_THREAD_ID`), or uncommitted changes to files this session did not edit.

- **On the default branch, no active editors:** ship from it as is. Do not create a branch. `gavel commit -p` pushes `HEAD` to an AI-generated topic branch and opens the PR from that, so the remote default branch is never pushed. Local main keeps the commits.
- **On the default branch, active editors:** do not switch branches in their checkout — `git switch` would move their next commit onto your ship branch. After Phase 1, branch off in a separate worktree and run Phases 2–6 there: `git worktree add ../<repo>-ship-<topic> -b <type>/<topic>-<yyyymmdd> HEAD` (sibling directory; Conventional Commit type, e.g. `fix/session-deliver-20261213`). The sandbox makes `.git/worktrees` read-only, so run `git worktree add` outside it. A repo wired with a gitignored `go.work` needs that file copied into the worktree.
- **On any other branch:** ship it as is.
- **A PR already exists and is merged or closed:** stop and report — do not reopen or push to it unless the user asks.
- Note which changed files belong to this session and which do not. Unrelated changes (the user's or another agent's) are never committed, stashed, reset or overwritten.

## Phase 1 — Commit session work

```bash
gavel commit          # session-scoped: only this agent session's edits, AI conventional message, hooks
gavel commit -A       # when the session's edits are several logical changes
git diff HEAD --stat  # what is still uncommitted
```

`gavel commit` defaults to `--stage session` and can commit a subset of the session's files without complaint, while build and lint read the whole tree and still pass. Check `git diff HEAD` after committing: any session file left over gets committed explicitly (`gavel commit <files>`). Skip this phase when there is nothing to commit.

## Phase 2 — Rebase onto the default branch

```bash
git fetch origin
git rebase origin/<default>
```

- **Rebase refuses because of unrelated tracked changes:** stop and tell the user which files block it. Never `--autostash` or `git stash` — that modifies work that is not yours.
- **Conflicts:** resolve each by intent (read both sides and the commits that introduced them), `git add` the resolved files, `git rebase --continue`. When the right resolution is ambiguous, `git rebase --abort` and ask.

## Phase 3 — Gate (remote runner first)

Remote runners are faster than this machine, so prefer them for the gate:

```bash
gavel remote list                                              # configured runners, no network
gavel remote status                                            # which are reachable (✓) right now
gavel test --lint --since origin/<default> --remote=<runner>   # offload every selected framework and linter
gavel test --failed --remote=<runner>                          # re-run only what failed, still remote
```

- **Pick the runner:** the one the repo's `.gavel.yaml` `remote.rules` names, else the reachable runner whose workspace matches this repo (`gavel remote list` shows the origin path), else the only reachable one. A bare `--remote` works when exactly one runner is configured.
- **Version mismatch (⚠) on an ssh runner:** `gavel remote update <runner>`, then retry.
- **A runner cannot run a framework or linter:** `gavel remote doctor <runner>` shows what is missing; `--fix` provisions what it can.
- **No runner reachable or none configured:** run locally with `gavel test --lint --since origin/<default> --no-remote`, and say in the final report that the gate ran locally and why.

Use `--since origin/<default>`, not bare `--changed`: `--changed` only sees uncommitted local edits and would skip the commits you just made. On failure, fix the root cause — never relax assertions, skip tests or add lint suppressions — re-run with `--failed` until green, then commit the fixes with `gavel commit`.

## Phase 4 — Push and open the PR with auto-merge

```bash
gavel commit -p --auto-merge                  # nothing staged → pushes commits ahead of upstream, opens/updates the PR
gavel commit --push=branch --auto-merge       # branch already pushed but has no PR yet
gavel pr merge <n> --auto                     # PR exists but auto-merge is off
```

- PR title, body and (on protected branches) branch name are generated by gavel's LLM. Never hand-write them.
- **Shipping from the default branch:** note the topic branch gavel printed for the new PR. Pin every later push to it with `gavel commit -p --auto-merge --target <default>:<topic>`, because gavel only reuses a PR whose head is an ancestor of `HEAD`, and after a rebase it would otherwise open a second PR.
- An explicit `--target` makes gavel rebase onto the base before pushing, so commit everything first.
- Pass `--merge-type squash|merge` (or `gavel pr merge --method …`) only when the user asked for it or GitHub cannot rebase the branch.
- **Non-fast-forward rejection after your own rebase:** retry with `gavel commit -p --auto-merge --force-with-lease`. The lease pins the tracking ref recorded before the push, so commits others pushed are never overwritten. If the remote branch holds commits that are not yours, stop and report instead.
- `--auto-merge` runs `pr.verification` fixtures and fixtures from the PR, linked issues and TODOs before requesting auto-merge. If it refuses because remote fixtures are untrusted, report the fixture digests to the user. Never set `GAVEL_TRUSTED_FIXTURES` yourself.
- If the provider rejects auto-merge, gavel exits non-zero with the PR number — report it; the PR stays open.

## Phase 5 — Verification status

```bash
gavel pr status --whole-pr --head-sha HEAD
git log origin/<default>..HEAD --format='%(trailers:key=Gavel-Issue-Id,valueonly)' | sort -u
gavel todos check <id>                        # for each Gavel-Issue-Id found
```

`--whole-pr` requires every check and every actionable review thread to be green, and covers linked-TODO verification fixtures. `--head-sha HEAD` pins the result to the commit you just pushed, so a stale run on an older head never reads as green. The exit code is 1 whenever the PR cannot merge (failing check, failing job, failing gavel shard, merge conflict).

## Phase 6 — Watch and fix

Start the watcher in the background (Bash `run_in_background`) so you are notified when it settles instead of polling:

```bash
gavel pr status --follow --whole-pr --head-sha HEAD --fail-fast
```

When it exits, read its output and act:

| Result | Action |
| --- | --- |
| Failing check / job / gavel shard | `gavel pr logs` (full logs under `.gavel/pr-logs/<pr>/`) or `gavel pr status --logs`; use the "Reproduce locally" block when present, adding `--remote=<runner>` (`gavel test --pr <n> --remote=<runner>` / `gavel lint --pr <n> --remote=<runner>`). Fix the root cause, re-run the Phase 3 gate, `gavel commit`, push (`gavel commit -p`, with `--target <default>:<topic>` when shipping from the default branch), restart the watcher. |
| Actionable review thread | Fix the code, gate, commit, push. Then resolve the addressed thread: `gavel pr resolve <n> --thread <threadId>` (IDs from `gavel pr status --json`). A thread that needs discussion rather than a code change stays open and goes in the final report — gavel cannot reply to comments and `gh` is not allowed. |
| Merge conflict with the base | Back to Phase 2 → 3 → 4 (rebase, gate, push with `--force-with-lease`), restart the watcher. |
| Merged | Done — report. |
| Closed without merging | Stop — report. |
| Green, only human approval missing | Stop — report. Auto-merge lands it once someone approves. |

Cap the loop at **5 fix rounds**. If it is still red after that, stop and hand back what is failing and what you tried. Every fix follows the normal rules: root cause, focused tests, no workarounds without asking.

## Final report

- PR URL, state, and whether auto-merge is enabled (and the merge method)
- commits pushed (`git log --oneline origin/<default>..HEAD`)
- gate result, and which runner it ran on (or why it fell back to local)
- whether it shipped from the default branch, a worktree branch, or the current branch, and the PR's topic branch
- verification result (`gavel pr status --whole-pr` and any `gavel todos check`)
- fix rounds used and what each fixed
- open review threads that need a person, and anything you stopped on

## Gotchas

- Never `gh`, never `git push` to the remote default branch, never a bare `git push --force`.
- Shipping from local main leaves its commits on local main; after a rebase merge GitHub rewrites them, so local main diverges from `origin/<default>` until the next `git pull --rebase` (which drops the now-upstream duplicates). Do not reset local main yourself.
- Without `--remote`, `gavel test` and `gavel lint` offload only what `.gavel.yaml` `remote.rules` routes and run the rest locally. Pass `--remote=<runner>` to offload everything, the `--pr` and `--failed` re-runs included.
- `gavel commit` is session-scoped by default and can silently commit a subset — always diff `HEAD` against the tree afterwards.
- `gavel test --changed` ignores committed work; use `--since origin/<default>` for the branch gate.
- `--logs` only shows failed, timed-out and cancelled jobs; on a green PR it prints nothing.
- Without `--head-sha HEAD`, status can report a previous head's checks right after a push.
- Azure DevOps: `gavel pr merge` requires `--head-sha` and does not support `--auto`; `gavel pr status` there has no `--ai-fix` or `--worktree`.
- Do not commit manually with `git commit`; do not stage with `git add .` / `git add -A`.
