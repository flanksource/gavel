package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	dotprompt "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/gavel/verify"
)

type ProfileSelection struct {
	Requested string
	Pinned    string
	Default   string
}

type PresetSelection struct {
	Requested    []string
	RequestedSet bool
	Pinned       []string
	PinnedSet    bool
	Default      []string
}

func (h *Host) resolveProfileLayers(ctx context.Context, in LayerInput) (runtimeprofiles.ResolveResult, error) {
	assembled, err := h.profileLayers(ctx, in)
	if err != nil {
		return runtimeprofiles.ResolveResult{}, err
	}
	resolved, err := api.ResolveSpecLayers(api.ResolveSpecOptions{
		Layers: assembled.Layers, Saved: h.savedDefaults(), RequireModel: in.RequireModel, Normalize: h.normalizeSandbox,
	})
	resolved.Warnings = mergeRuntimeWarnings(resolved.Warnings, assembled.Warnings)
	if err == nil && h.hosted {
		// The presets a run picks, not the repository's configuration, give the chain, so this is no
		// ConfigurationError.
		if refused := openRouterAlone(resolved.Spec.Model, assembled.Presets); refused != nil {
			return runtimeprofiles.ResolveResult{}, refused
		}
	}
	return runtimeprofiles.ResolveResult{
		Presets: assembled.Presets, Profile: assembled.Profile, Warnings: assembled.Warnings, Resolved: resolved,
	}, runtimeConfigurationError(err)
}

func (h *Host) profileLayers(ctx context.Context, in LayerInput) (runtimeprofiles.LayerResult, error) {
	if err := api.ValidateSpecLayers(projectLayers(in)...); err != nil {
		return runtimeprofiles.LayerResult{}, &ConfigurationError{Err: err}
	}
	options := runtimeprofiles.ResolveOptions{
		RequestedPresets:    in.RuntimePresets.Requested,
		RequestedPresetsSet: in.RuntimePresets.RequestedSet,
		PinnedPresets:       in.RuntimePresets.Pinned,
		PinnedPresetsSet:    in.RuntimePresets.PinnedSet,
		DefaultPresets:      in.RuntimePresets.Default,
		RequestedProfile:    in.RuntimeProfile.Requested,
		PinnedProfile:       in.RuntimeProfile.Pinned,
		DefaultProfile:      in.RuntimeProfile.Default,
	}
	layers := Layers(in)
	if in.Step == StepVerify && (in.Config.Todos.Verify.File != "" || in.Config.Todos.Verify.Spec.Prompt.User != "") {
		source, err := in.Config.Todos.Verify.TemplateSource(h.WorkDir, library.ChecklistDefault)
		if err != nil {
			return runtimeprofiles.LayerResult{}, &ConfigurationError{Err: err}
		}
		doc, err := dotprompt.Parse(source)
		if err != nil {
			return runtimeprofiles.LayerResult{}, &ConfigurationError{Err: err}
		}
		spec := withoutPromptBody(doc.Spec)
		if spec.Prompt.Metadata == nil {
			spec.Prompt.Metadata = map[string]string{}
		}
		spec.Prompt.Metadata[library.ChecklistTemplateKey] = source
		layers = append([]api.SpecLayer{api.PromptSpecLayer("todos.verify template", spec)}, layers...)
	}
	if h.hosted && h.ModelDefault != nil {
		if err := h.onTokenDefaults(ctx, layers); err != nil {
			return runtimeprofiles.LayerResult{}, err
		}
	}
	for _, layer := range layers {
		switch layer.Scope {
		case api.SpecLayerGlobal, api.SpecLayerContext:
			options.BaseLayers = append(options.BaseLayers, layer)
		default:
			options.SurfaceLayers = append(options.SurfaceLayers, layer)
		}
	}
	assembled, err := runtimeprofiles.NewResolver(h.RuntimeCatalog).Layers(ctx, options)
	if err != nil {
		var selection *runtimeprofiles.SelectionError
		var ownedLayers *runtimeprofiles.OwnedLayersError
		if errors.As(err, &selection) && (selection.Origin != runtimeprofiles.SelectionRequested || errors.As(err, &ownedLayers) || errors.Is(err, runtimeprofiles.ErrCatalogUnavailable)) {
			err = &ConfigurationError{Err: err}
		}
		return runtimeprofiles.LayerResult{}, err
	}
	if !h.hosted {
		return assembled, nil
	}
	if err := HostedOpenRouter(assembled.Layers); err != nil {
		return runtimeprofiles.LayerResult{}, &ConfigurationError{Err: err}
	}
	return assembled, nil
}

// HostedOpenRouter rewrites an OpenRouter model selector in layers onto Captain's Claude
// transport, which a hosted run sends to OpenRouter with the organization's key. Captain selects
// the runtime before its normalization hook, including for step previews.
func HostedOpenRouter(layers []api.SpecLayer) error {
	for i := range layers {
		model := &layers[i].Spec.Model
		if !strings.Contains(model.Name, modelkeys.OpenRouterSelector) && len(model.Fallbacks) == 0 {
			continue
		}
		expanded, err := model.Expand()
		if err != nil {
			return err
		}
		if OpenRouterFallback(expanded.Fallbacks) {
			return errors.New("select OpenRouter as the step's model, not as a fallback")
		}
		if slug, ok := strings.CutPrefix(expanded.Name, modelkeys.OpenRouterSelector); ok {
			expanded.Name = modelkeys.OpenRouterModelPrefix + slug
			*model = expanded
		}
	}
	return nil
}

// openRouterAlone refuses a step whose layers together give its OpenRouter model fallbacks, as
// presets that each pass alone can, naming its presets: a run on OpenRouter calls no other model.
func openRouterAlone(model api.Model, presets *runtimeprofiles.PresetResolution) error {
	slug, ok := strings.CutPrefix(model.Name, modelkeys.OpenRouterModelPrefix)
	if !ok || len(model.Fallbacks) == 0 {
		return nil
	}
	fallbacks := make([]string, 0, len(model.Fallbacks))
	for _, fallback := range model.Fallbacks {
		fallbacks = append(fallbacks, fallback.Name)
	}
	source := "the step's runtime gives"
	if presets != nil && len(presets.Presets) > 0 {
		names := make([]string, 0, len(presets.Presets))
		for _, preset := range presets.Presets {
			names = append(names, preset.Name)
		}
		source = "presets " + strings.Join(names, ", ") + " give"
	}
	return fmt.Errorf("%s OpenRouter model %s fallbacks (%s): OpenRouter's token takes the place of Anthropic's key in Claude, so a run on it calls no other model; pick presets that add no fallbacks to it",
		source, modelkeys.OpenRouterSelector+slug, strings.Join(fallbacks, ", "))
}

// OpenRouterFallback reports whether one of fallbacks is an OpenRouter model, which a run calls
// only as its model: OpenRouter's token takes the place of Anthropic's key in Claude.
func OpenRouterFallback(fallbacks api.ModelList) bool {
	return slices.ContainsFunc(fallbacks, func(fallback api.Model) bool {
		return strings.Contains(fallback.Name, modelkeys.OpenRouterSelector)
	})
}

// onTokenDefaults names, in gavel's own prompt's layers, the model one of the organization's LLM
// tokens gives in place of the model they name, keeping the mode, as captain resolves it, and the
// effort they name: another provider's model runs in the mode gavel's prompt needs. A model any
// other layer names, the repository's or a preset's, still wins over it.
func (h *Host) onTokenDefaults(ctx context.Context, layers []api.SpecLayer) error {
	for i := range layers {
		model := &layers[i].Spec.Model
		if !isBuiltinPromptLayer(layers[i]) || model.Name == "" {
			continue
		}
		resolved, err := api.ResolveModel(*model)
		if err != nil || resolved.Provider == nil {
			return &ConfigurationError{Err: fmt.Errorf("%s names model %q, which names no provider: %w", layers[i].Name, model.Name, err)}
		}
		name, err := h.ModelDefault(ctx, resolved.Provider.Name, resolved.Mode)
		if err != nil {
			return fmt.Errorf("read the model the organization's LLM tokens give in place of %s, which gavel's own prompt names: %w", model.Name, err)
		}
		if name != "" {
			model.Name = withModel(model.Name, name, resolved.Mode)
		}
	}
	return nil
}

// withModel is element, captain's [mode:]model[:effort], naming model instead, in mode when element
// names none.
func withModel(element, model string, mode api.RuntimeMode) string {
	tokens := strings.Split(element, ":")
	switch len(tokens) {
	case 1:
		tokens = []string{string(mode), model}
	default:
		tokens[1] = model
	}
	return strings.Join(tokens, ":")
}

func (h *Host) RuntimeCatalog(ctx context.Context) (*runtimeprofiles.Catalog, error) {
	if h.Catalog != nil {
		catalog, err := h.Catalog(ctx)
		if err != nil {
			return nil, &ConfigurationError{Err: err}
		}
		return catalog, nil
	}
	options := runtimeprofiles.DefaultCatalogOptions{Cwd: h.WorkDir, Config: h.Saved}
	if provider, ok := h.Provider.(interface{ Captain() *captaindb.DB }); ok {
		options.Read = func(context.Context) (*captaindb.DB, error) {
			if db := provider.Captain(); db != nil {
				return db, nil
			}
			return nil, fmt.Errorf("lifecycle runtime catalog: provider has no Captain database")
		}
	}
	if h.hosted {
		catalog, err := hostedCatalog(h.WorkDir, h.namespace, options.Read)
		if err != nil {
			return nil, &ConfigurationError{Err: err}
		}
		return catalog, nil
	}
	catalog, err := runtimeprofiles.NewDefaultCatalog(ctx, options)
	if err != nil {
		return nil, &ConfigurationError{Err: err}
	}
	return catalog, nil
}

// hostedCatalog is a hosted repository's runtime catalog: its organization's presets and profiles
// in captain's database under namespace, read through read, the repository's own under workDir's
// .captain and captain's built-ins. Serve's own configuration and directories aren't the
// organization's, so they aren't in it.
func hostedCatalog(workDir, namespace string, read func(context.Context) (*captaindb.DB, error)) (*runtimeprofiles.Catalog, error) {
	var sources []runtimeprofiles.Source
	if read != nil {
		source, err := runtimeprofiles.NewDBSource(runtimeprofiles.DBSourceOptions{Read: read, Namespace: namespace})
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	for _, kind := range []runtimeprofiles.Kind{runtimeprofiles.KindPreset, runtimeprofiles.KindProfile} {
		dir := filepath.Join(workDir, ".captain", string(kind)+"s")
		source, err := runtimeprofiles.NewFileSource(runtimeprofiles.FileSourceOptions{Kind: kind, Dir: dir, Label: dir, Implicit: true})
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return runtimeprofiles.NewCatalog(append(sources, runtimeprofiles.NewBuiltinSource())...)
}

func (h *Host) profileSelection(step string, requested, pinned string) ProfileSelection {
	profile := strings.TrimSpace(stepPromptSpec(h.Config.Todos, step).RuntimeProfile)
	if profile == "" {
		profile = h.Config.Todos.RuntimeProfile
	}
	return ProfileSelection{Requested: requested, Pinned: pinned, Default: profile}
}

func (h *Host) presetSelection(step string, requested []string, requestedSet bool, pinned []string, pinnedSet bool) PresetSelection {
	configured := stepPromptSpec(h.Config.Todos, step)
	defaults := configured.Presets
	if !configured.PresetsSet && configured.Presets == nil {
		defaults = h.Config.Todos.Presets
	}
	return PresetSelection{
		Requested: append([]string(nil), requested...), RequestedSet: requestedSet,
		Pinned: append([]string(nil), pinned...), PinnedSet: pinnedSet,
		Default: append([]string(nil), defaults...),
	}
}

func stepPromptSpec(cfg verify.TodosConfig, step string) verify.PromptSpec {
	switch step {
	case "run":
		return cfg.Run
	case "plan":
		return cfg.Plan
	case "triage":
		return cfg.Triage
	case "triage.new":
		return cfg.TriageNew
	case StepVerify:
		return cfg.Verify
	default:
		return cfg.Steps[step]
	}
}
