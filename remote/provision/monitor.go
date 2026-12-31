package provision

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/clicky/sse"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/verify"
)

// MonitorTiming is how often a Monitor asks.
type MonitorTiming struct {
	// Builder is the pause between two readings of a builder's slots and jobs, and
	// Handshake between two full checks of it. Healthy is the pause between two
	// checks of any other runner that answers, and Broken of one that does not.
	Builder, Handshake, Healthy, Broken time.Duration
	// Config is the pause between two readings of the config.
	Config time.Duration
	// Stale is how old a row may be that a new watcher is shown at first.
	Stale time.Duration
}

var defaultMonitorTiming = MonitorTiming{Builder: 3 * time.Second, Handshake: time.Minute, Healthy: 15 * time.Second, Broken: 30 * time.Second,
	Config: 10 * time.Second, Stale: time.Minute}

// Monitor keeps the status of every runner up to date for as long as anybody
// watches. All watchers share its checks, of which each runner has one at a time.
type Monitor struct {
	provisioner *Provisioner
	// load reads the runners of the config, and release ends what the checks keep
	// open once nobody watches.
	load    func() (StatusOptions, error)
	release func() error
	timing  MonitorTiming
	changed sse.Notifier

	mu       sync.Mutex
	watchers int
	stop     context.CancelFunc
	stopped  chan struct{} // closes when the last run has ended
	runners  map[string]*monitored
	report   MonitorReport // without Rows
	loaded   bool
}

// monitored is one runner. A check that began before its config changed is of
// another runner.
type monitored struct {
	runner  verify.RemoteRunner
	row     StatusRow
	checked time.Time
	next    time.Time
	full    time.Time // when the next full check is due
	busy    bool
}

// MonitorReport is what a Monitor knows. Err is why the config could not be read.
type MonitorReport struct {
	CheckedAt time.Time
	Rows      StatusReport
	Err       error
}

// NewMonitor checks the runners that load returns.
func NewMonitor(p *Provisioner, load func() (StatusOptions, error), release func() error) *Monitor {
	return &Monitor{provisioner: p, load: load, release: release, timing: defaultMonitorTiming, runners: map[string]*monitored{}}
}

// Watch has the runners checked until leave is called. wake receives after a change.
func (m *Monitor) Watch() (wake <-chan struct{}, leave func()) {
	wake, unsubscribe := m.changed.Subscribe()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.watchers++; m.watchers == 1 {
		m.start()
	}
	return wake, sync.OnceFunc(func() {
		unsubscribe()
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.watchers--; m.watchers == 0 {
			m.stop()
		}
	})
}

// start is called with the lock held.
func (m *Monitor) start() {
	previous, stopped := m.stopped, make(chan struct{})
	ctx, stop := context.WithCancel(context.Background())
	m.stop, m.stopped, m.loaded = stop, stopped, false
	for name, runner := range m.runners {
		runner.next, runner.full = time.Time{}, time.Time{}
		if time.Since(runner.checked) > m.timing.Stale {
			runner.row = checkingRow(name, runner.runner)
		}
	}
	go func() {
		defer close(stopped)
		if previous != nil {
			<-previous
		}
		m.run(ctx)
	}()
}

func checkingRow(name string, runner verify.RemoteRunner) StatusRow {
	row := StatusRow{Name: name, Kind: runner.Kind(), URL: runner.URL(), State: StateChecking}
	if runner.SSH != nil {
		row.Proxy, row.API, row.DashboardPort, row.Dashboard = runner.SSH.Proxy, runner.SSH.API, runner.SSH.DashboardPort, PrivateURL(runner.SSH.Dashboard)
	}
	return row
}

func (m *Monitor) run(ctx context.Context) {
	var checks sync.WaitGroup
	var opts StatusOptions
	var reload time.Time
	tick := time.NewTicker(min(m.timing.Builder/4, time.Second))
	defer tick.Stop()
	for ctx.Err() == nil {
		if now := time.Now(); !now.Before(reload) {
			loaded, err := m.load()
			if err == nil {
				opts = loaded
			}
			m.configure(opts, err)
			reload = now.Add(m.timing.Config)
		}
		current := opts
		for _, name := range m.due(current) {
			checks.Go(func() { m.check(ctx, name, current) })
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
	checks.Wait()
	if err := m.release(); err != nil {
		logger.Warnf("remote runner status: close the connections: %v", err)
	}
}

// configure takes over the runners of the config, or notes why it cannot be read.
func (m *Monitor) configure(opts StatusOptions, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	defer m.changed.Notify()
	m.loaded, m.report.Err = true, err
	if m.report.CheckedAt.IsZero() {
		m.report.CheckedAt = time.Now()
	}
	if err != nil {
		return
	}
	for name, runner := range opts.Runners {
		known, ok := m.runners[name]
		if ok && reflect.DeepEqual(known.runner, runner) {
			continue
		}
		changed := &monitored{runner: runner, row: checkingRow(name, runner), busy: ok && known.busy}
		m.runners[name] = changed
	}
	maps.DeleteFunc(m.runners, func(name string, known *monitored) bool {
		_, configured := opts.Runners[name]
		return !configured && !known.busy
	})
}

// due marks the runners to check now as busy.
func (m *Monitor) due(opts StatusOptions) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for name, runner := range m.runners {
		if _, configured := opts.Runners[name]; configured && !runner.busy && !time.Now().Before(runner.next) {
			runner.busy = true
			names = append(names, name)
		}
	}
	return names
}

func (m *Monitor) check(ctx context.Context, name string, opts StatusOptions) {
	m.mu.Lock()
	row, full := m.runners[name].row, !time.Now().Before(m.runners[name].full)
	m.mu.Unlock()
	checked := opts.Runners[name]
	full = full || row.Slots == nil
	var err error
	if full {
		row, err = m.provisioner.Check(ctx, name, opts)
	} else {
		row = row.ReadBuilder(ctx, opts)
	}
	if err != nil {
		row = StatusRow{Name: name, Kind: checked.Kind(), URL: checked.URL(), State: StateError, Error: err.Error()}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	runner := m.runners[name]
	runner.busy = false
	if ctx.Err() != nil || !reflect.DeepEqual(runner.runner, checked) {
		return
	}
	now := time.Now()
	if full {
		runner.full = now.Add(m.timing.Handshake)
	}
	if !full && row.SlotsError != "" {
		// Its next full check says what is wrong.
		runner.next, runner.full = now, now
		return
	}
	runner.row, runner.checked, runner.next = row, now, now.Add(m.pause(row))
	m.report.CheckedAt = now
	m.changed.Notify()
}

func (m *Monitor) pause(row StatusRow) time.Duration {
	switch {
	case row.Slots != nil:
		return m.timing.Builder
	case row.Health().Level == HealthOK:
		return m.timing.Healthy
	}
	return m.timing.Broken
}

// Report is what is known now, a runner that has not answered yet as StateChecking.
func (m *Monitor) Report() MonitorReport {
	m.mu.Lock()
	defer m.mu.Unlock()
	report := m.report
	report.Rows = StatusReport{}
	for _, name := range slices.Sorted(maps.Keys(m.runners)) {
		report.Rows = append(report.Rows, m.runners[name].row)
	}
	return report
}

// Checked watches until every runner has been checked.
func (m *Monitor) Checked(ctx context.Context) (MonitorReport, error) {
	_, leave := m.Watch()
	defer leave()
	return m.await(ctx, func(report MonitorReport) bool {
		return !slices.ContainsFunc(report.Rows, func(row StatusRow) bool { return row.State == StateChecking })
	})
}

// Configured is Report once a watched monitor has read the config.
func (m *Monitor) Configured(ctx context.Context) (MonitorReport, error) {
	return m.await(ctx, func(MonitorReport) bool { return true })
}

// await returns the first report since the config was read that is ready.
func (m *Monitor) await(ctx context.Context, ready func(MonitorReport) bool) (MonitorReport, error) {
	wake, unsubscribe := m.changed.Subscribe()
	defer unsubscribe()
	for {
		m.mu.Lock()
		loaded := m.loaded
		m.mu.Unlock()
		if report := m.Report(); loaded && ready(report) {
			return report, nil
		}
		select {
		case <-ctx.Done():
			return MonitorReport{}, context.Cause(ctx)
		case <-wake:
		}
	}
}
