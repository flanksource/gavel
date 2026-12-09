package assetstest

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
	prui "github.com/flanksource/gavel/pr/ui"
	"github.com/stretchr/testify/require"
)

func TestDashboardBundle(t *testing.T) {
	root := t.TempDir()
	for path, body := range map[string]string{
		"pr/prui.js":                "export default {}",
		"pr/prui.css":               ".test { color: blue }",
		"testrunner/testui.js":      "export default {}",
		"editor/index.html":         "<main>Editor</main>",
		"editor/page-runtime/sw.js": "self.addEventListener('fetch', () => {})",
	} {
		target := filepath.Join(root, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
		require.NoError(t, os.WriteFile(target, []byte(body), 0o644))
	}
	t.Setenv("GAVEL_WEB_ASSET_DIR", root)
	server := prui.NewServer(gavelctx.New(t.Context()), 0, github.Options{}, prui.SearchConfig{})
	require.NoError(t, server.PrepareAssets())
	handler := server.Handler()
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/prs", nil))
	require.Equal(t, http.StatusOK, page.Code)
	require.Contains(t, page.Body.String(), ".test { color: blue }")
	build := regexp.MustCompile(`name="gavel-ui-build" content="([0-9a-f]+)"`).FindStringSubmatch(page.Body.String())
	require.Len(t, build, 2)

	asset := httptest.NewRecorder()
	handler.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/_assets/prui.js", nil))
	require.Equal(t, http.StatusOK, asset.Code)
	require.Equal(t, "export default {}", asset.Body.String())

	verifySSEBuild(t, handler, build[1])
}

func verifySSEBuild(t *testing.T, handler http.Handler, build string) {
	t.Helper()
	server := httptest.NewServer(handler)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", nil)
	require.NoError(t, err)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	defer response.Body.Close() //nolint:errcheck
	require.Equal(t, http.StatusOK, response.StatusCode)
	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "data:") {
			require.Contains(t, scanner.Text(), `"build":"`+build+`"`)
			return
		}
	}
	require.FailNow(t, "dashboard did not send its asset build", "%v", scanner.Err())
}
