package github

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/flanksource/gavel/github/cache"
)

// Vary the size of an uncompressed, unrelated log without changing the JSON
// selected by a warm PR results read.
func BenchmarkArtifactDiskHit(b *testing.B) {
	for _, mib := range []int{0, 16} {
		b.Run(fmt.Sprintf("log-%dMiB", mib), func(b *testing.B) {
			const payload = `{"tests":[{"name":"TestRead","passed":true}]}`
			var archive bytes.Buffer
			writer := zip.NewWriter(&archive)
			for _, entry := range []struct {
				name string
				data []byte
			}{
				{"gavel-results.json", []byte(payload)},
				{"gavel.log", make([]byte, mib<<20)},
			} {
				out, err := writer.CreateHeader(&zip.FileHeader{Name: entry.name, Method: zip.Store})
				if err != nil {
					b.Fatal(err)
				}
				if _, err := out.Write(entry.data); err != nil {
					b.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				b.Fatal(err)
			}
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				_, _ = w.Write(archive.Bytes())
			}))
			defer server.Close()
			b.Setenv("GITHUB_API_URL", server.URL)
			opts := Options{Cache: &cache.Store{}, Repo: "acme/widgets", Token: "test", ArtifactCacheDir: b.TempDir()}
			read := func() {
				data, err := DownloadArtifact(opts, 1)
				if err != nil {
					b.Fatal(err)
				}
				if string(data) != payload {
					b.Fatal("unexpected artifact content")
				}
			}
			read()
			b.ReportAllocs()
			for b.Loop() {
				read()
			}
			if requests.Load() != 1 {
				b.Fatalf("expected one cold download, got %d", requests.Load())
			}
		})
	}
}
