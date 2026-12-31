package fixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/flanksource/commons-db/connection/plugin"

	"github.com/flanksource/gavel/connectionuse/prepare"
)

// kubeContexted is a runner that knows the cluster it is in, by the name of
// this host's Kubernetes context for it.
type kubeContexted interface{ KubeContext() string }

// sendConnections gives the runner's processes the step's connections, and what
// its `env:` reads from elsewhere: each is resolved here, its variables sent in the request and its private files copied
// beneath dir. One declared runsOn: remote is left for the runner. A foreach
// step's are prepared for each item. The returned func gives them back.
func (r *remoteStep) sendConnections(ctx context.Context, request *workerRequest, dir string) (func(context.Context) error, error) {
	none := func(context.Context) error { return nil }
	host := &ConnectionUses{}
	if r.step.Spec.Connections != nil {
		set, err := r.step.Connections()
		if err != nil {
			return none, err
		}
		var remote *ConnectionUses
		host, remote = r.step.Spec.Connections.split(set)
		sent := request.Nodes[0].Test.Step
		sent.Connections = nil
		if len(remote.entries) > 0 {
			sent.Connections = remote
		}
	}
	if len(host.entries) == 0 && len(r.step.envReferences()) == 0 {
		return none, nil
	}
	runs := []*StepContext{r.step}
	if r.step.Spec.Foreach != "" {
		items, err := evalForeach(r.step)
		if err != nil {
			return none, err
		}
		runs = runs[:0]
		for i, value := range items {
			runs = append(runs, r.step.forItem(i, value))
		}
	}
	var given []*prepare.Prepared
	release := func(ctx context.Context) error {
		var problems []error
		for _, prepared := range given {
			problems = append(problems, prepared.Release(ctx))
		}
		return errors.Join(problems...)
	}
	request.Connections = make([]map[string]string, len(runs))
	for i, run := range runs {
		env := map[string]string{}
		prepared, err := r.prepareSent(ctx, run, host)
		if err == nil && prepared != nil {
			given = append(given, prepared)
			err = r.copyPathVars(ctx, prepared, path.Join(dir, "connections", strconv.Itoa(i)))
			maps.Copy(env, prepared.Env)
			r.granted = append(r.granted, prepared.Granted...)
		}
		var own map[string]string
		if err == nil {
			own, err = run.ResolveEnv(ctx, run.envReferences())
		}
		if err != nil {
			return none, errors.Join(fmt.Errorf("step %s: %w", stepLabel(run), err), release(ctx))
		}
		maps.Copy(env, own)
		request.Connections[i] = env
	}
	return release, nil
}

func (r *remoteStep) prepareSent(ctx context.Context, run *StepContext, uses *ConnectionUses) (*prepare.Prepared, error) {
	connecting, err := run.connecting(uses, plugin.TargetRunner)
	if err != nil {
		return nil, err
	}
	if runner, ok := r.runner.(kubeContexted); ok {
		connecting.cluster = runner.KubeContext()
	}
	prepared, err := connecting.prepare(ctx)
	if prepared != nil {
		run.Scope.AddSecrets(prepared.Sensitive...)
	}
	return prepared, err
}

// copyPathVars copies what prepared's variables name to the runner, beneath
// dir, and points the variables there.
func (r *remoteStep) copyPathVars(ctx context.Context, prepared *prepare.Prepared, dir string) error {
	for _, name := range prepared.PathVars {
		local := prepared.Env[name]
		remote := path.Join(dir, name, filepath.Base(local))
		if err := r.copyPath(ctx, local, remote, false); err != nil {
			return fmt.Errorf("copy %s to runner %s: %w", name, r.runner.Name(), err)
		}
		prepared.Env[name], r.copiedCredentials = remote, true
	}
	return nil
}

// stampGranted adds the connections resolved here to those the worker says it
// resolved itself.
func (r *remoteStep) stampGranted(result *FixtureResult) {
	if len(r.granted) == 0 {
		return
	}
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	all, _ := result.Metadata[connectionsMetadata].([]any)
	for _, grant := range r.granted {
		all = append(all, grant)
	}
	result.Metadata[connectionsMetadata] = all
}

// credentialVars are the variables of the seed that may name a file of this
// host a remote step needs: the ones a connection of the setup set.
func (r *remoteStep) credentialVars() []string {
	var own []string
	if prepared := r.step.Opts.Setup; prepared != nil {
		own = prepared.pathVars
	}
	return slices.Concat(own, credentialEnv)
}

func isHostPath(local string) (bool, error) {
	if local == "" || !filepath.IsAbs(local) {
		return false, nil
	}
	_, err := os.Stat(local)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
