package testui

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// DetailsMount is where a detail a snapshot deferred is served whole, at
// DetailsMount<id>.
const DetailsMount = "/api/tests/detail/"

// deferredValueBytes is the encoded size above which a value of a test's
// detail is left out of a snapshot that defers details. The stream resends the
// snapshot on every change, so a step's result rows cannot ride in it.
const deferredValueBytes = 64 << 10

// detailsMode is how a snapshot carries test details: whole unless the request
// asks to defer them with ?details=deferred.
type detailsMode string

const (
	detailsWhole    detailsMode = ""
	detailsDeferred detailsMode = "deferred"
)

func detailsModeOf(r *http.Request) (detailsMode, error) {
	mode := detailsMode(r.URL.Query().Get("details"))
	if mode != detailsWhole && mode != detailsDeferred {
		return "", fmt.Errorf("details %q is not a mode; use %q or leave it out", mode, detailsDeferred)
	}
	return mode, nil
}

// deferredDetail is one detail split for a snapshot: the values it keeps, and
// the whole it was split from. ref is nil when nothing was large enough.
type deferredDetail struct {
	ref   *parsers.DeferredDetail
	kept  json.RawMessage
	whole json.RawMessage
}

// detailSplitter splits the details of one snapshot, reusing the splits of the
// snapshot before it: a finished step's detail is the same bytes in every one.
type detailSplitter struct {
	previous map[*byte]deferredDetail
	splits   map[*byte]deferredDetail
}

func (d *detailSplitter) tests(tests []parsers.Test) ([]parsers.Test, error) {
	if tests == nil {
		return nil, nil
	}
	out := make([]parsers.Test, len(tests))
	for i, test := range tests {
		var err error
		if test.Detail, test.DetailDeferred, err = d.split(test.Detail); err != nil {
			return nil, fmt.Errorf("detail of %q: %w", test.Name, err)
		}
		if test.Attempts, err = d.attempts(test.Attempts); err != nil {
			return nil, fmt.Errorf("attempts of %q: %w", test.Name, err)
		}
		if test.Children, err = d.tests(test.Children); err != nil {
			return nil, err
		}
		out[i] = test
	}
	return out, nil
}

func (d *detailSplitter) attempts(attempts []parsers.TestAttempt) ([]parsers.TestAttempt, error) {
	if attempts == nil {
		return nil, nil
	}
	out := make([]parsers.TestAttempt, len(attempts))
	for i, attempt := range attempts {
		var err error
		if attempt.Detail, attempt.DetailDeferred, err = d.split(attempt.Detail); err != nil {
			return nil, err
		}
		out[i] = attempt
	}
	return out, nil
}

func (d *detailSplitter) split(detail any) (any, *parsers.DeferredDetail, error) {
	if detail == nil {
		return nil, nil, nil
	}
	raw, err := encodedDetail(detail)
	if err != nil {
		return nil, nil, err
	}
	if len(raw) <= deferredValueBytes {
		return detail, nil, nil
	}
	split, known := d.previous[&raw[0]]
	if !known || len(split.whole) != len(raw) {
		if split, err = splitDetail(raw); err != nil {
			return nil, nil, err
		}
	}
	d.splits[&raw[0]] = split
	if split.ref == nil {
		return detail, nil, nil
	}
	return split.kept, split.ref, nil
}

// encodedDetail is detail as JSON. A provider that already holds JSON returns
// its own bytes, which is what lets a split be reused.
func encodedDetail(detail any) (json.RawMessage, error) {
	if encoded, ok := detail.(json.Marshaler); ok {
		return encoded.MarshalJSON()
	}
	return json.Marshal(detail)
}

func splitDetail(raw json.RawMessage) (deferredDetail, error) {
	split := deferredDetail{whole: raw}
	var values map[string]json.RawMessage
	if json.Unmarshal(raw, &values) != nil {
		return split, nil // another provider's detail that is not an object stays whole
	}
	deferred := false
	for key, value := range values {
		if len(value) > deferredValueBytes {
			delete(values, key)
			deferred = true
		}
	}
	if !deferred {
		return split, nil
	}
	kept, err := json.Marshal(values)
	if err != nil {
		return split, err
	}
	sum := sha256.Sum256(raw)
	split.kept = kept
	split.ref = &parsers.DeferredDetail{ID: hex.EncodeToString(sum[:16]), Bytes: len(raw)}
	return split, nil
}

// deferredDetailOf is the whole detail a deferring snapshot named id.
func (s *Server) deferredDetailOf(id string) (json.RawMessage, bool) {
	s.encoding.mu.Lock()
	defer s.encoding.mu.Unlock()
	for _, split := range s.encoding.details {
		if split.ref != nil && split.ref.ID == id {
			return split.whole, true
		}
	}
	return nil, false
}

// handleDetail serves DetailsMount<id>. The id is the detail's content hash, so
// a browser may keep the response for good.
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	detail, found := s.deferredDetailOf(id)
	if !found {
		// The id may come from a snapshot this process has not encoded yet.
		if _, _, err := s.encodedSnapshot(detailsDeferred); err != nil {
			http.Error(w, "encode test snapshot: "+err.Error(), http.StatusInternalServerError)
			return
		}
		detail, found = s.deferredDetailOf(id)
	}
	if !found {
		http.Error(w, fmt.Sprintf("no test of the current snapshot has the detail %q; it changed since", id), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(detail)
}
