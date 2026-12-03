package ui

func projectRebaseOpenAPIPaths() map[string]any {
	conflictParams := append(nameParam()["parameters"].([]any), worktreeParam(),
		queryParam("operation", "ID of the paused rebase or merge operation", true),
		queryParam("path", "Conflicted path, relative to the worktree root", true))
	return map[string]any{
		"/api/projects/{name}/branch/rebase/continue": map[string]any{
			"post": projectLifecycleOp("projects_branch_rebase_continue", "Continue a paused rebase or merge once every conflict is staged, then restore saved local edits", "200", "ProjectRebaseOperation", jsonRequestBody("ProjectRebaseRequest")),
		},
		"/api/projects/{name}/branch/rebase/conflict": map[string]any{
			"get": projectLifecycleOp("projects_branch_rebase_conflict", "Read a conflicted path of a paused operation with its base and both sides", "200", "ProjectRebaseConflictFile", map[string]any{"parameters": conflictParams}),
		},
		"/api/projects/{name}/branch/rebase/resolve": map[string]any{
			"post": projectLifecycleOp("projects_branch_rebase_resolve", "Save and stage the resolution of a conflicted path, or delete it", "200", "ProjectRebaseOperation", jsonRequestBody("ProjectRebaseResolveRequest")),
		},
	}
}

func projectRebaseOpenAPISchemas() map[string]any {
	side := objectSchema([]string{"label", "content", "present"}, map[string]any{
		"label": typed("string"), "content": typed("string"),
		"present": map[string]any{"type": "boolean", "description": "False when this side added or deleted the path"},
	})
	strategy := map[string]any{"type": "string", "enum": []string{"rebase", "merge"}, "description": "Rebase the branch onto the target (default) or merge the target into it"}
	operation := objectSchema([]string{"id", "worktree", "branch", "strategy", "target", "targetSha", "originalHead", "stashSha", "phase", "error", "conflicts", "aborted"}, map[string]any{
		"id": typed("string"), "worktree": typed("string"), "branch": typed("string"), "strategy": strategy, "rebaseMerges": typed("boolean"), "noFastForward": typed("boolean"), "target": typed("string"), "targetSha": typed("string"), "originalHead": typed("string"), "stashSha": typed("string"), "phase": typed("string"), "error": typed("string"), "conflicts": map[string]any{"type": "array", "items": typed("string")}, "aborted": typed("boolean"),
	})
	return map[string]any{
		"ProjectRebaseOperation": operation,
		"ProjectRebaseConflictFile": objectSchema([]string{"path", "content", "exists", "base", "ours", "theirs"}, map[string]any{
			"path": typed("string"), "content": map[string]any{"type": "string", "description": "Working file with conflict markers"},
			"exists": map[string]any{"type": "boolean", "description": "False when the working file was deleted"},
			"base":   side, "ours": map[string]any{"allOf": []any{side}, "description": "The line being built on: the target when rebasing, the branch when merging"},
			"theirs": map[string]any{"allOf": []any{side}, "description": "What is being applied: the replayed commit when rebasing, the target when merging"},
		}),
		"ProjectRebaseResolveRequest": objectSchema([]string{"worktree", "operation", "path"}, map[string]any{
			"worktree": typed("string"), "operation": typed("string"), "path": typed("string"),
			"content": map[string]any{"type": "string", "description": "Resolved file content; rejected while it holds conflict markers"},
			"delete":  map[string]any{"type": "boolean", "description": "Resolve by removing the path instead"},
		}),
		"ProjectRebaseRequest": objectSchema([]string{"worktree"}, map[string]any{
			"worktree": typed("string"), "branch": typed("string"), "target": map[string]any{"type": "string", "description": "Full refs/heads branch or refs/remotes/origin/main"}, "expectedHead": typed("string"), "operation": map[string]any{"type": "string", "description": "Required to resume or abort an existing operation; start requires branch, target and expectedHead"},
			"strategy":      strategy,
			"rebaseMerges":  map[string]any{"type": "boolean", "description": "Keep the branch's merge commits when rebasing (rebase strategy only)"},
			"noFastForward": map[string]any{"type": "boolean", "description": "Record a merge commit even when the branch could fast-forward (merge strategy only)"},
		}),
		"ProjectRebaseContext": objectSchema([]string{"executable", "branch", "head", "dirtyCount", "targets", "operation"}, map[string]any{
			"executable": typed("string"),
			"branch":     typed("string"), "head": typed("string"), "dirtyCount": typed("integer"),
			"targets":   map[string]any{"type": "array", "items": objectSchema([]string{"ref", "label"}, map[string]any{"ref": typed("string"), "label": typed("string")})},
			"operation": map[string]any{"anyOf": []any{operation, typed("null")}},
		}),
	}
}
