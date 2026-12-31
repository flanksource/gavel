package telltale

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("lookup", func() {
	It("lists a server's connected agents and an agent's operations", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			Expect(r.Header.Get("Authorization")).To(Equal("Bearer secret"))
			switch r.URL.EscapedPath() {
			case "/api/agents":
				_, _ = w.Write([]byte(`[{"agentId":"b","connected":true},{"agentId":"old","connected":false},{"agentId":"a/1","service":"api","connected":true}]`))
			case "/api/agents/a%2F1/catalog":
				_, _ = w.Write([]byte(`[{"name":"jvm.gc","title":"GC","mutates":true,"paramsSchema":{"type":"object"}}]`))
			default:
				http.NotFound(w, r)
			}
		}))
		DeferCleanup(server.Close)
		lookup := Lookup{Server: server.URL + "/", Token: "secret"}
		agents, err := lookup.Agents(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(agents).To(Equal([]Agent{{ID: "a/1", Service: "api", Connected: true}, {ID: "b", Connected: true}}))
		operations, err := lookup.Operations(context.Background(), "a/1")
		Expect(err).NotTo(HaveOccurred())
		Expect(operations).To(HaveLen(1))
		Expect(operations[0].ParamsSchema).To(MatchJSON(`{"type":"object"}`))
	})

	It("asks the telltale command without a server, and says what operations need", func() {
		dir := GinkgoT().TempDir()
		script := "#!/bin/sh\n[ \"$1\" = agents ] && echo '{\"host/x\":[{\"agentId\":\"local\",\"connected\":true}]}' || echo '[{\"name\":\"http\",\"summary\":\"HTTP\"}]'\n"
		Expect(os.WriteFile(filepath.Join(dir, "telltale"), []byte(script), 0o755)).To(Succeed())
		GinkgoT().Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		agents, err := Lookup{}.Agents(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(agents).To(Equal([]Agent{{ID: "local", Connected: true}}))
		captures, err := Lookup{}.Captures(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(captures).To(Equal([]Capture{{Name: "http", Summary: "HTTP"}}))
		_, err = Lookup{}.Operations(context.Background(), "local")
		Expect(err).To(MatchError(ContainSubstring("TELLTALE_URL")))
	})
})
