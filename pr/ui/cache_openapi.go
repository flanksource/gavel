package ui

func addDashboardCacheOpenAPI(document map[string]any) {
	paths := document["paths"].(map[string]any)
	paths["/api/prs/detail/touch"] = map[string]any{"post": map[string]any{
		"operationId": "prs_detail_touch", "summary": "Renew foreground refresh for a visible pull request", "tags": []string{"pr"},
		"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{
			"schema": objectSchema([]string{"repo", "number"}, map[string]any{
				"repo": typed("string"), "number": map[string]any{"type": "integer", "minimum": 1},
			}),
		}}},
		"responses": map[string]any{
			"204": map[string]any{"description": "Viewer activity accepted"},
			"400": map[string]any{"description": "Invalid repository or pull request number"},
			"404": map[string]any{"description": "Repository unavailable"},
			"503": map[string]any{"description": "Cache unavailable"},
		},
	}}
	paths["/api/v1/sessions/changes"] = map[string]any{"get": map[string]any{
		"operationId": "session_changes", "summary": "Follow local session summary changes through the SSE hub", "tags": []string{"sessions"},
		"parameters": []any{queryParam("after", "X-Change-Cursor returned by GET /api/v1/sessions", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Changes since the snapshot, with event IDs for resume", "content": map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}}},
			"400": map[string]any{"description": "Invalid cursor"},
		},
	}}
}
