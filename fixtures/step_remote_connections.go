package fixtures

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"

	"github.com/flanksource/commons-db/connection"
	"github.com/flanksource/commons-db/connection/crd"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/shell"
)

// credentialEnv are the variables a prepared connection points at its
// credential files with (commons-db connection.SetupConnection): a remote
// step gets a copy of each file, and the variable rewritten to it.
var credentialEnv = []string{"KUBECONFIG", "AWS_SHARED_CREDENTIALS_FILE", "GOOGLE_APPLICATION_CREDENTIALS", "CLOUDSDK_CONFIG"}

// materializeConnections makes the step's runsOn: local connections ready on
// the runner before its worker starts: its fixture connections resolved here
// and sent inline in the request (stdin, never argv), and the credential
// files of the setup the host prepared copied to the runner, with their
// variables rewritten in the seed. A runsOn: remote connection is sent as
// declared, without its runsOn, for the runner's gavel to resolve. The
// returned cleanup removes the copied credentials once the worker exited.
func (r *remoteStep) materializeConnections(ctx context.Context, request *workerRequest) (func(context.Context) error, error) {
	test := request.Nodes[0].Test
	if test.Connections != nil || test.Setup != nil || r.syncPrivate != "" || hasCredentialFiles(request.ScopeSeed) {
		r.step.ReportPhase("Preparing connections")
	}
	if err := r.rejectLocalAzure(); err != nil {
		return nil, err
	}
	connections, err := r.inlineConnections(ctx, test.Connections)
	if err != nil {
		return nil, err
	}
	test.Connections = connections
	return r.copyCredentials(ctx, request.ScopeSeed)
}

func hasCredentialFiles(seed *ScopeSeed) bool {
	for _, name := range credentialEnv {
		if filepath.IsAbs(seed.Env[name]) {
			return true
		}
	}
	return false
}

// rejectLocalAzure fails a remote step under a setup whose Azure connection
// is prepared on the host: `az login` writes the host's Azure config, which a
// runner cannot use.
func (r *remoteStep) rejectLocalAzure() error {
	if r.step.Opts.Setup == nil || !r.step.Opts.Setup.hostAzure {
		return nil
	}
	return fmt.Errorf("setup connections.azure is logged in on the host, which runner %s cannot use: use runsOn: remote", r.runner.Name())
}

// remoteSetup is the setup the runner prepares for the step: the runsOn:
// remote connections of the setup the host prepared (rendered, when it reads
// params), in the directory the host's setup ran in; nil when it has none.
func (r *remoteStep) remoteSetup() (*SetupSpec, error) {
	if r.step.Test.Setup == nil {
		return nil, nil
	}
	prepared := r.step.Opts.Setup
	if prepared == nil {
		return nil, fmt.Errorf("setup: the fixture's setup is not prepared yet (a setup that reads params is prepared once the params step passed)")
	}
	if prepared.remoteConnections == (connection.ExecConnections{}) {
		return nil, nil
	}
	setup := &SetupSpec{Setup: shell.Setup{Connections: prepared.remoteConnections}}
	if prepared.Cwd != "" {
		setup.Cwd = r.runner.SourceDir()
	}
	return setup, nil
}

// inlineConnections is set as the runner receives it: its runsOn: local
// entries, named and list alike, resolved and hydrated here, each an inline
// connection the runner decodes as is, and its runsOn: remote ones as
// declared, without their runsOn: on the runner they are its own to resolve.
func (r *remoteStep) inlineConnections(ctx context.Context, set *ConnectionSet) (*ConnectionSet, error) {
	if set == nil {
		return nil, nil
	}
	resolve := r.hostResolver(ctx, set)
	out := &ConnectionSet{}
	if set.Named != nil {
		out.Named = maps.Clone(set.Named)
	}
	for _, name := range set.NamedKeys() {
		if set.RemoteResolved(name) {
			continue
		}
		inline, err := resolve(name)
		if err != nil {
			return nil, fmt.Errorf("connections.%s: resolve on the host for runner %s: %w", name, r.runner.Name(), err)
		}
		out.Named[name] = inline
	}
	for i, entry := range set.Defaults {
		resolved, err := inlineDefault(entry, resolve)
		if err != nil {
			return nil, fmt.Errorf("connections[%d] %q: resolve on the host for runner %s: %w", i, entry.Label(), r.runner.Name(), err)
		}
		out.Defaults = append(out.Defaults, resolved)
	}
	return out, nil
}

// inlineDefault is a list entry as the runner receives it: a runsOn: local
// reference resolved through resolve; an inline one, or a runsOn: remote one,
// as declared.
func inlineDefault(entry ConnectionDefault, resolve func(string) (map[string]any, error)) (ConnectionDefault, error) {
	ref, isRef := entry.Connection.(string)
	if entry.RemoteResolved() || !isRef {
		return ConnectionDefault{Connection: entry.Connection}, nil
	}
	inline, err := resolve(ref)
	if err != nil {
		return ConnectionDefault{}, err
	}
	return ConnectionDefault{Connection: inline}, nil
}

// hostResolver resolves a reference into an inline connection through the
// host's connection catalog, opened on first use.
func (r *remoteStep) hostResolver(ctx context.Context, set *ConnectionSet) func(string) (map[string]any, error) {
	var catalog *dbcontext.Context
	return func(ref string) (map[string]any, error) {
		if catalog == nil {
			opened, err := r.connectionCatalog(ctx, set)
			if err != nil {
				return nil, err
			}
			catalog = &opened
		}
		return inlineConnection(*catalog, ref)
	}
}

func (r *remoteStep) connectionCatalog(ctx context.Context, set *ConnectionSet) (dbcontext.Context, error) {
	if StepConnectionCatalog == nil {
		return dbcontext.Context{}, fmt.Errorf("connections: no step connection catalog is registered to resolve them on the host (import fixtures/kinds/dbconn)")
	}
	catalog, err := StepConnectionCatalog(ctx, r.step.WorkDir, r.step.Opts.Connections, set)
	if err != nil {
		return dbcontext.Context{}, fmt.Errorf("connections: open the host's connection catalog: %w", err)
	}
	return catalog, nil
}

// inlineConnection is the connection catalog answers ref with, hydrated, as
// the inline connection object it is declared as, its name and namespace
// kept so the runner answers the same connection://<namespace>/<name>.
func inlineConnection(catalog dbcontext.Context, ref string) (map[string]any, error) {
	resolved, err := catalog.ConnectionResolver()(catalog, ref)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, fmt.Errorf("connection %q not found", ref)
	}
	hydrated, err := dbcontext.HydrateConnection(catalog, resolved)
	if err != nil {
		return nil, fmt.Errorf("hydrate: %w", err)
	}
	resource, err := crd.FromModel(*hydrated)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(resource.Spec)
	if err != nil {
		return nil, err
	}
	var inline map[string]any
	if err := json.Unmarshal(encoded, &inline); err != nil {
		return nil, err
	}
	for key, value := range map[string]string{"name": hydrated.Name, "namespace": hydrated.Namespace} {
		if value != "" {
			inline[key] = value
		}
	}
	return inline, nil
}

// copyCredentials copies every credential file (or directory) a credentialEnv
// variable of seed points at on the host to the runner, under
// <SourceDir>/.gavel/creds/<run>/<variable>/, and points the variable there.
// A path the host does not hold is left as is: it may be the runner's own.
func (r *remoteStep) copyCredentials(ctx context.Context, seed *ScopeSeed) (func(context.Context) error, error) {
	noop := func(context.Context) error { return nil }
	run, err := credentialsRunID()
	if err != nil {
		return nil, err
	}
	dir := path.Join(r.runner.SourceDir(), ".gavel", "creds", run)
	if hosted, ok := r.runner.(interface{ PrivateDir() string }); ok {
		dir = path.Join(hosted.PrivateDir(), run)
	}
	cleanup := func(ctx context.Context) error {
		if err := r.runner.RemoveAll(ctx, dir); err != nil {
			return fmt.Errorf("remove credentials %s from runner %s: %w", dir, r.runner.Name(), err)
		}
		return nil
	}
	copied := false
	for _, name := range credentialEnv {
		local := seed.Env[name]
		if local == "" || !filepath.IsAbs(local) {
			continue
		}
		if _, err := os.Stat(local); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, errors.Join(cleanup(ctx), fmt.Errorf("%s (%s): %w", name, local, err))
		}
		remote := path.Join(dir, name, filepath.Base(local))
		if err := r.copyPath(ctx, local, remote, false); err != nil {
			return nil, errors.Join(cleanup(ctx), fmt.Errorf("copy %s (%s) to runner %s: %w", name, local, r.runner.Name(), err))
		}
		seed.Env[name], copied = remote, true
	}
	if r.syncPrivate != "" {
		private := path.Join(dir, "private")
		if err := r.copyPath(ctx, r.syncPrivate, private, true); err != nil {
			return nil, errors.Join(cleanup(context.WithoutCancel(ctx)), fmt.Errorf("sync.private: %w", err))
		}
		if seed.Env == nil {
			seed.Env = map[string]string{}
		}
		seed.Env["GAVEL_SYNC_PRIVATE"], copied = private, true
	}
	if !copied {
		return noop, nil
	}
	r.copiedCredentials = true
	return cleanup, nil
}

// copyPath copies the file, or every file under the directory, local to
// remote with mode 0600.
func (r *remoteStep) copyPath(ctx context.Context, local, remote string, private bool) error {
	copied := false
	err := filepath.WalkDir(local, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if private && (file == local || !entry.Type().IsRegular()) {
			return fmt.Errorf("expected a directory containing regular files, got %s", file)
		}
		rel, err := filepath.Rel(local, file)
		if err != nil {
			return err
		}
		copied = true
		return r.runner.CopyFile(ctx, file, path.Join(remote, filepath.ToSlash(rel)), 0o600)
	})
	if private && err == nil && !copied {
		return fmt.Errorf("private directory %s contains no files", local)
	}
	return err
}

func credentialsRunID() (string, error) {
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return "", fmt.Errorf("credentials run id: %w", err)
	}
	return hex.EncodeToString(id), nil
}
