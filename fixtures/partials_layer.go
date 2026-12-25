package fixtures

import (
	"fmt"
	"maps"

	"github.com/flanksource/commons/merge"
)

// layerSettings are the partial-able fields that merge structurally.
type layerSettings struct {
	Env      map[string]any `json:"env,omitempty"`
	Defaults *StepDefaults  `json:"defaults,omitempty"`
	RunsOn   string         `json:"runsOn,omitempty"`
	Traces   *TraceSpecs    `json:"traces,omitempty"`
}

// layer is what one partial, one caller include or the document itself
// contributes to the merged document.
type layer struct {
	layerSettings
	Connections *ConnectionSet `json:"connections,omitempty"`
	Hooks       []HookSpec     `json:"hooks,omitempty"`
}

// layerPolicy keeps an explicit pointer (`traces: []`, `timeout: 0s`) from
// being read as unset.
var layerPolicy = merge.Policy{Replace: []any{(*TraceSpecs)(nil), (*Duration)(nil), (*int)(nil)}}

func (d fixtureDocument) layer() layer {
	return layer{
		layerSettings: layerSettings{Env: d.Env, Defaults: d.Defaults, RunsOn: d.RunsOn, Traces: d.Traces},
		Connections:   d.Connections,
		Hooks:         d.Hooks,
	}
}

func (d *fixtureDocument) setLayer(l layer) {
	d.Env, d.Defaults, d.RunsOn, d.Traces = l.Env, l.Defaults, l.RunsOn, l.Traces
	d.Connections, d.Hooks = l.Connections, l.Hooks
}

// over returns l with top layered on it: maps by key, defaults field by field,
// scalars last-wins, hooks by name.
func (l layer) over(top layer) (layer, error) {
	out := layer{layerSettings: merge.Apply(l.layerSettings, top.layerSettings, layerPolicy)}
	var err error
	if out.Connections, err = mergeConnections(l.Connections, top.Connections); err != nil {
		return layer{}, err
	}
	if out.Hooks, err = mergeHooks(l.Hooks, top.Hooks); err != nil {
		return layer{}, err
	}
	return out, nil
}

func foldLayers(layers []layer) (layer, error) {
	var acc layer
	for _, top := range layers {
		var err error
		if acc, err = acc.over(top); err != nil {
			return layer{}, err
		}
	}
	return acc, nil
}

// mergeConnections merges two map-form declarations by name (an overriding
// entry brings its own runsOn); a list-form declaration is one choice, so the
// upper layer's replaces the lower's. Mixing the two forms is an error.
func mergeConnections(base, top *ConnectionSet) (*ConnectionSet, error) {
	switch {
	case base == nil:
		return top, nil
	case top == nil:
		return base, nil
	case (base.Named == nil) != (top.Named == nil):
		return nil, fmt.Errorf("connections: cannot merge the list form with the map form")
	case base.Named == nil:
		return top, nil
	}
	out := &ConnectionSet{Named: maps.Clone(base.Named), RunsOn: maps.Clone(base.RunsOn)}
	for name := range top.Named {
		delete(out.RunsOn, name)
	}
	maps.Copy(out.Named, top.Named)
	if len(top.RunsOn) > 0 && out.RunsOn == nil {
		out.RunsOn = map[string]string{}
	}
	maps.Copy(out.RunsOn, top.RunsOn)
	return out, nil
}
