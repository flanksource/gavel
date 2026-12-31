package fixtures

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// FixturePartialKind is the `kind:` of a document other fixtures include.
const FixturePartialKind = "FixturePartial"

// PartialRefPrefix marks an include that names a partial registered in code.
const PartialRefPrefix = "gavel:"

// ParseOptions are what a caller layers onto every fixture it parses.
type ParseOptions struct {
	// Includes are merged under every document, before the document's own
	// include:. Same grammar as include: — paths (relative to BaseDir) or
	// gavel:<name>.
	Includes []string `json:"includes,omitempty"`
	// BaseDir resolves relative Includes; empty is the process working directory.
	BaseDir string `json:"baseDir,omitempty"`
	// Origin names where Includes came from in errors (--include,
	// RunnerOptions.Includes); empty is ParseOptions.Includes.
	Origin string `json:"origin,omitempty"`
}

// parseOptions are the runner's caller includes, resolved against its WorkDir.
func (o RunnerOptions) parseOptions() ParseOptions {
	origin := o.IncludesOrigin
	if origin == "" {
		origin = "RunnerOptions.Includes"
	}
	return ParseOptions{Includes: o.Includes, BaseDir: o.WorkDir, Origin: origin}
}

func (o ParseOptions) origin() string {
	if o.Origin == "" {
		return "ParseOptions.Includes"
	}
	return o.Origin
}

var partials = struct {
	mu     sync.RWMutex
	byName map[string][]byte
}{byName: map[string][]byte{}}

// RegisterPartial makes a `kind: FixturePartial` YAML document includable as
// gavel:<name>; a duplicate name panics.
func RegisterPartial(name string, yaml []byte) {
	partials.mu.Lock()
	defer partials.mu.Unlock()
	if _, exists := partials.byName[name]; exists {
		panic(fmt.Sprintf("fixtures: partial %q registered twice", name))
	}
	partials.byName[name] = yaml
}

// registeredPartial returns the YAML registered under ref (with or without
// the gavel: prefix).
func registeredPartial(ref string) ([]byte, error) {
	name := strings.TrimPrefix(ref, PartialRefPrefix)
	partials.mu.RLock()
	defer partials.mu.RUnlock()
	data, ok := partials.byName[name]
	if !ok {
		names := make([]string, 0, len(partials.byName))
		for registered := range partials.byName {
			names = append(names, registered)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("no partial registered as %q; registered: %v", name, names)
	}
	return data, nil
}
