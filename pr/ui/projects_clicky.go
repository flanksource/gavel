package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/formatters"
)

// clickyMediaType is the content type that selects the clicky table/detail
// representation of the projects entity (the shape @flanksource/clicky-ui's
// <Clicky/> renders), as opposed to the plain JSON the dashboard consumes.
const clickyMediaType = "application/json+clicky"

// wantsClicky reports whether the caller asked for the clicky representation,
// either via the Accept header or an explicit ?format=clicky override.
func wantsClicky(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), clickyMediaType) ||
		r.URL.Query().Get("format") == "clicky"
}

// Columns and Row make projectInfo an api.TableProvider so a slice of them
// renders as a clicky table node via api.NewTableFrom.
func (p projectInfo) Columns() []api.ColumnDef {
	return []api.ColumnDef{
		{Name: "name", Label: "Name"},
		{Name: "short", Label: "Short name"},
		{Name: "dir", Label: "Directory"},
		{Name: "repos", Label: "Repos"},
		{Name: "procfile", Label: "Procfile"},
		{Name: "todos", Label: "Todos"},
		{Name: "provider", Label: "Todo Backend"},
	}
}

func (p projectInfo) Row() map[string]any {
	// A project whose counts failed to load renders its error rather than a
	// misleading 0/0.
	todos := p.Error
	if p.TodoCounts != nil {
		todos = fmt.Sprintf("%d/%d", p.TodoCounts.Open, p.TodoCounts.Total)
	}
	return map[string]any{
		"name":     p.Name,
		"short":    p.Short,
		"dir":      p.Dir,
		"repos":    strings.Join(p.Repos, ", "),
		"procfile": yesNo(p.HasProcfile),
		"todos":    todos,
		"provider": p.TodoBackend,
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// writeProjectsClicky renders the projects as the clicky document consumed by
// clicky-ui (a "table" node), reusing the same node converter the clicky-json
// formatter uses so the shape stays in lock-step with the library.
func writeProjectsClicky(w http.ResponseWriter, infos []projectInfo) {
	w.Header().Set("Content-Type", clickyMediaType)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formatters.NewClickyDocument(api.NewTableFrom(infos))) //nolint:errcheck
}

// handleOpenAPI serves the OpenAPI document that describes the projects surface
// as a clicky entity and the status/action endpoints used by the Projects tab.
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	document := projectsOpenAPI()
	if s.launchService != nil {
		if err := s.launchService.AddOpenAPI(document); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := addLifecycleOpenAPI(document); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := addTodoNewOpenAPI(document); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := addPRLinkedOpenAPI(document); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := addTodoPRLinksOpenAPI(document); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !s.hosted {
		if err := addRoutingOpenAPI(document); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := addProviderSettingsOpenAPI(document); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	addConnectionsOpenAPI(document)
	addFiltersOpenAPI(document)
	addTodoListOpenAPI(document)
	addDashboardCacheOpenAPI(document)
	respondJSON(w, http.StatusOK, document)
}

// projectSchema is the JSON Schema for a project create/update body, also the
// shape clicky-ui renders its create/edit form from.
func projectSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"name", "dir"},
		"properties": map[string]any{
			"name": map[string]any{"type": "string", "description": "Unique workspace name"},
			"dir":  map[string]any{"type": "string", "description": "Absolute path to the local checkout (a leading ~ is expanded)"},
			"repos": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "GitHub repos this directory backs (owner/repo)",
			},
		},
	}
}

// clickyOp builds one OpenAPI operation carrying its x-clicky entity metadata.
// idParam is empty for collection-scoped operations. extra is merged in for
// per-operation additions (parameters, requestBody).
func clickyOp(id, summary, verb, scope, idParam string, extra ...map[string]any) map[string]any {
	xclicky := map[string]any{"surface": "projects", "verb": verb, "scope": scope}
	if idParam != "" {
		xclicky["idParam"] = idParam
	}
	op := map[string]any{
		"operationId": id,
		"summary":     summary,
		"tags":        []string{"project"},
		"x-clicky":    xclicky,
		"responses":   map[string]any{"200": map[string]any{"description": "OK"}},
	}
	for _, e := range extra {
		for k, v := range e {
			op[k] = v
		}
	}
	return op
}

func nameParam() map[string]any {
	return map[string]any{"parameters": []any{map[string]any{
		"name":     "name",
		"in":       "path",
		"required": true,
		"schema":   map[string]any{"type": "string"},
	}}}
}

func jsonBody() map[string]any {
	return map[string]any{"requestBody": map[string]any{
		"required": true,
		"content":  map[string]any{"application/json": map[string]any{"schema": projectSchema()}},
	}}
}

func projectActionRequestSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"action"},
		"properties": map[string]any{
			"action":  map[string]any{"type": "string", "enum": []string{"lint", "test"}},
			"files":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"options": map[string]any{"type": "object", "additionalProperties": true, "description": "Authored overrides validated against the action's v2 schema. Omitted properties inherit project configuration and command defaults."},
		},
	}
}

func projectCommitQueueRequestSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"action"},
		"properties": map[string]any{
			"action": map[string]any{"type": "string", "enum": []string{"commit", "open-pr"}},
			"files":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Working tree files to snapshot. Open PR pushes existing commits when empty."},
			"selections": map[string]any{
				"type": "object", "description": "Partial selections by commit path. Other selected files are committed in full.",
				"additionalProperties": map[string]any{
					"type": "object", "required": []string{"revision", "lines"},
					"properties": map[string]any{
						"revision": map[string]any{"type": "string"},
						"lines":    map[string]any{"$ref": "#/components/schemas/ProjectStageLinesRequest/properties/lines"},
					},
				},
			},
			"options":  map[string]any{"type": "object", "additionalProperties": true, "description": "Authored overrides; omitted properties inherit configuration. For commit, validated against the commit v2 schema and carrying the files. For open-pr, the open-pr schema's push flags (push, target, auto-merge, merge-type), beside the files."},
			"worktree": map[string]any{"type": "string", "description": "Absolute path of the project worktree to commit in; defaults to the project directory"},
		},
	}
}

func projectActionSchemaResponseSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"schemaVersion", "action", "schema", "defaults"},
		"properties": map[string]any{
			"schemaVersion": map[string]any{"type": "integer", "enum": []int{2}},
			"action":        map[string]any{"type": "string", "enum": []string{"commit", "open-pr", "lint", "test"}},
			"schema":        map[string]any{"type": "object", "additionalProperties": true, "description": "Embedded action schema with native Clicky form annotations."},
			"defaults":      map[string]any{"type": "object", "additionalProperties": true, "description": "Display hints only. Do not merge these into submitted options or saved preferences."},
		},
	}
}

func projectDiffResponseSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"path", "diff", "staged", "unstaged", "truncated", "binary", "editable"},
		"properties": map[string]any{
			"path":      map[string]any{"type": "string"},
			"diff":      map[string]any{"type": "string"},
			"revision":  map[string]any{"type": "string", "description": "Fingerprint of the single-file HEAD to working tree diff for line selections"},
			"staged":    map[string]any{"type": "string", "description": "For a single-file path, its HEAD→index patch; empty for folders"},
			"unstaged":  map[string]any{"type": "string", "description": "For a single-file path, its index→worktree patch (the /dev/null diff for an untracked file); empty for folders"},
			"truncated": map[string]any{"type": "boolean"},
			"binary":    map[string]any{"type": "boolean"},
			"editable":  map[string]any{"type": "boolean", "description": "Whether the diff has a single regular working-tree file eligible for editing"},
		},
	}
}

func projectActionStatusSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"running"},
		"properties": map[string]any{
			"action":    map[string]any{"type": "string", "enum": []string{"lint", "test"}},
			"running":   map[string]any{"type": "boolean"},
			"startedAt": map[string]any{"type": "string", "format": "date-time"},
			"endedAt":   map[string]any{"type": "string", "format": "date-time"},
			"exitCode":  map[string]any{"type": "integer"},
			"output":    map[string]any{"type": "string"},
			"error":     map[string]any{"type": "string"},
		},
	}
}

func projectCommitRunSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"runId"},
		"properties": map[string]any{
			"runId":  map[string]any{"type": "string", "description": "Clicky task group id"},
			"taskId": map[string]any{"type": "string", "description": "Task id for a single queued commit"},
		},
	}
}

func projectIgnoreRequestSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"path"},
		"properties": map[string]any{
			"path":      map[string]any{"type": "string"},
			"directory": map[string]any{"type": "boolean"},
			"extension": map[string]any{"type": "string", "pattern": `^\.[A-Za-z0-9._-]+$`, "description": "Ignore every file with this extension (rule *<extension>); path is then the changed file acted on. Mutually exclusive with directory"},
		},
	}
}

func projectIgnoreResponseSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"path", "directory", "rule", "added"},
		"properties": map[string]any{
			"path":      map[string]any{"type": "string"},
			"directory": map[string]any{"type": "boolean"},
			"extension": map[string]any{"type": "string"},
			"rule":      map[string]any{"type": "string"},
			"added":     map[string]any{"type": "boolean"},
		},
	}
}

func projectStatusSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"project", "workDir", "branch", "files", "resultsStale", "action"},
		"properties": map[string]any{
			"project":      map[string]any{"$ref": "#/components/schemas/Project"},
			"workDir":      map[string]any{"type": "string"},
			"branch":       map[string]any{"type": "string"},
			"files":        map[string]any{"type": "array", "items": map[string]any{"$ref": "#/components/schemas/ProjectFileStatus"}},
			"resultsStale": map[string]any{"type": "boolean"},
			"action":       map[string]any{"$ref": "#/components/schemas/ProjectActionStatus"},
		},
	}
}

func projectFileStatusSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"path", "state", "adds", "dels", "testStatus", "lintStatus", "resultsStale"},
		"properties": map[string]any{
			"path":         map[string]any{"type": "string"},
			"previousPath": map[string]any{"type": "string"},
			"state":        map[string]any{"type": "string", "enum": []string{"staged", "unstaged", "both", "untracked", "conflict"}},
			"stagedKind":   map[string]any{"type": "string"},
			"workKind":     map[string]any{"type": "string"},
			"adds":         map[string]any{"type": "integer"},
			"dels":         map[string]any{"type": "integer"},
			"resultsStale": map[string]any{"type": "boolean"},
			"testStatus":   map[string]any{"type": "object"},
			"lintStatus":   map[string]any{"type": "object"},
			"problems":     map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"linkedDependencies": map[string]any{"type": "array", "items": map[string]any{
				"type": "object", "required": []string{"name", "target"},
				"properties": map[string]any{"name": map[string]any{"type": "string"}, "target": map[string]any{"type": "string"}},
			}},
		},
	}
}

func projectLifecycleOp(id, summary, statusCode, responseSchema string, extra ...map[string]any) map[string]any {
	op := map[string]any{
		"operationId": id,
		"summary":     summary,
		"tags":        []string{"project"},
		"parameters":  nameParam()["parameters"],
		"responses": map[string]any{statusCode: map[string]any{
			"description": "OK",
			"content": map[string]any{"application/json": map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/" + responseSchema},
			}},
		}},
	}
	for _, fields := range extra {
		for key, value := range fields {
			op[key] = value
		}
	}
	return op
}

func projectsOpenAPI() map[string]any {
	return map[string]any{
		"openapi": "3.0.0",
		"info":    map[string]any{"title": "Gavel PR Dashboard", "version": "1.0.0"},
		"x-clicky": map[string]any{"surfaces": []any{map[string]any{
			"key":         "projects",
			"entity":      "project",
			"title":       "Projects",
			"description": "Local workspace directories tracked by the dashboard.",
		}}},
		"paths": withEntries(map[string]any{
			"/api/projects": map[string]any{
				"get": clickyOp("projects_list", "List projects", "list", "collection", "", map[string]any{"parameters": []any{map[string]any{
					"name": "exclude", "in": "query", "required": false,
					"description": "Drop the projects a workspace filter holds, e.g. hidden-projects; repeatable. Each project's hidden flag is computed from hidden-projects either way",
					"schema":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				}}}),
				"post": clickyOp("projects_create", "Create project", "create", "collection", "", jsonBody()),
			},
			"/api/projects/{name}": map[string]any{
				"get":    clickyOp("projects_get", "Get project", "get", "entity", "name", nameParam()),
				"put":    clickyOp("projects_update", "Update project", "update", "entity", "name", nameParam(), jsonBody()),
				"delete": clickyOp("projects_delete", "Delete project", "delete", "entity", "name", nameParam()),
			},
			"/api/projects/{name}/status": map[string]any{
				"get": projectLifecycleOp("projects_status", "Get project working-tree status", "200", "ProjectStatus", map[string]any{
					"parameters": append(nameParam()["parameters"].([]any), map[string]any{
						"name": "includeResults", "in": "query", "required": false,
						"description": "Enrich changed files with the latest test and lint snapshot",
						"schema":      map[string]any{"type": "boolean", "default": false},
					}, worktreeParam()),
				}),
			},
			"/api/projects/{name}/commit-queue": map[string]any{
				"post": projectLifecycleOp("projects_commit_queue_add", "Add a serial commit task to the project's current task group", "202", "ProjectCommitRun", map[string]any{
					"parameters": append(nameParam()["parameters"].([]any), gitLockPromptParam()),
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{"application/json": map[string]any{
							"schema": map[string]any{"$ref": "#/components/schemas/ProjectCommitQueueRequest"},
						}},
					},
				}),
			},
			"/api/projects/{name}/commit-queue/{runId}/retry": map[string]any{
				"post": projectLifecycleOp("projects_commit_queue_retry", "Re-queue the failed and canceled commits of a finished commit run as a new run", "202", "ProjectCommitRun", map[string]any{
					"parameters": append(nameParam()["parameters"].([]any), map[string]any{
						"name": "runId", "in": "path", "required": true,
						"description": "Id of the finished commit queue run to retry",
						"schema":      map[string]any{"type": "string"},
					}),
				}),
			},
			"/api/projects/{name}/actions": map[string]any{
				"post": projectLifecycleOp("projects_action", "Run a project lint or test action (commits are queued instead)", "202", "ProjectActionStatus", map[string]any{
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{"application/json": map[string]any{
							"schema": map[string]any{"$ref": "#/components/schemas/ProjectActionRequest"},
						}},
					},
				}),
			},
			"/api/projects/{name}/actions/schema": map[string]any{
				"get": projectLifecycleOp("projects_action_schema", "Get safe advanced commit, open-pr, lint, or test options", "200", "ProjectActionSchema", map[string]any{
					"parameters": append(nameParam()["parameters"].([]any), map[string]any{
						"name": "action", "in": "query", "required": true,
						"schema": map[string]any{"type": "string", "enum": []string{"commit", "open-pr", "lint", "test"}},
					}),
				}),
			},
			"/api/project-runs/{runId}/api/tests/stream": map[string]any{
				"get": map[string]any{
					"operationId": "project_action_run_stream",
					"summary":     "Stream structured project test or lint run details",
					"tags":        []string{"project"},
					"parameters": []any{map[string]any{
						"name": "runId", "in": "path", "required": true, "schema": map[string]any{"type": "string"},
					}},
					"responses": map[string]any{"200": map[string]any{"description": "Server-sent test-runner snapshots"}},
				},
			},
			"/api/projects/{name}/diff": map[string]any{
				"get": projectLifecycleOp("projects_diff", "Get a working-tree diff for a changed file or folder", "200", "ProjectDiff", map[string]any{
					"parameters": append(nameParam()["parameters"].([]any), map[string]any{
						"name": "path", "in": "query", "required": true,
						"schema": map[string]any{"type": "string"},
					}, map[string]any{
						"name": "image", "in": "query", "description": "Return image bytes for a single changed file",
						"schema": map[string]any{"type": "string", "enum": []string{"index", "worktree"}},
					}, worktreeParam()),
					"responses": map[string]any{"200": map[string]any{
						"description": "Project diff or requested image",
						"content": map[string]any{
							"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/ProjectDiff"}},
							"image/*":          map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
						},
					}},
				}),
			},
			"/api/projects/{name}/ignore": map[string]any{
				"post": projectLifecycleOp("projects_ignore", "Add an untracked file or directory to .gitignore", "200", "ProjectIgnoreResponse",
					jsonRequestBody("ProjectIgnoreRequest"),
					map[string]any{"parameters": append(nameParam()["parameters"].([]any), worktreeParam())}),
			},
		}, withEntries(projectGitOpenAPIPaths(), withEntries(projectCheckoutSwitchOpenAPIPaths(), withEntries(projectRebaseOpenAPIPaths(), projectIndexOpenAPIPaths())))),
		"components": map[string]any{"schemas": withEntries(map[string]any{
			"Project":                   projectSchema(),
			"ProjectFileStatus":         projectFileStatusSchema(),
			"ProjectStatus":             projectStatusSchema(),
			"ProjectActionRequest":      projectActionRequestSchema(),
			"ProjectCommitQueueRequest": projectCommitQueueRequestSchema(),
			"ProjectActionStatus":       projectActionStatusSchema(),
			"ProjectCommitRun":          projectCommitRunSchema(),
			"ProjectActionSchema":       projectActionSchemaResponseSchema(),
			"ProjectDiff":               projectDiffResponseSchema(),
			"ProjectIgnoreRequest":      projectIgnoreRequestSchema(),
			"ProjectIgnoreResponse":     projectIgnoreResponseSchema(),
		}, withEntries(projectGitOpenAPISchemas(), withEntries(projectCheckoutSwitchOpenAPISchemas(), projectIndexOpenAPISchemas())))},
	}
}

// withEntries adds extra's entries to base, so a document section can be
// assembled from several files.
func withEntries(base, extra map[string]any) map[string]any {
	for key, value := range extra {
		base[key] = value
	}
	return base
}
