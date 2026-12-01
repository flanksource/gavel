package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/pageruntime/runtimetest"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
)

var _ = Describe("gavel ui serve page runtime", func() {
	It("serves the page runtime a form step embeds, and stops its hosts on shutdown", func() {
		dir := GinkgoT().TempDir()
		facetCache := filepath.Join(dir, "facet")
		GinkgoT().Setenv("FACET_CACHE_DIR", facetCache)
		GinkgoT().Setenv("XDG_CACHE_HOME", filepath.Join(dir, "xdg"))
		const selector, version = "reports", "1.4.0"
		runtimetest.Install(facetCache, runtimetest.NamedRuntime{Name: selector, Version: version, ID: "4f0c3c4e-2d0a-4a4e-9a57-3f7d2d0b9b11", BuiltAt: "2026-11-17T10:00:00Z"})
		data, err := json.Marshal(testui.Snapshot{})
		Expect(err).NotTo(HaveOccurred())
		snapshot, urlFile := filepath.Join(dir, "run.json"), filepath.Join(dir, "url.txt")
		Expect(os.WriteFile(snapshot, data, 0o600)).To(Succeed())

		done := make(chan error, 1)
		go func() {
			opts := UIServeOptions{Addr: "127.0.0.1", ResultsFiles: []string{snapshot}, AutoStop: 5 * time.Second, IdleTimeout: 500 * time.Millisecond, URLFile: urlFile}
			_, err := runUIServe(workspace.With(context.Background(), workspace.Dirs{Invocation: dir, StateRoot: dir}), opts)
			done <- err
		}()
		var base string
		Eventually(func() (string, error) {
			data, err := os.ReadFile(urlFile)
			base = strings.TrimSpace(string(data))
			return base, err
		}, 2*time.Second, 10*time.Millisecond).ShouldNot(BeEmpty())

		client := &http.Client{Timeout: 5 * time.Second}
		response, err := client.Get(base + "/api/page-runtime?runtime=" + url.QueryEscape(selector))
		Expect(err).NotTo(HaveOccurred())
		var body struct {
			RuntimeOrigin string `json:"runtimeOrigin"`
			Runtime       string `json:"runtime"`
		}
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(json.NewDecoder(response.Body).Decode(&body)).To(Succeed())
		Expect(response.Body.Close()).To(Succeed())
		Expect(body.Runtime).To(Equal(selector + "@" + version))

		Eventually(done, 3*time.Second).Should(Receive(BeNil()))
		_, err = client.Get(body.RuntimeOrigin + "/profile.json")
		Expect(err).To(HaveOccurred(), "the runtime host must stop when the server shuts down")
	})
})
