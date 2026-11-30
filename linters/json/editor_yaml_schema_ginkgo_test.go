package jsonlint

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/flanksource/gavel/linters/json/jsonlinttest"
	"net/http"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Editor YAML schemas", func() {
	It("bundles YAML schemas and relative YML references without losing numeric precision", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "schema.yaml"), []byte("x-help-display: hover\ntype: object\nproperties:\n  count:\n    $ref: types.yml#/$defs/count\n"), 0o600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "types.yml"), []byte("$defs:\n  count:\n    type: integer\n    minimum: 9007199254740993\n"), 0o600)).To(Succeed())
		schema, err := EditorSchema(context.Background(), EditorSchemaOptions{Data: []byte("# yaml-language-server: $schema=./schema.yaml\ncount: 9007199254740993\n"), Path: filepath.Join(dir, "config.yaml"), Override: ""})
		Expect(err).NotTo(HaveOccurred())
		Expect(schema["$defs"]).To(HaveLen(2))
		encoded, err := json.Marshal(schema)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(encoded)).To(ContainSubstring("9007199254740993"))
		Expect(string(encoded)).NotTo(ContainSubstring("types.yml"))
	})

	It("loads extensionless remote YAML schemas by content type", func() {
		server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
			_, err := w.Write([]byte("type: object\nproperties:\n  name:\n    type: string\n"))
			Expect(err).NotTo(HaveOccurred())
		}))

		DeferCleanup(server.Close)
		_, err := EditorSchema(context.Background(), EditorSchemaOptions{Data: []byte("name: example"), Path: "config.yaml", Override: server.URL + "/schema", RemoteSchemas: true})
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("fetches remote schemas only when the editor user approved them",
		func(approve func(root, referenced string) []string, fetched bool, refused string) {
			server := jsonlinttest.ServePublicSchema(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := `{"$defs":{"name":{"type":"string"}}}`
				if r.URL.Path == "/root.json" {
					body = `{"type":"object","properties":{"name":{"$ref":"types.json#/$defs/name"}}}`
				}
				_, err := w.Write([]byte(body))
				Expect(err).NotTo(HaveOccurred())
			}))
			DeferCleanup(server.Close)
			root, referenced := server.URL+"/root.json", server.URL+"/types.json"
			data := []byte(`{"$schema":"` + root + `"}`)
			schema, err := EditorSchema(context.Background(), EditorSchemaOptions{Data: data, Path: "config.json", AllowedRemoteSchemas: approve(root, referenced)})
			if fetched {
				Expect(err).NotTo(HaveOccurred())
				Expect(schema["$defs"]).To(HaveLen(2))
				return
			}
			var disabled *RemoteSchemaDisabledError
			Expect(errors.As(err, &disabled)).To(BeTrue(), "%v", err)
			Expect(disabled.Location).To(Equal(map[string]string{"root": root, "referenced": referenced}[refused]))
		},
		Entry("refuses the root schema without approval", func(_, _ string) []string { return nil }, false, "root"),
		Entry("fetches the root and its references once the root is approved", func(root, _ string) []string { return []string{root} }, true, ""),
		Entry("refuses the root when only a reference is approved", func(_, referenced string) []string { return []string{referenced} }, false, "root"),
	)
})
