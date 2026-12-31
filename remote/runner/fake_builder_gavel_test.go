package runner

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// builderEnv makes this test binary, as gavel, act as it does in a builder's
// sandbox. Its value is the file whose existence lets the jobs finish.
const builderEnv = "GAVEL_RUNNER_TEST_BUILDER"

// failingStepEnv names the step a preparation there fails in, or none.
const failingStepEnv = "GAVEL_RUNNER_TEST_FAILING_STEP"

// builderResult is the result of a job on a fakeBuilder.
var builderResult = testui.Snapshot{Tests: []parsers.Test{{Name: "TestOnBuilder", Package: "example.com/acme", Passed: true}}}

// preparedFile, in the home lease, is what a preparation leaves for the jobs.
const preparedFile = "steps"

// prepareOnBuilder is `gavel __prepare`.
func prepareOnBuilder([]string) error {
	if _, err := job.ReadPreparation(os.Stdin); err != nil {
		return err
	}
	lease, err := prepare.NewHomeLease()
	if err != nil {
		return err
	}
	for _, step := range []string{"install", "generate"} {
		fmt.Fprintln(os.Stderr, PrepareStepLine(step))
		if step == os.Getenv(failingStepEnv) {
			return errors.New("exit status 3")
		}
	}
	return os.WriteFile(filepath.Join(lease, preparedFile), []byte("prepared\n"), 0o600)
}

// runOnBuilder is `gavel __run-job --stdio`, whose sandbox hides the limits of
// the machine.
func runOnBuilder() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	os.Exit(job.Serve(context.Background(), os.Stdin, job.Options{SourceDir: dir, GavelPath: os.Args[0], Host: "127.0.0.1",
		Events: os.Stdout, Stderr: os.Stderr, RunCommand: builderChild,
		SlotLimits: func() (slots.Limits, error) { return slots.Limits{}, errors.New("no cgroup v2 mount for /") }}))
	return nil
}

// builderChild is a job's child whose UI wants the token gavel gave it, and
// which delivers its result once it may finish.
func builderChild(ctx context.Context, spec job.CommandSpec) (int, error) {
	listener, err := net.FileListener(spec.ExtraFiles[0])
	if err != nil {
		return 0, err
	}
	env := map[string]string{}
	for _, entry := range spec.Env {
		name, value, _ := strings.Cut(entry, "=")
		env[name] = value
	}
	ui := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !testui.Authorized(r, env[testui.TokenEnv]) {
			testui.Unauthorized(w)
			return
		}
		fmt.Fprintf(w, "live UI %s cookie=%s", r.URL.Path, r.Header.Get("Cookie"))
	})}
	go func() { _ = ui.Serve(listener) }()
	defer ui.Close()
	// Every job adds a line to what was prepared, which only itself may see.
	file := filepath.Join(env[prepare.LeaseEnv], preparedFile)
	found, err := os.ReadFile(file)
	if err == nil {
		err = os.WriteFile(file, append(found, "used\n"...), 0o600)
	}
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(spec.Stderr, "running tests on %s slots in a home that is %q\n", env["GAVEL_SLOT_COUNT"], found)
	for finish := os.Getenv(builderEnv); ; {
		if _, err := os.Stat(finish); err == nil {
			return fakeJobChild(builderResult)(ctx, spec)
		}
		select {
		case <-time.After(5 * time.Millisecond):
		case <-ctx.Done():
			return 1, errors.Join(job.CloseFiles(spec.ExtraFiles), context.Cause(ctx))
		}
	}
}
