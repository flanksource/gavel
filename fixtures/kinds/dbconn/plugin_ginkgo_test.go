package dbconn

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons-db/connection/plugin"
	"github.com/flanksource/commons-db/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/fixtures"
)

// acmePlugin has one connection, uat, whose db is a postgres database, and
// notes each request in journal.
const acmePlugin = `#!/bin/sh
here=$(dirname "$0")
while read -r line; do
  id=$(printf '%s' "$line" | sed 's/.*"id":\([0-9][0-9]*\).*/\1/')
  method=$(printf '%s' "$line" | sed 's/.*"method":"\([^"]*\)".*/\1/')
  echo "$method" >> "$here/journal"
  case "$method $line" in
    initialize*) result='{"protocol":"flanksource.connections/v1","type":"acme","label":"Acme Cloud","icon":"acme-mark","capabilities":["temporary","lease"]}' ;;
    connections/describe*acme/uat*) result='{"ref":"connection://acme/uat","name":"uat","type":"acme","properties":{"country":"kenya"},"children":[{"name":"db","type":"postgres","ref":"connection://acme/uat/db"}]}' ;;
    connections/describe*) printf '{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"no such environment","data":{"reason":"not_found"}}}\n' "$id"; continue ;;
    credentials/request*) result='{"connection":{"type":"postgres","url":{"value":"postgres://db.example/app"},"username":{"value":"short"}},"lease":{"id":"one","expiresAt":"2999-01-01T00:00:00Z"}}' ;;
    *) result='{"connection":{"type":"postgres","url":{"value":"postgres://db.example/app"},"username":{"value":"ada"}}}' ;;
  esac
  printf '{"jsonrpc":"2.0","id":%s,"result":%s}\n' "$id" "$result"
done
`

var _ = Describe("a plugin's connections", func() {
	var step *fixtures.StepContext
	var journal string

	BeforeEach(func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		journal = filepath.Join(dir, "journal")
		Expect(os.WriteFile(filepath.Join(dir, "connection-acme"), []byte(acmePlugin), 0o700)).To(Succeed())
		registry := plugin.Open(plugin.Options{Binaries: plugin.Discover(plugin.SearchPath{Dirs: dir})})
		previous := fixtures.ConnectionPlugins
		fixtures.ConnectionPlugins = func() *plugin.Registry { return registry }
		DeferCleanup(func(ctx SpecContext) {
			fixtures.ConnectionPlugins = previous
			_ = registry.Close(ctx)
		})
		step = &fixtures.StepContext{WorkDir: GinkgoT().TempDir(), Scope: fixtures.NewStepScope(nil)}
		writeConnection(step.WorkDir, "lab", "file:/data/lab.db")
	})
	open := func(set *fixtures.ConnectionSet) *Connections {
		GinkgoHelper()
		step.Test.Connections = set
		conns, err := StepConnections(context.Background(), step, Options{})
		Expect(err).NotTo(HaveOccurred())
		return conns
	}
	asked := func() string {
		content, _ := os.ReadFile(journal)
		return string(content)
	}

	It("are the fields a param has, a connection beneath one resolved only when it is read", func() {
		stepCtx, end := context.WithCancel(context.Background())
		conns, err := StepConnections(stepCtx, step, Options{})
		Expect(err).NotTo(HaveOccurred())
		param := conns.Param("connection://acme/uat")
		end()
		Expect(param.Err).NotTo(HaveOccurred())
		Expect(param.Children).To(And(HaveKeyWithValue("name", "uat"), HaveKeyWithValue("country", "kenya"), HaveKeyWithValue("type", "acme")))
		db := param.Children["db"].(fixtures.ConnectionParam)
		Expect(db.Ref).To(Equal("connection://acme/uat/db"))
		Expect(asked()).NotTo(ContainSubstring("connections/resolve"))
		children, err := db.Load()
		Expect(err).NotTo(HaveOccurred())
		Expect(children).To(HaveKeyWithValue("host", "db.example"))
	})

	It("are listed under the plugin's own label and icon, and one beneath it under its type's", func(ctx SpecContext) {
		listed := func(entry plugin.Entry) []string {
			GinkgoHelper()
			connection, err := entry.Model()
			Expect(err).NotTo(HaveOccurred())
			option := PickerOption(ctx, connection, nil)
			return []string{option.Value, option.Icon, option.Group, option.Description}
		}
		Expect(listed(plugin.Entry{Ref: "connection://acme/uat", Name: "uat", Type: "acme", URL: "https://uat.example.com/api"})).To(Equal([]string{
			"connection://acme/uat", "acme-mark", "Acme Cloud", "uat.example.com"}))
		Expect(listed(plugin.Entry{Ref: "connection://acme/uat/db", Name: "db", Type: "postgres"})).To(Equal([]string{
			"connection://acme/uat/db", TypeIcon("postgres"), "Postgres", ""}))
	})

	It("are found by their short name, after what is stored under it", func() {
		conns := open(nil)
		Expect(conns.Canonical("uat", []string{"acme"})).To(Equal("connection://acme/uat"))
		Expect(conns.Canonical("lab", []string{"acme"})).To(Equal("lab"))
		Expect(conns.Canonical("uat", []string{"postgres"})).To(Equal("uat"))
		_, err := conns.Canonical("typo", []string{"acme"})
		Expect(err).To(MatchError(ContainSubstring("no such environment")))
	})

	It("are the default of the one type a step reads, whatever else is declared", func() {
		conns := open(&fixtures.ConnectionSet{Named: map[string]any{"db": "connection://acme/uat/db", "files": "lab"}})
		resolved, err := conns.SingleDefault(models.ConnectionTypePostgres)
		Expect(err).NotTo(HaveOccurred())
		Expect(resolved.Connection.Username).To(Equal("ada"))
		_, err = conns.SingleDefault(models.ConnectionTypeOpenSearch)
		Expect(err).To(MatchError(ErrNoDefault))
		_, err = conns.SingleDefault(models.ConnectionTypePostgres, models.ConnectionTypeSQLite)
		Expect(err).To(MatchError(And(ContainSubstring(`"db" (postgres)`), ContainSubstring(`"files" (sqlite)`))))
	})

	It("make one temporary credential for a step, when it is first used, and it is given back", func(ctx SpecContext) {
		var releases []func(context.Context) error
		conns, err := OpenConnections(ctx, OpenOptions{WorkDir: step.WorkDir,
			Set: &fixtures.ConnectionSet{Named: map[string]any{"db": "connection://acme/uat/db"},
				Access: map[string]connectionuse.Access{"db": {Access: connectionuse.AccessTemporary}}},
			Lease: fixtures.ConnectionLease{Needed: time.Minute, Release: func(release func(context.Context) error) { releases = append(releases, release) }}})
		Expect(err).NotTo(HaveOccurred())
		named, err := conns.NamedOfTypes(nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(named).To(HaveLen(1))
		Expect(asked()).NotTo(ContainSubstring("credentials/request"))
		for range 2 {
			resolved, err := conns.Resolve("db")
			Expect(err).NotTo(HaveOccurred())
			Expect(resolved.Connection.Username).To(Equal("short"))
		}
		Expect(releases).To(HaveLen(1))
		Expect(releases[0](ctx)).To(Succeed())
		Expect(asked()).To(And(ContainSubstring("credentials/request\nlease/release"), Not(MatchRegexp(`(?s)credentials/request.*credentials/request`))))
	})

	It("make no temporary credential for a caller that would not give it back", func() {
		conns, err := OpenConnections(context.Background(), OpenOptions{WorkDir: step.WorkDir,
			Set: &fixtures.ConnectionSet{Named: map[string]any{"db": "connection://acme/uat/db"},
				Access: map[string]connectionuse.Access{"db": {Access: connectionuse.AccessTemporary}}}})
		Expect(err).NotTo(HaveOccurred())
		_, err = conns.Resolve("db")
		Expect(err).To(MatchError(ContainSubstring("access: temporary")))
		Expect(asked()).NotTo(ContainSubstring("credentials/request"))
	})
})
