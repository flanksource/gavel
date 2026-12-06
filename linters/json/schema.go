package jsonlint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	commonshttp "github.com/flanksource/commons/http"
	"github.com/flanksource/commons/logger"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// remoteSchemaURL is an http(s) URL naming a host (a name or a bracketed IP
// literal) with an optional port, and no credentials.
var remoteSchemaURL = regexp.MustCompile(`^https?://(\[[0-9A-Fa-f:.]+\]|[A-Za-z0-9._~%-]+)(:[0-9]+)?([/?#]\S*)?$`)

type validator struct {
	ctx      context.Context
	compiler *jsonschema.Compiler
	schemas  map[string]*jsonschema.Schema
}

func newValidator(loader *schemaLoader) *validator {
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(loader)
	return &validator{ctx: loader.ctx, compiler: compiler, schemas: map[string]*jsonschema.Schema{}}
}

// ResolveSchema anchors a schema path before lint invocations change working directories.
func ResolveSchema(reference, directory string) (string, error) {
	parsed, err := url.Parse(reference)
	if err != nil {
		return "", fmt.Errorf("schema %q: %w", reference, err)
	}
	if parsed.IsAbs() {
		if parsed.Scheme != "file" && parsed.Scheme != "http" && parsed.Scheme != "https" && parsed.Scheme != BuiltinScheme {
			return "", fmt.Errorf("unsupported schema URL scheme %q", parsed.Scheme)
		}
		return parsed.String(), nil
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", err
	}
	base := &url.URL{Scheme: "file", Path: filepath.ToSlash(absolute) + "/"}
	return base.ResolveReference(parsed).String(), nil
}

func (v *validator) compile(reference, directory string) (*jsonschema.Schema, error) {
	if err := v.ctx.Err(); err != nil {
		return nil, err
	}
	location, err := ResolveSchema(reference, directory)
	if err != nil {
		return nil, err
	}
	if schema, ok := v.schemas[location]; ok {
		return schema, nil
	}
	schema, err := v.compiler.Compile(location)
	if err != nil {
		var load *jsonschema.LoadURLError
		var remote *RemoteSchemaDisabledError
		if errors.As(err, &load) && errors.As(load.Err, &remote) {
			return nil, remote
		}
		var invalid *jsonschema.SchemaValidationError
		var regex *jsonschema.InvalidRegexError
		if errors.As(err, &invalid) || errors.As(err, &regex) {
			return nil, &uncompilableSchemaError{location: location, err: err}
		}
		if errors.As(err, &load) && v.ctx.Err() == nil {
			return nil, &unloadableSchemaError{location: location, err: err}
		}
		return nil, fmt.Errorf("load schema %s: %w", location, err)
	}
	v.schemas[location] = schema
	return schema, nil
}

// unloadableSchemaError is a schema, or a schema it references, that could not
// be read (missing file, HTTP failure, unparseable document). It belongs to the
// file declaring it, which lintFile reports as an error on that file instead of
// aborting the whole run.
type unloadableSchemaError struct {
	location string
	err      error
}

func (e *unloadableSchemaError) Error() string {
	return fmt.Sprintf("load schema %s: %v", e.location, e.err)
}

func (e *unloadableSchemaError) Unwrap() error { return e.err }

// uncompilableSchemaError is a schema that loaded but is itself invalid: it
// fails its own metaschema or uses a pattern Go's regexp cannot compile (e.g.
// the published Vercel schema's ECMA lookaheads). A file declaring one cannot be
// validated, which lintFile reports as a warning on that file.
type uncompilableSchemaError struct {
	location string
	err      error
}

func (e *uncompilableSchemaError) Error() string {
	return fmt.Sprintf("load schema %s: %v", e.location, e.err)
}

func (e *uncompilableSchemaError) Unwrap() error { return e.err }

// RemoteSchemaDisabledError is an HTTP(S) schema the loader was not allowed to
// fetch; Location lets the editor ask to allow exactly that schema.
type RemoteSchemaDisabledError struct{ Location string }

func (e *RemoteSchemaDisabledError) Error() string {
	return fmt.Sprintf("remote schema %s was not fetched, so this file is not validated; enable --remote-schemas or lint.linters.json.options.remote-schemas: true", e.Location)
}

func remoteSchema(reference string) bool {
	parsed, err := url.Parse(reference)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

type schemaLoader struct {
	ctx           context.Context
	remoteSchemas bool
	// allowed lists remote schema URLs fetched even when remoteSchemas is off.
	allowed []string
	// seen holds the locations already logged, so each is logged once per run.
	seen map[string]bool
}

func (l *schemaLoader) Load(location string) (any, error) {
	if err := l.ctx.Err(); err != nil {
		return nil, err
	}
	parsed, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	remote := parsed.Scheme == "http" || parsed.Scheme == "https"
	if !l.seen[location] && (!remote || l.remoteSchemas || slices.Contains(l.allowed, location)) {
		if l.seen == nil {
			l.seen = map[string]bool{}
		}
		l.seen[location] = true
		if remote {
			logger.Infof("json: fetching remote schema %s", location)
		} else {
			logger.Debugf("json: loading schema %s", location)
		}
	}
	if parsed.Scheme == "file" {
		path, err := (jsonschema.FileLoader{}).ToFile(location)
		if err != nil {
			return nil, err
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return decodeSchema(file, path, "")
	}
	if parsed.Scheme == BuiltinScheme {
		return loadBuiltin(location)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported schema URL scheme %q", parsed.Scheme)
	}
	if !remoteSchemaURL.MatchString(location) {
		return nil, fmt.Errorf("remote schema URL %q must name a host and carry no credentials", location)
	}
	if !l.remoteSchemas && !slices.Contains(l.allowed, location) {
		return nil, &RemoteSchemaDisabledError{Location: location}
	}
	checked, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	// Non-public destinations are refused at dial time by the defensive transport below.
	request, err := http.NewRequestWithContext(l.ctx, http.MethodGet, checked.String(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{
		Transport: commonshttp.Defensive(commonshttp.DefensiveOptions{Public: true, Redirect: true})(http.DefaultTransport),
		Timeout:   2 * time.Minute,
	}
	defer client.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("schema %s: HTTP %s", location, response.Status)
	}
	return decodeSchema(response.Body, parsed.Path, response.Header.Get("Content-Type"))
}

func decodeSchema(reader io.Reader, path, contentType string) (any, error) {
	extension := strings.ToLower(filepath.Ext(path))
	yamlEncoded := extension == ".yaml" || extension == ".yml"
	if !yamlEncoded && contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil {
			return nil, fmt.Errorf("schema content type %q: %w", contentType, err)
		}
		switch mediaType {
		case "application/yaml", "application/x-yaml", "text/yaml", "text/x-yaml":
			yamlEncoded = true
		}
	}
	if !yamlEncoded {
		return jsonschema.UnmarshalJSON(reader)
	}
	decoder := yaml.NewDecoder(reader)
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("schema must contain exactly one YAML document")
	}
	return yamlValue(&document, map[*yaml.Node]bool{})
}

func schemaDeclaration(value any) (string, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return "", nil
	}
	declared, ok := object["$schema"]
	if !ok {
		return "", nil
	}
	reference, ok := declared.(string)
	if !ok || strings.TrimSpace(reference) == "" {
		return "", fmt.Errorf("$schema must be a nonempty path or URL")
	}
	return reference, nil
}

func yamlSchema(node *yaml.Node) (string, error) {
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return "", nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Value != "$schema" {
			continue
		}
		var value any
		if err := node.Content[i+1].Decode(&value); err != nil {
			return "", err
		}
		return schemaDeclaration(map[string]any{"$schema": value})
	}
	return "", nil
}
