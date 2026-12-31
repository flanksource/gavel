package fixtures

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/commons-db/connection/plugin"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// boxPlugin needs a private file, and says which target it was asked for.
const boxPlugin = `#!/bin/sh
while read -r line; do
  id=$(printf '%s' "$line" | sed 's/.*"id":\([0-9][0-9]*\).*/\1/')
  name=$(printf '%s' "$line" | sed -n 's|.*connection://box/\([a-z]*\).*|\1|p')
  target=$(printf '%s' "$line" | sed -n 's/.*"target":"\([a-z]*\)".*/\1/p')
  case "$line" in
    *'"initialize"'*) result='{"protocol":"flanksource.connections/v1","type":"box","capabilities":["inject"]}' ;;
    *) result='{"env":{"BOX":"'$name' on '$target'","BOX_HOME":"${CONNECTION_DIR}"},"files":[{"path":"conf/token","content":"aHVudGVyMg=="}]}' ;;
  esac
  printf '{"jsonrpc":"2.0","id":%s,"result":%s}\n' "$id" "$result"
done
`

var _ = Describe("connections of a remote step", func() {
	var runner *credsRunner
	var granted any

	BeforeEach(func() {
		runner = &credsRunner{inProcessRunner: inProcessRunner{name: "linux", root: "/work/src"}, copies: map[string]string{}}
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "connection-box"), []byte(boxPlugin), 0o700)).To(Succeed())
		registry := plugin.Open(plugin.Options{Binaries: plugin.Discover(plugin.SearchPath{Dirs: dir})})
		plugins, catalog := ConnectionPlugins, StepConnectionCatalog
		ConnectionPlugins = func() *plugin.Registry { return registry }
		StepConnectionCatalog = func(ctx context.Context, _ CatalogRequest) (dbcontext.Context, error) {
			return dbcontext.NewContext(ctx).WithConnectionResolver(func(dbcontext.Context, string) (*models.Connection, error) { return nil, nil }), nil
		}
		DeferCleanup(func(ctx SpecContext) {
			ConnectionPlugins, StepConnectionCatalog = plugins, catalog
			_ = registry.Close(ctx)
		})
	})

	// send is the request a step with spec reaches its runner with.
	send := func(spec string, set *ConnectionSet) (workerRequest, func(context.Context) error, error) {
		GinkgoHelper()
		step := StepSpec{ID: "remote", Kind: "exec"}
		Expect(json.Unmarshal([]byte(spec), &step)).To(Succeed())
		sent := step
		test := FixtureTest{Step: &step, Connections: set}
		r := &remoteStep{runner: runner, step: &StepContext{Test: test, Spec: step, WorkDir: GinkgoT().TempDir(), Scope: NewStepScope(nil), given: &given{}}}
		request := workerRequest{Nodes: []*FixtureNode{{Test: &FixtureTest{Step: &sent}}}, ScopeSeed: &ScopeSeed{Env: map[string]string{}}}
		cleanup, err := r.materializeConnections(context.Background(), &request)
		var result FixtureResult
		r.stampGranted(&result)
		granted = result.Metadata[connectionsMetadata]
		return request, cleanup, err
	}

	It("sends the variables resolved here, copies their private files and removes them after", func() {
		request, cleanup, err := send(`{"connections":["connection://box/uat"]}`, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(request.Nodes[0].Test.Step.Connections).To(BeNil())
		Expect(request.Connections).To(HaveLen(1))
		home := request.Connections[0]["BOX_HOME"]
		Expect(request.Connections[0]).To(HaveKeyWithValue("BOX", "uat on runner"))
		Expect(home).To(HavePrefix("/work/src/.gavel/creds/"))
		Expect(json.Marshal(granted)).To(MatchJSON(`[{"connection":"connection://box/uat","mode":"direct","access":"stored"}]`))
		Expect(runner.copies).To(HaveLen(1))
		local := runner.copies[home+"/conf/token"]
		Expect(os.ReadFile(local)).To(Equal([]byte("hunter2")))

		Expect(cleanup(context.Background())).To(Succeed())
		Expect(runner.removed).To(HaveLen(1))
		Expect(home).To(HavePrefix(runner.removed[0] + "/"))
		Expect(local).NotTo(BeAnExistingFile())
	})

	It("prepares each foreach item's own", func() {
		request, cleanup, err := send(`{"foreach":"['uat','dev']","connections":["connection://box/{{.item}}"]}`, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(cleanup(context.Background())).To(Succeed())
		Expect(request.Connections).To(HaveExactElements(HaveKeyWithValue("BOX", "uat on runner"), HaveKeyWithValue("BOX", "dev on runner")))
		Expect(request.Connections[0]["BOX_HOME"]).NotTo(Equal(request.Connections[1]["BOX_HOME"]))
	})

	It("leaves a connection declared runsOn: remote for the runner", func() {
		request, cleanup, err := send(`{"connections":["own"]}`, &ConnectionSet{
			Named: map[string]any{"own": "connection://k8s/in-cluster"}, RunsOn: map[string]string{"own": ConnectionRunsOnRemote}})
		Expect(err).NotTo(HaveOccurred())
		Expect(cleanup(context.Background())).To(Succeed())
		Expect(request.Connections).To(BeEmpty())
		Expect(json.Marshal(request.Nodes[0].Test.Step.Connections)).To(MatchJSON(`["own"]`))
	})

	It("sends what env reads with valueFrom as its value, for each item, and never the reference", func() {
		bin := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(bin, "op"), []byte("#!/bin/sh\nfor a; do case $a in op://*) printf 'got %s' \"$a\" ;; esac; done\n"), 0o700)).To(Succeed())
		GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		GinkgoT().Setenv("OP_SERVICE_ACCOUNT_TOKEN", "test")
		step := StepSpec{ID: "remote", Kind: "exec", Foreach: "['a','b']", Config: json.RawMessage(`{"exec":"true","env":{"PLAIN":"1","TOKEN":{"valueFrom":{"onePassword":"op://v/{{.item}}/f"}}}}`)}
		test, err := withoutEnvReferences(FixtureTest{Step: &step})
		Expect(err).NotTo(HaveOccurred())
		Expect(test.Step.Config).To(MatchJSON(`{"exec":"true","env":{"PLAIN":"1"}}`))

		r := &remoteStep{runner: runner, step: &StepContext{Test: FixtureTest{Step: &step}, Spec: step, WorkDir: GinkgoT().TempDir(), Scope: NewStepScope(nil), given: &given{}}}
		request := workerRequest{Nodes: []*FixtureNode{{Test: &test}}, ScopeSeed: &ScopeSeed{Env: map[string]string{}}}
		cleanup, err := r.materializeConnections(context.Background(), &request)
		Expect(err).NotTo(HaveOccurred())
		Expect(cleanup(context.Background())).To(Succeed())
		Expect(request.Connections).To(Equal([]map[string]string{{"TOKEN": "got op://v/a/f"}, {"TOKEN": "got op://v/b/f"}}))
	})

	It("refuses a proxied one, which a runner cannot reach", func() {
		_, _, err := send(`{"connections":[{"connection":"connection://box/uat","mode":"proxied"}]}`, nil)
		Expect(err).To(MatchError(ContainSubstring("not available on a runner")))
	})
})
