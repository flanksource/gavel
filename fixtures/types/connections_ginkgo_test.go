package types

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/connection/plugin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// acmePlugin serves connections uat and dev, each with a database, and notes
// every credential it makes and takes back in journal.
const acmePlugin = `#!/bin/sh
here=$(dirname "$0")
while read -r line; do
  id=$(printf '%s' "$line" | sed 's/.*"id":\([0-9][0-9]*\).*/\1/')
  name=$(printf '%s' "$line" | sed -n 's|.*connection://acme/\([a-z]*\).*|\1|p')
  expires=$(cat "$here/expires")
  case "$line" in
    *'"initialize"'*) result='{"protocol":"flanksource.connections/v1","type":"acme","capabilities":["inject","temporary","lease"]}' ;;
    *'"connections/describe"'*) result='{"ref":"connection://acme/'$name'","name":"'$name'","type":"acme","properties":{"country":"kenya"},"children":[{"name":"db","type":"postgres","ref":"connection://acme/'$name'/db"}]}' ;;
    *'"connections/inject"'*) result='{"env":{"ACME_CONTEXT":"'$name'","ACME_HOME":"${CONNECTION_DIR}"},"files":[{"path":"token","content":"aHVudGVyMg=="}]}' ;;
    *'"credentials/request"'*) echo "made $name" >> "$here/journal"
      result='{"connection":{"type":"postgres","url":{"value":"postgres://db.example:5432/app"},"username":{"value":"short"},"password":{"value":"lived"}},"lease":{"id":"'$name'","expiresAt":"'$expires'"}}' ;;
    *'"lease/release"'*) echo "released" >> "$here/journal"; result='{}' ;;
    *) result='{"connection":{"type":"postgres","url":{"value":"postgres://db.example:5432/app"},"username":{"value":"ada"},"password":{"value":"hunter2"}}}' ;;
  esac
  printf '{"jsonrpc":"2.0","id":%s,"result":%s}\n' "$id" "$result"
done
`

var _ = Describe("connections of a step", func() {
	var plugins string

	BeforeEach(func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		plugins = GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(plugins, "connection-acme"), []byte(acmePlugin), 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(plugins, "expires"), []byte(time.Now().Add(time.Hour).UTC().Format(time.RFC3339)), 0o600)).To(Succeed())
		registry := plugin.Open(plugin.Options{Binaries: plugin.Discover(plugin.SearchPath{Dirs: plugins})})
		previous := fixtures.ConnectionPlugins
		fixtures.ConnectionPlugins = func() *plugin.Registry { return registry }
		DeferCleanup(func(ctx SpecContext) {
			fixtures.ConnectionPlugins = previous
			Expect(registry.Close(ctx)).To(Succeed())
		})
	})

	// run runs a document and is its results by step name.
	run := func(document string, params map[string]any) map[string]fixtures.FixtureResult {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "steps.fixture.yaml")
		Expect(os.WriteFile(path, []byte("kind: Fixture\n"+document), 0o600)).To(Succeed())
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, MaxWorkers: 1, Params: params})
		Expect(err).NotTo(HaveOccurred())
		tree, err := runner.Run()
		Expect(tree).NotTo(BeNil(), "%v", err)
		results := map[string]fixtures.FixtureResult{}
		tree.Walk(func(node *fixtures.FixtureNode) {
			if node.Results != nil {
				results[node.Name] = *node.Results
			}
		})
		return results
	}
	journal := func() []string {
		content, err := os.ReadFile(filepath.Join(plugins, "journal"))
		if os.IsNotExist(err) {
			return nil
		}
		Expect(err).NotTo(HaveOccurred())
		return strings.Fields(strings.ReplaceAll(string(content), "made ", "made:"))
	}
	passed := func(results map[string]fixtures.FixtureResult) {
		GinkgoHelper()
		for name, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), "%s: %s\n%s", name, result.Error, result.Stderr)
		}
	}

	const params = `
params:
  type: object
  required: [context]
  properties:
    context: {type: string, format: connection, x-connection-types: [acme]}
`

	It("sets what the connection's type needs for that step alone, and removes its files after", func() {
		results := run(`
steps:
  - {id: given, kind: exec, connections: ["connection://acme/uat"], script: 'printf "{\"given\": \"%s %s\", \"home\": \"%s\"}" "$ACME_CONTEXT" "$(cat "$ACME_HOME/token")" "$ACME_HOME"'}
  - {id: after, kind: exec, script: 'echo "[$ACME_CONTEXT]"; test ! -e "{{.steps.given.json.home}}"'}
`, nil)
		passed(results)
		Expect(results["given"].Stdout).To(ContainSubstring(`"given": "uat hunter2"`))
		Expect(results["after"].Stdout).To(HavePrefix("[]"))
	})

	It("records which connections a step was given and never their credentials", func() {
		results := run(`
steps:
  - {id: quiet, kind: exec, connections: ["connection://acme/uat/db"], script: 'printf %s "$PGPASSWORD" | wc -c'}
`, nil)
		passed(results)
		encoded, err := json.Marshal(results["quiet"])
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(results["quiet"].Stdout)).To(Equal("7"))
		Expect(string(encoded)).To(And(ContainSubstring(`"connection://acme/uat/db"`), Not(ContainSubstring("hunter2"))))
	})

	It("takes a plugin's connection by its short name, and the connections and fields it has", func() {
		results := run(params+`
connections:
  db: params.context.db
steps:
  - {id: both, kind: exec, connections: [params.context, db], script: 'echo "$ACME_CONTEXT $PGUSER"'}
  - {id: fields, kind: exec, script: 'echo "{{.params.context}}"', cel: "params.context.name == 'uat' && params.context.country == 'kenya' && params.context.db.database == 'app'"}
`, map[string]any{"context": "uat"})
		passed(results)
		Expect(results["both"].Stdout).To(Equal("uat ada\n"))
		Expect(results["fields"].Stdout).To(Equal("connection://acme/uat\n"))
	})

	It("maps a connection's fields to the variables a step names, under the step's own env", func() {
		results := run(`
steps:
  - id: mapped
    kind: exec
    connections: [{connection: "connection://acme/uat/db", env: {DB_USER: username, DB_PASS: password}}]
    env: {DB_USER: mine}
    script: 'echo "$DB_USER $DB_PASS [$PGUSER]"'
    cel: stdout.trim() == "mine hunter2 []"
`, nil)
		passed(results)
		Expect(results["mapped"].Stdout).To(Equal("mine [REDACTED] []\n"))
	})

	It("gives each foreach item its own, at once", func() {
		results := run(`
steps:
  - id: each
    kind: exec
    foreach: "['uat', 'dev']"
    concurrency: 2
    connections: ["connection://acme/{{.item}}"]
    script: 'echo "$ACME_CONTEXT"'
  - {id: all, kind: exec, script: 'echo "{{range .steps.each.items}}{{.stdout}} {{end}}"'}
`, nil)
		passed(results)
		Expect(strings.Fields(results["all"].Stdout)).To(Equal([]string{"uat", "dev"}))
	})

	It("makes a temporary credential for a step and gives it back when the step fails", func() {
		results := run(`
connections:
  db: {connection: "connection://acme/uat/db", access: temporary}
steps:
  - {id: failing, kind: exec, continueOnError: true, connections: [db], script: 'echo "$PGUSER"; exit 1'}
  - {id: seen, kind: exec, script: 'cat "`+plugins+`/journal"'}
`, nil)
		Expect(results["failing"].Stdout).To(Equal("short\n"))
		Expect(results["seen"].Stdout).To(Equal("made uat\nreleased\n"))
		Expect(results["failing"].Metadata["connections"]).To(ConsistOf(And(HaveField("Access", "temporary"), HaveField("Type", "postgres"), HaveField("Revocable", true))))
	})

	It("gives a cleanup command a credential of its own", func() {
		passed(run(`
steps:
  - id: work
    kind: exec
    connections: [{connection: "connection://acme/uat/db", access: temporary}]
    script: 'test "$PGUSER" = short'
    cleanup: 'test "$PGUSER" = short'
`, nil))
		Expect(journal()).To(Equal([]string{"made:uat", "released", "made:uat", "released"}))
	})

	It("keeps a retried step's credential while it lasts", func() {
		marker := filepath.Join(GinkgoT().TempDir(), "tried")
		passed(run(`
steps:
  - id: flaky
    kind: exec
    retry: {attempts: 2, delay: 1ms, when: "exitCode != 0"}
    connections: [{connection: "connection://acme/uat/db", access: temporary}]
    script: 'test -e "`+marker+`" || { touch "`+marker+`"; exit 1; }'
`, nil))
		Expect(journal()).To(Equal([]string{"made:uat", "released"}))
	})

	It("gives a setup's connections to every step until the file ends", func() {
		passed(run(params+`
setup:
  connections: [params.context]
steps:
  - {id: first, kind: exec, script: 'test "$ACME_CONTEXT" = uat', cleanup: 'test -e "$ACME_HOME/token"'}
  - {id: second, kind: exec, connections: ["connection://acme/dev"], script: 'test "$ACME_CONTEXT" = dev'}
`, map[string]any{"context": "uat"}))
	})

	DescribeTable("fails the step before its command starts",
		func(uses, why string) {
			results := run("steps:\n  - {id: refused, kind: exec, connections: ["+uses+"], script: 'echo ran'}\n", nil)
			Expect(results["refused"].Stdout).To(BeEmpty())
			Expect(results["refused"].Error).To(ContainSubstring(why))
			Expect(journal()).To(HaveLen(0))
		},
		Entry("when two set one variable", `"connection://acme/uat", "connection://acme/dev"`, "ACME_CONTEXT"),
		Entry("when nothing can hold a database's credential for it", `{connection: "connection://acme/uat/db", mode: proxied}`, "proxied"),
		Entry("when no plugin adds its type", `"connection://nope/uat"`, "connection-nope"),
	)

	DescribeTable("refuses a document whose connections cannot work",
		func(document, why string) {
			path := filepath.Join(GinkgoT().TempDir(), "steps.fixture.yaml")
			Expect(os.WriteFile(path, []byte("kind: Fixture\n"+document), 0o600)).To(Succeed())
			_, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring(why)))
		},
		Entry("a ttl on a stored credential", "steps:\n  - {id: a, kind: exec, connections: [{connection: x, ttl: 5m}], script: 'true'}\n", "access: temporary"),
		Entry("an unknown key", "steps:\n  - {id: a, kind: exec, connections: [{connection: x, as: y}], script: 'true'}\n", `"as"`),
		Entry("a declaration in place of uses", "steps:\n  - {id: a, kind: exec, connections: {db: x}, script: 'true'}\n", "must be a list"),
	)

	It("refuses connections altogether when plugins are off", func() {
		fixtures.ConnectionPlugins = nil
		nodes := parseYAMLDocument("kind: Fixture\nsteps:\n  - {id: off, kind: exec, connections: ['connection://acme/uat'], script: 'echo ran'}\n")
		results, _, err := fixtures.RunNodes(context.Background(), nodes, fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results[0].Status).To(Equal(task.StatusERR), results[0].Error)
	})
})
