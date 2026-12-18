package changereport

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/repomap"
)

type hierarchySection struct {
	title        string
	level, count int
	changes      []Change
}

type hierarchyNode struct {
	children map[string]*hierarchyNode
	changes  []Change
	count    int
}

func (r Report) hierarchySections() []hierarchySection {
	root := &hierarchyNode{}
	hasHierarchy := false
	add := func(c Change) {
		node := root
		for _, part := range c.Hierarchy {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			hasHierarchy = true
			node = node.child(name)
		}
		if node == root {
			node = root.child("Other changes")
		}
		node.changes = append(node.changes, c)
	}
	for _, g := range r.Groups {
		for _, c := range g.Changes {
			add(c)
		}
	}
	for _, c := range r.Unclassified {
		add(c)
	}
	if !hasHierarchy {
		return nil
	}
	level := 2
	if r.Title != "" {
		level++
	}
	return root.sections(nil, level)
}

func (n *hierarchyNode) child(name string) *hierarchyNode {
	if n.children == nil {
		n.children = map[string]*hierarchyNode{}
	}
	if n.children[name] == nil {
		n.children[name] = &hierarchyNode{}
	}
	child := n.children[name]
	child.count++
	return child
}

func (n *hierarchyNode) sections(out []hierarchySection, level int) []hierarchySection {
	for _, name := range slices.Sorted(maps.Keys(n.children)) {
		child := n.children[name]
		title := name
		// Fold a single path until a branch or a directly affected scope.
		for len(child.changes) == 0 && len(child.children) == 1 {
			for part, next := range child.children {
				title += " › " + part
				child = next
			}
		}
		slices.SortStableFunc(child.changes, func(a, b Change) int {
			return cmp.Or(b.Severity.Value()-a.Severity.Value(), cmp.Compare(a.Symbol, b.Symbol))
		})
		out = append(out, hierarchySection{title: title, level: level, count: child.count, changes: child.changes})
		out = child.sections(out, min(level+1, 5))
	}
	return out
}

func (c Change) badges() api.Text {
	label := "Unclassified"
	if c.Category != "" {
		label = view(c.Category).Title
	}
	title := api.Text{}.Add(api.LabelBadge{Value: label, Color: "bg-blue-100", TextColor: "text-blue-900"})
	color, risk := "bg-gray-600", "Unrated"
	switch c.Severity {
	case repomap.Critical:
		color, risk = "bg-red-800", "Critical risk"
	case repomap.High:
		color, risk = "bg-orange-700", "High risk"
	case repomap.Medium:
		color, risk = "bg-yellow-700", "Medium risk"
	case repomap.Low:
		color, risk = "bg-green-700", "Low risk"
	case repomap.Info:
		risk = "Informational"
	}
	return title.Append(" ").Add(api.LabelBadge{Value: risk, Color: color, TextColor: "text-white"})
}
