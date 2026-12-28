package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/traces/goroutines"
)

// sectionGroupMin is how many entries of a section must share a message, with
// no output of their own, before the terminal prints the message once for all
// of them: a run its timeout cut short leaves every queued package not run
// for one reason.
const sectionGroupMin = 3

// sectionGroupNames is how many of a group's tests the terminal names.
const sectionGroupNames = 5

// sectionOutputLines bounds each entry's message (its head) and output (its
// tail) in the terminal; the JSON report keeps all of both.
const sectionOutputLines = 40

type messageGroup struct {
	Message string
	Names   []string
}

// printTestSection prints a section of the run's details, one test cell after
// another: each group of entries sharing a message (groupByMessage) once, then
// every other entry, trimmed to sectionOutputLines (trimForTerminal).
func printTestSection(title, style string, items []parsers.Test) {
	if len(items) == 0 {
		return
	}
	fmt.Println(clicky.MustFormat(clicky.Text(fmt.Sprintf("%s (%d)", title, len(items)), "bold "+style)))
	for _, cell := range splitByCell(items) {
		if name := cell[0].Cell; name != "" {
			fmt.Println(clicky.MustFormat(clicky.Text("in "+name, "text-muted")))
		}
		printSectionEntries(cell)
	}
}

// splitByCell splits tests into the runs of neighbours that share a cell.
func splitByCell(items []parsers.Test) [][]parsers.Test {
	var cells [][]parsers.Test
	start := 0
	for i := range items {
		if i+1 == len(items) || items[i+1].Cell != items[start].Cell {
			cells = append(cells, items[start:i+1])
			start = i + 1
		}
	}
	return cells
}

func printSectionEntries(items []parsers.Test) {
	var quiet, detailed []parsers.Test
	for _, t := range items {
		if onlyMessage(t) {
			quiet = append(quiet, t)
		} else {
			detailed = append(detailed, t)
		}
	}
	groups, rest := groupByMessage(quiet, sectionGroupMin)
	for _, group := range groups {
		for _, line := range group.lines(sectionGroupNames) {
			fmt.Println(line)
		}
	}
	for _, t := range append(rest, detailed...) {
		fmt.Println(clicky.MustFormat(trimForTerminal(t, sectionOutputLines).Pretty()))
	}
}

// onlyMessage reports whether a test's message is all the terminal would print
// of it: no output, structured detail or failing source line of its own.
func onlyMessage(t parsers.Test) bool {
	return t.Stdout == "" && t.Stderr == "" && t.Detail == nil && t.FailureDetail == nil && (!t.Failed || t.File == "")
}

// groupByMessage splits tests into the groups of at least min that share a
// non-empty message, in the order each message first appears, and the rest,
// in their order.
func groupByMessage(items []parsers.Test, min int) ([]messageGroup, []parsers.Test) {
	byMessage := map[string][]parsers.Test{}
	var messages []string
	for _, t := range items {
		if t.Message == "" {
			continue
		}
		if len(byMessage[t.Message]) == 0 {
			messages = append(messages, t.Message)
		}
		byMessage[t.Message] = append(byMessage[t.Message], t)
	}
	var groups []messageGroup
	for _, message := range messages {
		if tests := byMessage[message]; len(tests) >= min {
			group := messageGroup{Message: message}
			for _, t := range tests {
				group.Names = append(group.Names, t.Name)
			}
			groups = append(groups, group)
		}
	}
	var rest []parsers.Test
	for _, t := range items {
		if t.Message == "" || len(byMessage[t.Message]) < min {
			rest = append(rest, t)
		}
	}
	return groups, rest
}

// lines are the group as the terminal prints it: its count and message, then
// up to maxNames of its tests and how many more there are.
func (g messageGroup) lines(maxNames int) []string {
	names := g.Names[:min(maxNames, len(g.Names))]
	list := strings.Join(names, ", ")
	if more := len(g.Names) - len(names); more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	return []string{fmt.Sprintf("→ %d× %s", len(g.Names), headForTerminal(g.Message, sectionOutputLines)), "    " + list}
}

// trimForTerminal keeps the head of the test's message, where its reason is,
// and the tail of its stdout and stderr, where a failure or a hang shows,
// maxLines of each. A goroutine dump in the output (a test binary killed
// with SIGQUIT) is printed grouped instead (traces/goroutines), between the
// tails of what came before and after it.
func trimForTerminal(t parsers.Test, maxLines int) parsers.Test {
	t.Message = headForTerminal(t.Message, maxLines)
	t.Stdout, t.Stderr = outputForTerminal(t.Stdout, t.Package, maxLines), outputForTerminal(t.Stderr, t.Package, maxLines)
	if t.FailureDetail != nil {
		detail := *t.FailureDetail
		detail.Actual = headForTerminal(detail.Actual, maxLines)
		detail.Expected = headForTerminal(detail.Expected, maxLines)
		detail.Stack = outputForTerminal(detail.Stack, t.Package, maxLines)
		t.FailureDetail = &detail
	}
	return t
}

func headForTerminal(text string, maxLines int) string {
	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return text
	}
	return strings.Join(lines[:maxLines], "\n") + fmt.Sprintf("\n… %d more lines in the JSON report", len(lines)-maxLines)
}

// registerLine is a CPU register a killed Go binary prints after its dump.
var registerLine = regexp.MustCompile(`(?m)^[a-z][a-z0-9]*\s+0x[0-9a-f]+\n?`)

// goroutineDumpStart is a dump's first goroutine header, with the gp=, m= and
// mp= fields GOTRACEBACK=system adds.
var goroutineDumpStart = regexp.MustCompile(`(?m)^goroutine \d+ (?:gp=\S+ m=\S+ (?:mp=\S+ )?)?\[`)

func outputForTerminal(text, pkg string, maxLines int) string {
	start := goroutineDumpStart.FindStringIndex(text)
	if start == nil {
		return tailForTerminal(text, maxLines)
	}
	summary, err := goroutines.Summarize(text[start[0]:], goroutines.Options{Focus: []string{moduleOf(pkg)}})
	if err != nil {
		return tailForTerminal(text, maxLines) + fmt.Sprintf("\n(could not group its goroutine dump: %v)", err)
	}
	var out strings.Builder
	if before := tailForTerminal(text[:start[0]], maxLines); strings.TrimSpace(before) != "" {
		out.WriteString(strings.TrimRight(before, "\n") + "\n")
	}
	summary.Write(&out)
	if after := strings.TrimSpace(registerLine.ReplaceAllString(summary.Rest, "")); after != "" {
		out.WriteString(tailForTerminal(after, maxLines) + "\n")
	}
	return out.String()
}

// moduleOf is the first three elements of an import path, host/owner/repo,
// the code of a test's own module.
func moduleOf(importPath string) string {
	parts := strings.Split(importPath, "/")
	return strings.Join(parts[:min(3, len(parts))], "/")
}

func tailForTerminal(text string, maxLines int) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) <= maxLines {
		return text
	}
	return fmt.Sprintf("… %d earlier lines in the JSON report\n", len(lines)-maxLines) + strings.Join(lines[len(lines)-maxLines:], "\n")
}
