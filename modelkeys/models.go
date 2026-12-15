// What a key's runs may call: the models and efforts an admin enables on it, checked against
// captain's catalog, and its default model and effort, which runs use in place of others.
package modelkeys

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/captain/pkg/api/registry"
	"github.com/google/uuid"
)

// ErrInvalidModels refuses models, efforts or defaults a key can't enable.
var ErrInvalidModels = errors.New("invalid model settings")

// EnabledModel is a model a key's runs may call, with the efforts they may ask of it; none enables
// every effort it takes.
type EnabledModel struct {
	Model   string   `json:"model"`
	Efforts []string `json:"efforts,omitempty"`
}

// EnabledModels are a key's enabled models, as org_model_keys.models keeps them.
type EnabledModels []EnabledModel

// Scan reads org_model_keys.models.
func (m *EnabledModels) Scan(value any) error {
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("read a key's enabled models from %T", value)
	}
	models := EnabledModels{}
	if err := json.Unmarshal(data, &models); err != nil {
		return fmt.Errorf("read a key's enabled models: %w", err)
	}
	*m = models
	return nil
}

// Value writes org_model_keys.models.
func (m EnabledModels) Value() (driver.Value, error) {
	if m == nil {
		m = EnabledModels{}
	}
	data, err := json.Marshal(m)
	return string(data), err
}

// ModelSettings are what a key's runs may call. Without models, they may call every model of its
// provider. DefaultModel and DefaultEffort are what they use in place of a model or effort the key
// doesn't enable, and for a step naming none; a key enabling models names a default model.
type ModelSettings struct {
	Models        EnabledModels `json:"models"`
	DefaultModel  string        `json:"defaultModel,omitempty"`
	DefaultEffort string        `json:"defaultEffort,omitempty"`
}

// validate checks settings as a provider's key's, against captain's catalog.
func (settings ModelSettings) validate(provider string) error {
	invalid := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalidModels, fmt.Sprintf(format, args...))
	}
	seen := map[string]bool{}
	for _, enabled := range settings.Models {
		if seen[enabled.Model] {
			return invalid("%s is enabled twice", enabled.Model)
		}
		seen[enabled.Model] = true
		known, err := providerModel(provider, enabled.Model)
		if err != nil {
			return err
		}
		for _, effort := range enabled.Efforts {
			if err := takesEffort(known, enabled.Model, effort); err != nil {
				return err
			}
		}
	}
	if settings.DefaultModel == "" {
		if len(settings.Models) > 0 {
			return invalid("name a default model, which runs use in place of a model the key doesn't enable")
		}
	} else if len(settings.Models) > 0 {
		i := slices.IndexFunc(settings.Models, func(enabled EnabledModel) bool { return enabled.Model == settings.DefaultModel })
		if i < 0 {
			return invalid("the default model %s isn't one the key enables", settings.DefaultModel)
		}
		if efforts := settings.Models[i].Efforts; settings.DefaultEffort != "" && len(efforts) > 0 && !slices.Contains(efforts, settings.DefaultEffort) {
			return invalid("the default effort %s isn't one the key enables for %s", settings.DefaultEffort, settings.DefaultModel)
		}
	} else if _, err := providerModel(provider, settings.DefaultModel); err != nil {
		return err
	}
	if settings.DefaultEffort != "" {
		if err := takesEffort(nil, "", settings.DefaultEffort); err != nil {
			return err
		}
	}
	return nil
}

// RunsOn is the model and effort a run asking for model at effort runs on with the key: what it
// asks when the key enables them; else, for a model the key doesn't enable, its default model; and
// for an effort the model doesn't enable there, the key's default effort when it does, or else the
// first it enables. A run asking for no effort keeps none unless the key enables only some.
func (settings ModelSettings) RunsOn(model, effort string) (string, string) {
	if len(settings.Models) == 0 {
		return model, effort
	}
	i := slices.IndexFunc(settings.Models, func(m EnabledModel) bool { return m.Model == model })
	if i < 0 {
		model = settings.DefaultModel
		i = slices.IndexFunc(settings.Models, func(m EnabledModel) bool { return m.Model == model })
	}
	enabled := settings.Models[i]
	switch {
	case effort == "" && len(enabled.Efforts) == 0, effort != "" && enabled.enables(effort):
		return model, effort
	case enabled.enables(settings.DefaultEffort):
		return model, settings.DefaultEffort
	case len(enabled.Efforts) > 0:
		return model, enabled.Efforts[0]
	}
	return model, ""
}

// enables says whether runs may ask m for effort: one of its efforts or, with none, one captain's
// catalog says it takes, or any for a model the catalog lists none for.
func (m EnabledModel) enables(effort string) bool {
	if effort == "" {
		return false
	}
	if len(m.Efforts) > 0 {
		return slices.Contains(m.Efforts, effort)
	}
	known := registry.KnownModels()
	i := slices.IndexFunc(known, func(k registry.KnownModel) bool { return k.ID == m.Model })
	return i < 0 || len(known[i].SupportedEfforts) == 0 || slices.Contains(known[i].SupportedEfforts, registry.Effort(effort))
}

// providerModel is model in captain's catalog, which must be provider's; nil for an OpenRouter
// model, whose vendors' models captain doesn't list.
func providerModel(provider, model string) (*registry.KnownModel, error) {
	if provider == "openrouter" {
		vendor, name, _ := strings.Cut(model, "/")
		if vendor == "" || name == "" || strings.Contains(name, "/") {
			return nil, fmt.Errorf("%w: an OpenRouter model is vendor/model, such as qwen/qwen3-coder, not %s", ErrInvalidModels, model)
		}
		return nil, nil
	}
	known := registry.KnownModels()
	i := slices.IndexFunc(known, func(m registry.KnownModel) bool { return m.ID == model })
	if i < 0 {
		return nil, fmt.Errorf("%w: captain knows no %s model %s", ErrInvalidModels, ProviderLabel(provider), model)
	}
	if known[i].Provider != provider {
		return nil, fmt.Errorf("%w: %s is %s %s model, not one of %s's", ErrInvalidModels, model,
			article(ProviderLabel(known[i].Provider)), ProviderLabel(known[i].Provider), ProviderLabel(provider))
	}
	return &known[i], nil
}

// takesEffort checks effort is one, and one known takes when the catalog lists its efforts.
func takesEffort(known *registry.KnownModel, model, effort string) error {
	if e := registry.Effort(effort); e == registry.EffortNone || !e.Valid() {
		efforts := make([]string, 0, len(registry.AllEfforts()))
		for _, e := range registry.AllEfforts() {
			if e != registry.EffortNone {
				efforts = append(efforts, string(e))
			}
		}
		return fmt.Errorf("%w: %s is no effort; efforts are %s", ErrInvalidModels, effort, strings.Join(efforts, ", "))
	}
	if known == nil || len(known.SupportedEfforts) == 0 || slices.Contains(known.SupportedEfforts, registry.Effort(effort)) {
		return nil
	}
	takes := make([]string, len(known.SupportedEfforts))
	for i, e := range known.SupportedEfforts {
		takes[i] = string(e)
	}
	return fmt.Errorf("%w: %s takes no %s effort; it takes %s", ErrInvalidModels, model, effort, strings.Join(takes, ", "))
}

// SetModels sets what org's key id's runs may call, returning the key.
func (s Store) SetModels(ctx context.Context, org, id uuid.UUID, settings ModelSettings) (Summary, error) {
	current, err := s.get(ctx, org, id)
	if err != nil {
		return Summary{}, err
	}
	if settings.Models == nil {
		settings.Models = EnabledModels{}
	}
	if err := settings.validate(current.Provider); err != nil {
		return Summary{}, err
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE org_model_keys SET models = ?::jsonb, default_model = ?, default_effort = ? WHERE id = ?`,
		settings.Models, settings.DefaultModel, settings.DefaultEffort, id).Error; err != nil {
		return Summary{}, fmt.Errorf("save the models organization %s's %s key %q enables: %w", org, current.Provider, current.Name, err)
	}
	return s.get(ctx, org, id)
}
