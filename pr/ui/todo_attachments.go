package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/todos"
	"github.com/google/uuid"
)

// attachmentsDir is where uploaded todo attachments (e.g. React Grab screenshots)
// are persisted. It's centralized under the gavel config dir rather than a
// workspace so native issues can keep stable attachment URLs when a checkout
// moves. A package var lets tests point it at a temp dir.
var attachmentsDir = filepath.Join(os.Getenv("HOME"), ".config", "gavel", "attachments")

// attachmentURLPrefix is the path the dashboard loads stored attachments from; the
// markdown body embeds <prefix>/<id> and handler.go serves it from attachmentStore.
// The rewriting helpers live in package todos so the CLI shares them.
const attachmentURLPrefix = todos.AttachmentURLPrefix

type todoAttachmentUploadResponse struct {
	Attachments []todoAttachmentSummary `json:"attachments"`
}

// attachmentStore holds the Server's attachments: attachmentsDir, or attachments/ in the
// configured store. A Server scoped to an organization keeps them under orgs/<org>/, so
// another organization's attachment id is not found.
func (s *Server) attachmentStore() blob.Store {
	if s.blobs == nil {
		store := blob.Local(attachmentsDir)
		if s.org != uuid.Nil {
			store = blob.WithPrefix(store, "orgs/"+s.org.String()+"/")
		}
		return store
	}
	store := s.blobs
	if s.org != uuid.Nil {
		store = blob.WithPrefix(store, "orgs/"+s.org.String()+"/")
	}
	return blob.WithPrefix(store, "attachments/")
}

// persistMultipartAttachments writes every uploaded file in the form to the
// attachment store under a random id (keeping the original extension) and returns
// a summary per file carrying the served URL. Unlike a metadata-only summary this
// actually stores the bytes so the todo can reference and render them.
func (s *Server) persistMultipartAttachments(ctx context.Context, form *multipart.Form) ([]todoAttachmentSummary, error) {
	if form == nil || len(form.File) == 0 {
		return nil, nil
	}
	store := s.attachmentStore()
	var attachments []todoAttachmentSummary
	for field, headers := range form.File {
		for _, header := range headers {
			if header == nil || strings.TrimSpace(header.Filename) == "" {
				continue
			}
			summary, err := storeAttachment(ctx, store, field, header)
			if err != nil {
				return nil, err
			}
			attachments = append(attachments, summary)
		}
	}
	sort.Slice(attachments, func(i, j int) bool {
		if attachments[i].Field != attachments[j].Field {
			return attachments[i].Field < attachments[j].Field
		}
		return attachments[i].Filename < attachments[j].Filename
	})
	return attachments, nil
}

func storeAttachment(ctx context.Context, store blob.Store, field string, header *multipart.FileHeader) (todoAttachmentSummary, error) {
	src, err := header.Open()
	if err != nil {
		return todoAttachmentSummary{}, fmt.Errorf("open attachment %q: %w", header.Filename, err)
	}
	defer src.Close() //nolint:errcheck

	contentType := header.Header.Get("Content-Type")
	id := uuid.NewString() + attachmentExt(header.Filename, contentType)
	counted := &countingReader{r: src}
	if err := store.Write(ctx, id, counted); err != nil {
		return todoAttachmentSummary{}, fmt.Errorf("write attachment %q: %w", header.Filename, err)
	}
	written := counted.n
	return todoAttachmentSummary{
		Field:       field,
		Filename:    header.Filename,
		ContentType: contentType,
		Size:        written,
		ID:          id,
		URL:         attachmentURLPrefix + id,
		IsImage:     strings.HasPrefix(strings.ToLower(contentType), "image/"),
	}, nil
}

// attachmentExt picks a file extension for the stored id, preferring the original
// filename's extension and falling back to one derived from the content type.
func attachmentExt(filename, contentType string) string {
	if ext := strings.ToLower(filepath.Ext(filename)); ext != "" {
		return ext
	}
	if exts, _ := mime.ExtensionsByType(contentType); len(exts) > 0 {
		return exts[0]
	}
	return ""
}

// handleTodoAttachment serves a previously stored attachment by id. The id must be
// a bare filename — any path separator or traversal segment is rejected so a
// request can't escape the attachment store.
func (s *Server) handleTodoAttachment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || id != path.Base(id) || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		http.Error(w, "invalid attachment id", http.StatusBadRequest)
		return
	}
	reader, err := s.attachmentStore().Read(r.Context(), id)
	if errors.Is(err, blob.ErrNotFound) {
		http.Error(w, "attachment not found", http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Warnf("read attachment %s: %v", id, err)
		http.Error(w, "attachment could not be read", http.StatusInternalServerError)
		return
	}
	defer reader.Close() //nolint:errcheck
	data, err := io.ReadAll(reader)
	if err != nil {
		logger.Warnf("read attachment %s: %v", id, err)
		http.Error(w, "attachment could not be read", http.StatusInternalServerError)
		return
	}
	if ct := mime.TypeByExtension(filepath.Ext(id)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if _, err := w.Write(data); err != nil {
		logger.Debugf("write attachment %s: %v", id, err)
	}
}

// handleTodoAttachmentUpload stores attachment bytes without creating or
// commenting on a todo. React Grab's copy-screenshot actions use it to turn a
// captured image into a stable URL before writing Markdown to the clipboard.
func (s *Server) handleTodoAttachmentUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("unsupported content type %q", r.Header.Get("Content-Type")))
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid multipart form: %w", err))
		return
	}
	attachments, err := s.persistMultipartAttachments(r.Context(), r.MultipartForm)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if len(attachments) == 0 {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("attachment is required"))
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todoAttachmentUploadResponse{Attachments: attachments}) //nolint:errcheck
}

// todoBodyWithAttachments appends an "## Attachments" section to the todo body.
// Image attachments embed inline as markdown images (the dashboard's Markdown
// renderer renders them); everything else is a plain link.
func todoBodyWithAttachments(body string, attachments []todoAttachmentSummary) string {
	body = strings.TrimSpace(body)
	if len(attachments) == 0 {
		return body
	}
	var sb strings.Builder
	if body != "" {
		sb.WriteString(body)
		sb.WriteString("\n\n")
	}
	sb.WriteString("## Attachments\n\n")
	for _, a := range attachments {
		if a.IsImage {
			fmt.Fprintf(&sb, "![%s](%s)\n", a.Filename, a.URL)
		} else {
			fmt.Fprintf(&sb, "- [%s](%s)\n", a.Filename, a.URL)
		}
	}
	return strings.TrimSpace(sb.String())
}

// countingReader counts the bytes read through it.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}
