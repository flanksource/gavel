package notification

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

func TestNotification(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Notification fixture kind")
}

var _ = Describe("notification steps", func() {
	var received []map[string]any
	var server *httptest.Server
	var dir string
	BeforeEach(func() {
		received, dir = nil, GinkgoT().TempDir()
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			var body map[string]any
			if json.Unmarshal(raw, &body) == nil {
				received = append(received, body)
			}
			if strings.Contains(r.URL.Path, "refuse") {
				w.WriteHeader(http.StatusForbidden)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
	})
	run := func(document string) []fixtures.FixtureResult {
		GinkgoHelper()
		path := filepath.Join(dir, "notify.fixture.yaml")
		node, err := fixtures.ParseFixtureDocuments(path, []byte(strings.ReplaceAll(document, "SERVER", server.URL)), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{node}, fixtures.RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		return results
	}

	It("tells a channel what failed, and only when something did", func() {
		results := run(`kind: Fixture
connections:
  alerts: {type: webhook, url: "SERVER/hook/abcdef123"}
steps:
  - {id: early, kind: notification, connection: alerts, message: never, if: failure()}
  - {id: deploy, exec: sh, args: [-c, "exit 3"]}
  - id: alert
    kind: notification
    connection: alerts
    title: "{{.fixture.failed.step}} failed"
    message: "exit code {{.deploy.exitCode}}"
    properties: {severity: high, slack.channel: ops}
    if: failure()
`)
		Expect(results[0].Status).To(Equal(task.StatusSKIP), results[0].Error)
		Expect(results[2].Status).To(Equal(task.StatusPASS), results[2].Error)
		Expect(received).To(Equal([]map[string]any{{"title": "deploy failed", "message": "exit code 3", "severity": "high"}}))
		Expect(results[2].Metadata["outputs"]).To(Equal(map[string]any{"connection": "alerts", "channel": "webhook", "attached": false}))
	})

	It("does not send a credential, nor report the webhook that refused it", func() {
		results := run(`kind: Fixture
connections:
  alerts: {type: webhook, url: "SERVER/refuse/abcdef123", password: hunter22, username: me}
steps:
  - {id: alert, kind: notification, connection: alerts, message: "the password is hunter22"}
`)
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("403"))
		Expect(received).To(Equal([]map[string]any{{"title": "", "message": "the password is [REDACTED]"}}))
		reported, err := json.Marshal(results)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(reported)).NotTo(ContainSubstring("abcdef123"))
	})

	It("refuses an attachment the channel cannot carry, and a missing one", func() {
		Expect(os.WriteFile(filepath.Join(dir, "report.txt"), []byte("ok"), 0o600)).To(Succeed())
		results := run(`kind: Fixture
connections:
  alerts: {type: webhook, url: "SERVER/hook"}
steps:
  - {id: carried, kind: notification, connection: alerts, message: hi, attachments: [report.txt], continueOnError: true}
  - {id: missing, kind: notification, connection: alerts, message: hi, attachments: [none.txt]}
`)
		Expect(results[0].Error).To(ContainSubstring("cannot carry attachments"))
		Expect(results[1].Error).To(ContainSubstring("none.txt"))
		Expect(received).To(BeEmpty())
	})

	It("cannot wait: it would send the message again and again", func() {
		_, err := fixtures.ParseFixtureDocuments("n.fixture.yaml", []byte("kind: Fixture\nsteps:\n  - {id: a, kind: notification, connection: x, message: hi, wait: {until: \"true\"}}\n"), fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring("wait")))
	})
})
