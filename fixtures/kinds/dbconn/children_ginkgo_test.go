package dbconn

import (
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a connection's children", func() {
	children := func(c models.Connection, ref string) map[string]any {
		GinkgoHelper()
		found, err := Children(&Resolved{Connection: &c, Ref: ref})
		Expect(err).ToNot(HaveOccurred())
		return found
	}

	It("gives an AWS connection's account, region, profile and role, never its keys", func() {
		Expect(children(models.Connection{Name: "cloud", Type: models.ConnectionTypeAWS, Username: "example-access", Password: "example-secret",
			Properties: types.JSONStringMap{"account": "123456789012", "region": "eu-west-1", "profile": "example-profile", "sessionToken": "example-token"}},
			"connection://cloud")).To(Equal(map[string]any{
			"name": "cloud", "type": "aws", "ref": "connection://cloud",
			"account": "123456789012", "region": "eu-west-1", "profile": "example-profile"}))
	})

	It("gives a Kubernetes connection's context, kubeconfig and namespace", func() {
		Expect(children(models.Connection{Name: "cluster", Type: models.ConnectionTypeKubernetes,
			Properties: types.JSONStringMap{"kubecontext": "example-context", "kubeconfig": "/configs/example.yaml", "namespace": "example-ns"}},
			"cluster")).To(Equal(map[string]any{
			"name": "cluster", "type": "kubernetes", "ref": "cluster",
			"context": "example-context", "kubeconfig": "/configs/example.yaml", "namespace": "example-ns"}))
	})

	It("gives a SQL connection's host, port and database, never its user or password", func() {
		Expect(children(models.Connection{Name: "db", Type: models.ConnectionTypeSQLServer,
			URL: "sqlserver://reader:example-secret@db.example:1433?database=example_db"}, "db")).To(Equal(map[string]any{
			"name": "db", "type": "sql_server", "ref": "db", "host": "db.example", "port": "1433", "database": "example_db"}))
	})

	It("gives any other connection's URL without credentials or query", func() {
		Expect(children(models.Connection{Name: "prom", Type: models.ConnectionTypePrometheus,
			URL: "https://reader:example-secret@prometheus.example/api?token=example-token"}, "prom")).To(Equal(map[string]any{
			"name": "prom", "type": "prometheus", "ref": "prom", "url": "https://prometheus.example/api"}))
	})
})
