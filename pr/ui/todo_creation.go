package ui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"slices"
	"time"

	"github.com/flanksource/gavel/todos"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
)

type todoCreation struct {
	provider       *todoruntime.Provider
	key, hash, dir string
}

type creationReceipt struct {
	Attachments []todoAttachmentSummary `json:"attachments,omitempty"`
	Run         *todoNewRunResponse     `json:"run,omitempty"`
}

// Hash parsed fields and file contents so multipart boundaries can change on retry.
func creationHash(payload todoNewPayload, form *multipart.Form) (string, error) {
	hash := sha256.New()
	enc := json.NewEncoder(hash)
	// An explicit empty list clears inherited presets. The JSON payload's
	// omitempty tag would otherwise make it indistinguishable from omission.
	if err := enc.Encode(struct {
		todoNewPayload
		PresetsSet bool
	}{payload, payload.Presets != nil}); err != nil {
		return "", err
	}
	if form != nil {
		for _, field := range slices.Sorted(maps.Keys(form.File)) {
			for _, header := range form.File[field] {
				file, err := header.Open()
				if err != nil {
					return "", err
				}
				digest := sha256.New()
				_, err = io.Copy(digest, file)
				closeErr := file.Close()
				if err != nil {
					return "", err
				}
				if closeErr != nil {
					return "", closeErr
				}
				if err := enc.Encode([]string{field, header.Filename, header.Header.Get("Content-Type"), fmt.Sprintf("%x", digest.Sum(nil))}); err != nil {
					return "", err
				}
			}
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func newTodoCreation(r *http.Request, provider todos.Provider, dir string, payload todoNewPayload) (todoCreation, error) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return todoCreation{}, nil
	}
	native, ok := provider.(*todoruntime.Provider)
	if !ok {
		return todoCreation{}, fmt.Errorf("TODO provider does not support idempotent creation")
	}
	hash, err := creationHash(payload, r.MultipartForm)
	if err != nil {
		return todoCreation{}, err
	}
	scoped, err := native.CreationKey(r.Context(), key)
	if err != nil {
		return todoCreation{}, err
	}
	return todoCreation{provider: native, key: scoped, hash: hash, dir: dir}, nil
}

func (c todoCreation) replay(ctx context.Context, w http.ResponseWriter, autoSave bool) bool {
	if c.key == "" {
		return false
	}
	record, err := c.provider.FindCreation(ctx, c.key)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return true
	}
	if record.ID == "" {
		return false
	}
	if record.Hash != c.hash {
		writeTodoError(w, http.StatusConflict, fmt.Errorf("TODO %s was already saved by an earlier attempt with different input; edit it instead of creating another", record.ID))
		return true
	}
	if record.Result == "" {
		writeTodoError(w, http.StatusServiceUnavailable, fmt.Errorf("TODO %s was saved but its creation result is unconfirmed. Check Gavel before retrying", record.ID))
		return true
	}
	var receipt creationReceipt
	if err := json.Unmarshal([]byte(record.Result), &receipt); err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return true
	}
	todo, err := c.provider.Get(ctx, record.ID)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return true
	}
	sum, err := todoDetail(ctx, c.provider, c.dir, todo)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return true
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todoNewResponse{Todo: sum, AutoSave: autoSave, Attachments: receipt.Attachments, Run: receipt.Run}) //nolint:errcheck
	return true
}

func (c todoCreation) complete(ctx context.Context, id string, response todoNewResponse) error {
	if c.key == "" {
		return nil
	}
	data, err := json.Marshal(creationReceipt{Attachments: response.Attachments, Run: response.Run})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return c.provider.CompleteCreation(ctx, c.key, id, data)
}
