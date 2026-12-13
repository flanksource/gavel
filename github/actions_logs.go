package github

import (
	"bufio"
	"context"
	"errors"
	"io"
	"regexp"
	"strings"

	"github.com/flanksource/gavel/pr/model"
)

type actionsLog struct {
	lines     []string
	linesSeen int
	tailLines int
	groups    []actionsLogGroup
	steps     []actionsStepLog
}

type actionsLogGroup struct {
	title             string
	start, end, depth int
}

type actionsStepLog struct {
	start, firstGroup int
	text              string
	headings          []model.LogHeading
}

type actionsLogScope struct {
	group  int
	action string
	echo   bool
}

type actionsLogParser struct {
	log      actionsLog
	steps    []model.Step
	scopes   []actionsLogScope
	step     int
	nextStep int
}

func (log actionsLog) attach(job *model.Job) {
	job.Logs, job.LogHeadings = log.tail(0, log.linesSeen, log.groups, 0)
	for i := range job.Steps {
		step := &job.Steps[i]
		if !model.NeedsJobLogs(step.Conclusion) {
			continue
		}
		section := log.steps[i]
		step.Logs, step.LogHeadings = section.text, section.headings
	}
}

func parseActionsLog(ctx context.Context, src io.Reader, steps []model.Step, tailLines int) (actionsLog, int64, error) {
	log := actionsLog{steps: make([]actionsStepLog, len(steps)), tailLines: tailLines}
	parser := actionsLogParser{log: log, steps: steps, step: -1}
	reader := bufio.NewReader(src)
	var size int64
	for {
		if err := ctx.Err(); err != nil {
			return actionsLog{}, size, err
		}
		line, err := reader.ReadString('\n')
		size += int64(len(line))
		if line != "" {
			parser.addLine(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return actionsLog{}, size, err
		}
	}
	for len(parser.scopes) > 0 {
		parser.closeScope()
	}
	parser.closeStep()
	return parser.log, size, ctx.Err()
}

func (p *actionsLogParser) addLine(line string) {
	display, control := prepareLogLine(line)
	switch {
	case strings.HasPrefix(control, "##[group]"):
		title := strings.TrimPrefix(control, "##[group]")
		p.openStep(title)
		p.openScope(title, "", strings.HasPrefix(title, "Run "))
	case control == "##[endgroup]":
		if len(p.scopes) > 0 && p.scopes[len(p.scopes)-1].action == "" {
			p.closeScope()
		}
	case strings.HasPrefix(control, "##[start-action "):
		p.openAction(control)
	case strings.HasPrefix(control, "##[end-action "):
		p.closeAction(control)
	default:
		if len(p.scopes) > 0 && p.scopes[len(p.scopes)-1].echo {
			return
		}
		if len(p.scopes) == 0 && control == "Post job cleanup." {
			p.closeStep()
		}
		p.log.addLine(actionsAnnotation.ReplaceAllString(display, ""))
		if len(p.scopes) == 0 && strings.HasPrefix(control, "##[error]Process completed") {
			p.closeStep()
		}
	}
}

func (p *actionsLogParser) openStep(title string) {
	if len(p.scopes) > 0 {
		return
	}
	for i := p.nextStep; i < len(p.steps); i++ {
		if p.steps[i].Name == title {
			p.closeStep()
			p.step, p.nextStep = i, i+1
			p.log.steps[i] = actionsStepLog{start: p.log.linesSeen, firstGroup: len(p.log.groups)}
			return
		}
	}
}

func (p *actionsLogParser) closeStep() {
	if p.step < 0 {
		return
	}
	step := &p.log.steps[p.step]
	p.log.groups[step.firstGroup].end = p.log.linesSeen
	if model.NeedsJobLogs(p.steps[p.step].Conclusion) {
		step.text, step.headings = p.log.tail(step.start, p.log.linesSeen, p.log.groups[step.firstGroup+1:], 1)
	}
	p.step = -1
}

func (p *actionsLogParser) openScope(title, action string, echo bool) {
	depth := len(p.scopes)
	// The runner closes a step's header group before printing its output.
	if p.step >= 0 {
		root := p.log.steps[p.step].firstGroup
		if len(p.log.groups) > root && (len(p.scopes) == 0 || p.scopes[0].group != root) {
			depth++
		}
	}
	echo = echo || (len(p.scopes) > 0 && p.scopes[len(p.scopes)-1].echo)
	p.scopes = append(p.scopes, actionsLogScope{group: len(p.log.groups), action: action, echo: echo})
	p.log.groups = append(p.log.groups, actionsLogGroup{title: title, start: p.log.linesSeen, depth: depth})
}

func (p *actionsLogParser) closeScope() {
	last := len(p.scopes) - 1
	p.log.groups[p.scopes[last].group].end = p.log.linesSeen
	p.scopes = p.scopes[:last]
}

func (p *actionsLogParser) openAction(line string) {
	fields, ok := strings.CutPrefix(strings.TrimSuffix(line, "]"), "##[start-action display=")
	if !ok {
		return
	}
	if i := strings.LastIndex(fields, ";id="); i > 0 && i+len(";id=") < len(fields) {
		p.openScope(fields[:i], fields[i+len(";id="):], false)
	}
}

func (p *actionsLogParser) closeAction(line string) {
	fields, ok := strings.CutPrefix(strings.TrimSuffix(line, "]"), "##[end-action id=")
	if !ok {
		return
	}
	id, _, _ := strings.Cut(fields, ";")
	for i := len(p.scopes) - 1; i >= 0 && id != ""; i-- {
		if p.scopes[i].action == id {
			for len(p.scopes) > i {
				p.closeScope()
			}
			return
		}
	}
}

func (log *actionsLog) addLine(line string) {
	if log.tailLines <= 0 || len(log.lines) < log.tailLines {
		log.lines = append(log.lines, line)
	} else {
		log.lines[log.linesSeen%log.tailLines] = line
	}
	log.linesSeen++
}

func (log actionsLog) tail(start, end int, groups []actionsLogGroup, depth int) (string, []model.LogHeading) {
	if log.tailLines > 0 {
		start = max(start, end-log.tailLines)
	}
	var headings []model.LogHeading
	for _, group := range groups {
		if group.end < start || (group.end == start && group.start < start) {
			continue
		}
		headings = append(headings, model.LogHeading{
			Title: group.title, Line: max(group.start, start) - start,
			EndLine: group.end - start, Depth: group.depth - depth,
		})
	}
	if start == end {
		return "", headings
	}
	count := end - start
	start %= len(log.lines)
	if start+count <= len(log.lines) {
		return strings.Join(log.lines[start:start+count], "\n"), headings
	}
	return strings.Join(log.lines[start:], "\n") + "\n" + strings.Join(log.lines[:start+count-len(log.lines)], "\n"), headings
}

var logTimestampPrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+Z\s?`)
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
var actionsAnnotation = regexp.MustCompile(`##\[(error|warning|debug|notice|command)\]`)

func stripANSI(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}

func prepareLogLine(line string) (display string, control string) {
	display = logTimestampPrefix.ReplaceAllString(line, "")
	display = ansiEscape.ReplaceAllStringFunc(display, func(sequence string) string {
		if strings.HasSuffix(sequence, "m") {
			return sequence
		}
		return ""
	})
	return display, stripANSI(display)
}
