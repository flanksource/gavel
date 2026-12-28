package ui

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHostedPRLifecycleOffersPreviewsAndRefusesActions sends every request to one server, so a
// response that kept the shared checkout held would block the next request.
func TestHostedPRLifecycleOffersPreviewsAndRefusesActions(t *testing.T) {
	h := newHostedLanding(t)
	headSHA, headRepository := strings.Repeat("a", 40), "https://github.com/acme/app"
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"id":"P","number":7,"title":"Fix the build","state":"OPEN","url":"https://github.com/acme/app/pull/7",
			"headRefName":"fix","baseRefName":"main","headRefOid":%q,"headRepository":{"url":%q},"baseRef":{"target":{"oid":%q}}}}}}`, headSHA, headRepository, h.setup)
	}))
	t.Cleanup(gh.Close)
	t.Setenv("GITHUB_API_URL", gh.URL)

	call := func(method, query string, body any) (int, map[string]any) {
		return hostedCall(t, h.base, method, "/api/pr/lifecycle?"+query, h.creator, "org:member", body)
	}
	const pr = "repo=acme/app&number=7"
	refuses := func(want int, message, query string, body map[string]any) {
		t.Helper()
		status, answer := call(http.MethodPost, query, body)
		assert.Equal(t, want, status, answer)
		assert.Equal(t, message, answer["error"])
	}

	refuses(http.StatusBadRequest, "Unknown PR lifecycle operation.", pr, map[string]any{"operation": "merge"})
	refuses(http.StatusBadRequest, "A repository and a positive PR number are required.", "repo=acme/app&number=0", map[string]any{"operation": "preview"})
	refuses(http.StatusNotFound, "This organization has no connected GitHub repository with that name.", "repo=acme/other&number=7", map[string]any{"operation": "preview"})
	refuses(http.StatusNotFound, "No controllable run on this pull request.", pr, map[string]any{"operation": "cancel"})

	status, history := call(http.MethodGet, pr+"&history=1", nil)
	require.Equal(t, http.StatusOK, status, history)
	assert.Equal(t, map[string]any{"runs": []any{}}, history)

	status, view := call(http.MethodGet, pr, nil)
	require.Equal(t, http.StatusOK, status, view)
	assert.Equal(t, headSHA, view["headSha"])
	assert.Equal(t, true, view["sandboxUnavailable"])
	actions := view["actions"].([]any)
	require.Len(t, actions, 2, "a review of the PR's creation and of its update")
	action := actions[0].(map[string]any)
	step := action["step"].(map[string]any)
	assert.Equal(t, "review", step["name"])
	assert.Nil(t, step["spec"])

	selection := map[string]any{
		"headSha": headSHA, "definition": view["definition"], "step": step["name"],
		"eventId": action["event"].(map[string]any)["id"], "operation": "preview",
	}
	with := func(fields map[string]any) map[string]any {
		body := maps.Clone(selection)
		maps.Copy(body, fields)
		return body
	}
	refuses(http.StatusConflict, "The PR or repository settings changed. Choose an action again.", pr, with(map[string]any{"definition": "stale"}))

	status, preview := call(http.MethodPost, pr, selection)
	require.Equal(t, http.StatusOK, status, preview)
	assert.Contains(t, preview["spec"].(map[string]any)["user"], "Fix the build")
	assert.NotEmpty(t, preview["specHash"])
	delete(preview, "spec")
	delete(preview, "specHash")
	noSandbox := "No sandbox is configured for hosted actions."
	assert.Equal(t, map[string]any{
		"model": "claude-opus-5-5", "mode": "agent", "branch": "fix", "base": "main",
		"readOnly": true, "warning": noSandbox, "blocked": true,
	}, preview)
	refuses(http.StatusConflict, noSandbox, pr, with(map[string]any{"operation": "start"}))

	headRepository = "https://github.com/fork/app"
	_, view = call(http.MethodGet, pr, nil)
	status, preview = call(http.MethodPost, pr, with(map[string]any{"definition": view["definition"]}))
	require.Equal(t, http.StatusOK, status, preview)
	assert.Equal(t, "Hosted actions are unavailable for pull requests from forks.", preview["warning"])
}
