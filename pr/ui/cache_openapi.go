package ui

func addDashboardCacheOpenAPI(document map[string]any) {
	paths := document["paths"].(map[string]any)
	paths["/api/sessions/changes"] = map[string]any{"get": map[string]any{
		"operationId": "session_changes", "summary": "Follow local session summary changes through the SSE hub", "tags": []string{"sessions"},
		"parameters": []any{queryParam("after", "X-Change-Cursor returned by GET /api/sessions", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Changes since the snapshot, with event IDs for resume", "content": map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}}},
			"400": map[string]any{"description": "Invalid cursor"},
		},
	}}
}
