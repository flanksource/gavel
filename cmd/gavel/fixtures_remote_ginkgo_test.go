package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/commons-db/connection/store"
	dbcontext "github.com/flanksource/commons-db/context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel fixtures --remote", func() {
	DescribeTable("validate",
		func(check fixtureRemoteCheck, want string) {
			err := check.validate()
			if want == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("a run of one fixture", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks"}, Args: []string{"a.yaml"}, Changed: []string{"remote", "param", "db"}, ParamFlags: []string{"db"}}, ""),
		Entry("attach by id", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks", Attach: "r1"}}, ""),
		Entry("attach with the id as an argument", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks", Attach: attachNewest}, Args: []string{"r1"}}, ""),
		Entry("management without a runner", fixtureRemoteCheck{Options: fixtureRemoteOptions{List: true}}, "need --remote <runner>"),
		Entry("two modes", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks", List: true, Stop: "r1"}}, "only one of --attach, --list and --stop"),
		Entry("no fixture", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks"}}, "one fixture file"),
		Entry("two fixtures", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks"}, Args: []string{"a.yaml", "b.yaml"}}, "one fixture file"),
		Entry("list with a fixture", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks", List: true}, Args: []string{"a.yaml"}}, "--list and --stop take no fixture files"),
		Entry("a local-only flag", fixtureRemoteCheck{Options: fixtureRemoteOptions{Runner: "eks"}, Args: []string{"a.yaml"}, Changed: []string{"remote", "benchmark"}}, "--benchmark is not supported with --remote"),
	)

	It("attaches to the run the id names, else the newest", func() {
		Expect(fixtureRemoteOptions{Attach: attachNewest}.attachID(nil)).To(Equal(""))
		Expect(fixtureRemoteOptions{Attach: attachNewest}.attachID([]string{"r1"})).To(Equal("r1"))
		Expect(fixtureRemoteOptions{Attach: "r2"}.attachID(nil)).To(Equal("r2"))
	})

	DescribeTable("checkShippable refuses a connection only the host can use",
		func(inline map[string]any, want string) {
			err := checkShippable("conn", inline)
			if want == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("sql server", map[string]any{"type": "sql_server", "url": map[string]any{"value": "sqlserver://db"}}, ""),
		Entry("inline kubeconfig", map[string]any{"type": "kubernetes", "certificate": map[string]any{"value": "apiVersion: v1\nkind: Config\n"}}, ""),
		Entry("host kubeconfig file", map[string]any{"type": "kubernetes", "certificate": map[string]any{"value": "/Users/me/.kube/config"}}, "names the host kubeconfig file /Users/me/.kube/config"),
		Entry("host default kubeconfig", map[string]any{"type": "kubernetes"}, "the host's default kubeconfig"),
		Entry("az login", map[string]any{"type": "azure", "username": map[string]any{"value": "client"}}, "az login"),
	)

	It("writes a connection file the runner's gavel connection store resolves", func() {
		data, err := connectionFile(map[string]any{"name": "example-dev", "namespace": "example", "type": "postgres",
			"url": map[string]any{"value": "postgres://db/example"}})
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "00-example-dev.json"), data, 0o600)).To(Succeed())
		catalog, err := store.New(store.Layer{Name: store.LayerApp, Dir: dir})
		Expect(err).NotTo(HaveOccurred())
		resolved, err := catalog.ResolveConnection(dbcontext.Context{}, "connection://example/example-dev")
		Expect(err).NotTo(HaveOccurred())
		Expect(resolved).NotTo(BeNil())
		Expect(resolved.URL).To(Equal("postgres://db/example"))
		Expect(resolved.Type).To(Equal("postgres"))
	})
})
