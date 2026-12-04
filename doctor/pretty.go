package doctor

import (
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
)

// statusMarkers are each status's marker and colour.
var statusMarkers = map[Status][2]string{
	StatusOK:      {"✓", "text-green-600"},
	StatusFixed:   {"↻", "text-blue-600"},
	StatusMissing: {"✗", "text-red-600"},
	StatusFailed:  {"✗", "text-red-600"},
}

// Pretty renders the detected frameworks and linters, then one line per
// check grouped by kind (prepare steps first under --fix), then the counts.
func (r Report) Pretty() api.Text {
	text := clicky.Text("gavel doctor ", "font-bold").Append(r.WorkDir, "text-blue-500").Append(" ("+r.Platform+")", "text-muted")
	text = text.NewLine().Append("  frameworks ", "text-muted").Append(listOrNone(r.Frameworks)).
		NewLine().Append("  linters    ", "text-muted").Append(listOrNone(r.Linters))
	for _, kind := range []Kind{KindPrepare, KindToolchain, KindLinter} {
		var lines []api.Text
		for _, c := range r.Checks {
			if c.Kind == kind {
				lines = append(lines, c.Pretty())
			}
		}
		if len(lines) == 0 {
			continue
		}
		text = text.NewLine().NewLine().Append(strings.ToUpper(string(kind))+"S", "font-bold text-purple-600")
		for _, line := range lines {
			text = text.NewLine().Add(line)
		}
	}
	return text.NewLine().NewLine().Add(r.summary())
}

// Pretty is the check's marker, name, version or detail, path, what needs it and the hint.
func (c Check) Pretty() api.Text {
	marker := statusMarkers[c.Status]
	text := clicky.Text("  "+marker[0]+" ", marker[1]).Append(fmt.Sprintf("%-16s", c.Name), "font-bold")
	if c.Version != "" {
		text = text.Append(" " + c.Version)
	}
	if c.Status != StatusOK {
		text = text.Append(" "+string(c.Status), marker[1])
	}
	if c.Detail != "" {
		text = text.Append(" — "+c.Detail, "text-muted")
	}
	if c.Path != "" && c.Kind != KindPrepare {
		text = text.Append(" "+c.Path, "text-muted")
	}
	if len(c.For) > 0 {
		text = text.Append(" (for "+strings.Join(c.For, ", ")+")", "text-muted")
	}
	if c.Hint != "" && !c.ok() {
		text = text.NewLine().Append("      → "+c.Hint, "text-yellow-600")
	}
	return text
}

func (r Report) summary() api.Text {
	counts := map[Status]int{}
	for _, c := range r.Checks {
		counts[c.Status]++
	}
	problems := counts[StatusMissing] + counts[StatusFailed]
	text := clicky.Text(fmt.Sprintf("%d ok", counts[StatusOK]), "text-green-600")
	if counts[StatusFixed] > 0 {
		text = text.Append(fmt.Sprintf(", %d fixed", counts[StatusFixed]), "text-blue-600")
	}
	if problems == 0 {
		return text.Append(", no problems")
	}
	text = text.Append(fmt.Sprintf(", %d problem(s)", problems), "text-red-600 font-bold")
	if !r.Fix {
		text = text.Append(" — rerun with --fix to provision what it can", "text-muted")
	}
	return text
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none detected"
	}
	return strings.Join(names, ", ")
}
