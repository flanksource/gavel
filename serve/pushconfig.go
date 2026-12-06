package serve

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"text/template"

	"github.com/flanksource/gavel/remote"
	"github.com/ghodss/yaml"
)

// PushConfig is a push server's own commands (`gavel ssh serve --push-config`).
// They replace the pushed repository's .gavel.yaml ssh section, so a push
// runs only what the server's operator allows:
//
//	kinds:
//	  deploy: oipa-cli deploy {{.Dir}} --context "$GAVEL_PUSH_ENVIRONMENT"
//	  test: oipa-cli test --deploy-tree {{.Dir}} {{.Paths}}
type PushConfig struct {
	// Kinds maps each kind a push may name with gavel.kind to its shell command
	// template, rendered over PushTemplateData. A push must name one.
	Kinds map[string]string `json:"kinds"`
}

var pushKindPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// LoadPushConfig reads and checks a push config: at least one kind, each a
// lowercase name with a template that parses.
func LoadPushConfig(path string) (*PushConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("push config: %w", err)
	}
	var config PushConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("push config %s: %w", path, err)
	}
	if len(config.Kinds) == 0 {
		return nil, fmt.Errorf("push config %s defines no kinds", path)
	}
	for kind, text := range config.Kinds {
		if !pushKindPattern.MatchString(kind) {
			return nil, fmt.Errorf("push config %s: kind %q must be lowercase letters, digits and '-'", path, kind)
		}
		if _, err := template.New(kind).Option("missingkey=error").Parse(text); err != nil {
			return nil, fmt.Errorf("push config %s: kind %s: %w", path, kind, err)
		}
	}
	return &config, nil
}

// pushKinds are the kinds a push may name: the push config's, which have no
// default, else gavel's built-in test and lint.
func (c *PushConfig) pushKinds() remote.PushKinds {
	if c == nil {
		return remote.BuiltinPushKinds
	}
	return remote.PushKinds{Known: slices.Sorted(maps.Keys(c.Kinds))}
}
