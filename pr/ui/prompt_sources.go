package ui

import (
	captaincli "github.com/flanksource/captain/pkg/cli"
	promptlibrary "github.com/flanksource/gavel/prompts/library"
)

// gavelToolCatalogName is the catalog name prompts select the host's CLI
// tools under (`mcp: {gavel: …}`).
const gavelToolCatalogName = promptlibrary.ToolCatalogName

// SetToolCatalog installs the host's CLI tool catalog. It must be called
// before Handler: the chat session and the prompt sources read it there.
func (s *Server) SetToolCatalog(catalog ToolCatalog) {
	s.toolCatalog = catalog
}

// promptSources are what every Captain prompt operation served here resolves
// against: promptlibrary.HostSources over the host's CLI tool catalog when it
// runs one. A nil Server (a request outside any dashboard) has none.
func (s *Server) promptSources() (captaincli.PromptSources, error) {
	if s == nil || s.toolCatalog == nil {
		return promptlibrary.HostSources(nil)
	}
	return promptlibrary.HostSources(s.toolCatalog)
}
