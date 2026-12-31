package fixtures

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// DocumentSpec is what a YAML fixture document declares about itself as a
// node of its file's DAG. A file in which any document declares one of these
// runs as a DAG (Runner): every document gets a scope of its own, documents run
// concurrently once the documents they need are done, and `needs.<id>` exposes
// each needed document's result and outputs. A file declaring none keeps
// running its documents in order, sharing one scope.
type DocumentSpec struct {
	// ID names the document for needs: and the needs root.
	ID string `yaml:"id,omitempty" json:"id,omitempty"`
	// Needs are the ids of the documents that must finish before this one.
	// The document is skipped when any of them did not succeed, unless its
	// if: is status-aware (always(), failure()).
	Needs []string `yaml:"needs,omitempty" json:"needs,omitempty"`
	// If gates the whole document, like a step's if:, over the needs root.
	If string `yaml:"if,omitempty" json:"if,omitempty"`
	// Outputs are rendered once the document ends (Go templates over its
	// steps, or a `${{ }}` expression) and read by dependents as
	// needs.<id>.outputs.<name>.
	Outputs map[string]string `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	// Group schedules documents together: a matrix's cells.
	Group *DocumentGroup `yaml:"group,omitempty" json:"group,omitempty"`
}

// DocumentGroup is a set of documents scheduled together.
type DocumentGroup struct {
	Name string `yaml:"name" json:"name"`
	// FailFast cancels the group's other documents once one fails: their
	// steps not yet started are skipped, but for status-aware ones.
	FailFast bool `yaml:"failFast,omitempty" json:"failFast,omitempty"`
	// MaxParallel is how many of the group's documents run at once; 0 is no
	// limit. Documents start in file order.
	MaxParallel int `yaml:"maxParallel,omitempty" json:"maxParallel,omitempty"`
}

func (d DocumentSpec) declared() bool {
	return d.ID != "" || len(d.Needs) > 0 || d.If != "" || len(d.Outputs) > 0 || d.Group != nil
}

func (d DocumentSpec) label(index int) string {
	if d.ID != "" {
		return fmt.Sprintf("%q", d.ID)
	}
	return fmt.Sprintf("%d", index+1)
}

// validateDocuments refuses a DAG no runner can schedule: duplicate ids,
// needs naming no document or needing in a cycle, group members needing each
// other, and one group declared two ways.
func validateDocuments(docs []fixtureDocument) error {
	ids := map[string]int{}
	groups := map[string]fixtureDocument{}
	for i, doc := range docs {
		if doc.ID != "" {
			if _, dup := ids[doc.ID]; dup {
				return fmt.Errorf("two documents declare id %q", doc.ID)
			}
			ids[doc.ID] = i
		}
		if len(doc.Needs) > 0 && doc.ID == "" {
			return fmt.Errorf("document %d declares needs: but no id", i+1)
		}
		if err := validateDocumentGroup(doc, i, groups); err != nil {
			return err
		}
	}
	for _, doc := range docs {
		for _, need := range doc.Needs {
			j, ok := ids[need]
			if !ok {
				return fmt.Errorf("document %q needs %q, which no document of the file declares", doc.ID, need)
			}
			if doc.Group != nil && docs[j].Group != nil && docs[j].Group.Name == doc.Group.Name {
				return fmt.Errorf("document %q needs %q of its own group %q; a group's documents are scheduled side by side", doc.ID, need, doc.Group.Name)
			}
		}
	}
	specs := make([]DocumentSpec, len(docs))
	for i, doc := range docs {
		specs[i] = doc.DocumentSpec
	}
	_, err := documentOrder(specs)
	return err
}

func validateDocumentGroup(doc fixtureDocument, index int, groups map[string]fixtureDocument) error {
	if doc.Group == nil {
		return nil
	}
	switch {
	case doc.Group.Name == "":
		return fmt.Errorf("document %s declares a group with no name", doc.label(index))
	case doc.Group.MaxParallel < 0:
		return fmt.Errorf("group %q: maxParallel %d is negative", doc.Group.Name, doc.Group.MaxParallel)
	}
	first, seen := groups[doc.Group.Name]
	if !seen {
		groups[doc.Group.Name] = doc
		return nil
	}
	if *first.Group != *doc.Group {
		return fmt.Errorf("group %q is declared with different failFast/maxParallel by documents %q and %q", doc.Group.Name, first.ID, doc.ID)
	}
	return nil
}

// documentDeps is, per document, the documents it waits for: its needs, and
// the member of its group maxParallel starts it after.
func documentDeps(specs []DocumentSpec) [][]int {
	ids := map[string]int{}
	members := map[string][]int{}
	for i, spec := range specs {
		if spec.ID != "" {
			ids[spec.ID] = i
		}
		if spec.Group != nil {
			members[spec.Group.Name] = append(members[spec.Group.Name], i)
		}
	}
	deps := make([][]int, len(specs))
	for i, spec := range specs {
		for _, need := range spec.Needs {
			deps[i] = append(deps[i], ids[need])
		}
	}
	for _, group := range members {
		limit := specs[group[0]].Group.MaxParallel
		for at := limit; limit > 0 && at < len(group); at++ {
			deps[group[at]] = append(deps[group[at]], group[at-limit])
		}
	}
	return deps
}

// documentOrder is an order every document comes after those it waits for
// in, file order otherwise; an error names the first cycle.
func documentOrder(specs []DocumentSpec) ([]int, error) {
	const (
		visiting = iota + 1
		done
	)
	deps := documentDeps(specs)
	state := make([]int, len(specs))
	var order []int
	var path []string
	var visit func(i int) error
	visit = func(i int) error {
		label := firstNonEmpty(specs[i].ID, fmt.Sprintf("document %d", i+1))
		switch state[i] {
		case visiting:
			start := slices.Index(path, label)
			return fmt.Errorf("documents need each other in a cycle: %s", strings.Join(append(path[start:], label), " → "))
		case done:
			return nil
		}
		state[i] = visiting
		path = append(path, label)
		for _, dep := range deps[i] {
			if err := visit(dep); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		state[i] = done
		order = append(order, i)
		return nil
	}
	for i := range specs {
		if err := visit(i); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// errDocumentDAG is RunNodes refusing a tree whose documents form a DAG: it
// runs every node in one scope, in tree order, and would silently drop needs,
// document gates, outputs and groups.
var errDocumentDAG = errors.New("declares a document DAG (id/needs/if/outputs/group), which only `gavel fixtures <file>` schedules")

// hasDocumentDAG reports whether any node of the trees belongs to a document
// that declares a DocumentSpec.
func hasDocumentDAG(nodes []*FixtureNode) bool {
	found := false
	for _, node := range nodes {
		if node == nil {
			continue
		}
		node.Walk(func(n *FixtureNode) {
			found = found || (n.Test != nil && n.Test.Document != nil)
		})
	}
	return found
}
