package ui

// worktreeParam is the optional ?worktree= that scopes a project request to
// one of its linked worktrees.
func worktreeParam() map[string]any {
	return map[string]any{
		"name": "worktree", "in": "query", "required": false,
		"description": "Absolute path of one of the project's git worktrees; defaults to the project directory",
		"schema":      map[string]any{"type": "string"},
	}
}

func branchQueryParams(withFile bool) map[string]any {
	params := append(nameParam()["parameters"].([]any), map[string]any{
		"name": "branch", "in": "query", "required": true, "schema": map[string]any{"type": "string"},
	})
	if withFile {
		params = append(params, map[string]any{
			"name": "file", "in": "query", "required": false, "schema": map[string]any{"type": "string"},
		})
	}
	return map[string]any{"parameters": params}
}

func jsonRequestBody(schema string) map[string]any {
	return map[string]any{"requestBody": map[string]any{
		"required": true,
		"content": map[string]any{"application/json": map[string]any{
			"schema": map[string]any{"$ref": "#/components/schemas/" + schema},
		}},
	}}
}

func projectGitOpenAPIPaths() map[string]any {
	summary := projectLifecycleOp("projects_git_summary", "Get every project's unmerged line counts, worktrees, unmerged branches and branches with uncommitted files", "200", "ProjectGitSummaries")
	delete(summary, "parameters")
	merge := projectLifecycleOp("projects_branch_merge", "Merge a branch with autostash, then remove its worktree and branch", "200", "ProjectBranchMergeResponse", jsonRequestBody("ProjectBranchMergeRequest"))
	merge["responses"].(map[string]any)["409"] = map[string]any{
		"description": "Merge refused or aborted",
		"content":     map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/ProjectBranchMergeError"}}},
	}
	return map[string]any{
		"/api/projects/git-summary": map[string]any{"get": summary},
		"/api/projects/{name}/git": map[string]any{
			"get": projectLifecycleOp("projects_git", "Get a project's worktrees and unmerged branches", "200", "ProjectGit"),
		},
		"/api/projects/{name}/commits": map[string]any{
			"get": projectLifecycleOp("projects_commits", "List checkout history or a local branch's commits ahead of base", "200", "ProjectCommits", map[string]any{"parameters": append(nameParam()["parameters"].([]any), worktreeParam(), map[string]any{
				"name": "branch", "in": "query", "required": false,
				"description": "Local branch to compare to the project base. Mutually exclusive with worktree.",
				"schema":      map[string]any{"type": "string"},
			}, map[string]any{
				"name": "limit", "in": "query", "required": false,
				"description": "How many commits to list, newest first; 1 to 500, default 50",
				"schema":      map[string]any{"type": "integer", "minimum": 1, "maximum": maxProjectCommitLimit},
			})}),
		},
		"/api/projects/{name}/branch/files": map[string]any{
			"get": projectLifecycleOp("projects_branch_files", "List the files a branch changed since it forked from base", "200", "ProjectBranchFiles", branchQueryParams(false)),
		},
		"/api/projects/{name}/branch/diff": map[string]any{
			"get": projectLifecycleOp("projects_branch_diff", "Get a branch's diff since it forked from base", "200", "ProjectBranchDiff", branchQueryParams(true)),
		},
		"/api/projects/{name}/branch/merge": map[string]any{
			"post": merge,
		},
		"/api/projects/{name}/branch/merge/prepare": map[string]any{
			"post": projectLifecycleOp("projects_branch_merge_prepare", "Prepare the source worktree for an AI merge", "200", "PreparedBranchAIMerge", jsonRequestBody("PrepareBranchAIMergeRequest")),
		},
		"/api/projects/{name}/branch/pr": map[string]any{
			"post": projectLifecycleOp("projects_branch_pr", "Open a pull request carrying a branch's commits", "200", "ProjectBranchPRResponse", jsonRequestBody("ProjectBranchPRRequest")),
		},
		"/api/projects/{name}/branch/cherry-pick": map[string]any{
			"get": projectLifecycleOp("projects_branch_cherry_pick_candidates", "List a branch's commits not on a cherry-pick target and the targets it can be picked onto", "200", "ProjectBranchCherryPickCandidates", map[string]any{"parameters": append(branchQueryParams(false)["parameters"].([]any),
				map[string]any{"name": "remote", "in": "query", "required": false, "description": "Target an origin branch (true) or a checked-out local branch (false, default)", "schema": typed("boolean")},
				map[string]any{"name": "target", "in": "query", "required": false, "description": "Target branch; defaults to the PR base for origin, the project's base branch for local", "schema": typed("string")},
			)}),
			"post": projectLifecycleOp("projects_branch_cherry_pick", "Cherry-pick chosen commits of a branch onto an origin branch through a pull request, or onto a checked-out local branch", "200", "ProjectBranchCherryPickResponse", jsonRequestBody("ProjectBranchCherryPickRequest")),
		},
		"/api/projects/{name}/branch/rebase": map[string]any{
			"get":  projectLifecycleOp("projects_branch_rebase_context", "Get rebase targets and a worktree's recoverable operation", "200", "ProjectRebaseContext", map[string]any{"parameters": append(nameParam()["parameters"].([]any), worktreeParam())}),
			"post": projectLifecycleOp("projects_branch_rebase", "Rebase a checked-out branch and restore its saved local edits", "200", "ProjectRebaseOperation", jsonRequestBody("ProjectRebaseRequest")),
		},
		"/api/projects/{name}/branch/delete": projectBranchDeleteOpenAPIPath(),
		"/api/projects/{name}/branch/rebase/abort": map[string]any{
			"post": projectLifecycleOp("projects_branch_rebase_abort", "Abort an owned rebase and restore its saved local edits", "200", "ProjectRebaseOperation", jsonRequestBody("ProjectRebaseRequest")),
		},
		"/api/git/stream": map[string]any{"get": map[string]any{
			"operationId": "git_stream",
			"summary":     "Stream {project: generation} for every tracked project whenever a repository's git state changes",
			"tags":        []string{"project"},
			"responses": map[string]any{"200": map[string]any{
				"description": "Server-sent events; each data frame is a ProjectGitGenerations object",
				"content":     map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}},
			}},
		}},
		"/api/git/focus": map[string]any{"post": map[string]any{
			"operationId": "git_focus",
			"summary":     "Rescan a project's worktree at the hot cadence for the next 30 seconds",
			"tags":        []string{"project"},
			"requestBody": jsonRequestBody("GitFocusRequest")["requestBody"],
			"responses":   map[string]any{"204": map[string]any{"description": "Focused"}},
		}},
	}
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "required": required, "properties": properties}
}

func typed(kind string) map[string]any { return map[string]any{"type": kind} }

func projectGitOpenAPISchemas() map[string]any {
	diffStat := objectSchema([]string{"commits", "files", "adds", "dels"}, map[string]any{
		"commits": typed("integer"), "files": typed("integer"), "adds": typed("integer"), "dels": typed("integer"),
	})
	changes := objectSchema([]string{"staged", "unstaged", "both", "untracked", "conflict", "adds", "dels"}, map[string]any{
		"staged": typed("integer"), "unstaged": typed("integer"), "both": typed("integer"), "untracked": typed("integer"),
		"conflict": typed("integer"), "adds": typed("integer"), "dels": typed("integer"),
	})
	dateTime := map[string]any{"type": "string", "format": "date-time"}
	worktree := objectSchema([]string{"path", "branch", "head", "primary", "detached", "prunable", "changes", "ahead", "lastCommitAt"}, map[string]any{
		"path": typed("string"), "branch": typed("string"), "head": typed("string"), "primary": typed("boolean"),
		"detached": typed("boolean"), "prunable": typed("boolean"), "changes": changes, "ahead": typed("integer"),
		"lastCommitAt": dateTime, "touchedAt": dateTime, "statusScannedAt": dateTime,
	})
	branch := objectSchema([]string{"name", "head", "ahead", "behind", "worktree", "diff", "lastCommitAt"}, map[string]any{
		"name": typed("string"), "head": typed("string"), "ahead": typed("integer"), "behind": typed("integer"),
		"worktree": typed("string"), "diff": diffStat, "lastCommitAt": dateTime,
	})
	summary := objectSchema([]string{"name", "base", "adds", "dels", "worktrees", "branches", "uncommittedBranches"}, map[string]any{
		"name": typed("string"), "base": typed("string"),
		"adds":      map[string]any{"type": "integer", "description": "Lines added by the primary checkout's uncommitted changes"},
		"dels":      map[string]any{"type": "integer", "description": "Lines removed by the primary checkout's uncommitted changes"},
		"worktrees": map[string]any{"type": "integer", "description": "Linked worktrees, the primary checkout excluded"},
		"branches":  typed("integer"), "error": typed("string"),
		"uncommittedBranches": map[string]any{"type": "integer", "minimum": 0, "description": "Distinct named branches with uncommitted files in live worktrees, including the primary checkout and base branch; detached and prunable worktrees excluded"},
		"branch":              map[string]any{"type": "string", "description": "The primary checkout's current branch"},
		"lastActivityAt":      map[string]any{"type": "string", "format": "date-time", "description": "Newest commit or uncommitted edit across the live worktrees; absent when none is dated"},
	})
	schemas := map[string]any{
		"ProjectGitSummaries": map[string]any{"type": "array", "items": summary},
		"ProjectGit": objectSchema([]string{"base", "baseSha", "currentBranch", "baseCheckedOut", "upstreamAhead", "upstreamBehind", "worktrees", "branches", "computedAt", "generation"}, map[string]any{
			"base": typed("string"), "baseSha": typed("string"), "currentBranch": typed("string"), "baseCheckedOut": typed("boolean"),
			"upstream":       map[string]any{"type": "string", "description": "Ref the primary checkout tracks (e.g. origin/main); absent when it tracks none"},
			"upstreamAhead":  map[string]any{"type": "integer", "description": "Primary checkout commits not in its upstream"},
			"upstreamBehind": map[string]any{"type": "integer", "description": "Upstream commits not in the primary checkout"},
			"worktrees":      map[string]any{"type": "array", "items": worktree},
			"branches":       map[string]any{"type": "array", "items": branch},
			"computedAt":     dateTime, "generation": typed("integer"), "error": typed("string"),
		}),
		"ProjectGitGenerations": map[string]any{"type": "object", "additionalProperties": typed("integer")},
		"GitFocusRequest": objectSchema([]string{"project"}, map[string]any{
			"project": typed("string"),
			"worktree": map[string]any{
				"type":        "string",
				"description": "Absolute path of one of the project's git worktrees; defaults to the project directory",
			},
		}),
		"ProjectCommits": map[string]any{"type": "array", "items": objectSchema([]string{"hash", "subject", "authorName", "authorEmail", "authorDate"}, map[string]any{
			"hash": typed("string"), "subject": typed("string"), "body": typed("string"),
			"authorName": typed("string"), "authorEmail": typed("string"), "authorDate": map[string]any{"type": "string", "format": "date-time"},
			"refs": map[string]any{
				"type": "array", "description": "Refs decorating the commit, as git log --decorate shows them",
				"items": objectSchema([]string{"name", "kind"}, map[string]any{
					"name":    typed("string"),
					"kind":    map[string]any{"type": "string", "enum": []string{"head", "branch", "remote", "tag", "other"}},
					"current": map[string]any{"type": "boolean", "description": "HEAD is on this local branch"},
				}),
			},
		})},
		"ProjectBranchFiles": objectSchema([]string{"hash", "files"}, map[string]any{
			"hash": typed("string"), "base": typed("string"), "files": map[string]any{"type": "array", "items": typed("object")},
		}),
		"ProjectBranchDiff": objectSchema([]string{"diff", "truncated", "binary", "path", "commit"}, map[string]any{
			"diff": typed("string"), "truncated": typed("boolean"), "binary": typed("boolean"), "path": typed("string"), "commit": typed("string"),
		}),
		"ProjectBranchMergeRequest": objectSchema([]string{"branch", "mode"}, map[string]any{
			"branch": typed("string"), "mode": map[string]any{"type": "string", "enum": []string{"squash", "incremental"}},
			"message": map[string]any{"type": "string", "description": "Squash commit message; generated from the branch's commits when empty"},
			"target":  map[string]any{"type": "string", "description": "Local branch to land onto; defaults to the base branch in the primary checkout. Any other target must be checked out in one of the project's checkouts"},
		}),
		"ProjectBranchMergeResponse": objectSchema([]string{"targetBranch", "landedSha", "mode", "commits", "worktreeRemoved", "branchDeleted"}, map[string]any{
			"targetBranch": typed("string"), "landedSha": typed("string"), "mode": typed("string"), "commits": typed("integer"),
			"worktreeRemoved": typed("boolean"), "branchDeleted": typed("boolean"),
		}),
		"ProjectBranchMergeError": objectSchema([]string{"error"}, map[string]any{
			"error":     typed("string"),
			"aborted":   map[string]any{"type": "boolean", "description": "The attempted merge was rolled back and saved local changes were restored"},
			"conflicts": map[string]any{"type": "array", "items": typed("string")},
		}),
		"PrepareBranchAIMergeRequest": objectSchema([]string{"branch", "target", "source"}, map[string]any{
			"branch": typed("string"), "target": typed("string"),
			"source": map[string]any{"type": "string", "enum": []string{"existing", "new"}},
		}),
		"PreparedBranchAIMerge": objectSchema([]string{"repo", "worktree", "executable"}, map[string]any{
			"repo": typed("string"), "worktree": typed("string"), "executable": typed("string"),
		}),
		"ProjectBranchPRRequest": objectSchema([]string{"branch"}, map[string]any{
			"branch": typed("string"), "draft": typed("boolean"),
		}),
		"ProjectBranchPRResponse": objectSchema([]string{"number", "url", "topicBranch"}, map[string]any{
			"number": typed("integer"), "url": typed("string"), "topicBranch": typed("string"),
		}),
		"ProjectBranchCherryPickCandidates": objectSchema([]string{"target", "remote", "targets", "commits"}, map[string]any{
			"target": typed("string"), "remote": typed("boolean"),
			"targets": map[string]any{"type": "array", "items": typed("string"), "description": "Origin branches, or the local branches checked out in a project checkout"},
			"commits": map[string]any{"$ref": "#/components/schemas/ProjectCommits"},
		}),
		"ProjectBranchCherryPickRequest": objectSchema([]string{"branch", "target", "remote", "commits"}, map[string]any{
			"branch": typed("string"), "target": typed("string"), "remote": typed("boolean"),
			"commits": map[string]any{"type": "array", "items": typed("string"), "description": "Full shas, applied oldest first"},
			"draft":   map[string]any{"type": "boolean", "description": "Open the pull request as a draft (origin targets only)"},
		}),
		"ProjectBranchCherryPickResponse": objectSchema([]string{"targetBranch", "commits"}, map[string]any{
			"targetBranch": typed("string"), "commits": typed("integer"),
			"landedSha": map[string]any{"type": "string", "description": "Target tip after a local cherry-pick"},
			"number":    typed("integer"), "url": typed("string"), "topicBranch": typed("string"),
		}),
	}
	for name, schema := range projectRebaseOpenAPISchemas() {
		schemas[name] = schema
	}
	for name, schema := range projectBranchDeleteOpenAPISchemas() {
		schemas[name] = schema
	}
	return schemas
}
