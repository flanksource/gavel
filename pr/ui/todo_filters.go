package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
)

func todoFiltersFromRequest(r *http.Request) (todos.DiscoveryFilters, error) {
	status := types.Status(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		return todos.DiscoveryFilters{}, nil
	}
	// Filtering accepts every known status, including the run projections a
	// caller may not write.
	if !types.IsKnownStatus(status) {
		return todos.DiscoveryFilters{}, fmt.Errorf("invalid status %q", status)
	}
	return todos.DiscoveryFilters{IncludeStatuses: []types.Status{status}}, nil
}

func (s *Server) parseTodoNewPayload(r *http.Request) (todoNewPayload, []todoAttachmentSummary, error) {
	var payload todoNewPayload
	var attachments []todoAttachmentSummary
	contentType := strings.ToLower(r.Header.Get("Content-Type"))

	switch {
	case strings.HasPrefix(contentType, "multipart/form-data"):
		if err := r.ParseMultipartForm(maxAttachmentBytes); err != nil {
			return payload, nil, fmt.Errorf("invalid multipart form: %w", err)
		}
		if r.MultipartForm != nil {
			if err := applyTodoNewValues(&payload, r.MultipartForm.Value, true); err != nil {
				return payload, nil, err
			}
			stored, err := s.persistMultipartAttachments(r.Context(), r.MultipartForm, attachmentUpload{})
			if err != nil {
				return payload, nil, err
			}
			attachments = stored
		}
	case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"):
		if err := r.ParseForm(); err != nil {
			return payload, nil, fmt.Errorf("invalid form: %w", err)
		}
		if err := applyTodoNewValues(&payload, r.PostForm, true); err != nil {
			return payload, nil, err
		}
	case strings.HasPrefix(contentType, "application/json"):
		if r.ContentLength != 0 {
			if err := decodeTodoRequest(r, &payload); err != nil {
				return payload, nil, err
			}
		}
	case contentType == "":
		// Query-only create requests are valid.
	default:
		return payload, nil, fmt.Errorf("unsupported content type %q", r.Header.Get("Content-Type"))
	}

	if err := applyTodoNewValues(&payload, r.URL.Query(), false); err != nil {
		return payload, nil, err
	}
	return payload, attachments, nil
}

func (s *Server) parseTodoUpdatePayload(r *http.Request) (todoUpdatePayload, []todoAttachmentSummary, error) {
	var payload todoUpdatePayload
	var attachments []todoAttachmentSummary
	contentType := strings.ToLower(r.Header.Get("Content-Type"))

	switch {
	case strings.HasPrefix(contentType, "multipart/form-data"):
		if err := r.ParseMultipartForm(maxAttachmentBytes); err != nil {
			return payload, nil, fmt.Errorf("invalid multipart form: %w", err)
		}
		if r.MultipartForm != nil {
			if err := applyTodoUpdateValues(&payload, r.MultipartForm.Value); err != nil {
				return payload, nil, err
			}
			stored, err := s.persistMultipartAttachments(r.Context(), r.MultipartForm, attachmentUpload{})
			if err != nil {
				return payload, nil, err
			}
			attachments = stored
		}
	case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"):
		if err := r.ParseForm(); err != nil {
			return payload, nil, fmt.Errorf("invalid form: %w", err)
		}
		if err := applyTodoUpdateValues(&payload, r.PostForm); err != nil {
			return payload, nil, err
		}
	case strings.HasPrefix(contentType, "application/json"), contentType == "":
		// A body with no explicit Content-Type is treated as JSON — many clients
		// (and httptest.NewRequest) omit the header. A bodyless request decodes
		// nothing and falls through to the later "operation is required"
		// validation, so query-only PATCHes still work.
		if r.ContentLength != 0 {
			if err := decodeTodoRequest(r, &payload); err != nil {
				return payload, nil, err
			}
		}
	default:
		return payload, nil, fmt.Errorf("unsupported content type %q", r.Header.Get("Content-Type"))
	}
	if err := applyTodoUpdateValues(&payload, r.URL.Query()); err != nil {
		return payload, nil, err
	}
	return payload, attachments, nil
}

func applyTodoUpdateValues(payload *todoUpdatePayload, values map[string][]string) error {
	assignString := func(target *string, keys ...string) {
		if value, ok := firstTodoUpdateValue(values, keys...); ok {
			*target = strings.TrimSpace(value)
		}
	}
	assignPointer := func(target **string, trim bool, keys ...string) {
		if value, ok := firstTodoUpdateValue(values, keys...); ok {
			if trim {
				value = strings.TrimSpace(value)
			}
			*target = &value
		}
	}

	assignString(&payload.Dir, "dir")
	assignString(&payload.Ref, "ref")
	if value, ok := firstTodoUpdateValue(values, "status"); ok {
		payload.Status = types.Status(strings.TrimSpace(value))
	}
	if value, ok := firstTodoUpdateValue(values, "priority", "severity"); ok {
		payload.Priority = types.Priority(strings.TrimSpace(value))
	}
	assignPointer(&payload.Title, true, "title", "name")
	assignPointer(&payload.Body, false, "body", "description", "text")
	assignPointer(&payload.Parent, true, "parent")
	assignString(&payload.Comment, "comment")
	if raw, exists := firstTodoUpdateValue(values, "pr"); exists {
		pr, err := todoPRFormValue(raw)
		if err != nil {
			return err
		}
		payload.PR = pr
	}
	if raw, exists := firstTodoUpdateValue(values, "clearPR"); exists {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid clearPR: %w", err)
		}
		payload.ClearPR = value
	}
	return nil
}

func todoPRFormValue(raw string) (*types.PR, error) {
	if !strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return types.PRFromURL(raw)
	}
	var pr types.PR
	if err := json.Unmarshal([]byte(raw), &pr); err != nil {
		return nil, fmt.Errorf("invalid pr: %w", err)
	}
	if err := pr.Validate(); err != nil {
		return nil, err
	}
	return &pr, nil
}

func firstTodoUpdateValue(values map[string][]string, keys ...string) (string, bool) {
	for _, key := range keys {
		if vals, ok := values[key]; ok {
			if len(vals) == 0 {
				return "", true
			}
			return vals[0], true
		}
	}
	return "", false
}

func applyTodoNewValues(payload *todoNewPayload, values map[string][]string, overwrite bool) error {
	assignString := func(target *string, keys ...string) {
		if !overwrite && strings.TrimSpace(*target) != "" {
			return
		}
		if value := firstTodoNewValue(values, keys...); value != "" {
			*target = value
		}
	}
	assignPriority := func(target *types.Priority, keys ...string) {
		if !overwrite && *target != "" {
			return
		}
		if value := firstTodoNewValue(values, keys...); value != "" {
			*target = types.Priority(value)
		}
	}
	assignStatus := func(target *types.Status, keys ...string) {
		if !overwrite && *target != "" {
			return
		}
		if value := firstTodoNewValue(values, keys...); value != "" {
			*target = types.Status(value)
		}
	}

	assignString(&payload.Dir, "dir")
	assignString(&payload.Title, "title", "name")
	assignString(&payload.Body, "body", "description", "text")
	assignPriority(&payload.Priority, "priority", "severity")
	assignStatus(&payload.Status, "status")
	assignString(&payload.Parent, "parent")
	assignString(&payload.Visibility, "visibility")
	assignString(&payload.Step, "step")
	if raw := firstTodoNewValue(values, "spec"); raw != "" && (overwrite || payload.Spec == nil) {
		if err := json.Unmarshal([]byte(raw), &payload.Spec); err != nil {
			return fmt.Errorf("invalid spec: %w", err)
		}
	}
	if raw := firstTodoNewValue(values, "presets"); raw != "" && (overwrite || payload.Presets == nil) {
		if err := json.Unmarshal([]byte(raw), &payload.Presets); err != nil {
			return fmt.Errorf("invalid presets: %w", err)
		}
	}
	if raw := firstTodoNewValue(values, "pr"); raw != "" && (overwrite || payload.PR == nil) {
		pr, err := todoPRFormValue(raw)
		if err != nil {
			return err
		}
		payload.PR = pr
	}
	if overwrite || len(payload.Labels) == 0 {
		if labels := todoNewLabels(values, "labels", "label"); len(labels) > 0 {
			payload.Labels = labels
		}
	}
	if !overwrite && payload.AutoSave != nil {
		return nil
	}
	if raw, exists := firstTodoUpdateValue(values, "autoSave", "autosave", "auto_save"); exists {
		parsed, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("invalid autoSave %q", raw)
		}
		payload.AutoSave = &parsed
	}
	return nil
}

// todoNewLabels collects labels from every value of every key, splitting each on
// commas, so both `labels=a&labels=b` and `labels=a,b` work.
func todoNewLabels(values map[string][]string, keys ...string) []string {
	var labels []string
	for _, key := range keys {
		for _, value := range values[key] {
			for _, label := range strings.Split(value, ",") {
				if trimmed := strings.TrimSpace(label); trimmed != "" && !slices.Contains(labels, trimmed) {
					labels = append(labels, trimmed)
				}
			}
		}
	}
	return labels
}

func firstTodoNewValue(values map[string][]string, keys ...string) string {
	for _, key := range keys {
		for _, value := range values[key] {
			if trimmed := strings.TrimSpace(value); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}
