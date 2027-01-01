package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/fixturerun"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/remote/runnerapi"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// detachedRunKinds are the runner kinds a whole fixture runs on detached: a
// docker container or kubernetes pod runs any command, so it runs gavel's
// supervisor in its own session there.
var detachedRunKinds = []string{verify.RunnerDocker, verify.RunnerKubernetes}

// runFixturesRemote is `gavel fixtures --remote <runner>`: a detached run of
// one fixture, or --attach, --list or --stop of the runner workspace's runs.
func runFixturesRemote(cmd *cobra.Command, args []string) error {
	check := fixtureRemoteCheck{Options: fixturesRemote, Args: args, Changed: changedLocalFlags(cmd), ParamFlags: fixtureParamFlagNames(fixtureFiles)}
	if err := check.validate(); err != nil {
		return err
	}
	wd, err := getWorkingDir(cmd.Context())
	if err != nil {
		return err
	}
	runs, err := openDetachedRuns(cmd.Context(), wd, fixturesRemote.Runner)
	if err != nil {
		return err
	}
	switch o := fixturesRemote; {
	case o.List:
		return runs.printList(cmd.Context())
	case o.Stop != "":
		return runs.printStop(cmd.Context(), o.Stop)
	case o.Attach != "":
		return runs.attach(cmd.Context(), o.attachID(args))
	}
	params, err := fixtureRunParams(fixturesParamsFile, append(slices.Clone(fixturesParams), fixtureParamFlagValues(cmd)...))
	if err != nil {
		return err
	}
	record, err := runs.start(cmd.Context(), detachedStart{Fixture: args[0], Params: params, Cwd: wd})
	if err != nil {
		return err
	}
	return runs.forward(cmd.Context(), record)
}

// detachedRuns are the detached fixture runs of the work dir's stable
// workspace on one runner.
type detachedRuns struct {
	remote runnerapi.Runner
	kind   string
	root   string
}

// openDetachedRuns provisions the named runner and binds it to wd's stable
// workspace, the one `gavel remote sync` syncs.
func openDetachedRuns(ctx context.Context, wd, name string) (detachedRuns, error) {
	cfg, err := configuredRunner(name)
	if err != nil {
		return detachedRuns{}, err
	}
	if kind := cfg.Kind(); cfg.Proxy != nil || !slices.Contains(detachedRunKinds, kind) {
		return detachedRuns{}, fmt.Errorf("gavel fixtures --remote: runner %s is %s: detached fixture runs work on %s runners "+
			"(an ssh runner runs only allowlisted gavel subcommands, an https runner only takes pushed test runs)", name, kind, strings.Join(detachedRunKinds, " and "))
	}
	resolver, err := newRunnerResolver(wd)
	if err != nil {
		return detachedRuns{}, err
	}
	return resolveDetachedRuns(ctx, detachedRunner{Resolver: resolver, Name: name, Kind: cfg.Kind()})
}

// detachedRunner is a configured docker or kubernetes runner and the
// resolver that provisions it.
type detachedRunner struct {
	Resolver   *runner.Resolver
	Name, Kind string
}

func resolveDetachedRuns(ctx context.Context, r detachedRunner) (detachedRuns, error) {
	remote, err := r.Resolver.Resolve(ctx, r.Name)
	if err != nil {
		return detachedRuns{}, err
	}
	return detachedRuns{remote: remote, kind: r.Kind, root: r.Resolver.WorkDir()}, nil
}

func (d detachedRuns) recordsDir() string { return fixturerun.RecordsDir(d.remote.SourceDir()) }

// remotePath is local, under the synced root, as the runner sees it.
func (d detachedRuns) remotePath(local string) (string, error) {
	abs, err := filepath.Abs(local)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(d.root, abs)
	if err != nil || !filepath.IsLocal(rel) && rel != "." {
		return "", fmt.Errorf("%s is outside %s, the workspace synced to runner %s", local, d.root, d.remote.Name())
	}
	return path.Join(d.remote.SourceDir(), filepath.ToSlash(rel)), nil
}

// privateDir is where the run's connections and params land on the runner,
// beside the step credentials of copyCredentials.
func (d detachedRuns) privateDir(id string) string {
	if hosted, ok := d.remote.(interface{ PrivateDir() string }); ok {
		return path.Join(hosted.PrivateDir(), id)
	}
	return path.Join(d.remote.SourceDir(), ".gavel", "creds", id)
}

// runnerCommand is one `gavel __fixture-run` exec on the runner.
type runnerCommand struct {
	Argv []string
	Env  map[string]string
	Dir  string
}

// exec runs c and decodes its JSON stdout into out; a non-zero exit is an
// error carrying its stderr, after out is decoded.
func (d detachedRuns) exec(ctx context.Context, c runnerCommand, out any) error {
	var stdout, stderr bytes.Buffer
	code, err := d.remote.Exec(ctx, runnerapi.ExecRequest{Argv: c.Argv, Env: c.Env, Dir: c.Dir, Stdout: &stdout, Stderr: &stderr})
	if err != nil {
		return fmt.Errorf("runner %s: %s: %w", d.remote.Name(), strings.Join(c.Argv[1:3], " "), err)
	}
	decodeErr := json.Unmarshal(stdout.Bytes(), out)
	if code != 0 {
		return fmt.Errorf("runner %s: %s exited %d: %s", d.remote.Name(), strings.Join(c.Argv[1:3], " "), code, strings.TrimSpace(stderr.String()))
	}
	if decodeErr != nil {
		return fmt.Errorf("runner %s: decode %s output %q: %w", d.remote.Name(), strings.Join(c.Argv[1:3], " "), stdout.String(), decodeErr)
	}
	return nil
}

func (d detachedRuns) list(ctx context.Context) ([]fixturerun.Record, error) {
	var records []fixturerun.Record
	err := d.exec(ctx, runnerCommand{Argv: []string{d.remote.GavelPath(), fixturerun.Command, "list", "--dir", d.recordsDir()}}, &records)
	return records, err
}

func newRunID(now time.Time) (string, error) {
	suffix := make([]byte, 3)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("run id: %w", err)
	}
	return now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(suffix), nil
}

// signalContext ends on the first SIGINT or SIGTERM: it stops a forward,
// never the run on the runner.
func signalContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
}

// forward serves the run's UI locally until interrupted.
func (d detachedRuns) forward(ctx context.Context, record fixturerun.Record) error {
	if record.State != fixturerun.StateRunning {
		return fmt.Errorf("detached fixture run %s on runner %s is %s: it serves no UI (log %s on the runner)", record.ID, d.remote.Name(), record.State, record.Log)
	}
	ctx, stop := signalContext(ctx)
	defer stop()
	forward, err := runner.ForwardUI(ctx, d.remote, record.Port)
	if err != nil {
		return fmt.Errorf("forward run %s's UI from runner %s: %w", record.ID, d.remote.Name(), err)
	}
	name := d.remote.Name()
	fmt.Fprintf(os.Stderr, "Fixture UI of run %s on runner %s at %s\n", record.ID, name, forward.URL())
	fmt.Fprintf(os.Stderr, "Ctrl-C stops only this forward; the run keeps going on %s.\n  re-attach: gavel fixtures --remote %s --attach=%s\n  stop:      gavel fixtures --remote %s --stop %s\n", name, name, record.ID, name, record.ID)
	fmt.Fprintf(os.Stderr, "  gavel remote stop|update %s recreates or deletes the %s runner, killing this run.\n", name, d.kind)
	if err := testui.OpenBrowser(forward.URL()); err != nil {
		fmt.Fprintf(os.Stderr, "open %s in a browser: %v\n", forward.URL(), err)
	}
	<-ctx.Done()
	return forward.Close()
}

func (d detachedRuns) attach(ctx context.Context, id string) error {
	records, err := d.list(ctx)
	if err != nil {
		return err
	}
	record, err := fixturerun.Select(records, id)
	if err != nil {
		return fmt.Errorf("runner %s: %w", d.remote.Name(), err)
	}
	return d.forward(ctx, record)
}

func (d detachedRuns) printList(ctx context.Context) error {
	records, err := d.list(ctx)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "RUN\tSTATE\tSTARTED\tFIXTURE")
	for _, r := range records {
		state := r.State
		if r.ExitCode != nil {
			state = fmt.Sprintf("%s (%d)", state, *r.ExitCode)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.ID, state, r.Started.Local().Format(time.DateTime), r.Fixture)
	}
	return w.Flush()
}

func (d detachedRuns) printStop(ctx context.Context, id string) error {
	var record fixturerun.Record
	if err := d.exec(ctx, runnerCommand{Argv: []string{d.remote.GavelPath(), fixturerun.Command, "stop", "--dir", d.recordsDir(), id}}, &record); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Detached fixture run %s on runner %s: %s\n", record.ID, d.remote.Name(), record.State)
	if record.State == fixturerun.StateRunning {
		return fmt.Errorf("run %s is still finishing its teardown; check again with gavel fixtures --remote %s --list", id, d.remote.Name())
	}
	return nil
}

// detachedStart is one fixture file started detached, with its params and
// the host directory gavel fixtures runs in.
type detachedStart struct {
	Fixture string
	Params  map[string]any
	Cwd     string
}

// start syncs the workspace, ships the fixture's connections and params into
// the run's private dir and starts the run's supervisor on the runner.
func (d detachedRuns) start(ctx context.Context, s detachedStart) (fixturerun.Record, error) {
	tree, err := fixtures.ParseFixtureFile(s.Fixture, fixtures.ParseOptions{})
	if err != nil {
		return fixturerun.Record{}, err
	}
	if tree.On != nil {
		return fixturerun.Record{}, fmt.Errorf("%s is started by events (on:), which gavel fixtures --ui listens for on this machine: it cannot be combined with --remote", s.Fixture)
	}
	needs, err := fixtures.FixtureConnectionNeeds(tree, s.Params)
	if err != nil {
		return fixturerun.Record{}, err
	}
	command, err := d.startCommand(s)
	if err != nil {
		return fixturerun.Record{}, err
	}
	if err := requireIgnoredGavelDir(ctx, d.root); err != nil {
		return fixturerun.Record{}, err
	}
	if err := d.remote.SyncUp(ctx, d.root, nil); err != nil {
		return fixturerun.Record{}, fmt.Errorf("sync %s to runner %s: %w", d.root, d.remote.Name(), err)
	}
	id, err := newRunID(time.Now())
	if err != nil {
		return fixturerun.Record{}, err
	}
	private := d.privateDir(id)
	env, err := d.shipPrivate(ctx, privateShipment{Private: private, Params: s.Params, Shipment: connectionShipment{Runner: d.remote, WorkDir: s.Cwd, Tree: tree, Needs: needs, Private: private}})
	if err != nil {
		return fixturerun.Record{}, errors.Join(err, d.remote.RemoveAll(context.WithoutCancel(ctx), private))
	}
	return d.launch(ctx, detachedLaunch{ID: id, Private: private, Env: env, Fixture: command, Params: len(s.Params) > 0})
}

// detachedLaunch is a run whose workspace and private files are on the
// runner, ready to start.
type detachedLaunch struct {
	ID, Private string
	Env         map[string]string
	Fixture     startedFixture
	Params      bool
}

// launch execs `gavel __fixture-run start` and returns the run's record.
func (d detachedRuns) launch(ctx context.Context, l detachedLaunch) (fixturerun.Record, error) {
	ui := fixturerun.UIOptions{Gavel: d.remote.GavelPath(), Fixture: l.Fixture.fixture}
	if l.Params {
		ui.ParamsFile = path.Join(l.Private, "params.json")
	}
	argv := fixturerun.StartArgv(fixturerun.SuperviseOptions{Gavel: d.remote.GavelPath(), Dir: d.recordsDir(), ID: l.ID, Private: l.Private, Argv: fixturerun.UIArgv(ui)})
	var record fixturerun.Record
	private := l.Private
	if err := d.exec(ctx, runnerCommand{Argv: argv, Env: l.Env, Dir: l.Fixture.dir}, &record); err != nil && record.PID == 0 {
		// No supervisor owns the private dir to remove it once the run exits.
		return record, errors.Join(err, d.remote.RemoveAll(context.WithoutCancel(ctx), private))
	} else if err != nil {
		return record, err
	}
	return record, nil
}

// requireIgnoredGavelDir refuses a workspace whose .gavel/ git does not
// ignore: every sync removes untracked files that are not ignored, so a later
// `gavel remote sync` would delete a running run's records and private files.
func requireIgnoredGavelDir(ctx context.Context, root string) error {
	probe := path.Join(".gavel", "remote-runs", "probe.json")
	out, err := exec.CommandContext(ctx, "git", "-C", root, "check-ignore", "-q", probe).CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return fmt.Errorf("%s does not ignore .gavel/: add it to .gitignore, or a later sync to the runner deletes a detached run's records and private files", root)
	}
	return fmt.Errorf("git check-ignore %s in %s: %w: %s", probe, root, err, strings.TrimSpace(string(out)))
}

// startedFixture is the fixture and directory a run starts with, as runner paths.
type startedFixture struct{ fixture, dir string }

func (d detachedRuns) startCommand(s detachedStart) (startedFixture, error) {
	fixture, err := d.remotePath(s.Fixture)
	if err != nil {
		return startedFixture{}, err
	}
	dir, err := d.remotePath(s.Cwd)
	return startedFixture{fixture: fixture, dir: dir}, err
}

// privateShipment is what a run gets privately: its params and connections.
type privateShipment struct {
	Private  string
	Params   map[string]any
	Shipment connectionShipment
}

// shipPrivate copies the run's params and connections into its private dir
// and returns the run's env.
func (d detachedRuns) shipPrivate(ctx context.Context, p privateShipment) (map[string]string, error) {
	env, err := p.Shipment.ship(ctx)
	if err != nil {
		return nil, err
	}
	if env == nil {
		env = map[string]string{}
	}
	env[testui.NoBrowserEnv] = "true"
	if len(p.Params) == 0 {
		return env, nil
	}
	data, err := json.Marshal(p.Params)
	if err != nil {
		return nil, fmt.Errorf("encode params: %w", err)
	}
	return env, copyPrivateFile(ctx, privateFile{Runner: d.remote, Data: data, Remote: path.Join(p.Private, "params.json")})
}
