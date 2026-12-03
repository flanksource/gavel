package yamldiag

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/third_party/jsonschema"
	"github.com/flanksource/gavel/third_party/jsonschema/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"gopkg.in/yaml.v3"
)

// Violations resolves schema leaves against the authored document, not decoded JSON. A refused property name is its
// own leaf, at the refused key: its causes judge the name as a string, located at the name, not in the document.
func Violations(path string, data []byte, node *yaml.Node, offset int, invalid *jsonschema.ValidationError) []models.Violation {
	var out []models.Violation
	refused, isName := invalid.ErrorKind.(*kind.PropertyNames)
	if len(invalid.Causes) > 0 && !isName {
		for _, cause := range invalid.Causes {
			out = append(out, Violations(path, data, node, offset, cause)...)
		}
		return out
	}
	locations := [][]string{invalid.InstanceLocation}
	extra, isExtra := invalid.ErrorKind.(*kind.AdditionalProperties)
	if isExtra {
		locations = nil
		for _, property := range slices.Sorted(slices.Values(extra.Properties)) {
			locations = append(locations, append(slices.Clone(invalid.InstanceLocation), property))
		}
	}
	if isName {
		locations = [][]string{append(slices.Clone(invalid.InstanceLocation), refused.Property)}
	}
	printer := message.NewPrinter(language.English)
	for _, location := range locations {
		source := SourceNode(node, location, isExtra || isName)
		line, column := max(1, source.Line)+offset, max(1, source.Column)
		pointer := ""
		for _, part := range location {
			pointer += "/" + strings.ReplaceAll(strings.ReplaceAll(part, "~", "~0"), "/", "~1")
		}
		text := invalid.ErrorKind.LocalizedString(printer)
		if isName {
			text = fmt.Sprintf("%s: %s", text, strings.Join(leafMessages(invalid.Causes, printer), "; "))
		}
		if pointer != "" {
			text = fmt.Sprintf("%s: %s", pointer, text)
		}
		v := models.NewViolationBuilder().WithFile(path).WithLocation(line, column).WithSource("json").WithRuleFromLinter("json", "schema").WithMessage(text).Build()
		v.Severity = models.SeverityError
		v.Path = pointer
		// data is the fragment the node was parsed from; offset places it in the file.
		v.Excerpt = models.NewSourceExcerpt(data, line-offset, column)
		v.Excerpt.StartLine += offset
		v.Excerpt.Line += offset
		out = append(out, v)
	}
	return out
}

func leafMessages(causes []*jsonschema.ValidationError, printer *message.Printer) []string {
	var out []string
	for _, cause := range causes {
		if len(cause.Causes) > 0 {
			out = append(out, leafMessages(cause.Causes, printer)...)
		} else {
			out = append(out, cause.ErrorKind.LocalizedString(printer))
		}
	}
	return out
}

func SourceNode(node *yaml.Node, location []string, key bool) *yaml.Node {
	for node.Kind == yaml.DocumentNode || node.Kind == yaml.AliasNode {
		if node.Kind == yaml.AliasNode {
			node = node.Alias
		} else if len(node.Content) > 0 {
			node = node.Content[0]
		} else {
			return node
		}
	}
	if len(location) == 0 {
		return node
	}
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			if node.Content[i].Value == location[0] {
				if key && len(location) == 1 {
					return node.Content[i]
				}
				return SourceNode(node.Content[i+1], location[1:], key)
			}
		}
	case yaml.SequenceNode:
		index, err := strconv.Atoi(location[0])
		if err == nil && index >= 0 && index < len(node.Content) {
			return SourceNode(node.Content[index], location[1:], key)
		}
	}
	return node
}
