//go:build gavel_embed_assets

package assetembedtest

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/internal/webassets"
	prui "github.com/flanksource/gavel/pr/ui"
	"github.com/stretchr/testify/require"
)

func TestTheBundlesMonacoWorkersAreServedWhereItLoadsThem(t *testing.T) {
	s := prui.NewServer(gavelctx.New(t.Context()), 0, github.Options{}, prui.SearchConfig{})
	require.NoError(t, s.PrepareAssets())
	bundle, err := webassets.Resolve()
	require.NoError(t, err)
	files, err := fs.Sub(bundle.Files, "pr")
	require.NoError(t, err)
	chunks, err := fs.Glob(files, "chunks/*.js")
	require.NoError(t, err)
	workerCall := regexp.MustCompile(`new\s+Worker\(\s*["']([^"']*/(editor|json|yaml)\.worker-[^"'/]+\.js)["']`)
	workers := map[string]string{}
	for _, name := range append([]string{"prui.js"}, chunks...) {
		chunk, err := fs.ReadFile(files, name)
		require.NoError(t, err)
		for _, match := range workerCall.FindAllStringSubmatch(string(chunk), -1) {
			workers[match[2]] = match[1]
		}
	}
	for _, language := range []string{"editor", "json", "yaml"} {
		require.NotEmpty(t, workers[language], "no %s worker URL found in the PR UI bundle", language)
		response := httptest.NewRecorder()
		s.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, workers[language], nil))
		require.Equal(t, http.StatusOK, response.Code)
		require.Contains(t, response.Header().Get("Content-Type"), "javascript")
		require.NotEmpty(t, response.Body.Bytes())
	}
}
