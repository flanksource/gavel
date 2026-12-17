package main

import (
	"context"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons-db/models"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/verify"
)

// runnerDetection is what the host offers a new runner: the reachable
// container runtimes and the clusters kubernetes runners can run in.
type runnerDetection struct {
	// Runtimes describe each runtime option, keyed by runtime.
	Runtimes map[string]string
	// Reachable lists the container runtimes whose server answered.
	Reachable []string
	// Clusters are the local kubeconfig's contexts, then the catalog's
	// kubernetes connections.
	Clusters       []verify.RunnerFormChoice
	CurrentContext string
}

// DefaultRuntime is the first reachable container runtime, else kubernetes
// when a cluster is known, else ssh, which needs only a host.
func (d runnerDetection) DefaultRuntime() string {
	switch {
	case len(d.Reachable) > 0:
		return d.Reachable[0]
	case len(d.Clusters) > 0:
		return verify.RuntimeKubernetes
	}
	return verify.RuntimeSSH
}

func detectRunnerChoices(ctx context.Context, workDir string) (runnerDetection, error) {
	d := runnerDetection{Runtimes: map[string]string{
		verify.RuntimeSSH:        "Install gavel on a host over your own ssh and run its gavel ssh service.",
		verify.RuntimeProxy:      "Register an existing SSH runner or Gavel Proxy by URL without installing anything.",
		verify.RuntimeSubstrate:  "An environment on a named Captain Substrate backend.",
		verify.RuntimeKubernetes: "A bare pod in a kubeconfig context or a kubernetes connection.",
		verify.RuntimeHTTPS:      "A gavel endpoint reached by git push over https; takes gavel test and lint offload only.",
	}}
	for _, runtime := range []string{verify.RuntimeDocker, verify.RuntimePodman} {
		reachable, description := probeContainerRuntime(ctx, runtime)
		d.Runtimes[runtime] = description
		if reachable {
			d.Reachable = append(d.Reachable, runtime)
		}
	}
	contexts, current, err := kubeContexts()
	if err != nil {
		return runnerDetection{}, err
	}
	connections, err := kubeConnections(ctx, workDir)
	if err != nil {
		return runnerDetection{}, err
	}
	d.Clusters, d.CurrentContext = append(contexts, connections...), current
	return d, nil
}

// probeContainerRuntime reports whether binary is on PATH and its server
// answers, describing what it found.
func probeContainerRuntime(ctx context.Context, binary string) (bool, string) {
	if _, err := exec.LookPath(binary); err != nil {
		return false, binary + " is not on PATH"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, "version", "--format", "{{.Server.Version}}").CombinedOutput()
	if err != nil {
		return false, fmt.Sprintf("%s is on PATH but its server does not answer: %s", binary, strings.TrimSpace(string(out)))
	}
	return true, fmt.Sprintf("%s server %s is reachable", binary, strings.TrimSpace(string(out)))
}

// kubeContexts lists the default kubeconfig's contexts, sorted, and its
// current one; no kubeconfig lists none.
func kubeContexts() ([]verify.RunnerFormChoice, string, error) {
	config, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
	if err != nil {
		return nil, "", fmt.Errorf("load the kubeconfig: %w", err)
	}
	var choices []verify.RunnerFormChoice
	for _, name := range slices.Sorted(maps.Keys(config.Contexts)) {
		label := name + " (kubeconfig context)"
		if name == config.CurrentContext {
			label = name + " (current kubeconfig context)"
		}
		choices = append(choices, verify.RunnerFormChoice{Value: name, Label: label})
	}
	return choices, config.CurrentContext, nil
}

// kubeConnections lists the kubernetes connections of the catalog workDir
// sees, as connection:// refs.
func kubeConnections(ctx context.Context, workDir string) ([]verify.RunnerFormChoice, error) {
	service, err := dbconn.Service(ctx, workDir, dbconn.Options{})
	if err != nil {
		return nil, fmt.Errorf("open the connection catalog: %w", err)
	}
	connections, err := dbconn.Lookup(service, dbconn.LookupQuery{Types: []string{models.ConnectionTypeKubernetes}})
	if err != nil {
		return nil, fmt.Errorf("list kubernetes connections: %w", err)
	}
	choices := make([]verify.RunnerFormChoice, 0, len(connections))
	for _, connection := range connections {
		choices = append(choices, verify.RunnerFormChoice{Value: dbconn.PickerValue(connection), Label: dbconn.PickerLabel(connection) + " connection"})
	}
	return choices, nil
}
