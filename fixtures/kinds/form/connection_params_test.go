package form_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// exampleKubeconfig defines the one context the kubernetes connection selects.
const exampleKubeconfig = `apiVersion: v1
kind: Config
clusters: [{name: example-cluster, cluster: {server: 'https://cluster.example'}}]
users: [{name: example-user, user: {}}]
contexts: [{name: example-context, context: {cluster: example-cluster, user: example-user}}]
current-context: example-context
`

// connectionParamsDocument binds three params to an aws, a kubernetes (whose
// kubeconfig is at kubeconfig) and a sql_server connection.
func connectionParamsDocument(kubeconfig string) string {
	return `kind: Fixture
connections:
  cloud: {type: aws, properties: {account: '123456789012', region: eu-west-1, profile: example-profile}}
  cluster: {type: kubernetes, properties: {kubecontext: example-context, kubeconfig: '` + kubeconfig + `', namespace: example-ns}}
  db: {type: sql_server, url: 'sqlserver://reader:example-secret@db.example:1433?database=example_db'}
params:
  type: object
  properties:
    aws: {type: string, format: connection, x-connection-types: [aws]}
    k8s: {type: string, format: connection, x-connection-types: [kubernetes]}
    sql: {type: string, format: connection, x-connection-types: [sql_server]}
steps:
  - id: read
    kind: eval
    value:
      account: {$cel: params.aws.account}
      region: {$cel: params.aws.region}
      context: {$cel: params.k8s.context}
      namespace: {$cel: params.k8s.namespace}
      database: {$cel: params.sql.database}
      host: {$cel: params.sql.host}
      ref: {$cel: params.aws}
    cel: >-
      value == {'account': '123456789012', 'region': 'eu-west-1', 'context': 'example-context', 'namespace': 'example-ns',
        'database': 'example_db', 'host': 'db.example', 'ref': 'cloud'} &&
      params.aws == 'cloud' && has(params.sql.port) && !has(params.sql.password) && !has(params.aws.sessionToken)
`
}

var _ = Describe("a format: connection param", func() {
	supplied := fixtures.RunOptions{Params: map[string]any{"aws": "cloud", "k8s": "cluster", "sql": "db"}}

	It("is the resolved connection: its children read through params, its reference everywhere else", func() {
		kubeconfig := filepath.Join(GinkgoT().TempDir(), "kubeconfig.yaml")
		Expect(os.WriteFile(kubeconfig, []byte(exampleKubeconfig), 0o600)).To(Succeed())

		results := runDocument(context.Background(), connectionParamsDocument(kubeconfig), supplied)

		Expect(results).To(HaveLen(2))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
		raw, err := json.Marshal(outputsOf(results[0]))
		Expect(err).ToNot(HaveOccurred())
		Expect(string(raw)).To(And(ContainSubstring(`"aws":"cloud"`), ContainSubstring(`"sql":"db"`), Not(ContainSubstring("example-secret"))))
	})

	It("fails only the expression that reads a child of a connection that does not resolve, naming why", func() {
		document := `kind: Fixture
params:
  type: object
  properties:
    db: {type: string, format: connection}
steps:
  - id: compare
    kind: eval
    value: {$cel: "params.db == 'missing'"}
    cel: value
  - id: child
    kind: eval
    value: {$cel: params.db.database}
`
		results := runDocument(context.Background(), document, fixtures.RunOptions{Params: map[string]any{"db": "missing"}})

		Expect(results).To(HaveLen(3))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
		Expect(results[2].Status).ToNot(Equal(task.StatusPASS))
		Expect(results[2].Error).To(And(ContainSubstring("connection missing"), ContainSubstring("database is unavailable")))
	})
})
