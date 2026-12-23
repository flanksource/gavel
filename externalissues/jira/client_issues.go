package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// IssueFields describes the fields of an issue to create or update; unset
// fields are left out. Description is Markdown and is sent as an Atlassian
// Document Format document. Fields holds further fields by ID, each value a
// string or, when it starts with { or [, JSON. A string for a rich-text field
// in Catalog is Markdown and is sent as ADF too.
type IssueFields struct {
	Catalog     map[string]FieldDefinition
	Project     string
	Type        string
	Summary     string
	Description string
	Priority    string
	Labels      []string
	Components  []string
	Parent      string
	Fields      []string
}

// CreatedIssue is the key, ID and browse URL of a created issue.
type CreatedIssue struct {
	ID  string `json:"id,omitempty"`
	Key string `json:"key"`
	URL string `json:"url"`
}

func (c *Client) CreateIssue(ctx context.Context, options IssueFields) (CreatedIssue, error) {
	fields, err := options.CreateFields()
	if err != nil {
		return CreatedIssue{}, err
	}
	created, err := c.api.CreateIssue(ctx, fields)
	if err != nil {
		return CreatedIssue{}, err
	}
	return CreatedIssue{ID: created.ID, Key: created.Key, URL: c.browseURL(created.Key)}, nil
}

// UpdateIssue sets the given fields of the issue key and leaves the rest alone.
func (c *Client) UpdateIssue(ctx context.Context, key string, options IssueFields) (CreatedIssue, error) {
	fields, err := options.UpdateFields()
	if err != nil {
		return CreatedIssue{}, err
	}
	if err := c.api.UpdateIssue(ctx, key, fields); err != nil {
		return CreatedIssue{}, err
	}
	return CreatedIssue{Key: key, URL: c.browseURL(key)}, nil
}

func (c *Client) browseURL(key string) string {
	return strings.TrimRight(c.Site, "/") + "/browse/" + key
}

// CreateFields is the create request's fields; project, type and summary are required.
func (o IssueFields) CreateFields() (map[string]any, error) {
	for name, value := range map[string]string{"project": o.Project, "type": o.Type, "summary": o.Summary} {
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("jira issue %s is required", name)
		}
	}
	return o.fields()
}

// UpdateFields is the update request's fields; at least one is required.
func (o IssueFields) UpdateFields() (map[string]any, error) {
	fields, err := o.fields()
	if err == nil && len(fields) == 0 {
		err = fmt.Errorf("jira issue update has no fields to update")
	}
	return fields, err
}

func (o IssueFields) fields() (map[string]any, error) {
	fields := map[string]any{}
	if o.Project != "" {
		fields["project"] = map[string]string{"key": o.Project}
	}
	if o.Type != "" {
		fields["issuetype"] = map[string]string{"name": o.Type}
	}
	if o.Summary != "" {
		fields["summary"] = o.Summary
	}
	if strings.TrimSpace(o.Description) != "" {
		description, err := MarkdownToADF(o.Description)
		if err != nil {
			return nil, fmt.Errorf("description: %w", err)
		}
		fields["description"] = description
	}
	if o.Priority != "" {
		fields["priority"] = map[string]string{"name": o.Priority}
	}
	if len(o.Labels) > 0 {
		fields["labels"] = o.Labels
	}
	if len(o.Components) > 0 {
		components := make([]map[string]string, 0, len(o.Components))
		for _, name := range o.Components {
			components = append(components, map[string]string{"name": name})
		}
		fields["components"] = components
	}
	if o.Parent != "" {
		fields["parent"] = map[string]string{"key": o.Parent}
	}
	for _, assignment := range o.Fields {
		id, value, ok := strings.Cut(assignment, "=")
		if !ok || strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("--field %q must be ID=VALUE", assignment)
		}
		if _, exists := fields[id]; exists {
			return nil, fmt.Errorf("--field %s is already set by its own flag", id)
		}
		parsed, err := o.fieldValue(id, value)
		if err != nil {
			return nil, fmt.Errorf("--field %s: %w", id, err)
		}
		fields[id] = parsed
	}
	return fields, nil
}

func (o IssueFields) fieldValue(id, value string) (any, error) {
	if trimmed := strings.TrimSpace(value); strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		var parsed any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
			return nil, fmt.Errorf("invalid JSON: %w", err)
		}
		return parsed, nil
	}
	richText, err := isRichTextField(o.Catalog[id])
	if err != nil || !richText {
		return value, err
	}
	return MarkdownToADF(value)
}

func isRichTextField(field FieldDefinition) (bool, error) {
	if len(field.Schema) == 0 {
		return false, nil
	}
	var schema struct {
		Custom string `json:"custom"`
	}
	if err := json.Unmarshal(field.Schema, &schema); err != nil {
		return false, fmt.Errorf("field schema: %w", err)
	}
	return schema.Custom == "com.atlassian.jira.plugin.system.customfieldtypes:textarea", nil
}
