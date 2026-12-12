package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// rshModeEnv makes the test binary act as `gavel __remote-rsh`: "local" runs
// the remote command on this host, "docker" in the named docker runner. Run
// as `<test binary> __remote-glob ...` it acts as GlobCommand, so it stands in
// for a runner's gavel binary.
const rshModeEnv = "GAVEL_RUNNER_TEST_RSH"

func TestMain(m *testing.M) {
	if len(os.Args) > 1 {
		if command, ok := gavelSubcommands[os.Args[1]]; ok {
			if err := command(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
	mode := os.Getenv(rshModeEnv)
	if mode == "" {
		os.Exit(m.Run())
	}
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "test rsh: want <runner> <command...>, got %q\n", os.Args[1:])
		os.Exit(2)
	}
	var e Execer = localExec{}
	if mode == "docker" {
		e = newDocker(os.Args[1], verify.DockerRunner{}, "")
	}
	code, err := RSH(context.Background(), e, os.Args[2:], os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(255)
	}
	os.Exit(code)
}

// gavelSubcommands are the hidden gavel commands this test binary runs when
// it stands in for a runner's gavel, as `<test binary> <command> <args...>`.
var gavelSubcommands = map[string]func(args []string) error{
	GlobCommand: func(args []string) error { return RunGlobCommand(args, os.Stdout) },
	TarCommand:  func(args []string) error { return RunTarCommand(args, os.Stdin, os.Stdout) },
	serve.WorkspaceCommand: func(args []string) error {
		return serve.RunWorkspaceCommand(context.Background(), args, os.Stdout)
	},
	DialCommand: func(args []string) error { return RunDialCommand(context.Background(), args[0], os.Stdin, os.Stdout) },
	// RunJobCommand serves the job with a child that reports runnerResult
	// instead of running gavel test, then exits with the job's code.
	RunJobCommand: func([]string) error {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}
		os.Exit(job.Serve(context.Background(), os.Stdin, job.Options{SourceDir: dir, GavelPath: os.Args[0], Host: "127.0.0.1",
			Events: os.Stdout, Stderr: os.Stderr, RunCommand: fakeJobChild(runnerResult)}))
		return nil
	},
}

// runnerResult is the result a job run by this test binary reports.
var runnerResult = testui.Snapshot{Tests: []parsers.Test{{Name: "TestOnRunner", Package: "example.com/acme", Passed: true}}}

// fakeJobChild is a job child that writes result and serves "live UI" on the
// pre-bound listener until it is stopped, then exits 2.
func fakeJobChild(result testui.Snapshot) func(ctx context.Context, spec job.CommandSpec) (int, error) {
	return func(ctx context.Context, spec job.CommandSpec) (int, error) {
		listener, err := net.FileListener(spec.ExtraFiles[0])
		if err != nil {
			return 0, err
		}
		ui := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "live UI") })}
		go ui.Serve(listener) //nolint:errcheck // closed below
		data, err := json.Marshal(result)
		if err == nil {
			err = snapshots.EncodeZstd(spec.ExtraFiles[1], data)
		}
		if err := errors.Join(err, job.CloseFiles(spec.ExtraFiles)); err != nil {
			return 0, err
		}
		<-ctx.Done()
		return 2, ui.Close()
	}
}

func TestRunner(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "remote/runner")
}

// localExec is a runner that is this host: it runs commands locally.
type localExec struct{}

func (localExec) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	cmd := exec.CommandContext(ctx, req.Argv[0], req.Argv[1:]...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = req.Dir, req.Stdin, req.Stdout, req.Stderr
	cmd.Env = append(os.Environ(), "COPYFILE_DISABLE=1")
	for _, pair := range sortedEnv(req.Env) {
		cmd.Env = append(cmd.Env, pair)
	}
	err := cmd.Run()
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}
	return 0, err
}

// testRSH is the rsh argv reaching runners through this test binary.
func testRSH(mode string) []string {
	GinkgoT().Setenv(rshModeEnv, mode)
	return []string{os.Args[0]}
}
