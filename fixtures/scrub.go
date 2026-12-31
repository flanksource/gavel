package fixtures

import (
	"bytes"
	"encoding/json"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// Redacted stands for a credential in everything a run reports.
const Redacted = "[REDACTED]"

// minSecretLength is the shortest value redacted: a shorter one would blank out
// ordinary text wherever it happens to occur.
const minSecretLength = 4

// secretSet is the credentials a fixture's steps were given. What a run shows
// and saves is scrubbed of them; what its steps read of each other is not.
type secretSet struct {
	mu    sync.Mutex
	known map[string]bool
	index atomic.Pointer[secretIndex]
}

// AddSecrets has every report of the fixture, from now on, show values as
// Redacted. A kind that resolves a credential of its own calls it before it
// uses the credential.
func (s *StepScope) AddSecrets(values ...string) {
	if s != nil {
		s.secrets.add(values)
	}
}

func (s *secretSet) add(values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	added := false
	for _, value := range values {
		for _, spelling := range secretSpellings(value) {
			if !s.known[spelling] {
				if s.known == nil {
					s.known = map[string]bool{}
				}
				s.known[spelling], added = true, true
			}
		}
	}
	if !added {
		return
	}
	index := &secretIndex{}
	for spelling := range s.known {
		index.byFirst[spelling[0]] = append(index.byFirst[spelling[0]], spelling)
	}
	for _, spellings := range index.byFirst {
		slices.SortFunc(spellings, func(a, b string) int { return len(b) - len(a) })
	}
	s.index.Store(index)
}

// secretSpellings are the ways a value may be written out: as it is, trimmed,
// escaped for JSON or a URL, the password of a URL, and the lines of a PEM
// block, which a log may indent.
func secretSpellings(value string) []string {
	trimmed := strings.TrimSpace(value)
	spellings := []string{value, trimmed, url.QueryEscape(trimmed), url.PathEscape(trimmed)}
	var escaped bytes.Buffer
	encoder := json.NewEncoder(&escaped)
	for _, html := range []bool{true, false} {
		escaped.Reset()
		encoder.SetEscapeHTML(html)
		if encoder.Encode(trimmed) == nil {
			spellings = append(spellings, strings.Trim(strings.TrimSpace(escaped.String()), `"`))
		}
	}
	if address, err := url.Parse(trimmed); err == nil && address.User != nil {
		if password, ok := address.User.Password(); ok {
			_, encoded, _ := strings.Cut(address.User.String(), ":")
			spellings = append(spellings, password, encoded)
		}
	}
	if strings.Contains(trimmed, "-----BEGIN ") {
		for line := range strings.Lines(trimmed) {
			if line = strings.TrimSpace(line); !strings.HasPrefix(line, "-----") {
				spellings = append(spellings, line)
			}
		}
	}
	return slices.DeleteFunc(spellings, func(spelling string) bool {
		return len(strings.TrimSpace(spelling)) < minSecretLength || slices.Contains([]string{"true", "false", "null", Redacted}, spelling)
	})
}

// secretIndex finds secrets by their first byte, longest first. A nil one
// finds none.
type secretIndex struct{ byFirst [256][]string }

// scrub is text with each secret redacted. Unless final, it stops where the
// text to come could complete one, and rest is what it held back.
func (x *secretIndex) scrub(text string, final bool) (scrubbed, rest string) {
	if x == nil {
		return text, ""
	}
	var out strings.Builder
	start, at := 0, 0
	for at < len(text) {
		matched, partial := x.match(text[at:], final)
		if partial {
			break
		}
		if matched == 0 {
			at++
			continue
		}
		out.WriteString(text[start:at])
		out.WriteString(Redacted)
		at += matched
		start = at
	}
	if start == 0 {
		return text[:at], text[at:]
	}
	out.WriteString(text[start:at])
	return out.String(), text[at:]
}

func (x *secretIndex) match(text string, final bool) (length int, partial bool) {
	for _, secret := range x.byFirst[text[0]] {
		if strings.HasPrefix(text, secret) {
			return len(secret), false
		}
		if !final && strings.HasPrefix(secret, text) {
			return 0, true
		}
	}
	return 0, false
}

func (x *secretIndex) text(text string) string {
	scrubbed, _ := x.scrub(text, true)
	return scrubbed
}

// Scrub is text without the fixture's credentials, for a kind that sends it
// somewhere other than the step's result.
func (s *StepContext) Scrub(text string) string { return s.Scope.Scrub(text) }

// Scrub is text without the fixture's credentials.
func (s *StepScope) Scrub(text string) string {
	if s == nil {
		return text
	}
	return s.secrets.index.Load().text(text)
}

// scrubbed is value without scope's credentials: value itself when it holds
// none, else a copy, since steps go on reading the original.
func scrubbed[T any](scope *StepScope, value T) T {
	if scope == nil {
		return value
	}
	index := scope.secrets.index.Load()
	if index == nil {
		return value
	}
	at := reflect.ValueOf(&value).Elem()
	if clean, changed := index.deep(at); changed {
		return clean.Interface().(T)
	}
	return value
}

// scrubResult is result without scope's credentials.
func (s *StepScope) scrubResult(result FixtureResult) FixtureResult {
	return scrubbed(s, result)
}

var (
	resultType = reflect.TypeFor[FixtureResult]()
	nodeType   = reflect.TypeFor[*FixtureNode]()
	rawType    = reflect.TypeFor[json.RawMessage]()
	numberType = reflect.TypeFor[json.Number]()
)

// deep is v with the secrets of every string in it redacted, and whether there
// were any. Only what was changed is copied. Fields that JSON leaves out are
// left as they are: they are not reported, and may lead back up the tree.
func (x *secretIndex) deep(v reflect.Value) (reflect.Value, bool) {
	switch {
	case v.Type() == resultType:
		result, changed := x.result(v.Interface().(FixtureResult))
		return reflect.ValueOf(result), changed
	case v.Type() == nodeType:
		x.node(v.Interface().(*FixtureNode))
		return v, false
	case v.Type() == rawType:
		raw, changed := x.raw(v.Bytes())
		return reflect.ValueOf(raw), changed
	case v.Type() == numberType:
		return v, false
	}
	switch v.Kind() {
	case reflect.String:
		clean := x.text(v.String())
		if clean == v.String() {
			return v, false
		}
		copied := reflect.New(v.Type()).Elem()
		copied.SetString(clean)
		return copied, true
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return v, false
		}
		clean, changed := x.deep(v.Elem())
		if !changed {
			return v, false
		}
		if v.Kind() == reflect.Interface {
			return clean, true
		}
		copied := reflect.New(v.Type().Elem())
		copied.Elem().Set(clean)
		return copied, true
	case reflect.Map:
		return x.entries(v)
	case reflect.Slice:
		return x.items(v)
	case reflect.Struct:
		return x.fields(v)
	}
	return v, false
}

func (x *secretIndex) entries(v reflect.Value) (reflect.Value, bool) {
	var copied reflect.Value
	for entries := v.MapRange(); entries.Next(); {
		clean, changed := x.deep(entries.Value())
		if !changed {
			continue
		}
		if !copied.IsValid() {
			copied = reflect.MakeMapWithSize(v.Type(), v.Len())
			for all := v.MapRange(); all.Next(); {
				copied.SetMapIndex(all.Key(), all.Value())
			}
		}
		copied.SetMapIndex(entries.Key(), clean)
	}
	if !copied.IsValid() {
		return v, false
	}
	return copied, true
}

func (x *secretIndex) items(v reflect.Value) (reflect.Value, bool) {
	if v.Type().Elem().Kind() == reflect.Uint8 {
		clean := x.text(string(v.Bytes()))
		if clean == string(v.Bytes()) {
			return v, false
		}
		copied := reflect.New(v.Type()).Elem()
		copied.SetBytes([]byte(clean))
		return copied, true
	}
	var copied reflect.Value
	for i := range v.Len() {
		clean, changed := x.deep(v.Index(i))
		if !changed {
			continue
		}
		if !copied.IsValid() {
			copied = reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			reflect.Copy(copied, v)
		}
		copied.Index(i).Set(clean)
	}
	if !copied.IsValid() {
		return v, false
	}
	return copied, true
}

func (x *secretIndex) fields(v reflect.Value) (reflect.Value, bool) {
	var copied reflect.Value
	for i := range v.NumField() {
		if field := v.Type().Field(i); !field.IsExported() || field.Tag.Get("json") == "-" {
			continue
		}
		clean, changed := x.deep(v.Field(i))
		if !changed {
			continue
		}
		if !copied.IsValid() {
			copied = reflect.New(v.Type()).Elem()
			copied.Set(v)
		}
		copied.Field(i).Set(clean)
	}
	if !copied.IsValid() {
		return v, false
	}
	return copied, true
}

// raw keeps encoded JSON valid: a secret may also be spelled by a number or by
// its syntax, which only its strings are redacted for.
func (x *secretIndex) raw(raw json.RawMessage) (json.RawMessage, bool) {
	if x.text(string(raw)) == string(raw) {
		return raw, false
	}
	var decoded any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if decoder.Decode(&decoded) != nil {
		return json.RawMessage(`"` + Redacted + `"`), true
	}
	clean, changed := x.deep(reflect.ValueOf(&decoded).Elem())
	if !changed {
		return raw, false
	}
	encoded, err := json.Marshal(clean.Interface())
	if err != nil {
		return json.RawMessage(`"` + Redacted + `"`), true
	}
	return encoded, true
}

// unscrubbedMetadata is what gavel itself wrote on a result, which names
// things and holds no output.
var unscrubbedMetadata = []string{"step", connectionsMetadata, "runsOn", "reused"}

// result redacts what a result shows of its run. Its name and the trace
// windows it refers to are how it is found again, so they stay.
func (x *secretIndex) result(result FixtureResult) (FixtureResult, bool) {
	changed := false
	for _, text := range []*string{&result.Error, &result.CELExpression, &result.CELTrace, &result.Command, &result.CWD, &result.Stdout, &result.Stderr, &result.Log} {
		if clean := x.text(*text); clean != *text {
			*text, changed = clean, true
		}
	}
	for _, field := range []any{&result.Expected, &result.Actual, &result.CELVars, &result.ResolvedSource, &result.Run} {
		at := reflect.ValueOf(field).Elem()
		if clean, dirty := x.deep(at); dirty {
			at.Set(clean)
			changed = true
		}
	}
	var metadata map[string]any
	for key, value := range result.Metadata {
		if value == nil || slices.Contains(unscrubbedMetadata, key) {
			continue
		}
		clean, dirty := x.deep(reflect.ValueOf(value))
		if !dirty {
			continue
		}
		if metadata == nil {
			metadata = make(map[string]any, len(result.Metadata))
			for name, kept := range result.Metadata {
				metadata[name] = kept
			}
		}
		metadata[key] = clean.Interface()
	}
	if metadata != nil {
		result.Metadata, changed = metadata, true
	}
	for _, child := range result.Children {
		x.node(child)
	}
	return result, changed
}

// node redacts a result's child in place: the live view knows it by identity.
func (x *secretIndex) node(node *FixtureNode) {
	if node == nil {
		return
	}
	if node.Results != nil {
		if clean, changed := x.result(*node.Results); changed {
			node.Results = &clean
		}
	}
	for _, child := range node.Children {
		x.node(child)
	}
}
