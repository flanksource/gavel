# PR readiness review

Use `pr-gate` before opening or updating a PR (submit) or before merging a published PR (merge). This advisory Captain prompt cannot publish or merge. The caller should read `structuredOutput.verdict` and surface findings, gaps and next actions. Treat a failed run or malformed response as a failed assessment.

## Standalone

Build Captain and Gavel with the catalog and history actions installed. Register the checkout with Gavel. Add the absolute path to Gavel's `prompts/library` to Captain's `prompts.dirs` or use the full path to the prompt in place of its name. Register Gavel once in Captain's user configuration.

```sh
captain mcp add gavel -- gavel mcp serve --transport stdio
captain prompt render pr-gate --vars @examples/pr-gate/submit.json --json
```

Copy the example for your mode to `.tmp/readiness.json`. Replace the sample data with the original user request, the absolute registered worktree, target ref and full target and candidate SHAs. Include all commits in `baseSha..headSha`, a summary and what you actually ran. Use an empty verification array for no checks. Supply a saved run ID when available. Add optional requirements, knownIssues and todoIds as arrays of strings. For an update, include the existing PR number and its previous head SHA. Merge requires the published head to equal the candidate.

```sh
captain prompt run pr-gate --mcp-catalog gavel --vars @.tmp/readiness.json --no-stream --json
```

## Gavel server

The server embeds the same template and provides the catalog in process. With GAVEL_URL pointing at your local Gavel server, submit the same variables and follow the returned runId.

```sh
jq '{variables: .}' .tmp/readiness.json | curl --fail-with-body -H 'Content-Type: application/json' --data-binary @- "$GAVEL_URL/api/v1/prompt/run?id=pr-gate"
curl --fail-with-body "$GAVEL_URL/api/captain/prompt/runs/$RUN_ID"
```

## CELScript and result limits

Both the hosted catalog and standalone Captain expose `celscript` on structured read tools. The script runs against the tool's data before formatting. The gate pins the worktree and SHAs, so these arguments are sufficient for `git_worktree_compare`.

```json
{"celscript":"result.Head","maxResultTokens":128}
```

The history tools return up to ten matching run summaries per page. Pass `before` from the previous page's `Before` to continue. For example, to get the recorded IDs from the current page of `git_worktree_test-history` use the following arguments.

```json
{"celscript":"result.Items.map(i, i.Run.runId)","maxResultTokens":512}
```

Pass `run` with an ID to inspect the recorded selection and results, and `path` to narrow the result lines. Check `Truncated` before drawing conclusions about coverage. A projection omits everything it does not select.

The gate sets `budget.maxResultTokens` to 6000 per tool response. The same budget field works in a Captain preset. For example, a user-scoped preset can lower the default across catalogs.

```yaml
name: concise-review
scope: user
spec:
  budget:
    maxResultTokens: 3000
```

Captain resolves the budget using normal preset and prompt precedence. A positive `mcp.gavel.maxResultTokens` overrides the resolved default for Gavel alone. A zero or absent budget leaves catalogs without their own limit unrestricted. An agent may lower a configured ceiling for one call with the optional integer `maxResultTokens` argument.

If a response exceeds the limit, retry with `celscript` as shown above. If Gavel reports `Truncated`, narrow the path or page before projecting fields. Scripts only see data Gavel returned.

Captain estimates one token per four serialized JSON bytes, rounded up. Actual model token counts vary. Excess results return an error so the agent can narrow its query without mistaking partial data for a complete response. This limit applies to Captain-bound tools. Direct Gavel MCP calls use Clicky's script engine limits.

## Reading evidence

A clean run on the candidate is exact. A pre-commit run qualifies as content_match if the worktree Git tree stayed stable and equals the candidate tree. This includes non-ignored untracked files and unstaged changes. The comparison cannot prove what happened between samples or account for ignored files, external databases or environment differences.

Test, lint and fixture runner snapshots preserve recorded outcomes. Commit lint stores its own per-run record. Use the history actions with a saved run ID for detail and the verify-history action with a TODO reference for Captain iterations. A successful filtered run can contain baseline failures. Inspect skipped, inherited, cached and suppressed results separately.

Historical snapshots without both trees, multi-repository selections, merged remote results without independent provenance and unrecorded shell commands cannot independently establish readiness. Missing proof yields insufficient_evidence. Confirmed defects or failed required checks yield blocked. Only ready supports proceeding to the requested stage.
