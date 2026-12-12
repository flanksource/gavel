package jsonlint

import (
	"context"
	"github.com/flanksource/gavel/linters/json/jsonlinttest"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestJSON(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "JSON Linter")
}

var _ = Describe("JSON linter", func() {
	var adapter *JSON
	var write func(string, string) string
	var run func(string, string) ([]models.Violation, error)
	BeforeEach(func() {
		adapter = New(GinkgoT().TempDir())
		write = func(name, contents string) string {
			path := filepath.Join(adapter.WorkDir, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
			Expect(os.WriteFile(path, []byte(contents), 0o600)).To(Succeed())
			return path
		}
		run = func(name, contents string) ([]models.Violation, error) {
			adapter.Files = []string{write(name, contents)}
			return adapter.Run(commonsContext.NewContext(context.Background()), nil)
		}
	})

	DescribeTable("checks syntax without a schema", func(name, contents string, count int) {
		violations, err := run(name, contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(count))
		Expect(adapter.GetFileCount()).To(Equal(1))
		for _, violation := range violations {
			Expect(violation.Source).To(Equal("json"))
			Expect(violation.Rule.Method).To(Equal("syntax"))
			Expect(violation.Severity).To(Equal(models.SeverityError))
			Expect(violation.Line).To(BeNumerically(">", 0))
		}
	},
		Entry("JSON", "data.json", `{"enabled":true}`, 0),
		Entry("JSON scalar", "data.json", `null`, 0),
		Entry("bad JSON", "data.json", `{"enabled":}`, 1),
		Entry("trailing JSON", "data.json", `{} {}`, 1),
		Entry("YAML", "data.yaml", "enabled: true\n", 0),
		Entry("YML", "data.yml", "enabled: true\n", 0),
		Entry("YAML numeric keys without a schema", "data.yaml", "ports:\n  80: http\n", 0),
		Entry("YAML special numbers without a schema", "data.yaml", "value: .nan\n", 0),
		Entry("bad YAML", "data.yaml", "enabled: [\n", 1),
		Entry("duplicate YAML keys", "data.yaml", "enabled: true\nenabled: false\n", 1),
		Entry("YAML documents", "data.yaml", "enabled: true\n---\nenabled: false\n", 0),
		Entry("NDJSON with blank lines", "data.ndjson", "{}\n\n[]\nnull\n", 0),
		Entry("bad NDJSON records", "data.ndjson", "{}\n\n{bad}\n{} {}\n", 2),
		Entry("large NDJSON record", "data.ndjson", `{"text":"`+strings.Repeat("x", 70000)+`"}`, 0),
	)

	It("skips Helm chart templates, which are Go templates rather than YAML", func() {
		const template = "{{- if .Values.enabled }}\nkind: ConfigMap\n{{- end }}\n"
		write("chart/Chart.yaml", "apiVersion: v2\nname: example\nversion: 0.1.0\n")
		write("chart/templates/config.yaml", template)
		write("chart/templates/nested/secret.yaml", template)
		plain := write("other/templates/data.yaml", "enabled: [\n")
		adapter.Files = []string{"."}
		violations, err := adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(HaveField("File", plain)), "a templates/ directory outside a chart is still YAML")
		Expect(adapter.GetFileCount()).To(Equal(2), "Chart.yaml and the non-chart file are linted; the two templates are not")
	})

	It("reports original NDJSON line numbers and continues after malformed records", func() {
		violations, err := run("data.ndjson", "{}\n\n{bad}\n{bad}\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(HaveField("Line", 3), HaveField("Line", 4)))
	})

	DescribeTable("validates using an explicit schema", func(name, contents string, line int) {
		adapter.Schema = write("schema.json", `{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`)
		violations, err := run(name, contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(And(HaveField("Line", line), HaveField("Source", "json"), HaveField("Rule.Method", "schema"))))
		Expect(*violations[0].Message).To(HavePrefix("/name: "))
		Expect(violations[0].Path).To(Equal("/name"))
	},
		Entry("JSON source location", "data.json", "{\n  \"name\": 123\n}", 2),
		Entry("YAML source location", "data.yaml", "# example\nname: 123\n", 2),
		Entry("each YAML document", "data.yaml", "name: valid\n---\nname: 123\n", 3),
		Entry("each NDJSON record", "data.ndjson", "{\"name\":\"valid\"}\n\n{\"name\":123}\n", 3),
	)

	It("uses file-relative YAML headers and schema-relative references", func() {
		write("nested/schema.json", `{"$ref":"types.json#/$defs/name"}`)
		write("nested/types.json", `{"$defs":{"name":{"type":"object","required":["name"]}}}`)
		violations, err := run("nested/data.yaml", "# yaml-language-server: $schema=./schema.json\nwrong: value\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(1))
		Expect(*violations[0].Message).To(ContainSubstring("name"))
	})

	It("lets the explicit schema override a broken header", func() {
		adapter.Schema = write("schema.json", `true`)
		violations, err := run("data.yaml", "# yaml-language-server: $schema=missing.json\nname: valid\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(BeEmpty())
	})

	DescribeTable("uses object schema declarations", func(name, contents string) {
		write("nested/schema.json", `{"required":["name"]}`)
		violations, err := run(name, contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(1))
	}, Entry("JSON", "nested/data.json", `{"$schema":"schema.json"}`),
		Entry("NDJSON", "nested/data.ndjson", "{\"$schema\":\"schema.json\",\"name\":\"valid\"}\n{\"$schema\":\"schema.json\"}\n"))

	DescribeTable("preserves integer precision", func(name, contents string) {
		adapter.Schema = write("schema.json", `{"properties":{"number":{"const":9007199254740993}}}`)
		violations, err := run(name, contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(BeEmpty())
	}, Entry("JSON", "data.json", `{"number":9007199254740993}`), Entry("YAML", "data.yaml", "number: 9007199254740993\n"))

	DescribeTable("supports declared schema dialects", func(dialect string) {
		adapter.Schema = write("schema.json", `{"$schema":"`+dialect+`","type":"string"}`)
		violations, err := run("data.json", `123`)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(1))
	}, Entry("draft-07", "http://json-schema.org/draft-07/schema#"), Entry("2020-12", "https://json-schema.org/draft/2020-12/schema"))

	DescribeTable("fails on unusable schemas", func(schema string) {
		adapter.Schema = write("schema.json", schema)
		_, err := run("data.json", `{}`)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("schema.json"))
	}, Entry("malformed", `{`), Entry("invalid", `{"type":"unknown"}`), Entry("missing reference", `{"$ref":"missing.json"}`))

	DescribeTable("warns once and skips validation when a declared schema cannot be compiled", func(name, schema, contents string) {
		write("nested/schema.json", schema)
		violations, err := run(name, contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(And(
			HaveField("Severity", models.SeverityWarning),
			HaveField("Rule.Method", "schema"),
			HaveField("Line", 1),
		)))
		Expect(*violations[0].Message).To(And(ContainSubstring("schema.json"), ContainSubstring("not validated")))
	},
		Entry("fails its metaschema", "nested/data.json",
			`{"$schema":"http://json-schema.org/draft-04/schema#","properties":{"retry":{"exclusiveMinimum":0}}}`,
			`{"$schema":"schema.json","retry":5}`),
		Entry("uses a regex Go cannot compile", "nested/data.json",
			`{"properties":{"path":{"pattern":"^/(?!/).*$"}}}`,
			`{"$schema":"schema.json","path":"/x"}`),
		Entry("YAML header", "nested/data.yaml",
			`{"properties":{"path":{"pattern":"^/(?!/).*$"}}}`,
			"# yaml-language-server: $schema=./schema.json\npath: /x\n---\npath: /y\n"),
		Entry("every NDJSON record", "nested/data.ndjson",
			`{"properties":{"path":{"pattern":"^/(?!/).*$"}}}`,
			"{\"$schema\":\"schema.json\",\"path\":\"/x\"}\n{\"$schema\":\"schema.json\",\"path\":\"/y\"}\n"),
	)

	DescribeTable("reports a missing declared schema as an error on that file only", func(name, contents string) {
		write("ref.json", `{"$ref":"missing.json"}`)
		adapter.Files = []string{write(name, contents), write("other.json", `{"enabled":}`)}
		violations, err := adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(adapter.GetFileCount()).To(Equal(2))
		Expect(violations).To(HaveExactElements(
			And(HaveField("File", ContainSubstring(name)), HaveField("Severity", models.SeverityError), HaveField("Rule.Method", "schema"), HaveField("Line", 1),
				HaveField("Message", HaveValue(And(ContainSubstring("missing.json"), ContainSubstring("not validated"))))),
			And(HaveField("File", ContainSubstring("other.json")), HaveField("Rule.Method", "syntax")),
		))
	},
		Entry("YAML header", "data.yaml", "# yaml-language-server: $schema=missing.json\nname: value\n"),
		Entry("YAML file containing only a header", "data.yaml", "# yaml-language-server: $schema=missing.json\n"),
		Entry("JSON $schema", "data.json", `{"$schema":"missing.json"}`),
		Entry("every NDJSON record", "data.ndjson", "{\"$schema\":\"missing.json\"}\n{\"$schema\":\"missing.json\"}\n"),
		Entry("missing reference inside the schema", "data.json", `{"$schema":"ref.json"}`),
	)

	DescribeTable("rejects empty YAML schema declarations", func(reference string) {
		_, err := run("data.yaml", "# yaml-language-server: $schema="+reference+"\nname: example\n")
		Expect(err).To(HaveOccurred())
	}, Entry("bare", ""), Entry("quoted", `""`), Entry("blank", `" "`))

	It("loads remote schemas and references once per run", func() {
		var requests atomic.Int32
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if r.URL.Path == "/schema.json" {
				_, err := w.Write([]byte(`{"$ref":"types.json"}`))
				Expect(err).NotTo(HaveOccurred())
				return
			}
			_, err := w.Write([]byte(`{"type":"object","required":["name"]}`))
			Expect(err).NotTo(HaveOccurred())
		}))

		DeferCleanup(server.Close)
		adapter.Schema = server.URL + "/schema.json"
		adapter.SchemaExplicit = true
		violations, err := run("data.ndjson", "{}\n{}\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(2))
		Expect(requests.Load()).To(Equal(int32(2)))
	})

	It("logs each schema load once per unique location: local at debug, remote at info", func() {
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, err := w.Write([]byte(`{"type":"object"}`))
			Expect(err).NotTo(HaveOccurred())
		}))
		DeferCleanup(server.Close)
		var logged strings.Builder
		previous := logger.StandardLogger()
		logger.Use(&logged)
		logger.StandardLogger().SetLogLevel("debug")
		DeferCleanup(func() { logger.SetLogger(previous) })

		remote := server.URL + "/remote.json"
		write("local.json", `{"$ref":"`+remote+`"}`)
		adapter.RemoteSchemas = true
		adapter.Files = []string{
			write("a.json", `{"$schema":"local.json"}`), write("b.json", `{"$schema":"local.json"}`),
			write("c.json", `{"$schema":"missing.json"}`), write("d.json", `{"$schema":"missing.json"}`),
		}
		_, err := adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())

		lines := strings.Split(strings.TrimSpace(logged.String()), "\n")
		local := "file://" + filepath.ToSlash(filepath.Join(adapter.WorkDir, "local.json"))
		missing := "file://" + filepath.ToSlash(filepath.Join(adapter.WorkDir, "missing.json"))
		Expect(lines).To(ConsistOf(
			And(ContainSubstring("DBG"), ContainSubstring("loading schema "+local)),
			And(ContainSubstring("INF"), ContainSubstring("fetching remote schema "+remote)),
			And(ContainSubstring("DBG"), ContainSubstring("loading schema "+missing)),
		))
	})

	DescribeTable("warns once without fetching remote declarations or references by default", func(name, contents string, local bool) {
		var requests atomic.Int32
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			_, err := w.Write([]byte(`{"required":["name"]}`))
			Expect(err).NotTo(HaveOccurred())
		}))

		DeferCleanup(server.Close)
		reference := server.URL + "/schema.json"
		if local {
			write("schema.json", `{"$ref":"`+reference+`"}`)
			reference = "schema.json"
		}
		violations, err := run(name, strings.ReplaceAll(contents, "SCHEMA", reference))
		Expect(err).NotTo(HaveOccurred())
		Expect(requests.Load()).To(BeZero())
		Expect(violations).To(HaveExactElements(And(
			HaveField("File", filepath.Join(adapter.WorkDir, name)),
			HaveField("Severity", models.SeverityWarning), HaveField("Rule.Method", "schema"), HaveField("Line", 1),
		)))
		Expect(*violations[0].Message).To(And(ContainSubstring("not fetched"), ContainSubstring("not validated"), ContainSubstring("--remote-schemas")))
	},
		Entry("JSON declaration", "data.json", `{"$schema":"SCHEMA"}`, false),
		Entry("YAML header", "data.yaml", "# yaml-language-server: $schema=SCHEMA\n{}\n---\n{}\n", false),
		Entry("NDJSON records", "data.ndjson", "{\"$schema\":\"SCHEMA\"}\n{\"$schema\":\"SCHEMA\"}\n", false),
		Entry("local schema with remote reference", "data.json", `{"$schema":"SCHEMA"}`, true),
	)

	It("fetches and validates remote declarations when enabled", func() {
		var requests atomic.Int32
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			_, err := w.Write([]byte(`{"required":["name"]}`))
			Expect(err).NotTo(HaveOccurred())
		}))

		DeferCleanup(server.Close)
		adapter.RemoteSchemas = true
		violations, err := run("data.json", `{"$schema":"`+server.URL+`/schema.json"}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(requests.Load()).To(Equal(int32(1)))
		Expect(violations).To(HaveExactElements(And(HaveField("Severity", models.SeverityError), HaveField("Rule.Method", "schema"))))
		Expect(*violations[0].Message).To(ContainSubstring("name"))
	})

	It("warns for an empty NDJSON file when an explicit local schema reaches a remote reference", func() {
		adapter.Schema = write("schema.json", `{"$ref":"https://example.com/schema.json"}`)
		adapter.SchemaExplicit = true
		violations, err := run("data.ndjson", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(And(HaveField("Line", 1), HaveField("Severity", models.SeverityWarning))))
	})

	DescribeTable("refuses unsupported remote schemes even when fetching is enabled", func(reference string) {
		adapter.RemoteSchemas = true
		_, err := run("data.json", `{"$schema":"`+reference+`"}`)
		Expect(err).To(MatchError(ContainSubstring("unsupported schema URL scheme")))
	}, Entry("FTP", "ftp://example.com/schema.json"), Entry("data", "data:application/json,true"))

	It("surfaces HTTP failures", func() {
		server := jsonlinttest.ServePublicSchema(http.NotFoundHandler())
		DeferCleanup(server.Close)
		adapter.Schema = server.URL + "/schema.json"
		adapter.SchemaExplicit = true
		_, err := run("data.json", `{}`)
		Expect(err).To(MatchError(ContainSubstring("404")))
	})

	It("cancels an in-flight remote schema request", func() {
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
		DeferCleanup(server.Close)
		adapter.Schema = server.URL + "/schema.json"
		adapter.SchemaExplicit = true
		adapter.Files = []string{write("data.json", `{}`)}
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		DeferCleanup(cancel)
		_, err := adapter.Run(commonsContext.NewContext(ctx), nil)
		Expect(err).To(HaveOccurred())
		Expect(ctx.Err()).To(MatchError(context.DeadlineExceeded))
	})

	It("expands directory and glob targets without duplicate files", func() {
		write("nested/valid.json", `{}`)
		invalid := write("nested/bad.yaml", "broken: [\n")
		adapter.Files = []string{"nested", "nested/*.yaml"}
		violations, err := adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveExactElements(HaveField("File", invalid)))
		Expect(adapter.GetFileCount()).To(Equal(2))
	})

	It("respects gitignore for automatic discovery and validates explicitly named ignored files", func() {
		Expect(exec.Command("git", "-C", adapter.WorkDir, "init", "-q").Run()).To(Succeed())
		write(".gitignore", "ignored/\n")
		write("valid.json", `{}`)
		ignored := write("ignored/bad.json", `{bad}`)
		violations, err := adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(BeEmpty())
		Expect(adapter.GetFileCount()).To(Equal(1))
		adapter.Files = []string{ignored}
		violations, err = adapter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(1))
	})

	It("compiles an explicit schema even for an empty NDJSON file", func() {
		adapter.Schema = write("schema.json", `{"type":"unknown"}`)
		_, err := run("data.ndjson", "")
		Expect(err).To(HaveOccurred())
	})

	DescribeTable("handles YAML aliases and exact scalar values", func(contents, schema string, count int) {
		adapter.Schema = write("schema.json", schema)
		violations, err := run("data.yaml", contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(count))
	},
		Entry("merge keys", "defaults: &defaults\n  name: valid\nvalue:\n  <<: *defaults\n", `{"properties":{"value":{"required":["name"]}}}`, 0),
		Entry("cyclic aliases", "value: &value [*value]\n", `true`, 1),
		Entry("integer above uint64", "value: !!int 18446744073709551616\n", `{"properties":{"value":{"const":18446744073709551616}}}`, 0),
		Entry("non-JSON numeric value", "value: .nan\n", `true`, 1),
		Entry("YAML exponent with trailing decimal", "value: 1.e+3\n", `{"properties":{"value":{"const":1000}}}`, 0),
		Entry("YAML float with leading zero", "value: 01.50\n", `{"properties":{"value":{"const":1.5}}}`, 0),
		Entry("exact decimal", "value: .123456789123456789\n", `{"properties":{"value":{"const":0.123456789123456789}}}`, 0),
	)
})
