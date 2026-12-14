package ui

func addDashboardCacheOpenAPI(document map[string]any) {
	paths := document["paths"].(map[string]any)
	resource := map[string]any{"name": "resource", "in": "path", "required": true, "schema": typed("string"), "example": "projects"}
	id := map[string]any{"name": "id", "in": "path", "required": true, "schema": typed("string")}
	base := cacheDataPrefix + "/{resource}"
	paths[base] = map[string]any{"get": map[string]any{
		"operationId": "listing_query", "summary": "List authorized rows with PostgREST filters", "tags": []string{"listings"},
		"parameters": []any{resource, queryParam("select", "Fields to return", false), queryParam("order", "Fields and sort directions", false), queryParam("limit", "Page size", false), queryParam("offset", "Rows to skip", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Listing page with X-Change-Cursor when a change feed is available", "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"type": "array", "items": typed("object")}}}},
			"400": map[string]any{"description": "Invalid query"},
			"404": map[string]any{"description": "Unknown resource"},
		},
	}}
	paths[base+"/{id}"] = map[string]any{"get": map[string]any{
		"operationId": "listing_lookup", "summary": "Get a listing row by ID", "tags": []string{"listings"},
		"parameters": []any{resource, id},
		"responses": map[string]any{
			"200": map[string]any{"description": "Listing row", "content": map[string]any{"application/json": map[string]any{"schema": typed("object")}}},
			"404": map[string]any{"description": "Unknown row or lookup unavailable"},
		},
	}}
	paths[base+"/changes"] = map[string]any{"get": map[string]any{
		"operationId": "listing_changes", "summary": "Follow listing changes through the SSE hub", "tags": []string{"listings"},
		"parameters": []any{resource, queryParam("after", "X-Change-Cursor from the listing page", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Listing changes", "content": map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}}},
			"404": map[string]any{"description": "Change feed unavailable"},
		},
	}}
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
	paths["/api/sessions/changes"] = map[string]any{"get": map[string]any{
		"operationId": "session_changes", "summary": "Follow local session summary changes through the SSE hub", "tags": []string{"sessions"},
		"parameters": []any{queryParam("after", "X-Change-Cursor returned by GET /api/sessions", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Changes since the snapshot, with event IDs for resume", "content": map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}}},
			"400": map[string]any{"description": "Invalid cursor"},
		},
	}}
}
