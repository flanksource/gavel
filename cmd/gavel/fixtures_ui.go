package main

import (
	"fmt"
	"time"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner"
)

var fixturesUI fixtureUIOptions

type fixtureUIOptions struct {
	UI          bool
	Edit        bool
	Addr        string
	Port        int
	Detach      bool
	Dev         bool
	AutoStop    time.Duration
	IdleTimeout time.Duration
}

type fixtureUIRunRequest struct {
	Runner *fixtures.RunnerOptions
	UI     fixtureUIOptions
	// Resume and Command are the run's RunOptions.FixtureResume and
	// FixtureCommand. The resume is the first run's alone: a UI rerun of the
	// whole fixture must not resume, so it stays off Runner.
	Resume  *fixtures.Resume
	Command *fixtures.RerunBase
}

func fixtureUIRunOptions(request fixtureUIRunRequest) (testrunner.RunOptions, bool) {
	opts := testrunner.RunOptions{
		Context:        request.Runner.Context,
		WorkDir:        request.Runner.WorkDir,
		UI:             request.UI.UI,
		Addr:           request.UI.Addr,
		UIPort:         request.UI.Port,
		Dev:            request.UI.Dev,
		Fixtures:       true,
		FixtureFiles:   append([]string(nil), request.Runner.Paths...),
		FixturesOnly:   true,
		FixtureRunner:  request.Runner,
		FixtureResume:  request.Resume,
		FixtureCommand: request.Command,
		SkipHooks:      true,
		AutoStop:       request.UI.AutoStop,
		IdleTimeout:    request.UI.IdleTimeout,
	}
	if request.UI.Edit {
		opts.FixtureEditRoots = append([]string(nil), request.Runner.Paths...)
		if len(opts.FixtureEditRoots) == 0 {
			opts.FixtureEditRoots = []string{request.Runner.WorkDir}
		}
	}
	if request.Runner.Display != nil {
		opts.ShowPassed = request.Runner.Display.ShowPassed
		opts.ShowStdout = testrunner.OutputMode(request.Runner.Display.ShowStdout)
		opts.ShowStderr = testrunner.OutputMode(request.Runner.Display.ShowStderr)
	}
	return opts, request.UI.Detach
}

// validate refuses --edit without --ui, and with --detach, which hands off a
// finished run's snapshot and so has no editor to serve.
func (o fixtureUIOptions) validate() error {
	if o.Edit && !o.UI {
		return fmt.Errorf("--edit opens the fixture editor in the --ui dashboard; it needs --ui")
	}
	if o.Edit && o.Detach {
		return fmt.Errorf("--edit serves the editor until stopped; it cannot be combined with --detach")
	}
	if o.Port != 0 && !o.UI {
		return fmt.Errorf("--port is the --ui dashboard's; it needs --ui")
	}
	if o.Port < 0 || o.Port > 65535 {
		return fmt.Errorf("--port %d must be from 1 to 65535, or 0 for any free one", o.Port)
	}
	return nil
}

func init() {
	fixturesCmd.Flags().BoolVar(&fixturesUI.UI, "ui", false, "Launch a browser with the live fixture execution tree")
	fixturesCmd.Flags().BoolVar(&fixturesUI.Edit, "edit", false, "With --ui, open the fixture editor over the given fixture files or directories (default the working directory) without running them; run files from the editor")
	fixturesCmd.Flags().StringVar(&fixturesUI.Addr, "addr", "0.0.0.0", "Interface to bind the fixture UI HTTP server")
	fixturesCmd.Flags().BoolVar(&fixturesUI.Dev, "dev", false, "With --ui, serve the UI from the testrunner/ui Vite dev server, with clicky-ui from the sibling checkout's source (requires a source checkout)")
	fixturesCmd.Flags().BoolVar(&fixturesUI.Detach, "detach", false, "With --ui, keep serving the completed fixture run in a detached process")
	fixturesCmd.Flags().DurationVar(&fixturesUI.AutoStop, "auto-stop", 0, "With --ui --detach, hard deadline for the detached UI server")
	fixturesCmd.Flags().DurationVar(&fixturesUI.IdleTimeout, "idle-timeout", 0, "With --ui --detach, stop serving after this long without HTTP requests")
}
