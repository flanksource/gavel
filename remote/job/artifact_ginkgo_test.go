package job

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/internal/safefs"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Proxy artifacts", func() {
	var dir string
	BeforeEach(func() {
		Expect(os.MkdirAll(".tmp", 0700)).To(Succeed())
		var err error
		dir, err = os.MkdirTemp(".tmp", "artifacts-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(safefs.SafeRemove, dir, safefs.RemoveContext{AllowedRoot: ".tmp"})
	})
	It("rejects endpoints outside the job and never follows a redirect", func(ctx SpecContext) {
		_, err := newOutputs("http://example.com:80/key/artifacts/run-1/", "")
		Expect(err).To(MatchError(ContainSubstring("local Gavel artifact endpoint")))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/redirect", http.StatusTemporaryRedirect)
		}))
		DeferCleanup(server.Close)
		o, err := newOutputs(server.URL+"/key/artifacts/run-1/", dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(o.put(ctx, "build/data", strings.NewReader("content"))).To(MatchError("upload \"build/data\": 307 Temporary Redirect"))
	})
	It("rejects a symlink instead of uploading a file outside the output directory", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		}))
		DeferCleanup(server.Close)
		o, err := newOutputs(server.URL+"/key/artifacts/run-1/", dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink("../secret", filepath.Join(dir, "build", "alias"))).To(Succeed())
		Expect(o.uploadFiles(ctx)).To(MatchError(ContainSubstring("must be a regular file")))
	})
	It("uploads results and declared outputs for a failed run and preserves the result event", func() {
		var mu sync.Mutex
		stored := map[string]string{}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, err := io.ReadAll(r.Body)
			if err != nil || r.Method != http.MethodPut {
				w.WriteHeader(400)
				return
			}
			mu.Lock()
			stored[r.URL.Path] = string(b)
			mu.Unlock()
			w.WriteHeader(201)
		}))
		DeferCleanup(server.Close)
		child := newFakeChild(&testui.Snapshot{Error: "failed"}, 3)
		var events bytes.Buffer
		opts := Options{SourceDir: dir, GavelPath: "gavel", Host: "127.0.0.1", Events: &events, Stderr: io.Discard, Stdin: strings.NewReader(`{"cmd":"shutdown"}`), ArtifactURL: server.URL + "/key/artifacts/run-1/"}
		opts.RunCommand = func(ctx context.Context, spec CommandSpec) (int, error) {
			for _, env := range spec.Env {
				name, value, _ := strings.Cut(env, "=")
				if name == "GAVEL_COVERAGE_DIR" || name == "GAVEL_ARTIFACT_DIR" {
					if err := os.WriteFile(filepath.Join(value, "data"), []byte(name), 0600); err != nil {
						return 1, err
					}
				}
			}
			return child.run(ctx, spec)
		}
		Expect(Execute(context.Background(), Job{Protocol: ProtocolVersion, Kind: KindTest}, opts)).To(Equal(3))
		dec := json.NewDecoder(&events)
		var event Event
		Expect(dec.Decode(&event)).To(Succeed())
		Expect(dec.Decode(&event)).To(Succeed())
		snap, err := DecodeResult(event)
		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Error).To(Equal("failed"))
		Expect(snap.Metadata.ArtifactRun).To(Equal("run-1"))
		mu.Lock()
		defer mu.Unlock()
		Expect(stored["/key/artifacts/run-1/result/test.json"]).To(ContainSubstring("failed"))
		Expect(stored["/key/artifacts/run-1/coverage/data"]).To(Equal("GAVEL_COVERAGE_DIR"))
		Expect(stored["/key/artifacts/run-1/build/data"]).To(Equal("GAVEL_ARTIFACT_DIR"))
	})
})
