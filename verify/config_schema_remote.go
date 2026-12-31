package verify

func remoteSchema() map[string]any {
	rule := object("Assigns the frameworks and linters it lists to a runner when its paths and when "+
		"conditions pass. Rules are evaluated in order; the first matching rule wins.", map[string]any{
		"name":       stringProp("Label used in errors and run output."),
		"runner":     stringProp("The runner that takes the work: a name under remote.runners, or local for this machine."),
		"runners":    stringArray("Runners the router chooses among; local is this machine. Without routing the first one takes the work."),
		"frameworks": stringArray("Test frameworks this rule offloads (e.g. go, vitest)."),
		"linters":    stringArray("Linters this rule offloads (e.g. golangci-lint, eslint)."),
		"paths": stringArray("Doublestar globs; at least one changed file must match. A rule with paths " +
			"never matches a run with no changed files."),
		"when": stringProp("CEL boolean over changed (list<string>), frameworks (list<string>), " +
			"linters (list<string>), os (string), ci (bool) and env (map<string,string>)."),
	})
	rule["oneOf"] = []any{map[string]any{"required": []any{"runner"}}, map[string]any{"required": []any{"runners"}}}
	router := object("Spreads the test packages and linters no rule claims over this machine and a pool of runners, "+
		"by load and by how long the work took on each before.", map[string]any{
		"runners": stringArray("The pool: ssh, docker and kubernetes runners that sync with git. A runner left out " +
			"is used only when a rule or --remote names it."),
		"when":    stringProp("CEL boolean over the variables of a rule's when. False keeps unclaimed work on this machine."),
		"minGain": stringWithDefault("How much sooner a runner must be expected to finish than this machine, as a duration.", "5s"),
	})
	return object("Runners that gavel test and lint offload to through rules, and that fixture steps run on with `runsOn: <name>`.", map[string]any{
		"runners": mapObject("Runners by name: lowercase letters, digits and '-', at most 50 characters. "+
			"A later layer naming a runner replaces it wholesale.", remoteRunnerSchema()),
		"rules":  arrayOf("Offload rules, appended across layers in layer order.", rule),
		"router": router,
		"env":    remoteEnvSchema("Environment for every runner's offloaded jobs and fixture steps."),
	})
}

func remoteRunnerSchema() map[string]any {
	proxy := sshRunnerSchema()
	proxy["description"] = "Hosted workspace runner. Use ssh://ws@host:port/owner/repo."
	delete(proxy["properties"].(map[string]any), "proxy")
	delete(proxy["properties"].(map[string]any), "api")
	delete(proxy["properties"].(map[string]any), "dashboard")
	proxy["properties"].(map[string]any)["workspace"] = stringProp("Sticky workspace name. Omit for disposable runs.")
	runner := object("A remote runner: set exactly one of ssh, https, docker, kubernetes or proxy.", map[string]any{
		"proxy":      proxy,
		"ssh":        sshRunnerSchema(),
		"https":      httpsRunnerSchema(),
		"docker":     dockerRunnerSchema(),
		"kubernetes": kubernetesRunnerSchema(),
		"workdir": stringWithDefault("Absolute remote root of a docker or kubernetes runner; the workspace syncs to "+
			"<workdir>/src. An ssh runner manages its own workspaces.", "/workspace"),
		"sync": object("How the workspace reaches a docker, kubernetes or ssh runner and what comes back after each step.", map[string]any{
			"mode": map[string]any{"type": "string", "enum": []any{"auto", "git", "rsync"}, "default": "auto",
				"description": "auto uses rsync when both ends have it, else git when the runner has git and the workspace is a " +
					"git repository. ssh runners sync with git only."},
			"exclude": stringArray("Extra rsync excludes, on top of .gitignore filtering."),
			"down":    stringArrayWithDefault("Source-relative paths copied back after each step.", []string{".gavel/"}),
		}),
		"env": remoteEnvSchema("Environment for this runner's jobs and steps, added to remote.env; its set values win."),
	})
	oneOf := make([]any, 0, len(runnerKinds))
	for _, kind := range runnerKinds {
		oneOf = append(oneOf, map[string]any{"required": []any{kind}})
	}
	runner["oneOf"] = oneOf
	return runner
}

func sshRunnerSchema() map[string]any {
	ssh := object("A host running the `gavel ssh serve` service.", map[string]any{
		"proxy": map[string]any{"type": "boolean", "description": "A gavel-proxy builder, which updates its own gavel."},
		"api":   stringProp("https://host[:port] of a gavel-proxy builder's API. gavel uses it instead of ssh when set."),
		"dashboard": stringProp("Address of a gavel-proxy builder's dashboard, for links to it. Its path is a secret: gavel shows it only on this machine. " +
			"gavel remote add and update save it when your ssh login may ask the builder for it."),
		"dashboardPort": map[string]any{"type": "integer", "minimum": 1, "maximum": 65535, "description": "Private HTTP port served directly by the runner host."},
		"url":           stringProp("ssh://host[:port], optionally with a /<repo> or /<owner>/<repo> path used only for a checkout without a git origin. The port defaults to 22."),
		"identity": stringProp("Private key path used to authenticate. Defaults to the keys offered by " +
			"ssh-agent."),
		"knownHosts": stringWithDefault("known_hosts file used to verify the runner's host key.",
			"~/.ssh/known_hosts"),
	})
	ssh["required"] = []any{"url"}
	return ssh
}

func httpsRunnerSchema() map[string]any {
	https := object("A gavel endpoint reached by git push over https. The push is the run, so it takes "+
		"gavel test and lint offload only, not fixture steps.", map[string]any{
		"url": stringProp("https://host/<repository path>."),
	})
	https["required"] = []any{"url"}
	return https
}

func dockerRunnerSchema() map[string]any {
	docker := object("Run the runner as a docker or podman container.", map[string]any{
		"image":   stringProp("Container image. Its entrypoint is replaced with `sleep infinity`."),
		"binary":  map[string]any{"type": "string", "enum": []any{"docker", "podman"}, "default": "docker", "description": "Container CLI."},
		"network": stringProp("Network the container joins (docker run --network)."),
		"volumes": stringArray("Volume mounts (docker run -v)."),
	})
	docker["required"] = []any{"image"}
	return docker
}

func kubernetesRunnerSchema() map[string]any {
	kubernetes := object("Run the runner as a bare kubernetes pod.", map[string]any{
		"connection":     stringProp("connection:// ref to a kubernetes connection. Defaults to the local kubeconfig."),
		"context":        stringProp("Context of the local kubeconfig. Defaults to its current context; cannot be set with connection."),
		"namespace":      stringProp("Pod namespace. Defaults to the kubeconfig context's namespace."),
		"image":          stringProp("Container image. Its command is replaced with `sleep infinity`."),
		"serviceAccount": stringProp("Service account the pod runs as."),
		"resources": object("The pod's requests and limits; each unset value takes its default. A request may not exceed its limit.", map[string]any{
			"requests": resourceListSchema("Resources the pod is scheduled with.", DefaultKubernetesResources.Requests,
				"No default: with only a limit, kubernetes sets the request to the limit."),
			"limits": resourceListSchema("Most the pod may use.", DefaultKubernetesResources.Limits, ""),
		}),
		"nodeSelector": mapObject("Node labels the pod must schedule on.", map[string]any{"type": "string"}),
		"tools":        arrayOf("Files copied from other images into the pod before it starts, on the PATH of every command gavel runs there.", kubernetesToolSchema()),
	})
	kubernetes["required"] = []any{"image"}
	return kubernetes
}

func kubernetesToolSchema() map[string]any {
	tool := object("A file an init container copies out of image with `cp <path> "+KubernetesToolsDir+"/<name>`, so the image needs cp.", map[string]any{
		"name": map[string]any{"type": "string", "pattern": runnerNamePattern.String(), "maxLength": maxToolName,
			"description": "File name on PATH, unique among the tools: lowercase letters, digits and '-'."},
		"image": stringProp("Image the file is copied from."),
		"path":  stringProp("Absolute path of the file inside image."),
	})
	tool["required"] = []any{"name", "image", "path"}
	return tool
}

// resourceListSchema describes one ResourceList, each field defaulting to
// def's value; noEphemeralDefault explains an ephemeral storage without one.
func resourceListSchema(desc string, def ResourceList, noEphemeralDefault string) map[string]any {
	quantity := func(desc, value, none string) map[string]any {
		if value == "" {
			return stringProp(desc + " " + none)
		}
		return stringWithDefault(desc, value)
	}
	return object(desc, map[string]any{
		"cpu":              quantity("CPU quantity, e.g. \"2\" or \"500m\".", def.CPU, ""),
		"memory":           quantity("Memory quantity, e.g. \"4Gi\".", def.Memory, ""),
		"ephemeralStorage": quantity("Scratch disk quantity, e.g. \"20Gi\".", def.EphemeralStorage, noEphemeralDefault),
	})
}
