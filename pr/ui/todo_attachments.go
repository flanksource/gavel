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
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/todos"
	"github.com/google/uuid"
)

// attachmentURLPrefix is the path the dashboard loads stored attachments from; the
// markdown body embeds <prefix>/<id> and handleTodoAttachment serves it.
// The rewriting helpers live in package todos so the CLI shares them.
const attachmentURLPrefix = todos.AttachmentURLPrefix

const (
	// maxAttachmentBytes bounds an uploaded form and each attachment in it.
	maxAttachmentBytes = 32 << 20
	// attachmentOrphanTTL is how long a todo form's upload survives when its todo or comment
	// is never saved: saving the body that links it claims it for good.
	attachmentOrphanTTL = 24 * time.Hour
)

// attachmentUpload says how long uploads are kept until a todo links them.
type attachmentUpload struct {
	// Standalone uploads (React Grab's copy-screenshot) hand their URL to the clipboard, to be
	// pasted where nothing claims it, so they never expire.
	Standalone bool
}

type todoAttachmentUploadResponse struct {
	Attachments []todoAttachmentSummary `json:"attachments"`
}

// persistMultipartAttachments saves every uploaded file in the form as a todo-attachment
// artifact of the request's organization, under a random id keeping the original extension,
// and returns a summary per file carrying the served URL.
func (s *Server) persistMultipartAttachments(ctx context.Context, form *multipart.Form, upload attachmentUpload) ([]todoAttachmentSummary, error) {
	if form == nil || len(form.File) == 0 {
		return nil, nil
	}
	store, err := artifact.Blobs(ctx)
	if err != nil {
		return nil, fmt.Errorf("store todo attachments: %w", err)
	}
	var attachments []todoAttachmentSummary
	for field, headers := range form.File {
		for _, header := range headers {
			if header == nil || strings.TrimSpace(header.Filename) == "" {
				continue
			}
			summary, err := storeAttachment(ctx, store, field, header, upload)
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

func storeAttachment(ctx context.Context, store *artifact.Store, field string, header *multipart.FileHeader, upload attachmentUpload) (todoAttachmentSummary, error) {
	src, err := header.Open()
	if err != nil {
		return todoAttachmentSummary{}, fmt.Errorf("open attachment %q: %w", header.Filename, err)
	}
	defer src.Close() //nolint:errcheck

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = mime.TypeByExtension(filepath.Ext(header.Filename))
	}
	id := uuid.NewString() + attachmentExt(header.Filename, contentType)
	var expires *time.Time
	if !upload.Standalone {
		orphanUntil := time.Now().Add(attachmentOrphanTTL)
		expires = &orphanUntil
	}
	saved, err := store.Save(ctx, artifact.SaveRequest{
		Kind: artifacts.KindTodoAttachment, Ref: id, Filename: header.Filename, ContentType: contentType,
		MaxSize: maxAttachmentBytes, ExpiresAt: expires, Body: src,
	})
	if err != nil {
		return todoAttachmentSummary{}, fmt.Errorf("save attachment %q: %w", header.Filename, err)
	}
	return todoAttachmentSummary{
		Field:       field,
		Filename:    header.Filename,
		ContentType: contentType,
		Size:        saved.Size,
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

// handleTodoAttachment serves the request organization's attachment by id. The id must be a
// bare filename: any path separator or traversal segment is rejected.
func (s *Server) handleTodoAttachment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || id != path.Base(id) || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		http.Error(w, "invalid attachment id", http.StatusBadRequest)
		return
	}
	a, body, err := openTodoAttachment(r.Context(), id)
	switch status := artifactErrorStatus(err); {
	case err == nil:
	case status == http.StatusInternalServerError:
		logger.Warnf("read attachment %s: %v", id, err)
		http.Error(w, "attachment could not be read", status)
		return
	default:
		http.Error(w, "attachment not found", status)
		return
	}
	defer body.Close() //nolint:errcheck
	w.Header().Set("Cache-Control", "private, max-age=86400")
	writeArtifact(w, r, a, body)
}

func openTodoAttachment(ctx context.Context, id string) (*artifact.Artifact, io.ReadCloser, error) {
	store, err := artifact.Blobs(ctx)
	if err != nil {
		return nil, nil, err
	}
	return store.OpenRef(ctx, artifacts.KindTodoAttachment, id)
}

// attachmentUploadStatus is the status of a failed upload: the client's fault unless the
// server has no store, or the file is over the limit.
func attachmentUploadStatus(err error) int {
	switch {
	case errors.Is(err, artifact.ErrTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, artifact.ErrNoStore):
		return http.StatusInternalServerError
	}
	return http.StatusBadRequest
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
	if err := r.ParseMultipartForm(maxAttachmentBytes); err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid multipart form: %w", err))
		return
	}
	attachments, err := s.persistMultipartAttachments(r.Context(), r.MultipartForm, attachmentUpload{Standalone: true})
	if err != nil {
		writeTodoError(w, attachmentUploadStatus(err), err)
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
