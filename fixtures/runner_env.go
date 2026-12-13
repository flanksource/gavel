package fixtures

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"syscall"
	"time"

	cexec "github.com/flanksource/clicky/exec"

	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gomplate/v4"
)

// maxWorkers is RunnerOptions.MaxWorkers with its zero value resolved to serial
// execution. A negative value is a caller bug rather than a request for
// unlimited concurrency, so it collapses to 1 as well.
func (r *Runner) maxWorkers() int {
	if r.options.MaxWorkers < 1 {
		return 1
	}
	return r.options.MaxWorkers
}

// getBuildCommand extracts build command from first fixture that has one
func (r *Runner) getBuildCommand() (string, *PreparedSetup) {
	return r.firstDeclared("build", func(f FixtureTest) string { return f.Build })
}

// firstDeclared returns the first command any fixture declares, together with
// the setup prepared for the file that declared it. Tree order is the order
// parseFixtureFiles builds r.fixtures in, so first-wins means the same fixture
// either way.
//
// build: and daemon: are run-wide, but a setup is per file, so a run with more
// than one prepared tree can only put them in one of them. That is a real
// ambiguity rather than a bug to paper over — warn and name the file, and make
// them per-file only if the warning proves common.
func (r *Runner) firstDeclared(kind string, pick func(FixtureTest) string) (string, *PreparedSetup) {
	var command, owner string
	r.tree.Walk(func(node *FixtureNode) {
		if command != "" || node.Test == nil {
			return
		}
		if value := pick(*node.Test); value != "" {
			command = value
			if node.Origin != nil {
				owner = node.Origin.File
			}
		}
	})

	setup, prepared := r.setups.get(owner), r.setups.count()
	switch {
	case command == "" || prepared == 0:
	case setup == nil:
		logger.Warnf("%s: runs in %s because %s declares no setup:, while other files in this run do",
			kind, r.options.WorkDir, owner)
	case prepared > 1:
		logger.Warnf("%s: runs in %s (declared by %s); the other %d prepared setup(s) in this run do not get their own",
			kind, setup.Cwd, owner, prepared-1)
	}
	return command, setup
}

// executeBuildCommand runs the build command with context cancellation and gomplate templating
func (r *Runner) executeBuildCommand(ctx flanksourceContext.Context, buildCmd string, setup *PreparedSetup) error {
	workDir := setup.Dir(r.options.WorkDir)

	// Prepare template context for build command
	templateData := make(map[string]interface{})
	templateData["PWD"] = workDir
	templateData["WorkDir"] = workDir
	templateData["GOOS"] = runtime.GOOS
	templateData["GOARCH"] = runtime.GOARCH
	templateData["GOPATH"] = os.Getenv("GOPATH")

	// Template the build command (expand $VAR first, then gomplate)
	buildCmd = ExpandVars(buildCmd, templateData)
	templatedCmd, err := renderBuildTemplate(buildCmd, templateData)
	if err != nil {
		ctx.Errorf("Failed to template build command: %v", err)
		return fmt.Errorf("failed to template build command: %w", err)
	}

	ctx.Logger.V(4).Infof("🔨 Build command: %s", templatedCmd)

	cmd := processruntime.NewCommand(ctx, r.options.ProcessRuntime, "sh", "-c", templatedCmd)
	cmd.Dir = workDir
	if setup != nil {
		cmd.Process.WithEnv(setup.Env)
	}
	buildOut, err := cmd.CombinedOutput()
	if err != nil {
		if len(bytes.TrimSpace(buildOut)) == 0 {
			ctx.Errorf("Build failed: %v", err)
			return fmt.Errorf("build command failed: %w", err)
		}
		ctx.Errorf("Build failed: %v\nOutput: %s", err, buildOut)
		return fmt.Errorf("build command failed: %w\nOutput: %s", err, buildOut)
	}
	if len(buildOut) > 0 {
		ctx.Logger.V(5).Infof("Build output: %s", buildOut)
	}

	return nil
}

// getDaemonCommand extracts daemon command from first fixture that has one
func (r *Runner) getDaemonCommand() (string, *PreparedSetup) {
	return r.firstDeclared("daemon", func(f FixtureTest) string { return f.FrontMatter.Daemon })
}

// startDaemon picks a free port, templates the command, starts the process, and waits for the port to be ready.
func (r *Runner) startDaemon(ctx flanksourceContext.Context, daemonCmd string, setup *PreparedSetup) error {
	port, err := freePort()
	if err != nil {
		return fmt.Errorf("failed to find free port: %w", err)
	}
	r.daemonPort = port

	workDir := setup.Dir(r.options.WorkDir)
	templateData := map[string]interface{}{
		"port":    strconv.Itoa(port),
		"PWD":     workDir,
		"WorkDir": workDir,
		"GOOS":    runtime.GOOS,
		"GOARCH":  runtime.GOARCH,
	}

	daemonCmd = ExpandVars(daemonCmd, templateData)
	templated, err := renderBuildTemplate(daemonCmd, templateData)
	if err != nil {
		return fmt.Errorf("failed to template daemon command: %w", err)
	}

	logger.Infof("Starting daemon on port %d: %s", port, templated)

	process := cexec.NewExec("sh", "-c", templated).WithContext(ctx).WithCwd(workDir).WithProcessGroup()
	if err := r.options.ProcessRuntime.Apply(process); err != nil {
		return err
	}
	if setup != nil {
		process.WithEnv(setup.Env)
	}
	cmd, err := process.PrepareCommand()
	if err != nil {
		return err
	}
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}
	r.daemonCmd = cmd

	// Wait for port to be ready
	addr := net.JoinHostPort("localhost", strconv.Itoa(port))
	for i := 0; i < 60; i++ {
		if ctx.Err() != nil {
			return errors.Join(ctx.Err(), r.stopDaemon())
		}
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			conn.Close()
			logger.Infof("Daemon ready on port %d", port)
			return nil
		}
		// Check if process died
		if cmd.ProcessState != nil {
			return fmt.Errorf("daemon exited prematurely with code %d", cmd.ProcessState.ExitCode())
		}
		time.Sleep(500 * time.Millisecond)
	}
	stopErr := r.stopDaemon()
	return errors.Join(fmt.Errorf("daemon did not start listening on port %d within 30s", port), stopErr)
}

// stopDaemon sends SIGTERM, waits up to 5s, then SIGKILL.
func (r *Runner) stopDaemon() error {
	if r.daemonCmd == nil || r.daemonCmd.Process == nil {
		return nil
	}

	logger.Infof("Stopping daemon (PID %d)", r.daemonCmd.Process.Pid)

	// Kill the process group to include child processes
	pgid := -r.daemonCmd.Process.Pid
	signalErr := syscall.Kill(pgid, syscall.SIGTERM)
	if errors.Is(signalErr, syscall.ESRCH) {
		signalErr = nil
	}

	done := make(chan error, 1)
	go func() {
		done <- r.daemonCmd.Wait()
	}()

	var waitErr, killErr error
	forced := false
	select {
	case waitErr = <-done:
	case <-time.After(5 * time.Second):
		logger.Warnf("Daemon did not exit after SIGTERM, sending SIGKILL")
		forced = true
		killErr = syscall.Kill(pgid, syscall.SIGKILL)
		waitErr = <-done
	}

	r.daemonCmd = nil
	var exit *exec.ExitError
	if errors.As(waitErr, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() &&
			(status.Signal() == syscall.SIGTERM || status.Signal() == syscall.SIGKILL) {
			waitErr = nil
		}
	}
	if forced {
		waitErr = errors.Join(waitErr, fmt.Errorf("daemon required SIGKILL after SIGTERM timeout"))
	}
	return errors.Join(signalErr, killErr, waitErr)
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return port, nil
}

// renderBuildTemplate renders a gomplate template for build commands
func renderBuildTemplate(template string, data map[string]interface{}) (string, error) {
	return gomplate.RunTemplate(data, gomplate.Template{Template: template, Strict: true})
}
