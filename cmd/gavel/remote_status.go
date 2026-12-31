package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	"golang.org/x/term"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/verify"
)

type RemoteStatusOptions struct {
	Args    []string `json:"-" args:"true"`
	Details bool     `json:"details,omitempty" flag:"details" help:"Also show each runner's gavel version, commit, build date, protocol, platform and addresses, and whole errors"`
	Watch   bool     `json:"watch,omitempty" flag:"watch" help:"Keep the status up to date on the terminal until Ctrl-C"`
}

func runRemoteStatus(ctx context.Context, opts RemoteStatusOptions) (_ any, err error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("usage: gavel remote status [name], got %d arguments", len(opts.Args))
	}
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return nil, err
	}
	source := runner.NewStatusSource(resolver)
	status, err := source.Options()
	if err != nil {
		return nil, err
	}
	if len(opts.Args) == 1 {
		status.Name = opts.Args[0]
	}
	checking, err := status.Checking()
	if err != nil {
		return nil, err
	}
	if opts.Watch {
		return nil, watchRemoteStatus(ctx, p, source, status.Name, opts.Details)
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	view := &statusView{details: opts.Details, rows: checking}
	clickytask.SetLiveRenderer(view)
	defer clickytask.SetLiveRenderer(nil)
	status.OnRow = view.set
	report, err := p.Status(ctx, status)
	clicky.WaitForGlobalCompletion()
	if err != nil {
		return nil, err
	}
	return shownStatus(report, opts.Details), nil
}

// newRunnerMonitor checks the runners of the working directory's config for a dashboard.
func newRunnerMonitor() (*provision.Monitor, error) {
	p, err := newProvisioner()
	if err != nil {
		return nil, err
	}
	resolver, err := newRunnerResolver(".")
	if err != nil {
		return nil, err
	}
	source := runner.NewStatusSource(resolver)
	return provision.NewMonitor(p, source.Options, source.Close), nil
}

func shownStatus(report provision.StatusReport, details bool) api.Pretty {
	if details {
		return provision.DetailedStatusReport(report)
	}
	return report
}

// statusView draws the report as its rows arrive. Where nothing can be redrawn it
// prints a line per runner as it answers, and then how many are fine.
type statusView struct {
	details bool

	mu      sync.Mutex
	rows    provision.StatusReport
	printed []api.Text
}

func (v *statusView) set(row provision.StatusRow) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.rows {
		if v.rows[i].Name == row.Name {
			v.rows[i] = row
		}
	}
	v.printed = append(v.printed, clicky.Text(row.Name+": "+row.Health().Summary))
}

func (v *statusView) RenderLive([]*clickytask.Task) api.Text {
	v.mu.Lock()
	defer v.mu.Unlock()
	if clickytask.IsInteractiveRenderActive() {
		return shownStatus(v.rows, v.details).Pretty()
	}
	text := api.Text{}
	for i, line := range v.printed {
		if i > 0 {
			text = text.NewLine()
		}
		text = text.Add(line)
	}
	v.printed = nil
	return text
}

// RenderFinal clears the live rows: the caller prints the report.
func (v *statusView) RenderFinal([]*clickytask.Task) api.Text {
	if clickytask.IsInteractiveRenderActive() {
		return api.Text{}
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return clicky.Text(statusSummary(v.rows), "text-muted")
}

func statusSummary(rows provision.StatusReport) string {
	count := map[string]int{}
	for _, row := range rows {
		count[row.Health().Level]++
	}
	runners := "runners"
	if len(rows) == 1 {
		runners = "runner"
	}
	summary := fmt.Sprintf("%d %s checked", len(rows)-count[provision.HealthChecking], runners)
	if bad := count[provision.HealthError] + count[provision.HealthWarning]; bad > 0 {
		return fmt.Sprintf("%s: %d ok, %d with a problem", summary, count[provision.HealthOK], bad)
	}
	return summary + ", all ok"
}

// watchView draws what a monitor knows, and leaves the last of it on the terminal.
type watchView struct {
	monitor *provision.Monitor
	details bool
}

func (v watchView) RenderLive([]*clickytask.Task) api.Text {
	return v.RenderFinal(nil).NewLine().Append("Ctrl-C ends this", "text-muted")
}

func (v watchView) RenderFinal([]*clickytask.Task) api.Text {
	report := v.monitor.Report()
	text := shownStatus(report.Rows, v.details).Pretty()
	if report.Err != nil {
		text = text.NewLine().Append("The config could not be read again: "+report.Err.Error(), "text-red-600")
	}
	return text
}

func watchRemoteStatus(parent context.Context, p *provision.Provisioner, source *runner.StatusSource, name string, details bool) error {
	if !term.IsTerminal(int(os.Stdout.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
		return errors.New("--watch redraws the terminal, which this output is not: run gavel remote status without it")
	}
	if format := clicky.Flags.ResolveFormat(); format != "" && format != "pretty" {
		return fmt.Errorf("--watch cannot write %s: leave out one of the two", format)
	}
	ctx, stop := statusCommandContext(parent)
	defer stop()
	monitor := provision.NewMonitor(p, func() (provision.StatusOptions, error) {
		opts, err := source.Options()
		if runner, ok := opts.Runners[name]; name != "" {
			opts.Runners = map[string]verify.RemoteRunner{}
			if ok {
				opts.Runners[name] = runner
			}
		}
		return opts, err
	}, source.Close)
	_, leave := monitor.Watch()
	defer leave()
	clickytask.SetLiveRenderer(watchView{monitor: monitor, details: details})
	defer clickytask.SetLiveRenderer(nil)
	clicky.StartTask("watch remote runners", func(flanksourceContext.Context, *clickytask.Task) (struct{}, error) {
		<-ctx.Done()
		return struct{}{}, nil
	})
	clicky.WaitForGlobalCompletion()
	return nil
}
