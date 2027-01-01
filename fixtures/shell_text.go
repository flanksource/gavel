package fixtures

import (
	"fmt"
	"maps"
	osExec "os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	clickyExec "github.com/flanksource/clicky/exec"
)

// noScript is the script index of a command whose arguments hold no shell code.
const noScript = -1

// interpreter matches the programs that take a script after -c.
var interpreter = regexp.MustCompile(`^(sh|bash|zsh|dash|ksh|python[0-9.]*)$`)

// VarNames are the names of the $VAR and ${VAR} references in text that vars has.
func VarNames(text string, vars map[string]any) []string {
	var names []string
	for _, match := range varReference.FindAllStringSubmatch(text, -1) {
		name := match[1] + match[2]
		if _, ok := varText(name, vars); ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// ShellVars are the values of the names in vars that text, which a shell runs,
// refers to. They belong in the shell's environment: written into text, a value
// would be parsed as code.
func ShellVars(text string, vars map[string]any) map[string]string {
	values := map[string]string{}
	for _, name := range VarNames(text, vars) {
		values[name], _ = varText(name, vars)
	}
	return values
}

// inShell reports whether clicky's exec gives command and its arguments to a
// shell, joined by spaces, because it cannot execute command itself.
func (e ExecFixtureBase) inShell(command string) bool {
	if e.Terminal == "pty" {
		return false
	}
	_, err := osExec.LookPath(command)
	return err != nil || clickyExec.ContainsShellOperators(command)
}

// scriptArg is the index of the argument that command, when it is an
// interpreter, runs as its script: the first one after its options when they include -c.
func scriptArg(command string, args []string) int {
	if !interpreter.MatchString(filepath.Base(command)) {
		return noScript
	}
	script := false
	for i := 0; i < len(args); i++ {
		option := args[i]
		switch {
		case !strings.HasPrefix(option, "-") && !strings.HasPrefix(option, "+"):
			if script {
				return i
			}
			return noScript
		case strings.HasPrefix(option, "--"):
			continue
		}
		script = script || strings.Contains(option, "c")
		if strings.HasSuffix(option, "o") {
			// -o takes the option's name.
			i++
		}
	}
	return noScript
}

// commandVars are what $VAR in a program's own arguments expands to: the
// environment it runs with, under the template variables, under the command's
// own `env:`. A value from the environment is final, so its template actions
// are escaped where the text is still to be rendered.
func (e ExecFixtureBase) commandVars(t CommandTemplate) map[string]any {
	final := func(value string) string {
		if t.Rendered {
			return value
		}
		return strings.ReplaceAll(value, "{{", `{{"{{"}}`)
	}
	vars := make(map[string]any, max(len(t.Data), len(t.Env)))
	for name, value := range t.Env {
		vars[name] = final(value)
	}
	maps.Copy(vars, t.Data)
	for name, value := range e.Env {
		if set, ok := t.Env[name]; ok {
			value = set
		}
		vars[name] = final(fmt.Sprint(value))
	}
	return vars
}
