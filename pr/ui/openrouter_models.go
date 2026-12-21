package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/modelkeys"
)

// Only the public catalog is shared. Each request checks the caller's key separately.
var openRouterCatalog struct {
	sync.Mutex
	models []ai.ModelInfo
	next   time.Time
}

var openRouterSlug = regexp.MustCompile(`^[a-zA-Z0-9._-]+/[a-zA-Z0-9._-]+$`)

func openRouterModels(ctx context.Context) ([]ai.ModelInfo, error) {
	c := &openRouterCatalog
	c.Lock()
	defer c.Unlock()
	if time.Now().After(c.next) {
		models, err := fetchOpenRouterModels(ctx)
		if err == nil && len(models) > 0 {
			c.models, c.next = models, time.Now().Add(7*24*time.Hour)
		} else if ctx.Err() == nil {
			// Keep the last good list during an outage, including between preview and send.
			c.next = time.Now().Add(time.Minute)
		}
	}
	if len(c.models) == 0 {
		return nil, errors.New("could not load OpenRouter models; try again in a minute")
	}
	return c.models, nil
}

func fetchOpenRouterModels(ctx context.Context) ([]ai.ModelInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openrouter.ai/api/v1/models?supported_parameters=tools", nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	var catalog struct {
		Data []struct {
			ID, Name     string
			Parameters   []string `json:"supported_parameters"`
			Architecture struct {
				Output []string `json:"output_modalities"`
			} `json:"architecture"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&catalog); err != nil {
		return nil, err
	}
	var models []ai.ModelInfo
	for _, m := range catalog.Data {
		// Hosted agents need synchronous text and tool calls. Exclude routing variants like :batch.
		if !openRouterSlug.MatchString(m.ID) || !slices.Contains(m.Parameters, "tools") || !slices.Contains(m.Architecture.Output, "text") {
			continue
		}
		name := modelkeys.OpenRouterSelector + m.ID
		models = append(models, ai.ModelInfo{ID: name, Label: m.Name, Provider: "openrouter",
			Runtime: api.Model{Name: name, Mode: api.ModeAgent}, Configured: true, Availability: api.Available()})
	}
	return models, nil
}
