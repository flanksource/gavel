// Tests todo attachments in the artifact store: a todo form's upload is an orphan for a day, a
// standalone upload is kept for good, saving a todo or comment that links an upload claims it,
// and GET /api/todos/attachments/{id} serves the request organization's attachment.
package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/todos"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

// attachmentRow is what the artifacts table records about one attachment.
type attachmentRow struct {
	Ref       string
	OwnerKind string
	OwnerID   string
	ExpiresAt *time.Time
}

func readAttachmentRow(db *gorm.DB, ref string) attachmentRow {
	GinkgoHelper()
	var row attachmentRow
	Expect(db.Raw(`SELECT ref, COALESCE(owner_kind, '') AS owner_kind, COALESCE(owner_id, '') AS owner_id, expires_at
		FROM artifacts WHERE kind = ? AND ref = ?`, artifacts.KindTodoAttachment, ref).Scan(&row).Error).To(Succeed())
	return row
}

// multipartTodoForm is a form carrying fields and one PNG named screen.png.
func multipartTodoForm(fields map[string]string) (*bytes.Buffer, string) {
	GinkgoHelper()
	return multipartTodoFormWith(fields, pngBytes)
}

func multipartTodoFormWith(fields map[string]string, content []byte) (*bytes.Buffer, string) {
	GinkgoHelper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		Expect(writer.WriteField(key, value)).To(Succeed())
	}
	part, err := writer.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="attachment"; filename="screen.png"`},
		"Content-Type":        {"image/png"},
	})
	Expect(err).NotTo(HaveOccurred())
	_, err = part.Write(content)
	Expect(err).NotTo(HaveOccurred())
	Expect(writer.Close()).To(Succeed())
	return &body, writer.FormDataContentType()
}

func sendAs(server *httptest.Server, org uuid.UUID, req *http.Request) (*http.Response, []byte) {
	GinkgoHelper()
	if org != uuid.Nil {
		req.Header.Set(testOrgHeader, org.String())
	}
	resp, err := server.Client().Do(req)
	Expect(err).NotTo(HaveOccurred())
	defer resp.Body.Close() //nolint:errcheck
	var body bytes.Buffer
	_, err = body.ReadFrom(resp.Body)
	Expect(err).NotTo(HaveOccurred())
	return resp, body.Bytes()
}

var _ = Describe("todo attachments", Ordered, func() {
	var (
		ctx     = context.Background()
		db      *gorm.DB
		store   *artifact.Store
		server  *httptest.Server
		workDir string
		other   uuid.UUID
	)

	BeforeAll(func() {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_prui_todo_attachments"}).DSN())
		opened, err := database.Open(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		GinkgoT().Setenv(database.EnvDSN, "")
		db = opened.Gorm()
		other = uuid.New()
		Expect(db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'test', ?, 'Other')`, other, other.String()).Error).To(Succeed())
		store, err = artifacts.Open(artifacts.Options{DB: db, Blobs: blob.Local(GinkgoT().TempDir())})
		Expect(err).NotTo(HaveOccurred())

		workDir = GinkgoT().TempDir()
		provider, err := todoruntime.New(ctx, db, todoruntime.WorkspaceOptions{Name: "attachments", RootPath: workDir})
		Expect(err).NotTo(HaveOccurred())
		previous := openTodoProvider
		openTodoProvider = func(context.Context, string) (todos.Provider, error) { return provider, nil }
		DeferCleanup(func() { openTodoProvider = previous })
		server = serveArtifactsAPI(artifact.WithStore(ctx, store))
	})

	upload := func(org uuid.UUID) todoAttachmentSummary {
		GinkgoHelper()
		body, contentType := multipartTodoForm(nil)
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/todos/attachments", body)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw := sendAs(server, org, req)
		Expect(resp.StatusCode).To(Equal(http.StatusCreated), string(raw))
		Expect(resp.Header.Get("Access-Control-Allow-Origin")).To(Equal("*"), "React Grab uploads from the page it runs on")
		var uploaded todoAttachmentUploadResponse
		Expect(json.Unmarshal(raw, &uploaded)).To(Succeed())
		Expect(uploaded.Attachments).To(HaveLen(1))
		return uploaded.Attachments[0]
	}
	get := func(org uuid.UUID, id, etag string) (*http.Response, []byte) {
		GinkgoHelper()
		req, err := http.NewRequest(http.MethodGet, server.URL+attachmentURLPrefix+id, nil)
		Expect(err).NotTo(HaveOccurred())
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		return sendAs(server, org, req)
	}

	It("keeps a standalone upload, whose URL is copied elsewhere, for good and serves it only to its organization", func() {
		uploaded := upload(other)

		row := readAttachmentRow(db, uploaded.ID)
		Expect(row.OwnerKind).To(BeEmpty())
		Expect(row.ExpiresAt).To(BeNil(), "React Grab pastes the URL outside gavel, where nothing claims it")

		resp, served := get(other, uploaded.ID, "")
		sum := sha256.Sum256(pngBytes)
		etag := `"` + hex.EncodeToString(sum[:]) + `"`
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		Expect(served).To(Equal(pngBytes))
		Expect(map[string]string{"type": resp.Header.Get("Content-Type"), "etag": resp.Header.Get("ETag"),
			"cache": resp.Header.Get("Cache-Control"), "length": resp.Header.Get("Content-Length")}).To(Equal(map[string]string{
			"type": "image/png", "etag": etag, "cache": "private, max-age=86400", "length": "33"}))

		resp, served = get(other, uploaded.ID, etag)
		Expect(resp.StatusCode).To(Equal(http.StatusNotModified))
		Expect(served).To(BeEmpty())

		resp, _ = get(uuid.Nil, uploaded.ID, "")
		Expect(resp.StatusCode).To(Equal(http.StatusNotFound), "the local organization does not see another's attachment")
	})

	It("claims the attachments a created todo, an edited body and a comment link", func() {
		form, contentType := multipartTodoForm(map[string]string{"title": "Fix the layout"})
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/todos/new?dir="+url.QueryEscape(workDir), form)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw := sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusCreated), string(raw))
		var created todoNewResponse
		Expect(json.Unmarshal(raw, &created)).To(Succeed())
		Expect(created.Todo.Body).To(ContainSubstring("![screen.png](" + created.Attachments[0].URL + ")"))

		linked := upload(uuid.Nil)
		pasted := uuid.NewString() + ".png"
		edited := created.Todo.Body + "\n\n![again](" + linked.URL + ")\n![elsewhere](https://gavel.example.com" + attachmentURLPrefix + pasted + ")"
		patch, err := json.Marshal(todoUpdatePayload{Ref: created.Todo.ID, Body: &edited})
		Expect(err).NotTo(HaveOccurred())
		req, err = http.NewRequest(http.MethodPatch, server.URL+"/api/todos/item?dir="+url.QueryEscape(workDir), bytes.NewReader(patch))
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", "application/json")
		resp, raw = sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusOK), "an id this organization never stored does not fail the save: %s", raw)

		form, contentType = multipartTodoForm(map[string]string{"ref": created.Todo.ID, "comment": "Still broken"})
		req, err = http.NewRequest(http.MethodPatch, server.URL+"/api/todos/item?dir="+url.QueryEscape(workDir), form)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw = sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusOK), string(raw))

		var claimed []attachmentRow
		Expect(db.Raw(`SELECT ref, owner_kind, owner_id, expires_at FROM artifacts WHERE kind = ? AND owner_id = ?`,
			artifacts.KindTodoAttachment, created.Todo.ID).Scan(&claimed).Error).To(Succeed())
		owned := func(ref string) attachmentRow {
			return attachmentRow{Ref: ref, OwnerKind: "todo", OwnerID: created.Todo.ID}
		}
		Expect(claimed).To(HaveLen(3), "the created todo's screenshot, the edited body's link and the comment's screenshot")
		Expect(claimed).To(ContainElements(owned(created.Attachments[0].ID), owned(linked.ID)))
		for _, row := range claimed {
			Expect(row).To(Equal(owned(row.Ref)))
		}
	})

	DescribeTable("refuses a file over the limit with 413",
		func(method, path string) {
			form, contentType := multipartTodoFormWith(map[string]string{"title": "Too large"}, make([]byte, maxAttachmentBytes+1))
			req, err := http.NewRequest(method, server.URL+path+"?dir="+url.QueryEscape(workDir), form)
			Expect(err).NotTo(HaveOccurred())
			req.Header.Set("Content-Type", contentType)
			resp, raw := sendAs(server, uuid.Nil, req)
			Expect(resp.StatusCode).To(Equal(http.StatusRequestEntityTooLarge), string(raw))
		},
		Entry("a standalone upload", http.MethodPost, "/api/todos/attachments"),
		Entry("a new todo", http.MethodPost, "/api/todos/new"),
		Entry("an edited todo", http.MethodPatch, "/api/todos/item"),
	)

	It("expires a todo form's upload whose todo was never saved within a day, and keeps claimed and standalone ones", func() {
		standalone := upload(uuid.Nil)
		before := map[string]bool{}
		var refs []string
		Expect(db.Raw(`SELECT ref FROM artifacts WHERE kind = ?`, artifacts.KindTodoAttachment).Scan(&refs).Error).To(Succeed())
		for _, ref := range refs {
			before[ref] = true
		}
		rejected, contentType := multipartTodoForm(map[string]string{"title": "Rejected", "priority": "bogus"})
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/todos/new?dir="+url.QueryEscape(workDir), rejected)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw := sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusBadRequest), string(raw))
		Expect(db.Raw(`SELECT ref FROM artifacts WHERE kind = ?`, artifacts.KindTodoAttachment).Scan(&refs).Error).To(Succeed())
		var orphan string
		for _, ref := range refs {
			if !before[ref] {
				orphan = ref
			}
		}
		Expect(orphan).NotTo(BeEmpty(), "the rejected todo's screenshot was stored before the create failed")
		Expect(*readAttachmentRow(db, orphan).ExpiresAt).To(BeTemporally("~", time.Now().Add(attachmentOrphanTTL), time.Minute))

		form, contentType := multipartTodoForm(map[string]string{"title": "Keep my screenshot"})
		req, err = http.NewRequest(http.MethodPost, server.URL+"/api/todos/new?dir="+url.QueryEscape(workDir), form)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw = sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusCreated), string(raw))
		var created todoNewResponse
		Expect(json.Unmarshal(raw, &created)).To(Succeed())

		_, err = artifacts.Expire(ctx, store, artifacts.ExpireOptions{Now: time.Now().Add(attachmentOrphanTTL + time.Hour)})
		Expect(err).NotTo(HaveOccurred())

		resp, _ = get(uuid.Nil, orphan, "")
		Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		for _, kept := range []string{created.Attachments[0].ID, standalone.ID} {
			resp, served := get(uuid.Nil, kept, "")
			Expect(resp.StatusCode).To(Equal(http.StatusOK), kept)
			Expect(served).To(Equal(pngBytes))
		}
	})
})

var _ = Describe("todo attachments without a store", func() {
	It("refuses an upload instead of dropping it", func() {
		server := serveArtifactsAPI(context.Background())
		body, contentType := multipartTodoForm(nil)
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/todos/attachments", body)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Content-Type", contentType)
		resp, raw := sendAs(server, uuid.Nil, req)
		Expect(resp.StatusCode).To(Equal(http.StatusInternalServerError))
		Expect(string(raw)).To(ContainSubstring(artifact.ErrNoStore.Error()))
	})
})

// Migrating runs for every database, test ones included, so it must never import files from
// the machine: attachments stored before the artifact store are not migrated.
var _ = Describe("todo attachments stored before the artifact store", func() {
	It("are left on disk and not imported by a migration", func() {
		home, storage := GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"),
			[]byte(homeModelConfig+"storage:\n  type: local\n  path: "+storage+"\n"), 0o600)).To(Succeed())
		legacy := map[string][]byte{
			filepath.Join(storage, "attachments", uuid.NewString()+".png"):                  pngBytes,
			filepath.Join(home, ".config", "gavel", "attachments", uuid.NewString()+".png"): pngBytes,
		}
		for file, content := range legacy {
			Expect(os.MkdirAll(filepath.Dir(file), 0o700)).To(Succeed())
			Expect(os.WriteFile(file, content, 0o600)).To(Succeed())
		}

		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_prui_legacy_attachments"}).DSN())
		opened, err := database.Open(context.Background(), database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		GinkgoT().Setenv(database.EnvDSN, "")

		var imported int64
		Expect(opened.Gorm().Model(&artifact.Artifact{}).Where("kind = ?", artifacts.KindTodoAttachment).Count(&imported).Error).To(Succeed())
		Expect(imported).To(BeZero())
		entries, err := os.ReadDir(storage)
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(HaveLen(1), "nothing was written to storage beside the legacy attachments/ directory")
	})
})
