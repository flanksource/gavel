package router

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	loadTimeout  = 3 * time.Second
	refreshEvery = 3 * time.Second
	firstBackoff = 250 * time.Millisecond
	maxBackoff   = 5 * time.Second
	// localRefresh is short because other gavel processes on this machine wait
	// for its slots too, and look for a free one far more often.
	localRefresh = 250 * time.Millisecond
)

// Options is one run's work and where it may go.
type Options struct {
	Units   []Unit
	Targets []Target
	// Local names the target that is this machine (verify.LocalRunner).
	Local string
	// MinGain is how much sooner than this machine another target must be
	// expected to finish a unit to get it.
	MinGain   time.Duration
	Estimator Estimator
	// Suits reports whether a unit that is not Pinned may run on another target
	// with this load, such as by its OS; nil lets every unit. It is called often.
	Suits func(unit Unit, load Load) bool
	// OnRoute is called whenever a shard starts or ends; it may be nil. OnRoute,
	// Warn and Estimator are never called concurrently.
	OnRoute func(Route)
	Warn    func(message string)
}

func (o Options) validate() error {
	var errs []error
	if o.Local == "" || o.Estimator == nil || o.Warn == nil || o.MinGain < 0 {
		errs = append(errs, errors.New("router: Local, Estimator, Warn and a nonnegative MinGain are required"))
	}
	targets := map[string]bool{}
	for _, target := range o.Targets {
		if targets[target.Name()] {
			errs = append(errs, fmt.Errorf("router: target %q listed twice", target.Name()))
		}
		targets[target.Name()] = true
	}
	units := map[string]bool{}
	for _, unit := range o.Units {
		key := unit.Key()
		if units[key] {
			errs = append(errs, fmt.Errorf("router: unit %s: listed twice", key))
		}
		units[key] = true
		if len(unit.Candidates) == 0 {
			errs = append(errs, fmt.Errorf("router: unit %s: no candidates", key))
		}
		for _, name := range unit.Candidates {
			if !targets[name] {
				errs = append(errs, fmt.Errorf("router: unit %s: unknown target %q", key, name))
			}
		}
	}
	return errors.Join(errs...)
}

// item is a unit in the queue or on a target.
type item struct {
	Unit
	order  int
	losses int
	unfit  map[string]error // targets that cannot run it, by name
}

// router is one run's queue. Only the goroutine in Run touches its state:
// others hand it a function to apply through events.
type router struct {
	Options
	ctx      context.Context
	targets  []*target
	byName   map[string]*target
	queue    []*item
	running  int
	routes   []Route
	errs     []error
	events   chan func()
	inflight int
}

func newRouter(ctx context.Context, opts Options) *router {
	r := &router{Options: opts, ctx: ctx, byName: map[string]*target{}, events: make(chan func())}
	for _, t := range opts.Targets {
		added := newTarget(ctx, t, t.Name() == opts.Local)
		r.targets, r.byName[t.Name()] = append(r.targets, added), added
	}
	for i, unit := range opts.Units {
		r.queue = append(r.queue, &item{Unit: unit, order: i})
	}
	return r
}

// Run places and runs every unit, and returns once no shard is running. The
// error joins the shards' final errors, units left without a target, and ctx's
// error when it kept units from running.
func Run(ctx context.Context, opts Options) ([]Route, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	r := newRouter(runCtx, opts)
	for !r.finished() {
		r.schedule()
		if !r.finished() {
			r.wait()
		}
	}
	cancel()
	for r.inflight > 0 {
		r.apply(<-r.events)
	}
	if len(r.queue) > 0 {
		r.errs = append(r.errs, fmt.Errorf("%d units did not run: %w", len(r.queue), context.Cause(ctx)))
	}
	return r.routes, errors.Join(r.errs...)
}

func (r *router) finished() bool {
	return r.ctx.Err() != nil || len(r.queue) == 0 && r.running == 0
}

// async runs work on its own goroutine and what it returns on the router's.
func (r *router) async(work func() func()) {
	r.inflight++
	go func() { r.events <- work() }()
}

func (r *router) apply(event func()) {
	r.inflight--
	event()
}

// wait blocks until something may have changed the plan.
func (r *router) wait() {
	var tick <-chan time.Time
	if at := r.nextWake(); !at.IsZero() {
		timer := time.NewTimer(time.Until(at))
		defer timer.Stop()
		tick = timer.C
	}
	select {
	case event := <-r.events:
		r.apply(event)
	case <-tick:
		for _, t := range r.targets {
			if t.contactedAndIdle() && !time.Now().Before(t.loadedAt.Add(t.refreshEvery())) {
				r.load(t)
			}
		}
	case <-r.ctx.Done():
	}
}

// nextWake is when a queued unit's prospects may change without an event: a
// load grows stale or a busy target may be tried again.
func (r *router) nextWake() time.Time {
	var at time.Time
	if len(r.queue) == 0 {
		return at
	}
	sooner := func(t time.Time) {
		if at.IsZero() || t.Before(at) {
			at = t
		}
	}
	for _, t := range r.targets {
		if t.contactedAndIdle() {
			sooner(t.loadedAt.Add(t.refreshEvery()))
		}
		if t.state != lost && t.retryAt.After(time.Now()) {
			sooner(t.retryAt)
		}
	}
	return at
}

// schedule pushes what can start now, first failing units no target is left for.
func (r *router) schedule() {
	r.failStranded()
	for pushed := true; pushed; {
		pushed = false
		plan := r.plan()
		size := r.shardWork(plan)
		for _, t := range r.targets {
			assigned := plan[t]
			switch {
			case len(assigned) == 0:
			case t.state == untouched && !t.loading:
				r.load(t)
			case t.state == contacted:
				r.open(t)
			case t.canPush():
				r.push(t, cut(assigned, size, t.shardRoom()))
				pushed = true
			}
		}
	}
}

// load reads the target's room, once more afterwards if asked while reading.
func (r *router) load(t *target) {
	if len(r.queue) == 0 || t.state == lost {
		return
	}
	if t.loading {
		t.reload = true
		return
	}
	t.loading, t.reload, t.pushed = true, false, 0
	r.async(func() func() {
		ctx, cancel := context.WithTimeout(t.ctx, loadTimeout)
		defer cancel()
		room, err := t.Load(ctx)
		return func() { r.loaded(t, room, err) }
	})
}

func (r *router) loaded(t *target, room Load, err error) {
	t.loading = false
	if t.state == lost || r.ctx.Err() != nil {
		return
	}
	if err == nil {
		err = room.check()
	}
	switch {
	case err == nil:
		t.setRoom(room)
	case t.local && (t.state != untouched || errors.Is(err, context.DeadlineExceeded)):
		// This machine cannot go away, and its own shards are still counted.
		if t.state == untouched {
			t.setRoom(Load{Slots: 1}) // none free until it answers
		}
		r.keepRoom(t, err)
	case t.opened() && errors.Is(err, ErrAway):
		t.away = true
		r.keepRoom(t, err)
	default:
		r.loseIdle(t, "connect", err)
		return
	}
	if t.reload {
		r.load(t)
	}
}

// keepRoom goes on with t's last known room, warning once, until the next Load.
func (r *router) keepRoom(t *target, err error) {
	if !t.warned {
		r.Warn(fmt.Sprintf("reading the free slots of %s failed, keeping the last count: %v", t.Name(), err))
	}
	t.warned, t.loadedAt = true, time.Now()
}

func (r *router) open(t *target) {
	t.state, t.openedAt = opening, time.Now()
	r.async(func() func() {
		err := t.Open(t.ctx)
		return func() {
			switch {
			case t.state == lost || r.ctx.Err() != nil:
			case err != nil:
				r.loseIdle(t, "sync", err)
			default:
				t.state = ready
				// Its room was read before what may have been a long Open.
				r.load(t)
			}
		}
	})
}

// loseIdle records a target lost by its Load or Open rather than by a shard.
func (r *router) loseIdle(t *target, stage string, err error) {
	loss := lossOf(t, stage, err)
	now := time.Now()
	r.emit(Route{ID: r.nextID(), Target: t.Name(), Outcome: RouteLost, Error: loss.Error(), Started: now, Finished: now})
	r.lose(t, loss)
}

func (r *router) lose(t *target, loss *LostError) {
	if t.state == lost {
		return
	}
	t.state, t.loss = lost, loss
	t.cancel()
	r.Warn(fmt.Sprintf("%s takes no more work this run: %v", t.Name(), loss))
}

func (r *router) nextID() int { return len(r.routes) + 1 }

func (r *router) emit(route Route) {
	if route.ID > len(r.routes) {
		r.routes = append(r.routes, route)
	} else {
		r.routes[route.ID-1] = route
	}
	if r.OnRoute != nil {
		r.OnRoute(route)
	}
}
