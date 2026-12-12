package serve

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func runHTTPPushStep(ctx context.Context, out io.Writer, step pushStep, run pushStepRun) (int, error) {
	banner(out, step.Label)
	started := time.Now().UTC()
	idSeed, err := job.MintToken()
	if err != nil {
		return 0, err
	}
	id := idSeed[:24]
	root := envValue(run.Env, httpPushRunDirEnv)
	if !filepath.IsAbs(root) {
		return 0, errors.New("HTTPS push run directory must be absolute")
	}
	dir := filepath.Join(root, id)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return 0, err
	}
	token, err := job.MintToken()
	if err != nil {
		return 0, err
	}
	childToken, err := job.MintToken()
	if err != nil {
		return 0, err
	}
	listener, port, err := job.ListenUI("127.0.0.1")
	if err != nil {
		return 0, err
	}
	manifest := httpRunManifestData{TokenHash: sha256.Sum256([]byte(token)), Port: port, ChildToken: childToken}
	base := remote.HTTPRunPrefix + id
	announcement := remote.PushRun{ID: id, Kind: step.Kind, URL: testui.WithToken(envValue(run.Env, httpPushRunURLEnv)+base, token)}
	line, err := announcement.Line()
	if err == nil {
		err = writeHTTPRun(dir, manifest)
	}
	if err == nil {
		_, err = io.WriteString(out, line)
	}
	if err != nil {
		return 0, errors.Join(err, listener.Close())
	}

	snap, exit := runHTTPChild(ctx, out, step, run, httpChildUI{listener: listener, token: childToken, base: base, state: dir})
	result := completeHTTPPush(step, run, id, started, snap, exit)
	if snap == nil {
		snap = &testui.Snapshot{Error: result.Error, Metadata: &testui.SnapshotMetadata{
			Kind: step.Kind, Started: started, Ended: time.Now().UTC(), ExitCode: result.ExitCode,
		}, Status: testui.SnapshotStatus{LintRun: step.Kind == job.KindLint}}
	}
	if snap.Metadata == nil {
		return 0, errors.New("HTTPS child result has no run metadata")
	}
	if snap.Metadata.SavedRun == "" {
		if _, err := snapshots.SavePerRun(dir, snap, started, ""); err != nil {
			return 0, fmt.Errorf("save HTTPS run: %w", err)
		}
	}
	manifest.SavedRun, manifest.ChildToken, manifest.Port = snap.Metadata.SavedRun, "", 0
	if err := writeHTTPRun(dir, manifest); err != nil {
		return 0, err
	}
	return *result.ExitCode, printResult(out, result)
}

type childExit struct {
	code int
	err  error
}

type httpChildUI struct {
	listener    *os.File
	token, base string
	state       string
}

func runHTTPChild(ctx context.Context, out io.Writer, step pushStep, run pushStepRun, ui httpChildUI) (*testui.Snapshot, childExit) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, childExit{err: errors.Join(err, ui.listener.Close())}
	}
	defer reader.Close()
	args := step.Args
	if !strings.HasPrefix(run.Update.Name, remote.HTTPSRunRefPrefix) {
		args = slices.Concat(args, []string{"--no-remote", "--ui", "--ui-listener-fd", strconv.Itoa(job.UIListenerFD), "--result-fd", strconv.Itoa(job.ResultFD)})
	}
	publicURL, err := url.Parse(envValue(run.Env, httpPushRunURLEnv))
	if err != nil || publicURL.Hostname() == "" {
		return nil, childExit{err: errors.Join(errors.New("invalid HTTPS push public URL"), job.CloseFiles([]*os.File{ui.listener, writer}))}
	}
	env := slices.Concat(run.Env, []string{remote.PushResultFileEnv + "=" + run.ResultFile, testui.TokenEnv + "=" + ui.token,
		remote.PushRunBaseEnv + "=" + ui.base, remote.PushRunStateEnv + "=" + ui.state, remote.PushRunRunnerEnv + "=" + publicURL.Hostname()})
	childCtx, stop := context.WithCancel(ctx)
	defer stop()
	exited := make(chan childExit, 1)
	go func() {
		code, err := job.RunCommand(childCtx, job.CommandSpec{Dir: run.Dir, Args: args, Env: env, ExtraFiles: []*os.File{ui.listener, writer}, Stdout: out, Stderr: out})
		exited <- childExit{code: code, err: err}
	}()
	snap, err := readHTTPChildResult(reader)
	stop()
	exit := <-exited
	if err != nil {
		exit.err = errors.Join(exit.err, err)
	}
	return snap, exit
}

func readHTTPChildResult(reader io.Reader) (*testui.Snapshot, error) {
	zstd, err := snapshots.DecodeZstd(reader)
	if err != nil {
		return nil, err
	}
	defer zstd.Close()
	var snap testui.Snapshot
	if err := json.NewDecoder(zstd).Decode(&snap); err != nil {
		return nil, fmt.Errorf("read HTTPS child result: %w", err)
	}
	return &snap, nil
}

func completeHTTPPush(step pushStep, run pushStepRun, id string, started time.Time, snap *testui.Snapshot, exit childExit) remote.PushResult {
	code := exit.code
	result := remote.PushResult{RunID: id, Kind: step.Kind, Ref: run.Update.Name, SHA: run.Update.New,
		Status: remote.PushPassed, DurationMs: time.Since(started).Milliseconds(), ExitCode: &code}
	if snap == nil {
		// The caller publishes a failure snapshot if the child did not produce one.
		result.Error = "job exited without a run snapshot"
	}
	if exit.err != nil {
		result.Error = exit.err.Error()
	}
	if result.Error != "" {
		code = max(code, 1)
	}
	if code != 0 {
		result.Status = remote.PushFailed
	}
	return result
}
