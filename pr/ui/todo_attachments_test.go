package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flanksource/gavel/github"
)

// pngBytes is a 1x1 transparent PNG — enough to assert the bytes round-trip.
var pngBytes = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89,
}

func TestAttachmentRejectsTraversal(t *testing.T) {
	s := &Server{ghOpts: github.Options{WorkDir: t.TempDir()}}
	for _, id := range []string{"..%2f..%2fetc%2fpasswd", "..", "foo/bar"} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentURLPrefix+id, nil))
		if rec.Code == http.StatusOK {
			t.Fatalf("id %q served 200, want rejection", id)
		}
	}
}
