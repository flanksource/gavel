package ui

import (
	"fmt"
	"os"
	"sync"

	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	promptlibrary "github.com/flanksource/gavel/prompts/library"
)

// gavelToolCatalogName is the catalog name prompts select the host's CLI
// tools under (`mcp: {gavel: …}`).
const gavelToolCatalogName = "gavel"

// gavelExecutable is this process's binary, resolved once: the host-layer
// default for the gavelExecutable variable prompts shell out to.
var gavelExecutable = sync.OnceValues(os.Executable)

// SetToolCatalog installs the host's CLI tool catalog. It must be called
// before Handler: the chat session and the prompt sources read it there.
func (s *Server) SetToolCatalog(catalog aichat.ToolProvider) {
	s.toolCatalog = catalog
}

// promptSources are what every Captain prompt operation served here resolves
// against: gavel's prompt library, the host layer (this binary as
// gavelExecutable, a default a request may still override), and the host's
// CLI tool catalog when it runs one.
func (s *Server) promptSources() (captaincli.PromptSources, error) {
	executable, err := gavelExecutable()
	if err != nil {
		return captaincli.PromptSources{}, fmt.Errorf("resolve the gavel executable for prompt runs: %w", err)
	}
	sources := captaincli.PromptSources{
		FS: []captaincli.PromptFS{{Label: promptlibrary.Label, FS: promptlibrary.FS}},
		Layers: []api.SpecLayer{api.HostSpecLayer(gavelToolCatalogName, api.Spec{
			Variables: map[string]any{"gavelExecutable": executable},
		})},
	}
	if s.toolCatalog != nil {
		sources.Catalogs = map[string]aichat.ToolProvider{gavelToolCatalogName: s.toolCatalog}
	}
	return sources, nil
}
