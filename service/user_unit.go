package service

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"text/template"
)

type unitData struct {
	Description      string
	ExecStart        string
	WorkingDirectory string
	Environment      []string
}

const userUnitTemplate = `[Unit]
Description={{.Description}}
After=default.target

[Service]
Type=simple
WorkingDirectory={{.WorkingDirectory}}
{{- range .Environment}}
Environment={{.}}
{{- end}}
ExecStart={{.ExecStart}}
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=default.target
`

func renderUserUnit(spec Spec, inv invocation) (string, error) {
	t, err := template.New("unit").Parse(userUnitTemplate)
	if err != nil {
		return "", fmt.Errorf("parse unit template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, unitData{
		Description:      spec.Description,
		ExecStart:        renderSystemdCommand(userShellInvocation(spec, inv)),
		WorkingDirectory: escapeSystemdSpecifiers(inv.Home),
		Environment:      SystemdEnvironment(spec.Env),
	}); err != nil {
		return "", fmt.Errorf("render unit template: %w", err)
	}
	return buf.String(), nil
}

func renderSystemdCommand(arguments []string) string {
	quoted := make([]string, len(arguments))
	for i, argument := range arguments {
		quoted[i] = quoteSystemdArgument(argument)
	}
	return strings.Join(quoted, " ")
}

func quoteSystemdArgument(argument string) string {
	return strconv.Quote(escapeSystemdSpecifiers(strings.ReplaceAll(argument, "$", "$$")))
}

// escapeSystemdSpecifiers escapes % for path settings such as WorkingDirectory=,
// which take the rest of the line verbatim: quotes there are not stripped and
// fail the unit with "path is not absolute".
func escapeSystemdSpecifiers(value string) string {
	return strings.ReplaceAll(value, "%", "%%")
}

// SystemdEnvironment renders env as sorted, quoted values for Environment= lines.
// Environment= expands %-specifiers but not $, so only % is escaped.
func SystemdEnvironment(env map[string]string) []string {
	assignments := make([]string, 0, len(env))
	for _, name := range slices.Sorted(maps.Keys(env)) {
		assignments = append(assignments, strconv.Quote(escapeSystemdSpecifiers(name+"="+env[name])))
	}
	return assignments
}
