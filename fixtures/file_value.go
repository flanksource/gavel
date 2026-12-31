package fixtures

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

func fileValue(fields orderedObject, vars map[string]any) (any, error) {
	var path string
	format := "text"
	for _, field := range fields {
		text, ok := field.Value.(string)
		if !ok || strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("$file: expected a nonempty string for %s", field.Key)
		}
		switch field.Key {
		case "$file":
			rendered, err := RenderGoTemplate(text, vars)
			if err != nil {
				return nil, fmt.Errorf("$file: %w", err)
			}
			path = rendered
		case "format":
			format = text
		default:
			return nil, fmt.Errorf("$file: unexpected key %q", field.Key)
		}
	}
	if !filepath.IsAbs(path) {
		fixture, _ := vars["fixture"].(map[string]any)
		dir, _ := fixture["dir"].(string)
		if dir == "" {
			return nil, errors.New("$file: missing fixture directory")
		}
		path = filepath.Join(dir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("$file: %w", err)
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("$file %s: invalid UTF-8", path)
	}
	if format == "text" {
		return string(data), nil
	}
	var value any
	switch format {
	case "json":
		value, err = decodeOrderedJSON(data)
		if err == nil {
			value, err = nativeConfig(value)
		}
	case "yaml":
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		err = decoder.Decode(&value)
		if err == nil && !errors.Is(decoder.Decode(new(any)), io.EOF) {
			err = errors.New("expected one YAML document")
		}
	default:
		return nil, fmt.Errorf("$file %s: expected format text, json or yaml, got %q", path, format)
	}
	if err != nil {
		return nil, fmt.Errorf("$file %s (%s): %w", path, format, err)
	}
	return value, nil
}

func nativeConfig(value any) (any, error) {
	switch v := value.(type) {
	case orderedObject:
		m := make(map[string]any, len(v))
		for _, field := range v {
			result, err := nativeConfig(field.Value)
			if err != nil {
				return nil, err
			}
			m[field.Key] = result
		}
		return m, nil
	case []any:
		for i, item := range v {
			result, err := nativeConfig(item)
			if err != nil {
				return nil, err
			}
			v[i] = result
		}
	case json.Number:
		if strings.ContainsAny(string(v), ".eE") {
			return v.Float64()
		}
		return v.Int64()
	}
	return value, nil
}
