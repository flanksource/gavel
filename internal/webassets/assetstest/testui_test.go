package assetstest

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/stretchr/testify/require"
)

func TestAssetHandler(t *testing.T) {
	server := testui.NewServer()
	server.Assets = fstest.MapFS{
		"testui.js":         {Data: []byte(`import "./chunks/tab.js"`)},
		"testui.js.map":     {Data: []byte(`{"version":3}`)},
		"chunks/tab.js":     {Data: []byte("export default {}")},
		"lib/testrunner.js": {Data: []byte("export default {}")},
	}
	for _, request := range []struct {
		path  string
		code  int
		cache string
	}{
		{"/testui.js", http.StatusOK, "max-age=300"},
		{"/testui.js.map", http.StatusOK, "max-age=300"},
		{"/chunks/tab.js", http.StatusOK, "immutable"},
		{"/chunks/", http.StatusNotFound, ""},
		{"/lib/testrunner.js", http.StatusNotFound, ""},
	} {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, testui.AssetsMount+request.path, nil))
		require.Equal(t, request.code, response.Code, request.path)
		require.Contains(t, response.Header().Get("Cache-Control"), request.cache, request.path)
	}
}
