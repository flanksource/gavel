package fixtures

import (
	"fmt"
	"regexp"

	"github.com/flanksource/commons/logger"
)

var varReference = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

// ExpandVars replaces $VAR and ${VAR} references in s with values from vars.
// Everything else is left exactly as written: unknown variables, shell
// parameter expansions such as ${VAR:-default} or ${0#prefix}, and specials
// like $1 or $?. Text a shell runs is not for ExpandVars, see ShellVars.
func ExpandVars(s string, vars map[string]any) string {
	return varReference.ReplaceAllStringFunc(s, func(ref string) string {
		match := varReference.FindStringSubmatch(ref)
		key := match[1] + match[2]
		val, ok := varText(key, vars)
		if !ok {
			return ref
		}
		logger.V(6).Infof("ExpandVars: $%s → %s", key, val)
		return val
	})
}

// varText is the value $name stands for; false when vars has none. $events and
// $batch have none: what a sender wrote must not become command text.
func varText(name string, vars map[string]any) (string, bool) {
	v, ok := vars[name]
	_, text := v.(string)
	if !ok || (name == eventsRoot || name == batchRoot) && !text {
		return "", false
	}
	return fmt.Sprintf("%v", v), true
}
