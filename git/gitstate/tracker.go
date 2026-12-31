package gitstate

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons-db/git/watch"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"
)

const (
	// DefaultHot is how often a worktree someone is looking at has its status
	// rescanned, and how soon one an agent is working in is rescanned after a
	// scan that found a change; each scan of an agent's worktree finding
	// nothing doubles its interval, up to DefaultIdle.
	DefaultHot = 5 * time.Second
	// DefaultIdle is how soon every other worktree's status, and every repo's
	// refs, are rescanned after a scan that found a change; each scan finding
	// nothing doubles it, up to DefaultMaxIdle. .git metadata events rescan
	// sooner.
	DefaultIdle = time.Minute
	// DefaultMaxIdle caps the idle interval of a long-unchanged key.
	DefaultMaxIdle = 30 * time.Minute
	// DefaultDebounce coalesces a burst of .git metadata events into one scan.
	DefaultDebounce = 250 * time.Millisecond
	// DefaultConcurrency bounds the scans running at once.
	DefaultConcurrency = 4
	// scanTimeout bounds one background scan, which is also how long Close can wait for it.
	scanTimeout = 2 * time.Minute
)

// Options configures a Tracker. Zero durations and concurrency take the
// defaults.
type Options struct {
	Store *Store
	// Context schedules background scans while it lasts: the process's root context. A scan
	// running when it ends finishes; Close waits for it.
	Context     context.Context
	Hot         time.Duration
	Idle        time.Duration
	MaxIdle     time.Duration
	Debounce    time.Duration
	Concurrency int
	// ShadowDir is where the copies of the worktrees' indexes that status scans
	// run against are kept (see shadowIndexes). It must be outside every
	// worktree. Empty scans each worktree's own index.
	ShadowDir string
}

// Tracker keeps the git_* rows of every repository it has been asked about
// current. Reads go to the Store; git runs only in scans, which a ref or
// index change under .git, a file event in a worktree, a Touch after a
// server-side mutation, or the per-worktree hot/idle cadence schedules. Scans
// of one key coalesce: a request while one is queued joins it, a request while
// one runs queues at most one more.
//
// Where the build can watch a tree recursively (watch.Available), a
// worktree is scanned when a file in it changes instead of by the clock, which
// then only sweeps it once every longest idle interval in case an event was
// lost unreported.
//
// A scan holds no database connection while git runs. Within this process the
// scans of one key run one at a time, so they write in the order they read git.
// Two gavel processes sharing the database are not serialized against each
// other: each scans on its own schedule, the second to write an identical
// result writes nothing (Store.ApplyRefs), and an older result that lands after
// a newer one is replaced by the next scan, which the change it reports
// schedules within the idle interval.
type Tracker struct {
	store              *Store
	snapshots          snapshots
	ctx                context.Context
	hot, idle, maxIdle time.Duration
	debounce           time.Duration
	sem                chan struct{}
	resolve            singleflight.Group
	watcher            *metadataWatcher
	// folders is the running file-event stream, and foldersRetryAt when a start
	// that failed may be tried again. Only the cadence goroutine touches them.
	folders        *watch.Folders
	foldersRetryAt time.Time
	shadow         *shadowIndexes // nil without Options.ShadowDir
	// background holds the background scans enqueue started.
	background sync.WaitGroup

	mu      sync.Mutex
	repos   map[string]*trackedRepo // by root dir
	byDir   map[string]*trackedRepo // by the directory a caller named
	jobs    map[jobKey]*jobState
	scans   map[jobKey]chan struct{} // held while a scan of the key runs
	focus   map[string]time.Time     // worktree path → lease expiry
	active  []string                 // directories agents are working in
	watched []watchedRoot            // worktrees file events cover
	rewatch bool                     // a watched worktree moved: the stream must be restarted
	started bool
	// closed stops enqueue from starting background scans.
	closed bool
	// unlocatable remembers directories that are not in a git repository.
	unlocatable map[string]locateFailure
}

type locateFailure struct {
	err   error
	until time.Time
}

type trackedRepo struct {
	id        uuid.UUID
	root      string
	commonDir string
	// worktrees are the live, non-prunable worktree paths of the last ref
	// scan; status/refs are when each is next due.
	worktrees []string
	status    map[string]*pollSchedule
	refs      pollSchedule
}

// schedule is path's status schedule, created on first use. The tracker's lock
// must be held.
func (r *trackedRepo) schedule(path string) *pollSchedule {
	schedule := r.status[path]
	if schedule == nil {
		schedule = &pollSchedule{}
		r.status[path] = schedule
	}
	return schedule
}

// jobKey names a scan: the repo's refs when worktree is "", else one
// worktree's status.
type jobKey struct {
	root     string
	worktree string
}

// jobState is a key's background scan: running from enqueue until its drain
// returns, started while it holds a slot, pending when requested again after
// it started.
type jobState struct {
	running, started, pending bool
}

func NewTracker(opts Options) *Tracker {
	t := &Tracker{
		store: opts.Store, ctx: opts.Context, hot: opts.Hot, idle: opts.Idle, maxIdle: opts.MaxIdle, debounce: opts.Debounce,
		repos: map[string]*trackedRepo{}, byDir: map[string]*trackedRepo{}, jobs: map[jobKey]*jobState{},
		scans: map[jobKey]chan struct{}{}, focus: map[string]time.Time{}, unlocatable: map[string]locateFailure{},
	}
	t.folders = watch.NewFolders(t.fileEvents)
	if t.ctx == nil {
		t.ctx = context.Background()
	}
	if opts.ShadowDir != "" {
		t.shadow = &shadowIndexes{dir: opts.ShadowDir}
	}
	if t.hot == 0 {
		t.hot = DefaultHot
	}
	if t.idle == 0 {
		t.idle = DefaultIdle
	}
	if t.maxIdle == 0 {
		t.maxIdle = DefaultMaxIdle
	}
	if t.debounce == 0 {
		t.debounce = DefaultDebounce
	}
	concurrency := opts.Concurrency
	if concurrency == 0 {
		concurrency = DefaultConcurrency
	}
	t.sem = make(chan struct{}, concurrency)
	return t
}

// Store is the tracker's store, for reads that need no scheduling.
func (t *Tracker) Store() *Store {
	return t.store
}

// Start begins watching .git metadata and the hot/idle cadence. Repos are
// added as callers Track them. It stops when the tracker's context ends.
func (t *Tracker) Start() error {
	if t.shadow != nil {
		if err := t.shadow.validate(); err != nil {
			return err
		}
	}
	rebuilt, err := t.store.EnsureOverview(t.ctx)
	if err != nil {
		return err
	}
	if rebuilt {
		logger.Infof("git state: rebuilt the worktree overview after crash recovery emptied it")
	}
	watcher := newMetadataWatcher(t)
	t.mu.Lock()
	t.watcher, t.started = watcher, true
	repos := make([]*trackedRepo, 0, len(t.repos))
	for _, repo := range t.repos {
		repos = append(repos, repo)
	}
	t.mu.Unlock()
	for _, repo := range repos {
		if err := watcher.add(repo); err != nil {
			return err
		}
	}
	if !watch.Available {
		logger.Infof("git state: this build cannot watch worktrees for file events (it needs macOS and cgo); their status is polled")
	}
	go watcher.run(t.ctx)
	go t.cadence()
	return nil
}

// Track registers the repository containing dir and returns its id. A
// repository an earlier process scanned is registered with the rows that
// process stored, so a read that follows returns at once; the cadence, which
// finds every key of a newly tracked repository due, rescans it in the
// background, and each change it finds is announced on ChangeChannel. Only a
// repository with no stored rows is scanned before Track returns: there is
// nothing to show for it otherwise.
func (t *Tracker) Track(ctx context.Context, dir string) (uuid.UUID, error) {
	dir = filepath.Clean(dir)
	t.mu.Lock()
	repo := t.byDir[dir]
	t.mu.Unlock()
	if repo != nil {
		return repo.id, nil
	}
	v, err, _ := t.resolve.Do(dir, func() (any, error) {
		return t.register(ctx, dir)
	})
	if err != nil {
		return uuid.Nil, err
	}
	return v.(*trackedRepo).id, nil
}

func (t *Tracker) register(ctx context.Context, dir string) (*trackedRepo, error) {
	t.mu.Lock()
	failed, ok := t.unlocatable[dir]
	t.mu.Unlock()
	if ok && time.Now().Before(failed.until) {
		return nil, failed.err
	}
	loc, err := locateRepo(ctx, dir)
	if err != nil {
		// Remembered for a while: a directory that is not a git work tree would
		// otherwise run git again on every read that names it.
		t.mu.Lock()
		t.unlocatable[dir] = locateFailure{err: err, until: time.Now().Add(t.idle)}
		t.mu.Unlock()
		return nil, err
	}
	t.mu.Lock()
	repo, known := t.repos[loc.RootDir]
	t.mu.Unlock()
	if !known {
		id, err := t.store.EnsureRepo(ctx, loc.RootDir, loc.CommonDir)
		if err != nil {
			return nil, err
		}
		repo = &trackedRepo{id: id, root: loc.RootDir, commonDir: loc.CommonDir, status: map[string]*pollSchedule{}}
		if repo.worktrees, err = t.store.LiveWorktrees(ctx, id); err != nil {
			return nil, err
		}
		if len(repo.worktrees) == 0 {
			// A failed scan is recorded on the repo's rows (State.Error,
			// Worktree.StatusError) for readers to show; the repo is tracked
			// regardless, so the cadence and watcher retry it instead of every read.
			if err := t.scanRepo(ctx, repo); err != nil {
				logger.Warnf("git state: first scan of %s: %v", loc.RootDir, err)
			}
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if existing, ok := t.repos[loc.RootDir]; ok {
		repo = existing
	} else {
		t.repos[loc.RootDir] = repo
		trackedRepos.Set(float64(len(t.repos)))
		if t.started {
			if err := t.watcher.add(repo); err != nil {
				return nil, err
			}
		}
	}
	t.byDir[dir] = repo
	return repo, nil
}

// scanRepo scans refs and then the status of every worktree.
func (t *Tracker) scanRepo(ctx context.Context, repo *trackedRepo) error {
	if _, err := t.runRefs(ctx, repo); err != nil {
		return err
	}
	var errs []error
	for _, path := range t.worktreesOf(repo) {
		if err := t.runStatus(ctx, repo, path); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Touch schedules an immediate rescan of the refs of the repository owning
// path and of the worktree at or above path: what a server-side git mutation
// calls once it has changed either. A path no tracked repository owns has no
// rows to refresh.
func (t *Tracker) Touch(path string) {
	repo, worktree := t.owner(path)
	if repo == nil {
		logger.Debugf("git state: touch of untracked path %s", path)
		return
	}
	t.enqueue(jobKey{root: repo.root}, sourceTouch)
	if worktree != "" {
		t.enqueue(jobKey{root: repo.root, worktree: worktree}, sourceTouch)
	}
}

// Focus marks the worktree at path as being looked at until ttl passes, so its
// status is rescanned at the hot cadence; renewing the lease extends it.
func (t *Tracker) Focus(path string, ttl time.Duration) {
	repo, worktree := t.owner(path)
	if repo == nil || worktree == "" {
		return
	}
	t.mu.Lock()
	expired := t.focus[worktree].Before(time.Now())
	t.focus[worktree] = time.Now().Add(ttl)
	t.mu.Unlock()
	if expired {
		t.enqueue(jobKey{root: repo.root, worktree: worktree}, sourceFocus)
	}
}

// SetActive replaces the directories agents are working in; the worktrees
// containing them are rescanned at the hot cadence.
func (t *Tracker) SetActive(dirs []string) {
	cleaned := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if dir != "" {
			cleaned = append(cleaned, filepath.Clean(dir))
		}
	}
	t.mu.Lock()
	t.active = cleaned
	t.mu.Unlock()
}

// owner finds the tracked repo owning path and the live worktree containing
// it, the deepest one when worktrees nest.
func (t *Tracker) owner(path string) (*trackedRepo, string) {
	path = filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var (
		owner *trackedRepo
		best  string
	)
	for _, repo := range t.repos {
		for _, wt := range repo.worktrees {
			if pathWithin(path, wt) && len(wt) > len(best) {
				owner, best = repo, wt
			}
		}
		if owner == nil && pathWithin(path, repo.commonDir) {
			owner = repo
		}
	}
	return owner, best
}

func (t *Tracker) worktreesOf(repo *trackedRepo) []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string(nil), repo.worktrees...)
}

// lockScan waits for this process's running scan of key, so the scans of one
// key never overlap; the returned func ends the caller's turn.
func (t *Tracker) lockScan(ctx context.Context, key jobKey) (func(), error) {
	t.mu.Lock()
	turn := t.scans[key]
	if turn == nil {
		turn = make(chan struct{}, 1)
		t.scans[key] = turn
	}
	t.mu.Unlock()
	select {
	case turn <- struct{}{}:
		return func() { <-turn }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// runRefs scans the repo's refs and reports whether its rows changed.
func (t *Tracker) runRefs(ctx context.Context, repo *trackedRepo) (bool, error) {
	unlock, err := t.lockScan(ctx, jobKey{root: repo.root})
	if err != nil {
		return false, err
	}
	defer unlock()
	start := time.Now()
	result, scanErr := scanRefs(ctx, t.store, repo.id, repo.root)
	observeSince(refsScanDuration.WithLabelValues(scanResult(result.Changed, scanErr)), start)
	t.mu.Lock()
	repo.refs.record(time.Now(), result.Changed, t.idle, t.maxIdle)
	t.mu.Unlock()
	if scanErr != nil {
		if recordErr := t.store.RecordError(ctx, repo.id, scanErr); recordErr != nil {
			return false, errors.Join(scanErr, recordErr)
		}
		return false, fmt.Errorf("scan refs of %s: %w", repo.root, scanErr)
	}
	live := make([]string, 0, len(result.Worktrees))
	for _, wt := range result.Worktrees {
		if !wt.Prunable {
			live = append(live, filepath.Clean(wt.Path))
		}
	}
	t.mu.Lock()
	gone := repo.worktrees
	repo.worktrees = live
	t.mu.Unlock()
	var removals []error
	if t.shadow != nil {
		for _, path := range gone {
			if !slices.Contains(live, path) {
				removals = append(removals, t.shadow.remove(ctx, path))
			}
		}
	}
	return result.Changed, errors.Join(removals...)
}

// scanCopied scans the status of the worktree at path against its index copy
// when the tracker keeps copies and git.shadowIndex is on, else, or when the
// copy is not one the worktree can be scanned against, against its own index.
// copied is whether the scan was meant for a copy, even one it failed to get.
func (t *Tracker) scanCopied(ctx context.Context, repo *trackedRepo, path string, config pollConfig) (changed, copied bool, err error) {
	var held shadowCopy
	if copied = t.shadow != nil && config.ShadowIndex; copied {
		if held, err = t.shadow.acquire(ctx, path); err != nil {
			return false, true, err
		}
		copied = held.index != ""
	}
	changed, err = scanStatus(ctx, t.store, repo.id, path, config.git(held.index))
	return changed, copied, errors.Join(err, held.release(err))
}

// repeatedFailure is a status scan failing the way its last scan did: the
// worktree's row already says so, and saying it again in the log every cycle
// buries what is new.
type repeatedFailure struct{ error }

func (f repeatedFailure) Unwrap() error { return f.error }

func (t *Tracker) runStatus(ctx context.Context, repo *trackedRepo, path string) error {
	unlock, err := t.lockScan(ctx, jobKey{root: repo.root, worktree: path})
	if err != nil {
		return err
	}
	defer unlock()
	// Cleared before git reads anything: a file event during the scan may be
	// for a change it did not see, and marks the worktree for the next one.
	t.mu.Lock()
	schedule := repo.schedule(path)
	schedule.dirty = false
	t.mu.Unlock()
	config := currentPollConfig()
	start := time.Now()
	changed, copied, err := t.scanCopied(ctx, repo, path, config)
	observeSince(statusScanDuration.WithLabelValues(
		scanResult(changed, err), strconv.FormatBool(config.FSMonitor), strconv.FormatBool(config.UntrackedCache),
		strconv.FormatBool(copied),
	), start)
	t.mu.Lock()
	schedule.record(time.Now(), changed, t.idle, t.maxIdle)
	// A scan that failed has not seen the change it was started for.
	schedule.dirty = schedule.dirty || err != nil
	t.mu.Unlock()
	if err == nil {
		return nil
	}
	err = fmt.Errorf("scan status of %s: %w", path, err)
	recorded, recordErr := t.store.RecordStatusError(ctx, repo.id, path, err)
	if recordErr != nil {
		return errors.Join(err, recordErr)
	}
	if !recorded {
		return repeatedFailure{err}
	}
	return err
}

// enqueue runs the scan named key in the background. A request while that
// scan still waits for a slot joins it, since it has yet to read anything;
// one while it runs schedules it once more after.
func (t *Tracker) enqueue(key jobKey, source string) {
	scansEnqueued.WithLabelValues(jobKind(key), source).Inc()
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	state := t.jobs[key]
	if state == nil {
		state = &jobState{}
		t.jobs[key] = state
	}
	if state.running {
		state.pending = state.pending || state.started
		t.mu.Unlock()
		return
	}
	state.running = true
	t.background.Add(1)
	t.mu.Unlock()
	go func() {
		defer t.background.Done()
		t.drain(key, state)
	}()
}

// Close stops starting background scans and returns once those running have finished.
func (t *Tracker) Close() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
	t.background.Wait()
}

func (t *Tracker) drain(key jobKey, state *jobState) {
	for {
		queued := time.Now()
		select {
		case t.sem <- struct{}{}:
		case <-t.ctx.Done():
			return
		}
		if t.ctx.Err() != nil {
			// The slot and the context's end were both ready.
			<-t.sem
			return
		}
		observeSince(scanQueueWait.WithLabelValues(jobKind(key)), queued)
		t.mu.Lock()
		state.started = true
		t.mu.Unlock()
		scansInFlight.Inc()
		t.run(key)
		scansInFlight.Dec()
		<-t.sem
		t.mu.Lock()
		state.started = false
		if !state.pending {
			state.running = false
			t.mu.Unlock()
			return
		}
		state.pending = false
		t.mu.Unlock()
	}
}

func (t *Tracker) run(key jobKey) {
	t.mu.Lock()
	repo := t.repos[key.root]
	t.mu.Unlock()
	if repo == nil {
		return
	}
	// The scan finishes even if the tracker's context ends meanwhile, rather than being
	// cancelled partway through its queries.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.ctx), scanTimeout)
	defer cancel()
	var err error
	if key.worktree == "" {
		var changed bool
		if changed, err = t.runRefs(ctx, repo); changed {
			// A moved HEAD changes what is uncommitted; a new worktree has no
			// status yet.
			for _, path := range t.worktreesOf(repo) {
				t.enqueue(jobKey{root: repo.root, worktree: path}, sourceRefs)
			}
		}
	} else if slices.Contains(t.worktreesOf(repo), key.worktree) {
		// A worktree that left the repository while its scan was queued has no
		// status to keep.
		err = t.runStatus(ctx, repo, key.worktree)
	}
	switch {
	case err == nil || errors.Is(err, context.Canceled):
	case errors.As(err, &repeatedFailure{}):
		logger.Debugf("git state: %v", err)
	default:
		logger.Warnf("git state: %v", err)
	}
}

// cadence keeps the file-event stream on the live worktrees and schedules the
// scans that are due: see due.
func (t *Tracker) cadence() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-t.ctx.Done():
			t.folders.Close()
			return
		case now := <-ticker.C:
			if moved := t.folders.Moved(); len(moved) > 0 {
				t.fileEvents(moved)
			}
			t.syncWorktreeEvents(now)
			for _, scan := range t.due(now) {
				t.enqueue(scan.key, scan.source)
			}
		}
	}
}

// dueScan is a scan the cadence found due and what made it so.
type dueScan struct {
	key    jobKey
	source string
}

// due lists the scans whose time has come: a repo's refs once their backed-off
// idle interval ends, or every hot interval while one of its worktrees is
// focused; a worktree's status as statusDue decides.
func (t *Tracker) due(now time.Time) []dueScan {
	t.mu.Lock()
	defer t.mu.Unlock()
	var scans []dueScan
	counts := map[string]int{cadenceHot: 0, cadenceIdle: 0, cadenceBackoff: 0}
	hot := t.hotLocked(now)
	watched := make(map[string]bool, len(t.watched))
	for _, root := range t.watched {
		watched[root.Path] = true
	}
	// A scan is last scanned when it finishes, so one queued or running longer
	// than a tick still looks due; asking for it again would run it twice.
	underway := func(key jobKey) bool {
		state := t.jobs[key]
		return state != nil && state.running
	}
	for _, repo := range t.repos {
		refsDue := !now.Before(repo.refs.next)
		if t.focusedLocked(repo, now) {
			refsDue = now.Sub(repo.refs.last) >= t.hot
		}
		if refsDue && !underway(jobKey{root: repo.root}) {
			scans = append(scans, dueScan{key: jobKey{root: repo.root}, source: sourceCadence})
		}
		for _, path := range repo.worktrees {
			schedule := repo.schedule(path)
			switch {
			case hot[path]:
				counts[cadenceHot]++
			case schedule.streak > 0:
				counts[cadenceBackoff]++
			default:
				counts[cadenceIdle]++
			}
			key := jobKey{root: repo.root, worktree: path}
			heat := worktreeHeat{focused: t.focus[path].After(now), hot: hot[path], watched: watched[path]}
			if source := t.statusDue(now, schedule, heat); source != "" && !underway(key) {
				scans = append(scans, dueScan{key: key, source: source})
			}
		}
	}
	for cadence, count := range counts {
		trackedWorktrees.WithLabelValues(cadence).Set(float64(count))
	}
	return scans
}

// worktreeHeat is why a worktree's status might be scanned ahead of its idle
// interval: someone is looking at it (focused), it is focused or an agent
// works in it (hot), and whether file events cover it (watched).
type worktreeHeat struct {
	focused, hot, watched bool
}

// statusDue names what makes a worktree's status scan due at now, "" while
// nothing does.
//
// A worktree file events do not cover is polled: every hot interval while it
// is focused; at the hot interval after a change, doubling per unchanged scan
// up to the idle interval, while an agent works in it; otherwise once its
// backed-off idle interval ends.
//
// A watched worktree is scanned once an event reported a change in it, at
// those same intervals. One that is neither focused nor an agent's doubles up
// to the longest idle interval instead: events cannot tell an ignored file from
// a tracked one, and a worktree whose build output churns all day would
// otherwise be scanned every minute where the clock alone had backed off to
// every half hour. With no event it is only swept (pollSchedule.sweep).
func (t *Tracker) statusDue(now time.Time, schedule *pollSchedule, heat worktreeHeat) string {
	since := now.Sub(schedule.last)
	var early bool
	switch {
	case heat.watched && !schedule.dirty:
	case heat.focused:
		early = since >= t.hot
	case heat.hot:
		// A live agent session is mostly an idle one: measured over four hours
		// with three agent worktrees hot, 7,010 of 7,031 status scans found
		// nothing changed.
		early = since >= backoff(t.hot, max(t.hot, t.idle), schedule.streak)
	case heat.watched:
		early = since >= backoff(t.hot, t.maxIdle, schedule.streak)
	}
	switch {
	case early && heat.watched:
		return sourceEvents
	case early:
		return sourceCadence
	case heat.watched && !now.Before(schedule.sweep):
		return sourceCadence
	case !heat.watched && !heat.hot && !now.Before(schedule.next):
		return sourceCadence
	}
	return ""
}

// hotLocked is the set of worktrees rescanned at the hot cadence: the focused
// ones, and for each directory an agent works in, the deepest live worktree
// containing it. A session in a worktree nested inside another checkout (say
// repo/.claude/worktrees/x) heats only that worktree, not the checkout around
// it, whose status the session does not change.
func (t *Tracker) hotLocked(now time.Time) map[string]bool {
	hot := map[string]bool{}
	for path, until := range t.focus {
		if until.After(now) {
			hot[path] = true
		}
	}
	for _, dir := range t.active {
		var deepest string
		for _, repo := range t.repos {
			for _, wt := range repo.worktrees {
				if pathWithin(dir, wt) && len(wt) > len(deepest) {
					deepest = wt
				}
			}
		}
		if deepest != "" {
			hot[deepest] = true
		}
	}
	return hot
}

// focusedLocked reports whether someone is looking at one of repo's worktrees.
func (t *Tracker) focusedLocked(repo *trackedRepo, now time.Time) bool {
	for _, path := range repo.worktrees {
		if t.focus[path].After(now) {
			return true
		}
	}
	return false
}

// pathWithin reports whether path is root or below it.
func pathWithin(path, root string) bool {
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}
