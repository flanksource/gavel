// Package goroutines summarizes a Go goroutine dump for a log: goroutines
// that share a stack collapse into one bucket with a count, the runtime's
// parking frames are dropped, and stacks that never enter the code in focus
// (an ssh read loop, an idle HTTP server) are counted, not printed. The full
// dump belongs in the run's process trace; this is what a reader of the log
// needs to see where the run is stuck.
package goroutines

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/maruel/panicparse/v2/stack"
)

// DefaultMaxFrames is how many of a stack's innermost frames Write prints.
const DefaultMaxFrames = 8

type Options struct {
	// Focus are the import-path prefixes of the code worth reading, such as
	// "github.com/flanksource/". A stack with no frame in focus, its creator
	// included, is hidden. With no focus every stack is shown.
	Focus []string
}

// Frame is one call of a stack: its function and, as the dump prints it, its
// file's directory and name.
type Frame struct {
	Func string
	File string
	Line int
}

// Bucket is the goroutines that share a stack, ignoring argument values.
type Bucket struct {
	Count int
	State string
	// WaitMin and WaitMax are the range of minutes its goroutines have waited,
	// zero when the dump gives none.
	WaitMin, WaitMax int
	// Frames are innermost first, the runtime's parking frames dropped.
	Frames    []Frame
	CreatedBy string
	Focused   bool
}

type Summary struct {
	Goroutines int
	// Shown are the stacks in focus, running ones first, then by count.
	Shown []Bucket
	// Hidden are the stacks that never enter the code in focus.
	Hidden []Bucket
	// Unchanged counts the stacks in focus left out of Shown because an
	// earlier capture, UnchangedSince, showed them with the same count.
	Unchanged      int
	UnchangedSince string
	// Rest is the text of the dump that belongs to no goroutine.
	Rest string
}

var createdIn = regexp.MustCompile(` in goroutine \d+$`)

// Summarize parses dump, as runtime/pprof's debug=2 profile or a panic prints
// it, into buckets of goroutines sharing a stack.
func Summarize(dump string, opts Options) (Summary, error) {
	goroutines, rest, err := parse(dump)
	if err != nil {
		return Summary{}, err
	}
	// Buckets key on what Write prints: argument values and the creating
	// goroutine's id differ between goroutines doing the same thing.
	var order []string
	buckets := map[string]*Bucket{}
	for _, g := range goroutines {
		bucket := newBucket(g, opts.Focus)
		key := bucket.signature()
		if b, ok := buckets[key]; ok {
			b.Count++
			b.WaitMin, b.WaitMax = min(b.WaitMin, bucket.WaitMin), max(b.WaitMax, bucket.WaitMax)
			continue
		}
		buckets[key] = &bucket
		order = append(order, key)
	}
	summary := Summary{Goroutines: len(goroutines), Rest: rest}
	for _, key := range order {
		bucket := *buckets[key]
		if bucket.Focused || len(opts.Focus) == 0 {
			summary.Shown = append(summary.Shown, bucket)
		} else {
			summary.Hidden = append(summary.Hidden, bucket)
		}
	}
	sortBuckets(summary.Shown)
	sortBuckets(summary.Hidden)
	return summary, nil
}

// parse reads every goroutine of dump, which may hold several dumps with other
// output between them, and returns that other output.
func parse(dump string) ([]*stack.Goroutine, string, error) {
	var goroutines []*stack.Goroutine
	var rest strings.Builder
	for in := io.Reader(strings.NewReader(dump)); ; {
		snapshot, suffix, err := stack.ScanSnapshot(in, &rest, &stack.Opts{})
		if snapshot != nil {
			goroutines = append(goroutines, snapshot.Goroutines...)
		}
		switch {
		case err != nil && !errors.Is(err, io.EOF):
			return nil, "", fmt.Errorf("parse goroutine dump: %w", err)
		case err != nil && len(suffix) == 0:
			if len(goroutines) == 0 {
				return nil, "", errors.New("parse goroutine dump: it holds no goroutine")
			}
			return goroutines, rest.String(), nil
		}
		// The suffix is only what the scan had buffered past the snapshot.
		in = io.MultiReader(bytes.NewReader(suffix), in)
	}
}

func newBucket(g *stack.Goroutine, focus []string) Bucket {
	bucket := Bucket{Count: 1, State: g.State, WaitMin: g.SleepMin, WaitMax: g.SleepMax}
	calls := g.Stack.Calls
	for len(calls) > 1 && parking(calls[0].Func.ImportPath) {
		calls = calls[1:]
	}
	for _, call := range calls {
		bucket.Frames = append(bucket.Frames, Frame{Func: call.Func.Complete, File: call.DirSrc, Line: call.Line})
		bucket.Focused = bucket.Focused || inFocus(call.Func.Complete, focus)
	}
	if created := g.CreatedBy.Calls; len(created) > 0 {
		bucket.CreatedBy = createdIn.ReplaceAllString(created[0].Func.Complete, "")
		bucket.Focused = bucket.Focused || inFocus(bucket.CreatedBy, focus)
	}
	return bucket
}

// parking is the runtime code a goroutine parks in (gopark, chanrecv,
// semacquire, pollWait), which every waiting stack shares.
func parking(importPath string) bool {
	return importPath == "runtime" || strings.HasPrefix(importPath, "internal/")
}

func inFocus(fn string, focus []string) bool {
	for _, prefix := range focus {
		if strings.HasPrefix(fn, prefix) {
			return true
		}
	}
	return false
}

func sortBuckets(buckets []Bucket) {
	sort.SliceStable(buckets, func(i, j int) bool {
		if ri, rj := running(buckets[i]), running(buckets[j]); ri != rj {
			return ri
		}
		if buckets[i].Count != buckets[j].Count {
			return buckets[i].Count > buckets[j].Count
		}
		return buckets[i].WaitMax > buckets[j].WaitMax
	})
}

func running(b Bucket) bool { return b.State == "running" || b.State == "runnable" }

// signature is the bucket's stack, state and creator, without its count or
// waits.
func (b Bucket) signature() string {
	var key strings.Builder
	fmt.Fprintf(&key, "%s|%s|", b.State, b.CreatedBy)
	for _, frame := range b.Frames {
		fmt.Fprintf(&key, "%s:%d,", frame.Func, frame.Line)
	}
	return key.String()
}

// Since keeps in Shown only the stacks that are new, or hold a different
// count, since prev, the capture label names; the rest are counted as
// unchanged. Waits are ignored: a stuck goroutine's wait grows between
// captures while it stays stuck.
func (s Summary) Since(prev Summary, label string) Summary {
	before := map[string]int{}
	for _, b := range prev.Shown {
		before[b.signature()] = b.Count
	}
	since := s
	since.Shown, since.Unchanged, since.UnchangedSince = nil, 0, label
	for _, b := range s.Shown {
		if count, ok := before[b.signature()]; ok && count == b.Count {
			since.Unchanged++
			continue
		}
		since.Shown = append(since.Shown, b)
	}
	return since
}

// Write prints the summary with each shown stack's DefaultMaxFrames
// innermost frames.
func (s Summary) Write(w io.Writer) { s.WriteFrames(w, DefaultMaxFrames) }

func (s Summary) WriteFrames(w io.Writer, maxFrames int) {
	hidden := 0
	for _, b := range s.Hidden {
		hidden += b.Count
	}
	fmt.Fprintf(w, "goroutines: %d in %s", s.Goroutines, plural(len(s.Shown)+s.Unchanged+len(s.Hidden), "stack"))
	if len(s.Hidden) > 0 {
		fmt.Fprintf(w, "; %d parked in library code (%s) not shown", hidden, plural(len(s.Hidden), "stack"))
	}
	if s.Unchanged > 0 {
		fmt.Fprintf(w, "; %s unchanged since %s not shown", plural(s.Unchanged, "stack"), s.UnchangedSince)
	}
	fmt.Fprintln(w)
	for _, b := range s.Shown {
		fmt.Fprintf(w, "  %d× %s%s", b.Count, b.State, wait(b))
		if b.CreatedBy != "" {
			fmt.Fprintf(w, "  created by %s", b.CreatedBy)
		}
		fmt.Fprintln(w)
		frames := b.Frames
		if len(frames) > maxFrames {
			frames = frames[:maxFrames]
		}
		for _, frame := range frames {
			fmt.Fprintf(w, "      %s  %s:%d\n", frame.Func, frame.File, frame.Line)
		}
		if more := len(b.Frames) - len(frames); more > 0 {
			fmt.Fprintf(w, "      … %s\n", plural(more, "more frame"))
		}
	}
}

func wait(b Bucket) string {
	switch {
	case b.WaitMax == 0:
		return ""
	case b.WaitMin == b.WaitMax:
		return fmt.Sprintf(", %s", plural(b.WaitMax, "minute"))
	default:
		return fmt.Sprintf(", %d-%d minutes", b.WaitMin, b.WaitMax)
	}
}

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
