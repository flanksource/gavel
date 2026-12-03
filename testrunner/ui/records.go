package testui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/flanksource/commons-db/cmd/query/recordserve"
	cdbquery "github.com/flanksource/commons-db/query"

	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// RecordsMount is where the test UI serves the record stores its fixture
// steps recorded into, read-only, each at RecordsMount/<store>: the
// records/<kind> result profiles a step's detail pane pages by its stream.
const RecordsMount = "/records"

// RecordStore is one record store as the UI reaches it: where it is served,
// or why it is not.
type RecordStore struct {
	Mount       string `json:"mount,omitempty"`
	Unavailable string `json:"unavailable,omitempty"`
}

// servedRecords is one record store on the server.
type servedRecords struct {
	handler     http.Handler
	unavailable string
	close       func() error
	present     func([]records.Ref) error
	revision    uint64
}

// recordsStatusLocked is every record store a request opened, nil when none.
func (s *Server) recordsStatusLocked() map[string]RecordStore {
	if len(s.recordStores) == 0 {
		return nil
	}
	status := make(map[string]RecordStore, len(s.recordStores))
	for name, served := range s.recordStores {
		store := RecordStore{Unavailable: served.unavailable}
		if served.handler != nil {
			store.Mount = RecordsMount + "/" + name
		}
		status[name] = store
	}
	return status
}

// handleRecords serves RecordsMount/<store>/api/... from that store, opened
// on its first request from the ref a step of the shown run recorded: the
// run's own process, when it is the one recording, stays the store's writer.
func (s *Server) handleRecords(w http.ResponseWriter, r *http.Request) {
	name, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, RecordsMount+"/"), "/")
	if name == "" || (rest != "api" && !strings.HasPrefix(rest, "api/")) {
		http.Error(w, "name a record store and an API path: "+RecordsMount+"/<store>/api/...", http.StatusNotFound)
		return
	}
	served := s.recordStore(name)
	if served.handler == nil {
		http.Error(w, served.unavailable, http.StatusNotFound)
		return
	}
	http.StripPrefix(RecordsMount+"/"+name, served.handler).ServeHTTP(w, r)
}

// recordStore is the served store name, opening it first.
func (s *Server) recordStore(name string) *servedRecords {
	served, opened := s.openedRecordStore(name)
	if opened {
		s.notify() // the status now lists it
	}
	return served
}

func (s *Server) openedRecordStore(name string) (*servedRecords, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	revision := s.revision.Load()
	loaded := s.recordStores[name]
	if loaded != nil && loaded.handler != nil && loaded.revision == revision {
		return loaded, false
	}
	refs, err := recordRefsIn(s.tests)
	if err != nil {
		return &servedRecords{unavailable: err.Error()}, false
	}
	if loaded != nil && loaded.handler != nil {
		if err := loaded.present(refs); err != nil {
			return &servedRecords{unavailable: err.Error()}, false
		}
		loaded.revision = revision
		return loaded, false
	}
	served := openRecordStore(name, refs)
	served.revision = revision
	if s.recordStores == nil {
		s.recordStores = map[string]*servedRecords{}
	}
	s.recordStores[name] = served
	return served, served.handler != nil
}

func openRecordStore(name string, refs []records.Ref) *servedRecords {
	path := ""
	for _, ref := range refs {
		if ref.Store == name {
			path = ref.Path
			break
		}
	}
	if path == "" {
		return &servedRecords{unavailable: fmt.Sprintf("no step of this run recorded into a record store named %q", name)}
	}
	store, err := records.OpenServed(path)
	if err != nil {
		return &servedRecords{unavailable: err.Error()}
	}
	presented := map[string][]cdbquery.ColumnDef{}
	present := func(refs []records.Ref) error {
		latest := map[string]records.Ref{}
		for _, ref := range refs {
			if ref.Store == name && len(ref.Presentation) > 0 {
				latest[ref.Kind] = ref
			}
		}
		for kind, ref := range latest {
			if reflect.DeepEqual(presented[kind], ref.Presentation) {
				continue
			}
			if err := store.Registry.PresentKind(context.Background(), kind, ref.Presentation); err != nil {
				return fmt.Errorf("present the columns of step kind %q: %w", kind, err)
			}
			presented[kind] = ref.Presentation
		}
		return nil
	}
	if err := present(refs); err != nil {
		return &servedRecords{unavailable: errors.Join(err, store.Close()).Error()}
	}
	handler, err := recordserve.Handler(store.Registry)
	if err != nil {
		return &servedRecords{unavailable: errors.Join(err, store.Close()).Error()}
	}
	return &servedRecords{handler: handler, close: store.Close, present: present}
}

// recordRefsIn are the record refs the steps of tests carry in their outputs.
func recordRefsIn(tests []parsers.Test) ([]records.Ref, error) {
	var refs []records.Ref
	for _, test := range tests {
		ref, err := recordRefOf(test.Detail)
		if err != nil {
			return nil, fmt.Errorf("test %q: %w", test.Name, err)
		}
		if ref != nil {
			refs = append(refs, *ref)
		}
		children, err := recordRefsIn(test.Children)
		if err != nil {
			return nil, err
		}
		refs = append(refs, children...)
	}
	return refs, nil
}

// recordRefOf reads the records a step reported as outputs or as transform input.
func recordRefOf(detail any) (*records.Ref, error) {
	if detail == nil {
		return nil, nil
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return nil, fmt.Errorf("encode detail: %w", err)
	}
	var step struct {
		Outputs map[string]json.RawMessage `json:"outputs"`
		Query   struct {
			SourceRecords json.RawMessage `json:"sourceRecords"`
		} `json:"query"`
	}
	if json.Unmarshal(raw, &step) != nil {
		return nil, nil // a detail that is not an object holds no outputs
	}
	held := step.Outputs["records"]
	if len(held) == 0 || string(held) == "null" {
		held = step.Query.SourceRecords
	}
	if len(held) == 0 || string(held) == "null" {
		return nil, nil
	}
	ref, err := records.RefFrom(held)
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

// closeRecords closes every record store the server opened.
func (s *Server) closeRecords() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for name, served := range s.recordStores {
		if served.close != nil {
			errs = append(errs, served.close())
		}
		s.recordStores[name] = &servedRecords{unavailable: "this run's record store was closed"}
	}
	return errors.Join(errs...)
}
