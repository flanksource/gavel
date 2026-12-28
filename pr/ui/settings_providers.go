package ui

import (
	"net/http"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
)

type providerSettings struct {
	DefaultProvider string           `json:"defaultProvider"`
	Providers       []providerChoice `json:"providers"`
}

type providerChoice struct {
	Provider string                         `json:"provider"`
	Family   string                         `json:"family"`
	Defaults captaincli.ProviderDefaultView `json:"defaults"`
	Modes    []providerMode                 `json:"modes"`
}

type providerMode struct {
	Mode         string           `json:"mode"`
	Keyless      bool             `json:"keyless"`
	Availability api.Availability `json:"availability"`
	DefaultModel string           `json:"defaultModel,omitempty"`
	Models       []providerModel  `json:"models"`
}

type providerModel struct {
	ID      string       `json:"id"`
	Efforts []api.Effort `json:"efforts,omitempty"`
}

func registerProviderSettings(mux *http.ServeMux) {
	providers := http.NewServeMux()
	captaincli.RegisterProviderConfiguration(providers)
	mux.HandleFunc("/api/captain/ai/", func(w http.ResponseWriter, r *http.Request) {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		origins := r.Header.Values("Origin")
		if len(origins) > 1 || len(origins) == 1 && !strings.EqualFold(origins[0], scheme+"://"+r.Host) {
			http.Error(w, "provider configuration requires a same-origin request", http.StatusForbidden)
			return
		}
		providers.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /api/settings/providers", handleProviderSettings)
}

func handleProviderSettings(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	who, err := todoRunWhoami()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	settings := providerSettings{DefaultProvider: who.DefaultProvider}
	disabled := who.Disabled.Set()
	models := make(map[api.Runtime][]providerModel, len(who.Adapters))
	for _, adapter := range who.Adapters {
		if adapter.Disabled {
			continue
		}
		runtime := api.Runtime{Provider: adapter.Provider, Mode: api.RuntimeMode(adapter.Mode)}
		for _, model := range adapter.ModelDetails {
			if !model.Disabled {
				models[runtime] = append(models[runtime], providerModel{ID: model.ID, Efforts: disabled.Efforts(model.SupportedEfforts)})
			}
		}
	}
	for _, family := range who.Runtimes {
		p := providerChoice{Provider: family.Provider, Family: family.Family, Defaults: who.ProviderDefaults[family.Provider]}
		for _, entry := range family.Modes {
			runtime := api.Runtime{Provider: family.Provider, Mode: api.RuntimeMode(entry.Mode)}
			p.Modes = append(p.Modes, providerMode{
				Mode: entry.Mode, Keyless: entry.Keyless, Availability: entry.Availability,
				DefaultModel: entry.DefaultModel, Models: append([]providerModel{}, models[runtime]...),
			})
		}
		settings.Providers = append(settings.Providers, p)
	}
	respondJSON(w, http.StatusOK, settings)
}

func addProviderSettingsOpenAPI(document map[string]any) error {
	schemas := document["components"].(map[string]any)["schemas"].(map[string]any)
	name, err := todoOpenAPISchema(&providerSettings{}, schemas)
	if err != nil {
		return err
	}
	paths := document["paths"].(map[string]any)
	for path, operations := range captaincli.ProviderConfigurationPaths() {
		paths[path] = operations
	}
	paths["/api/settings/providers"] = map[string]any{"get": map[string]any{
		"operationId": "providerSettings", "summary": "List provider runtimes, models and local defaults",
		"responses": map[string]any{"200": map[string]any{"description": "Provider setup choices", "content": map[string]any{
			"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/" + name}},
		}}},
	}}
	return nil
}
