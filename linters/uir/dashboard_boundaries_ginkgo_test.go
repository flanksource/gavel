package uir_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/gavel/models"
	"github.com/flanksource/uir/lint"
	"github.com/flanksource/uir/storage"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDashboardUIRBoundaries(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Dashboard UIR Boundary Suite")
}

var _ = Describe("dashboard UIR boundaries", func() {
	It("rejects typed terminal, sink and context references while allowing CLI and server adapters", func(ctx SpecContext) {
		GinkgoT().Setenv("GOWORK", "off")
		raw, err := os.ReadFile("../../.uir.d/dashboard-service-boundaries.yaml")
		Expect(err).NotTo(HaveOccurred())
		root := GinkgoT().TempDir()
		files := map[string]string{
			".uir.yaml":                   string(raw),
			"go.mod":                      "module github.com/flanksource\n\ngo 1.27\n\nrequire github.com/muesli/termenv v0.0.0\nreplace github.com/muesli/termenv => ./termenv\n",
			"termenv/go.mod":              "module github.com/muesli/termenv\n\ngo 1.27\n",
			"termenv/termenv.go":          "package termenv\nfunc HasDarkBackground() bool { return false }\n",
			"clicky/formatters/format.go": "package formatters\nfunc NewFormatManager(...bool) {}\n",
			"clicky/api/api.go":           "package api\nfunc AutoTheme() {}\n",
			"commons/logger/logger.go":    "package logger\nfunc SetOutput(any) {}\n",
			"github/search.go":            "package github\nimport c \"context\"\nfunc Search() { _ = c.Background(); _ = c.TODO() }\n",
			"pr/ui/handler.go": `package ui
import (
	env "os"
	f "fmt"
	"github.com/flanksource/clicky/api"
	alias "github.com/flanksource/clicky/formatters"
	"github.com/flanksource/commons/logger"
	"github.com/muesli/termenv"
)
func respond() {
	alias.NewFormatManager()
	api.AutoTheme()
	_ = termenv.HasDarkBackground()
	_ = env.Stderr
	f.Println("not an HTTP response")
	logger.SetOutput(nil)
}
`,
			"pr/ui/pr_export_render.go": `package ui
import "github.com/flanksource/clicky/formatters"
func export() { formatters.NewFormatManager(true) }
func AutoTheme() {}
func custom() { AutoTheme() }
`,
			"cmd/gavel/cli.go": `package main
import (
	"os"
	"fmt"
	"github.com/flanksource/clicky/formatters"
)
func main() { formatters.NewFormatManager(); fmt.Println(os.Stdout) }
`,
		}
		for name, content := range files {
			path := filepath.Join(root, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
			Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		}
		config, err := lint.Load(filepath.Join(root, ".uir.yaml"))
		Expect(err).NotTo(HaveOccurred())
		db, err := storage.UirDB(ctx, storage.DBOptions{DSN: filepath.Join(root, "uir.db")})
		Expect(err).NotTo(HaveOccurred())
		sql, err := db.DB()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(sql.Close)
		report := lint.Run(ctx, db, config, lint.Options{Directory: root})
		Expect(report.Success).To(BeTrue(), report.Error)
		var rules []string
		for _, finding := range report.Violations {
			Expect(finding.File).To(Or(HaveSuffix("pr/ui/handler.go"), HaveSuffix("github/search.go")))
			Expect(finding.Line).To(BeNumerically(">", 0))
			Expect(finding.Severity).To(Equal(models.SeverityError))
			Expect(finding.Rule).NotTo(BeNil())
			rules = append(rules, finding.Rule.Method)
		}
		Expect(rules).To(ConsistOf("server-terminal-formatting", "server-terminal-theme", "server-terminal-probe", "server-stdio-writes",
			"server-implicit-stdout", "server-log-sink-ownership", "pr-poll-context", "pr-poll-context"))
	})
})
