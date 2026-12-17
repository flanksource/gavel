package library

import (
	"fmt"
	"os"
	"sync"

	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
)

// ToolCatalogName is the catalog name prompts select the host's CLI tools
// under (`mcp: {gavel: …}`), and the name of the host layer.
const ToolCatalogName = "gavel"

// gavelExecutable is this process's binary, resolved once: the host-layer
// default for the gavelExecutable variable prompts shell out to.
var gavelExecutable = sync.OnceValues(os.Executable)

// HostSources are what every prompt run a gavel process starts resolves
// against — the dashboard's prompt operations and the comment agents alike:
// gavel's prompt library, the host layer (this binary as gavelExecutable, a
// default a request may still override), and the host's CLI tool catalog when
// it runs one (nil: none).
func HostSources(catalog aichat.ToolProvider) (captaincli.PromptSources, error) {
	executable, err := gavelExecutable()
	if err != nil {
		return captaincli.PromptSources{}, fmt.Errorf("resolve the gavel executable for prompt runs: %w", err)
	}
	sources := captaincli.PromptSources{
		FS: []captaincli.PromptFS{{Label: Label, FS: FS}},
		Layers: []api.SpecLayer{api.HostSpecLayer(ToolCatalogName, api.Spec{
			Variables: map[string]any{"gavelExecutable": executable},
		})},
	}
	if catalog != nil {
		sources.Catalogs = map[string]aichat.ToolProvider{ToolCatalogName: catalog}
	}
	return sources, nil
}
