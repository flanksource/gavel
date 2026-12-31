package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/run"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Durable TODO creation", Ordered, func() {
	var server *Server
	var provider *todoruntime.Provider

	BeforeAll(func(ctx SpecContext) {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_todo_creation"}).DSN())
		GinkgoT().Setenv(database.EnvDisable, "")
		db, err := database.Open(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(db.Close()).To(Succeed()) })
		GinkgoT().Setenv(database.EnvDSN, "")
		dir := GinkgoT().TempDir()
		provider, err = todoruntime.New(ctx, db.Gorm(), todoruntime.WorkspaceOptions{
			Name: "creation", RootPath: dir, Repositories: []string{"acme/creation"},
		})
		Expect(err).NotTo(HaveOccurred())
		previous := openTodoProvider
		DeferCleanup(func() { openTodoProvider = previous })
		openTodoProvider = func(context.Context, string) (todos.Provider, error) { return provider, nil }
		server = &Server{ghOpts: github.Options{WorkDir: dir}}
	})

	post := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/todos/new", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "queued-capture")
		w := httptest.NewRecorder()
		server.handleTodoNew(w, r)
		return w
	}

	It("rejects unclosed frontmatter without leaving an unreadable issue", func(ctx SpecContext) {
		w := post(`{"title":"Bad input","body":"---\nUnclosed"}`)
		Expect(w.Code).To(Equal(http.StatusBadRequest), w.Body.String())
		items, err := provider.List(ctx, todos.DiscoveryFilters{})
		Expect(err).NotTo(HaveOccurred())
		Expect(items).To(BeEmpty())
	})

	It("replays the saved todo and admission once and refuses a changed request", func() {
		resolve, start := run.Resolve, run.Start
		DeferCleanup(func() { run.Resolve, run.Start = resolve, start })
		count := 0
		run.Resolve = func(context.Context, run.Request) (*run.Prepared, error) {
			return &run.Prepared{Resolution: &lifecycle.Resolution{}}, nil
		}
		run.Start = func(run.Request) (run.StartResult, error) {
			count++
			if count == 1 {
				pending := post(`{"title":"One capture","step":"plan"}`)
				Expect(pending.Code).To(Equal(http.StatusServiceUnavailable), pending.Body.String())
			}
			return run.StartResult{Status: "started", SessionID: "one-session"}, nil
		}
		const body = `{"title":"One capture","step":"plan"}`
		var first todoNewResponse
		for range 2 {
			w := post(body)
			Expect(w.Code).To(Equal(http.StatusCreated), w.Body.String())
			var result todoNewResponse
			Expect(json.Unmarshal(w.Body.Bytes(), &result)).To(Succeed())
			if first.Run == nil {
				first = result
			}
			Expect(result.Todo.Ref).To(Equal(first.Todo.Ref))
			Expect(result.Run).To(Equal(&todoNewRunResponse{Status: "started", SessionID: "one-session"}))
		}
		Expect(count).To(Equal(1))
		Expect(post(`{"title":"Changed"}`).Code).To(Equal(http.StatusConflict))
		Expect(post(`{"title":"One capture","step":"plan","presets":[]}`).Code).To(Equal(http.StatusConflict))
	})
	It("reuses a multipart attachment across changed boundaries and rejects changed bytes", func() {
		previous := attachmentsDir
		DeferCleanup(func() { attachmentsDir = previous })
		attachmentsDir = GinkgoT().TempDir()
		upload := func(content string) *httptest.ResponseRecorder {
			var data bytes.Buffer
			writer := multipart.NewWriter(&data)
			Expect(writer.WriteField("title", "Screenshot")).To(Succeed())
			part, err := writer.CreateFormFile("attachment", "capture.png")
			Expect(err).NotTo(HaveOccurred())
			_, err = part.Write([]byte(content))
			Expect(err).NotTo(HaveOccurred())
			Expect(writer.Close()).To(Succeed())
			r := httptest.NewRequest(http.MethodPost, "/api/todos/new", &data)
			r.Header.Set("Idempotency-Key", "screenshot")
			r.Header.Set("Content-Type", writer.FormDataContentType())
			w := httptest.NewRecorder()
			server.handleTodoNew(w, r)
			return w
		}
		var first todoNewResponse
		for range 2 {
			w := upload("first")
			Expect(w.Code).To(Equal(http.StatusCreated), w.Body.String())
			var result todoNewResponse
			Expect(json.Unmarshal(w.Body.Bytes(), &result)).To(Succeed())
			Expect(result.Attachments).To(HaveLen(1))
			if first.Attachments == nil {
				first = result
			}
			Expect(result.Attachments).To(Equal(first.Attachments))
			Expect(result.Todo.Ref).To(Equal(first.Todo.Ref))
		}
		Expect(upload("other").Code).To(Equal(http.StatusConflict))
		files, err := os.ReadDir(attachmentsDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(HaveLen(1))
	})
})
