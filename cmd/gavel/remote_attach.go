package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

type RemoteAttachOptions struct {
	Args   []string `json:"-" args:"true"`
	Runner string   `json:"runner,omitempty" flag:"runner" help:"The builder the job runs on; default the one that has it"`
}

func (RemoteAttachOptions) Help() api.Textable {
	return clicky.Text("Follow job ").Append("[job]", remoteHelpValue).Append(" of a gavel-proxy builder again, from its first line to its result, whether it still runs or has ended. ").
		Append("The result is printed and saved like the run's own. Ctrl-C leaves the job running.").NewLine().NewLine().
		Append("The start of its ID is enough when no other job's starts the same. Without an ID it follows your only job of this repository that runs or waits, and asks which one if there are several.").NewLine().NewLine().
		Append("A run prints its jobs' IDs, ").Append("gavel remote status", remoteHelpCommand).Append(" lists those that run. ").
		Append("This needs the builder's HTTPS API: over ssh a job ends with the command that started it.")
}

func addRemoteAttachCommand(cmd *cobra.Command) {
	attach := clicky.AddNamedCommandWithContext("attach", cmd, RemoteAttachOptions{}, runRemoteAttach)
	attach.Short = "Follow a job on a gavel-proxy builder again, running or ended"
	attach.Example = "  gavel remote attach\n  gavel remote attach 7f3a2c91 --runner builder"
}

func runRemoteAttach(ctx context.Context, opts RemoteAttachOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("usage: gavel remote attach [job] [--runner name], got %d arguments", len(opts.Args))
	}
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return nil, err
	}
	runners, err := configuredRunners()
	if err != nil {
		return nil, err
	}
	find := jobFinder{list: resolver.BuilderJobs, builders: []string{opts.Runner}, choose: chooseBuilderJob}
	if len(opts.Args) == 1 {
		find.id = opts.Args[0]
	}
	if opts.Runner == "" {
		if find.builders, err = attachBuilders(find.id, runners, resolver.WorkDir()); err != nil {
			return nil, err
		}
	}
	found, err := find.job(ctx)
	if err != nil {
		return nil, err
	}
	name, id := found.runner, found.ID
	logger.Infof("Following job %s", found)
	log := newRunnerLog(name)
	snapshot, code, err := resolver.AttachJob(ctx, name, id, runner.RunJobOptions{Stderr: log,
		OnUI: func(ui runner.UI) { logRemoteUI(name, ui.URL, ui.Token) }})
	log.Flush()
	if err != nil {
		return nil, err
	}
	return attachedResult(resolver.WorkDir(), testui.BuilderJob{Runner: name, Job: id}, remoteJobResult{snapshot: snapshot, exitCode: code})
}

// builderOfJob is the only builder with an API, or the one that a saved run
// started the job on.
func builderOfJob(id string, runners map[string]verify.RemoteRunner, root string) (string, error) {
	builders := apiBuilders(runners)
	switch len(builders) {
	case 0:
		return "", errors.New("no runner is a gavel-proxy builder with an HTTPS API, which following a job needs: over ssh a job ends with the command that started it")
	case 1:
		return builders[0], nil
	}
	runs, err := snapshots.LoadRuns(root)
	if err != nil {
		return "", fmt.Errorf("find the builder of job %s: %w", id, err)
	}
	for _, run := range runs {
		if run.Snapshot.Metadata == nil {
			continue
		}
		for _, started := range run.Snapshot.Metadata.BuilderJobs {
			if started.Job == id {
				return started.Runner, nil
			}
		}
	}
	return "", noSavedRun{id: id, builders: builders}
}

// attachedResult saves and prints a job's result as the run that started it does.
func attachedResult(root string, attached testui.BuilderJob, result remoteJobResult) (any, error) {
	snapshot := result.snapshot
	attached.Kind = job.KindTest
	if len(snapshot.Tests) == 0 && len(snapshot.Lint) > 0 {
		attached.Kind = job.KindLint
	}
	offload := &remoteOffload{gitRoot: root, stateRoot: root}
	if err := offload.saveRemoteRun(&remoteJob{runner: attached.Runner, builderJobs: []testui.BuilderJob{attached}}, snapshot); err != nil {
		return nil, err
	}
	if linters.HasFailures(snapshot.Lint) || parsers.Tests(snapshot.Tests).Sum().Failed > 0 {
		exitCode = 1
	}
	if attached.Kind == job.KindTest {
		printTestRunResults(snapshot.Tests, testrunner.RunOptions{ShowStdout: testrunner.OutputOnFailure, ShowStderr: testrunner.OutputOnFailure},
			parsers.Tests(snapshot.Tests).Sum(), snapshot.Lint)
	}
	// Packages, as whether the run may have had no tests is not known here.
	if err := checkRemoteResult(job.Job{Kind: attached.Kind, Packages: true}, result); err != nil {
		return nil, fmt.Errorf("job %s on %s: %w", attached.Job, attached.Runner, err)
	}
	if attached.Kind == job.KindLint {
		return lintRunReturnValue(snapshot, LintOptions{}), nil
	}
	return testRunReturnValue(*snapshot), nil
}
