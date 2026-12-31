package http

import (
	"encoding/json"
	"fmt"

	"github.com/flanksource/commons-db/curl"
)

// optionGroups are the groups of curl's options that a step's `curl:` takes.
// curl's own retry, timeout and diagnostics are left out: a step has its own.
var optionGroups = []string{"auth", "connection", "dns", "http", "proxy", "tls", "transfer"}

const stepSchema = `{
  "type": "object", "additionalProperties": false,
  "description": "Send an HTTP request with curl. A response outside expectStatus fails the step, which keeps its outputs for retry.when.",
  "anyOf": [{"required": ["url"]}, {"required": ["connection"]}],
  "properties": {
    "url": {"type": "string", "minLength": 1, "description": "Absolute URL, or with a connection a path beneath the connection's URL (default that URL itself)."},
    "method": {"type": "string", "pattern": "^[A-Za-z]+$", "examples": ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"], "description": "Default GET, or POST with a body."},
    "headers": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Request headers. Read a token from the environment ({{.env.TOKEN}}) rather than writing it here."},
    "body": {"description": "Request body: text as it is, anything else as JSON with a JSON Content-Type."},
    "username": {"type": "string", "description": "Login for HTTP authentication."},
    "password": {"type": "string", "format": "password", "writeOnly": true, "description": "Password for username."},
    "connection": {
      "description": "An HTTP, Prometheus, OpenSearch, Loki or Jaeger connection: its URL, login, bearer token, OAuth client, headers and certificates. They are sent to its own address only.",
      "oneOf": [
        {"type": "string", "minLength": 1, "format": "connection", "title": "Connection"},
        {"type": "object", "title": "Inline spec"}
      ]
    },
    "expectStatus": {
      "description": "The status codes that pass; default any 2xx. A step with a wait is judged by wait.until instead.",
      "oneOf": [
        {"type": "integer", "minimum": 100, "maximum": 599},
        {"type": "array", "minItems": 1, "items": {"type": "integer", "minimum": 100, "maximum": 599}}
      ]
    },
    "followRedirects": {"type": "boolean", "description": "Follow redirects. Default true, and false with a connection that sends headers of its own, which curl would send on to another host."},
    "curl": {"type": "object", "additionalProperties": false, "description": "Further curl options by group, named as curl names them. A file is an absolute path, such as {{.fixture.dir}}/ca.pem.", "properties": {}}
  }
}`

var schema = mustSchema()

func mustSchema() json.RawMessage {
	raw, err := buildSchema()
	if err != nil {
		panic(fmt.Sprintf("http kind schema: %v", err))
	}
	return raw
}

func buildSchema() (json.RawMessage, error) {
	var step map[string]any
	if err := json.Unmarshal([]byte(stepSchema), &step); err != nil {
		return nil, err
	}
	request, err := curl.Schema(curl.ProtocolHTTPS)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	var transfer struct {
		Properties map[string]struct {
			Title      string                    `json:"title"`
			Properties map[string]map[string]any `json:"properties"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(encoded, &transfer); err != nil {
		return nil, err
	}
	groups := map[string]any{}
	for _, name := range optionGroups {
		group, ok := transfer.Properties[name]
		if !ok {
			return nil, fmt.Errorf("curl has no %s options", name)
		}
		fields := map[string]any{}
		for field, option := range group.Properties {
			fields[field] = trimOption(option)
		}
		groups[name] = map[string]any{"type": "object", "title": group.Title, "additionalProperties": false, "properties": fields}
	}
	step["properties"].(map[string]any)["curl"].(map[string]any)["properties"] = groups
	return json.Marshal(step)
}

// trimOption keeps what validates and names an option: curl's manual on each
// would be most of every fixture schema.
func trimOption(option map[string]any) map[string]any {
	trimmed := map[string]any{}
	for _, key := range []string{"type", "enum", "items", "minimum", "format", "writeOnly"} {
		if value, ok := option[key]; ok {
			trimmed[key] = value
		}
	}
	if title, ok := option["title"].(string); ok {
		trimmed["description"] = title
	}
	return trimmed
}
