package verify

import (
	"encoding/json"
	"fmt"
	"maps"
)

// TargetFormChoice is one option of a form enum.
type TargetFormChoice struct {
	Value, Label string
}

// TargetFormOptions tunes TargetFormSchema.
type TargetFormOptions struct {
	// AskName adds a required name field.
	AskName bool
	// Runtimes describe each runtime option, e.g. whether it was found.
	Runtimes map[string]string
	// Clusters are the kubeconfig contexts and connection:// refs offered for
	// a kubernetes target; none leaves the field free text.
	Clusters []TargetFormChoice
}

// TargetFormSchema is the JSON schema of a TargetForm, its fields described by
// the remote.targets config schema. The runtime decides which fields show:
// network and volumes for docker and podman, cluster and namespace for
// kubernetes.
func TargetFormSchema(opts TargetFormOptions) json.RawMessage {
	props := map[string]any{
		"runtime":     targetRuntimeProp(opts.Runtimes),
		"image":       titled("Image", targetSchemaProp("docker", "image")),
		"workdir":     titled("Work dir", targetSchemaProp("workdir")),
		"syncMode":    titled("Sync mode", targetSchemaProp("sync", "mode")),
		"syncDown":    titled("Pull back after each step (paths or doublestar globs)", targetSchemaProp("sync", "down")),
		"syncExclude": titled("Sync excludes", targetSchemaProp("sync", "exclude")),
		"envForward":  titled("Forward environment", targetSchemaProp("env", "forward")),
		"envSet":      titled("Set environment", targetSchemaProp("env", "set")),
	}
	required := []any{"runtime", "image"}
	if opts.AskName {
		props["name"] = map[string]any{"type": "string", "title": "Name", "pattern": targetNamePattern.String(),
			"description": "Target name: lowercase letters, digits and '-'; steps select it with runsOn."}
		required = append([]any{"name"}, required...)
	}
	docker := map[string]any{
		"network": titled("Network", targetSchemaProp("docker", "network")),
		"volumes": titled("Volumes", targetSchemaProp("docker", "volumes")),
	}
	kubernetes := map[string]any{
		"cluster":   targetClusterProp(opts.Clusters),
		"namespace": titled("Namespace", targetSchemaProp("kubernetes", "namespace")),
	}
	schema := map[string]any{
		"type": "object", "title": "Remote target", "properties": props, "required": required,
		"x-order": []string{"name", "runtime", "image", "network", "volumes", "cluster", "namespace",
			"workdir", "syncMode", "syncDown", "syncExclude", "envForward", "envSet"},
		"allOf": []any{
			runtimeBranch(map[string]any{"enum": []any{RuntimeDocker, RuntimePodman}}, docker),
			runtimeBranch(map[string]any{"const": RuntimeKubernetes}, kubernetes),
		},
	}
	data, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("marshal the target form schema: %v", err))
	}
	return data
}

func runtimeBranch(predicate, props map[string]any) map[string]any {
	return map[string]any{
		"if":   map[string]any{"properties": map[string]any{"runtime": predicate}, "required": []any{"runtime"}},
		"then": map[string]any{"properties": props},
	}
}

func targetRuntimeProp(descriptions map[string]string) map[string]any {
	prop := map[string]any{"type": "string", "title": "Runtime", "enum": []any{RuntimeDocker, RuntimePodman, RuntimeKubernetes},
		"description": "Run the target as a docker or podman container, or as a kubernetes pod."}
	if len(descriptions) > 0 {
		prop["x-enum-descriptions"] = descriptions
	}
	return prop
}

func targetClusterProp(clusters []TargetFormChoice) map[string]any {
	prop := map[string]any{"type": "string", "title": "Cluster",
		"description": "A context of the local kubeconfig, or a connection:// ref to a kubernetes connection. Empty is the kubeconfig's current context."}
	if len(clusters) == 0 {
		return prop
	}
	values, labels := make([]any, 0, len(clusters)), map[string]string{}
	for _, c := range clusters {
		values, labels[c.Value] = append(values, c.Value), c.Label
	}
	prop["enum"], prop["x-enum-labels"] = values, labels
	return prop
}

func titled(title string, prop map[string]any) map[string]any {
	prop["title"] = title
	return prop
}

// targetSchemaProp is a copy of the remote.targets config schema property at
// keys, so the form and the config describe a field alike.
func targetSchemaProp(keys ...string) map[string]any {
	prop := remoteTargetSchema()
	for _, key := range keys {
		next, ok := prop["properties"].(map[string]any)[key].(map[string]any)
		if !ok {
			panic(fmt.Sprintf("remote target schema has no property %v", keys))
		}
		prop = next
	}
	return maps.Clone(prop)
}
