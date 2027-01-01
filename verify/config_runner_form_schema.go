package verify

import (
	"encoding/json"
	"fmt"
	"maps"
)

// RunnerFormChoice is one option of a form enum.
type RunnerFormChoice struct {
	Value, Label string
}

// RunnerFormOptions tunes RunnerFormSchema.
type RunnerFormOptions struct {
	// AskName adds a required name field.
	AskName bool
	// Edit shows an existing ssh runner's url instead of the host, port and
	// service kind a new one is provisioned with.
	Edit bool
	// Runtimes describe each runtime option, e.g. whether it was found.
	Runtimes map[string]string
	// Clusters are the kubeconfig contexts and connection:// refs offered for
	// a kubernetes runner; none leaves the field free text.
	Clusters []RunnerFormChoice
}

var runnerFormOrder = []string{"name", "runtime", "host", "port", "system", "url", "identity", "knownHosts", "dashboardPort", "workspace", "backend", "image", "network", "volumes",
	"cluster", "namespace", "cpuRequest", "cpuLimit", "memoryRequest", "memoryLimit", "ephemeralStorageRequest", "ephemeralStorageLimit", "tools",
	"workdir", "syncMode", "syncDown", "syncExclude", "envForward", "envSet"}

// RunnerFormSchema is the JSON schema of a RunnerForm, its fields described
// by the remote.runners config schema. The runtime decides which fields
// show: host, port, identity and service kind for a new ssh runner, url for
// https, image, sync and the container or pod fields for docker, podman and
// kubernetes, backend and sync for substrate.
func RunnerFormSchema(opts RunnerFormOptions) json.RawMessage {
	props := map[string]any{"runtime": runnerRuntimeProp(opts.Runtimes)}
	required := []any{"runtime"}
	if opts.AskName {
		props["name"] = map[string]any{"type": "string", "title": "Name", "pattern": runnerNamePattern.String(),
			"description": "Runner name: lowercase letters, digits and '-'; remote.rules and runsOn select it."}
		required = append([]any{"name"}, required...)
	}
	ssh, sshRequired := sshFormProps(opts.Edit)
	proxy, _ := sshFormProps(true)
	proxy["knownHosts"] = titled("Known hosts", runnerSchemaProp("proxy", "knownHosts"))
	proxy["workspace"] = titled("Sticky workspace", runnerSchemaProp("proxy", "workspace"))
	proxy["url"] = titled("Proxy SSH URL", stringProp("ssh://ws@host:port/owner/repo"))
	schema := map[string]any{
		"type": "object", "title": "Remote runner", "properties": props, "required": required, "x-order": runnerFormOrder,
		"allOf": []any{

			runtimeBranch(map[string]any{"const": RuntimeSSH}, ssh, sshRequired),
			runtimeBranch(map[string]any{"const": RuntimeHTTPS}, withEnv(map[string]any{
				"url": titled("URL", runnerSchemaProp("https", "url"))}), "url"),
			runtimeBranch(map[string]any{"enum": []any{RuntimeDocker, RuntimePodman}}, containerFormProps(map[string]any{
				"network": titled("Network", runnerSchemaProp("docker", "network")),
				"volumes": titled("Volumes", runnerSchemaProp("docker", "volumes")),
			}), "image"),
			runtimeBranch(map[string]any{"const": RuntimeKubernetes}, containerFormProps(kubernetesFormProps(opts.Clusters)), "image"),
			runtimeBranch(map[string]any{"const": RuntimeProxy}, proxy, "url"),
			runtimeBranch(map[string]any{"const": RuntimeSubstrate}, workspaceFormProps(map[string]any{
				"backend": titled("Backend", runnerSchemaProp("substrate", "backend")),
			}), "backend"),
		},
	}
	data, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("marshal the runner form schema: %v", err))
	}
	return data
}

// sshFormProps are a new ssh runner's provisioning inputs, or an existing
// one's url, identity, down paths and env.
func sshFormProps(edit bool) (map[string]any, string) {
	identity := titled("Identity", runnerSchemaProp("ssh", "identity"))
	if edit {
		return withEnv(map[string]any{"url": titled("URL", runnerSchemaProp("ssh", "url")), "identity": identity,
			"dashboardPort": titled("Dashboard port", runnerSchemaProp("ssh", "dashboardPort")),
			"syncDown":      titled("Pull back after each step (paths or doublestar globs)", runnerSchemaProp("sync", "down"))}), "url"
	}
	identity["description"] = "Private key to authorize on the runner. Default ~/.ssh/id_ed25519, else the first ssh-agent key."
	return map[string]any{
		"host": map[string]any{"type": "string", "title": "Host",
			"description": "[user@]host[:sshport] gavel is installed on over your own ssh; an ~/.ssh/config alias works."},
		"port": map[string]any{"type": "integer", "title": "gavel ssh port", "default": 2222, "minimum": 1, "maximum": 65535,
			"description": "Port the runner's gavel ssh service listens on."},
		"system": map[string]any{"type": "boolean", "title": "System service",
			"description": "Install a root systemd service via sudo instead of a user-level service."},
		"identity": identity,
	}, "host"
}

func kubernetesFormProps(clusters []RunnerFormChoice) map[string]any {
	return map[string]any{
		"cluster":                 runnerClusterProp(clusters),
		"namespace":               titled("Namespace", runnerSchemaProp("kubernetes", "namespace")),
		"cpuRequest":              titled("CPU request", resourceProp("requests", "cpu")),
		"cpuLimit":                titled("CPU limit", resourceProp("limits", "cpu")),
		"memoryRequest":           titled("Memory request", resourceProp("requests", "memory")),
		"memoryLimit":             titled("Memory limit", resourceProp("limits", "memory")),
		"ephemeralStorageRequest": titled("Ephemeral storage request", resourceProp("requests", "ephemeralStorage")),
		"ephemeralStorageLimit":   titled("Ephemeral storage limit", resourceProp("limits", "ephemeralStorage")),
		"tools": titled("Tools", stringArray(runnerSchemaProp("kubernetes", "tools")["description"].(string)+
			" Each is name=image#/absolute/path/in/image; the image needs cp.")),
	}
}

// containerFormProps adds the image and workspace fields every docker, podman
// and kubernetes runner has to props.
func containerFormProps(props map[string]any) map[string]any {
	props["image"] = titled("Image", runnerSchemaProp("docker", "image"))
	return workspaceFormProps(props)
}

// workspaceFormProps adds the work dir, sync and env fields of a runner gavel
// syncs a workspace into to props.
func workspaceFormProps(props map[string]any) map[string]any {
	maps.Copy(props, map[string]any{
		"workdir":     titled("Work dir", runnerSchemaProp("workdir")),
		"syncMode":    titled("Sync mode", runnerSchemaProp("sync", "mode")),
		"syncDown":    titled("Pull back after each step (paths or doublestar globs)", runnerSchemaProp("sync", "down")),
		"syncExclude": titled("Sync excludes", runnerSchemaProp("sync", "exclude")),
	})
	return withEnv(props)
}

func withEnv(props map[string]any) map[string]any {
	props["envForward"] = titled("Forward environment", runnerSchemaProp("env", "forward"))
	props["envSet"] = titled("Set environment", runnerSchemaProp("env", "set"))
	return props
}

func runtimeBranch(predicate, props map[string]any, required string) map[string]any {
	return map[string]any{
		"if":   map[string]any{"properties": map[string]any{"runtime": predicate}, "required": []any{"runtime"}},
		"then": map[string]any{"properties": props, "required": []any{required}},
	}
}

func runnerRuntimeProp(descriptions map[string]string) map[string]any {
	prop := map[string]any{"type": "string", "title": "Runtime",
		"enum": []any{RuntimeSSH, RuntimeDocker, RuntimePodman, RuntimeKubernetes, RuntimeHTTPS, RuntimeProxy, RuntimeSubstrate},
		"description": "Install gavel on a host over ssh, run a docker or podman container, a kubernetes pod or a substrate environment, " +
			"or register an https gavel endpoint (test and lint offload only)."}
	if len(descriptions) > 0 {
		prop["x-enum-descriptions"] = descriptions
	}
	return prop
}

func runnerClusterProp(clusters []RunnerFormChoice) map[string]any {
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

// resourceProp is a kubernetes resources.<list>.<name> config schema property.
func resourceProp(list, name string) map[string]any {
	return runnerSchemaProp("kubernetes", "resources", list, name)
}

// runnerSchemaProp is a copy of the remote.runners config schema property at
// keys, so the form and the config describe a field alike.
func runnerSchemaProp(keys ...string) map[string]any {
	prop := remoteRunnerSchema()
	for _, key := range keys {
		next, ok := prop["properties"].(map[string]any)[key].(map[string]any)
		if !ok {
			panic(fmt.Sprintf("remote runner schema has no property %v", keys))
		}
		prop = next
	}
	return maps.Clone(prop)
}
