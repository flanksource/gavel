package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"

	"github.com/flanksource/commons-db/connection"
	"github.com/flanksource/commons-db/connection/crd"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/shell"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// credsRunner records the files copied to it and the paths removed from it.
type credsRunner struct {
	inProcessRunner
	copies  map[string]string
	modes   []os.FileMode
	removed []string
}

func (t *credsRunner) CopyFile(_ context.Context, local, remote string, mode os.FileMode) error {
	t.copies[remote], t.modes = local, append(t.modes, mode)
	return nil
}

func (t *credsRunner) RemoveAll(_ context.Context, remote string) error {
	t.removed = append(t.removed, remote)
	return nil
}

var _ = Describe("remote step connections", func() {
	var runner *credsRunner

	BeforeEach(func() {
		runner = &credsRunner{inProcessRunner: inProcessRunner{name: "linux", root: "/work/src"}, copies: map[string]string{}}
	})

	remote := func(test FixtureTest, prepared *PreparedSetup) *remoteStep {
		return &remoteStep{step: &StepContext{Test: test, WorkDir: GinkgoT().TempDir(), Opts: RunOptions{Setup: prepared}}, runner: runner}
	}

	It("copies the host's credential files to the runner, points their variables there and removes them after", func() {
		host := GinkgoT().TempDir()
		kubeconfig := filepath.Join(host, "kubeconfig")
		gcloud := filepath.Join(host, "gcloud")
		Expect(os.WriteFile(kubeconfig, []byte("apiVersion: v1"), 0o600)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(gcloud, "configurations"), 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(gcloud, "configurations", "config_default"), []byte("[core]"), 0o600)).To(Succeed())
		seed := &ScopeSeed{Env: map[string]string{"KUBECONFIG": kubeconfig, "CLOUDSDK_CONFIG": gcloud,
			"AWS_SHARED_CREDENTIALS_FILE": "/etc/runner/aws", "REGION": "eu-west-1"}}

		cleanup, err := remote(FixtureTest{}, nil).copyCredentials(context.Background(), &workerRequest{ScopeSeed: seed})
		Expect(err).NotTo(HaveOccurred())

		dir := path.Dir(path.Dir(seed.Env["KUBECONFIG"]))
		Expect(dir).To(MatchRegexp(`^/work/src/\.gavel/creds/[0-9a-f]{16}$`))
		Expect(seed.Env).To(Equal(map[string]string{
			"KUBECONFIG": dir + "/KUBECONFIG/kubeconfig", "CLOUDSDK_CONFIG": dir + "/CLOUDSDK_CONFIG/gcloud",
			"AWS_SHARED_CREDENTIALS_FILE": "/etc/runner/aws", "REGION": "eu-west-1"}))
		Expect(runner.copies).To(Equal(map[string]string{
			dir + "/KUBECONFIG/kubeconfig":                                kubeconfig,
			dir + "/CLOUDSDK_CONFIG/gcloud/configurations/config_default": filepath.Join(gcloud, "configurations", "config_default"),
		}))
		Expect(runner.modes).To(Equal([]os.FileMode{0o600, 0o600}))
		Expect(cleanup(context.Background())).To(Succeed())
		Expect(runner.removed).To(Equal([]string{dir}))
	})

	It("rejects an Azure setup connection prepared on the host, and sends the runner only the setup's runsOn: remote connections", func() {
		azure := &connection.AzureConnection{TenantID: "tenant"}
		authored := FixtureTest{Setup: &SetupSpec{}}
		request := workerRequest{Nodes: []*FixtureNode{{Test: &FixtureTest{}}}, ScopeSeed: &ScopeSeed{}}
		_, err := remote(authored, &PreparedSetup{hostAzure: true}).materializeConnections(context.Background(), &request)
		Expect(err).To(MatchError(ContainSubstring("use runsOn: remote")))

		prepared := &PreparedSetup{Cwd: "/host/fixtures", remoteConnections: connection.ExecConnections{Azure: azure}}
		_, err = remote(authored, prepared).materializeConnections(context.Background(), &request)
		Expect(err).NotTo(HaveOccurred())
		onRunner, err := remote(authored, prepared).remoteSetup()
		Expect(err).NotTo(HaveOccurred())
		Expect(onRunner.Setup).To(Equal(shell.Setup{Cwd: "/work/src", Connections: connection.ExecConnections{Azure: azure}}))

		_, err = remote(authored, nil).remoteSetup()
		Expect(err).To(MatchError(ContainSubstring("setup is not prepared yet")))
	})

	It("copies the declared private directory and removes the remote copy after the step", func() {
		local := GinkgoT().TempDir()
		file := filepath.Join(local, "oipa", "qa.yaml")
		Expect(os.MkdirAll(filepath.Dir(file), 0o700)).To(Succeed())
		Expect(os.WriteFile(file, []byte("kind: OIPAEnvironment"), 0o600)).To(Succeed())
		step := remote(FixtureTest{}, nil)
		step.syncPrivate = local
		seed := &ScopeSeed{Env: map[string]string{}}

		cleanup, err := step.copyCredentials(context.Background(), &workerRequest{ScopeSeed: seed})
		Expect(err).NotTo(HaveOccurred())
		staged := seed.Env["GAVEL_SYNC_PRIVATE"]
		Expect(staged).To(MatchRegexp(`^/work/src/\.gavel/creds/[0-9a-f]{16}/private$`))
		Expect(runner.copies).To(Equal(map[string]string{staged + "/oipa/qa.yaml": file}))
		Expect(runner.modes).To(Equal([]os.FileMode{0o600}))
		Expect(cleanup(context.Background())).To(Succeed())
		Expect(runner.removed).To(Equal([]string{path.Dir(staged)}))
	})

	Describe("inlineConnections", func() {
		warehouse := map[string]any{"name": "warehouse", "namespace": "pg", "type": models.ConnectionTypePostgres,
			"url": map[string]any{"value": "postgres://db:5432/w"}, "username": map[string]any{"value": "ada"},
			"password": map[string]any{"value": "s3cret"}, "port": map[string]any{}, "certificate": map[string]any{}}

		BeforeEach(func() {
			previous := StepConnectionCatalog
			DeferCleanup(func() { StepConnectionCatalog = previous })
			StepConnectionCatalog = func(ctx context.Context, _ CatalogRequest) (dbcontext.Context, error) {
				return dbcontext.NewContext(ctx).WithConnectionResolver(func(_ dbcontext.Context, ref string) (*models.Connection, error) {
					Expect(ref).To(Equal("warehouse"))
					return &models.Connection{Name: "warehouse", Namespace: "pg", Type: models.ConnectionTypePostgres, URL: "postgres://db:5432/w", Username: "ada", Password: "s3cret"}, nil
				}), nil
			}
		})

		It("resolves runsOn: local named connections on the host into inline ones and passes runsOn: remote ones as declared", func() {
			set := &ConnectionSet{
				Named:  map[string]any{"warehouse": "connection://pg/warehouse", "cluster": "connection://k8s/in-cluster"},
				RunsOn: map[string]string{"cluster": ConnectionRunsOnRemote},
			}
			out, err := remote(FixtureTest{}, nil).inlineConnections(context.Background(), set)
			Expect(err).NotTo(HaveOccurred())
			Expect(out).To(Equal(&ConnectionSet{Named: map[string]any{"warehouse": warehouse, "cluster": "connection://k8s/in-cluster"}}))

			// The runner reads the inline entry back as the connection the host resolved.
			encoded, err := json.Marshal(out.Named["warehouse"])
			Expect(err).NotTo(HaveOccurred())
			var spec map[string]any
			Expect(json.Unmarshal(encoded, &spec)).To(Succeed())
			delete(spec, "name")
			delete(spec, "namespace")
			encoded, err = json.Marshal(spec)
			Expect(err).NotTo(HaveOccurred())
			decoder := json.NewDecoder(bytes.NewReader(encoded))
			decoder.DisallowUnknownFields()
			resource := crd.Connection{ObjectMeta: metav1.ObjectMeta{Name: "warehouse"}}
			Expect(decoder.Decode(&resource.Spec)).To(Succeed())
			model, err := crd.ToModel(&resource)
			Expect(err).NotTo(HaveOccurred())
			Expect([]string{model.Type, model.URL, model.Username, model.Password}).To(Equal([]string{models.ConnectionTypePostgres, "postgres://db:5432/w", "ada", "s3cret"}))
		})

		It("resolves runsOn: local list entries on the host into inline ones, the runner receiving every entry without its runsOn", func() {
			set := &ConnectionSet{Defaults: []ConnectionDefault{
				{Connection: "warehouse", RunsOn: runnerapi.Local},
				{Connection: "connection://k8s/box", RunsOn: ConnectionRunsOnRemote},
			}}
			out, err := remote(FixtureTest{}, nil).inlineConnections(context.Background(), set)
			Expect(err).NotTo(HaveOccurred())
			Expect(out).To(Equal(&ConnectionSet{Defaults: []ConnectionDefault{{Connection: warehouse}, {Connection: "connection://k8s/box"}}}))
		})
	})
})

var _ = Describe("setup connection runsOn", func() {
	const authored = `{"connections":{"kubernetes":{"connection":"connection://k8s/in-cluster","runsOn":"remote"},"aws":{"region":"eu-west-1","runsOn":"local"}}}`

	It("keeps runsOn beside the setup, leaves the remote connection out of the host's and round-trips it", func() {
		var spec SetupSpec
		Expect(json.Unmarshal([]byte(authored), &spec)).To(Succeed())
		Expect(spec.connectionRunsOn).To(Equal(map[string]string{"kubernetes": ConnectionRunsOnRemote, "aws": runnerapi.Local}))

		host, onRunner := splitConnections(spec.Connections, spec.connectionRunsOn)
		Expect(host.Kubernetes).To(BeNil())
		Expect(host.AWS.Region).To(Equal("eu-west-1"))
		Expect(onRunner).To(Equal(connection.ExecConnections{Kubernetes: spec.Connections.Kubernetes}))

		encoded, err := json.Marshal(spec)
		Expect(err).NotTo(HaveOccurred())
		var again SetupSpec
		Expect(json.Unmarshal(encoded, &again)).To(Succeed())
		Expect(again.connectionRunsOn).To(Equal(spec.connectionRunsOn))
	})

	It("rejects a runsOn that is neither local nor remote", func() {
		var spec SetupSpec
		err := json.Unmarshal([]byte(`{"connections":{"aws":{"region":"x","runsOn":"linux"}}}`), &spec)
		Expect(err).To(MatchError(ContainSubstring("connections.aws.runsOn must be local or remote")))
	})
})
