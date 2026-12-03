package gitstate

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Scan results, the result label of the scan histograms.
const (
	resultChanged   = "changed"
	resultUnchanged = "unchanged"
	resultError     = "error"
)

// Scan triggers, the source label of gavel_git_scans_enqueued_total.
const (
	sourceCadence = "cadence"
	sourceWatch   = "watch"
	sourceTouch   = "touch"
	sourceFocus   = "focus"
	// sourceRefs is a ref scan that found changed refs rescanning every worktree.
	sourceRefs = "refs"
	// sourceEvents is a file event in a worktree.
	sourceEvents = "events"
)

// File event kinds, the kind label of gavel_git_file_events_total: a change in
// a watched worktree, lost events calling for a rescan, or a change that is no
// worktree's (under .git, or outside every watched worktree).
const (
	eventChange  = "change"
	eventRescan  = "rescan"
	eventIgnored = "ignored"
)

// Worktree cadences, the cadence label of gavel_git_tracked_worktrees: hot
// (focused or agent-active), idle at the base interval, or backed off after
// unchanged scans.
const (
	cadenceHot     = "hot"
	cadenceIdle    = "idle"
	cadenceBackoff = "backoff"
)

// scanBuckets span a fingerprint-only status scan of a small worktree (a few
// ms) to a cold ref scan comparing many branches (tens of seconds).
var scanBuckets = prometheus.ExponentialBuckets(0.002, 2, 15)

var (
	refsScanDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gavel_git_refs_scan_duration_seconds",
		Help:    "Duration of a repository ref scan, by result (changed, unchanged, error).",
		Buckets: scanBuckets,
	}, []string{"result"})
	statusScanDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gavel_git_status_scan_duration_seconds",
		Help:    "Duration of a worktree status scan, by result, the git.fsmonitor / git.untrackedCache properties it ran with, and whether it read a copy of the worktree's index.",
		Buckets: scanBuckets,
	}, []string{"result", "fsmonitor", "untracked_cache", "shadow_index"})
	gitCommandDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gavel_git_command_duration_seconds",
		Help:    "Duration of a git command a scan ran, by subcommand and whether core.fsmonitor was on.",
		Buckets: scanBuckets,
	}, []string{"command", "fsmonitor"})
	scanQueueWait = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gavel_git_scan_queue_wait_seconds",
		Help:    "Time a background scan waited for one of the tracker's concurrency slots, by kind (refs, status).",
		Buckets: scanBuckets,
	}, []string{"kind"})
	scansEnqueued = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gavel_git_scans_enqueued_total",
		Help: "Background scans requested, by kind (refs, status) and source (cadence, watch, touch, focus, refs, events); a request for a scan already queued joins it.",
	}, []string{"kind", "source"})
	fileEventsReceived = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gavel_git_file_events_total",
		Help: "File events received from the watched worktrees, by kind (change, rescan, ignored).",
	}, []string{"kind"})
	watchedWorktrees = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gavel_git_watched_worktrees",
		Help: "Worktrees covered by file events, which are scanned when they change; 0 when every worktree is polled.",
	})
	scansInFlight = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gavel_git_scans_in_flight",
		Help: "Background scans holding a concurrency slot.",
	})
	rangesComputed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gavel_git_ranges_computed_total",
		Help: "Base/head comparisons computed because no cached git_range_stats row had them.",
	}, nil)
	trackedRepos = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gavel_git_tracked_repos",
		Help: "Repositories the tracker keeps current.",
	})
	trackedWorktrees = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gavel_git_tracked_worktrees",
		Help: "Live worktrees of the tracked repositories, by cadence (hot, idle, backoff).",
	}, []string{"cadence"})
	readDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gavel_git_read_duration_seconds",
		Help:    "Duration of a read of the stored git state, by operation (states, files).",
		Buckets: prometheus.ExponentialBuckets(0.0005, 2, 15),
	}, []string{"op"})
)

// The ranges counter has no labels, so its one series is created up front: a
// scrape sees it at 0 before the first range is computed instead of missing it.
func init() { rangesComputed.WithLabelValues() }

// ResetMetrics clears recorded git activity without changing live tracker state.
func ResetMetrics() {
	refsScanDuration.Reset()
	statusScanDuration.Reset()
	gitCommandDuration.Reset()
	scanQueueWait.Reset()
	scansEnqueued.Reset()
	fileEventsReceived.Reset()
	rangesComputed.Reset()
	rangesComputed.WithLabelValues()
	readDuration.Reset()
}

func scanResult(changed bool, err error) string {
	switch {
	case err != nil:
		return resultError
	case changed:
		return resultChanged
	default:
		return resultUnchanged
	}
}

func jobKind(key jobKey) string {
	if key.worktree == "" {
		return "refs"
	}
	return "status"
}

func observeSince(observer prometheus.Observer, start time.Time) {
	observer.Observe(time.Since(start).Seconds())
}

// observeGitCommand records how long git took to run args, labelled by the
// subcommand: the first argument after the global options.
func observeGitCommand(args []string, start time.Time) {
	command := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-c" || args[i] == "-C":
			i++
		case strings.HasPrefix(args[i], "-"):
		default:
			command = args[i]
		}
		if command != "" {
			break
		}
	}
	fsmonitor := strconv.FormatBool(slices.Contains(args, "core.fsmonitor=true"))
	observeSince(gitCommandDuration.WithLabelValues(command, fsmonitor), start)
}
