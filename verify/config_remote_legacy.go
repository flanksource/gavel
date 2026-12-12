package verify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/commons/logger"
)

// legacySSHKeys are the shipped top-level keys of a remote.runners entry,
// before its url moved under ssh or https.
var legacySSHKeys = []string{"url", "identity", "knownHosts"}

// legacyUIHost is a shipped top-level key that no longer does anything: a
// job's live UI is relayed to a local URL, so no runner host is ever named.
const legacyUIHost = "uiHost"

// translateLegacyRunners moves each remote.runners entry's top-level url (and
// identity, knownHosts) under ssh: or https: by the url's scheme, dropping
// uiHost with a warning. It returns the rewritten JSON config and the names
// it translated, sorted; a config without legacy runners comes back unchanged.
func translateLegacyRunners(encoded []byte) ([]byte, []string, error) {
	if !bytes.Contains(encoded, []byte(`"runners"`)) {
		return encoded, nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var doc map[string]any
	if err := decoder.Decode(&doc); err != nil {
		return nil, nil, err
	}
	remote, _ := doc["remote"].(map[string]any)
	runners, _ := remote["runners"].(map[string]any)
	var names []string
	for name, value := range runners {
		runner, ok := value.(map[string]any)
		if _, legacy := runner["url"]; !ok || !legacy {
			continue
		}
		if err := translateLegacyRunner(name, runner); err != nil {
			return nil, nil, err
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return encoded, nil, nil
	}
	slices.Sort(names)
	rewritten, err := json.Marshal(doc)
	return rewritten, names, err
}

func translateLegacyRunner(name string, runner map[string]any) error {
	for _, kind := range runnerKinds {
		if _, set := runner[kind]; set {
			return fmt.Errorf("remote.runners.%s: top-level url cannot be combined with %s; move it under %s", name, kind, kind)
		}
	}
	raw, _ := runner["url"].(string)
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("remote.runners.%s: url %q: %w", name, raw, err)
	}
	if _, set := runner[legacyUIHost]; set {
		delete(runner, legacyUIHost)
		warnOnce(fmt.Sprintf("remote.runners.%s: uiHost is deprecated and ignored: the remote UI is relayed to a local URL; remove it", name))
	}
	moved := map[string]any{}
	for _, key := range legacySSHKeys {
		if value, set := runner[key]; set {
			moved[key] = value
			delete(runner, key)
		}
	}
	switch u.Scheme {
	case RunnerSSH:
		runner[RunnerSSH] = moved
	case RunnerHTTPS:
		if len(moved) > 1 {
			return fmt.Errorf("remote.runners.%s: identity and knownHosts apply to ssh urls, not %q", name, raw)
		}
		runner[RunnerHTTPS] = moved
	default:
		return fmt.Errorf("remote.runners.%s: url %q: scheme must be ssh or https", name, raw)
	}
	return nil
}

var warned sync.Map

// warnOnce logs message the first time this process sees it: a config layer
// decodes more than once per load (parse, then the disk cache).
func warnOnce(message string) {
	if _, seen := warned.LoadOrStore(message, true); !seen {
		logger.Warnf("%s", message)
	}
}

// legacyRunnersWarning is the one warning a config file with legacy runners
// logs, naming each runner and the command that rewrites it.
func legacyRunnersWarning(path string, names []string) string {
	return fmt.Sprintf("%s: remote.runners.%s: top-level url is deprecated; run gavel remote edit %s to rewrite it",
		path, strings.Join(names, ", remote.runners."), strings.Join(names, ", gavel remote edit "))
}
