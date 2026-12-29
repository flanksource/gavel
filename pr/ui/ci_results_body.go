// Reads the snapshot a job uploads, plain or gzip.
package ui

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/flanksource/commons/logger"
)

// maxCIResultsBytes bounds one uploaded snapshot, once decompressed.
const maxCIResultsBytes = 50 << 20

var errResultsTooLarge = errors.New("results are limited to 50 MB")

// readResults reads r's snapshot. When it can't, it answers and logs why, naming what uploaded it:
// a job whose upload was cut off never sees the answer. Every answer carries Accept-Encoding: gzip,
// which tells a job this server reads compressed results.
func readResults(w http.ResponseWriter, r *http.Request, what string) ([]byte, bool) {
	w.Header().Set("Accept-Encoding", "gzip")
	started := time.Now()
	received := &countingReader{r: http.MaxBytesReader(w, r.Body, maxCIResultsBytes)}
	data, status, err := decodeResults(received, r.Header.Get("Content-Encoding"))
	if err != nil {
		logger.Warnf("refused results for %s: %s %s: %v (%d of %d bytes received in %s)", what, r.Method, r.URL.Path, err,
			received.n, r.ContentLength, time.Since(started).Round(time.Millisecond))
		writeCIError(w, status, err.Error())
		return nil, false
	}
	return data, true
}

// decodeResults reads body, compressed as encoding says, and returns the HTTP status of a failure.
func decodeResults(body io.Reader, encoding string) ([]byte, int, error) {
	switch encoding {
	case "", "identity":
	case "gzip":
		reader, err := gzip.NewReader(body)
		if err != nil {
			return nil, http.StatusBadRequest, fmt.Errorf("read the results: %w", err)
		}
		body = reader
	default:
		return nil, http.StatusUnsupportedMediaType, fmt.Errorf("Content-Encoding %q is not supported: send gzip or none", encoding)
	}
	data, err := io.ReadAll(io.LimitReader(body, maxCIResultsBytes+1))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || len(data) > maxCIResultsBytes {
		return nil, http.StatusRequestEntityTooLarge, errResultsTooLarge
	}
	if err != nil {
		return nil, http.StatusBadRequest, fmt.Errorf("read the results: %w", err)
	}
	return data, 0, nil
}
