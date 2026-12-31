// Tests reading an uploaded snapshot: plain or gzip, bounded by its decoded size, with a failed read
// both answered and logged.
package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/flanksource/commons/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gzipped(t *testing.T, data string) string {
	t.Helper()
	var out bytes.Buffer
	writer := gzip.NewWriter(&out)
	_, err := io.WriteString(writer, data)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return out.String()
}

func TestReadResults(t *testing.T) {
	snapshot := `{"tests":[{"name":"TestA","passed":true}]}`
	packed := gzipped(t, snapshot)
	for name, tc := range map[string]struct {
		encoding string
		body     io.Reader
		want     string
		status   int
		message  string
	}{
		"plain":                   {body: strings.NewReader(snapshot), want: snapshot},
		"gzip":                    {encoding: "gzip", body: strings.NewReader(packed), want: snapshot},
		"another encoding":        {encoding: "br", body: strings.NewReader(packed), status: http.StatusUnsupportedMediaType, message: `Content-Encoding "br" is not supported: send gzip or none`},
		"not gzip":                {encoding: "gzip", body: strings.NewReader(snapshot), status: http.StatusBadRequest, message: "read the results: gzip: invalid header"},
		"cut off":                 {body: io.MultiReader(strings.NewReader(snapshot[:10]), failingReader{}), status: http.StatusBadRequest, message: "read the results: unexpected EOF"},
		"gzip cut off":            {encoding: "gzip", body: strings.NewReader(packed[:len(packed)-12]), status: http.StatusBadRequest, message: "read the results: unexpected EOF"},
		"too large":               {body: strings.NewReader(strings.Repeat("a", maxCIResultsBytes+1)), status: http.StatusRequestEntityTooLarge, message: "results are limited to 50 MB"},
		"gzip too large unpacked": {encoding: "gzip", body: strings.NewReader(gzipped(t, strings.Repeat("a", maxCIResultsBytes+1))), status: http.StatusRequestEntityTooLarge, message: "results are limited to 50 MB"},
	} {
		t.Run(name, func(t *testing.T) {
			var logged bytes.Buffer
			previous := logger.GetOutput()
			logger.SetOutput(&logged)
			t.Cleanup(func() { logger.SetOutput(previous) })
			r := httptest.NewRequest(http.MethodPut, "/api/ci/results/run-1", tc.body)
			r.Header.Set("Content-Encoding", tc.encoding)
			w := httptest.NewRecorder()
			data, ok := readResults(w, r, "acme/app")
			assert.Equal(t, "gzip", w.Header().Get("Accept-Encoding"), "tells the job it can send gzip")
			if tc.status == 0 {
				require.True(t, ok, w.Body.String())
				assert.Equal(t, tc.want, string(data))
				assert.Empty(t, logged.String())
				return
			}
			assert.False(t, ok)
			assert.Equal(t, tc.status, w.Code)
			assert.Contains(t, w.Body.String(), strings.ReplaceAll(tc.message, `"`, `\"`))
			assert.Contains(t, logged.String(), "refused results for acme/app")
			assert.Contains(t, logged.String(), "bytes received in")
		})
	}
}

// failingReader is the rest of a body whose connection broke.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
