package remote

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote/job"
)

// PushOptionPrefix namespaces the git push options a `gavel ssh serve` push
// reads; any other option is left to other hooks.
const PushOptionPrefix = "gavel."

// The push options that steer a push's run. Each selector option mirrors the
// Job field of the same JSON name and may be repeated, one value per option:
//
//	git push -o gavel.kind=test -o gavel.tags=smoke -o gavel.tags=gl gavel HEAD
const (
	PushOptionKind         = "gavel.kind"
	PushOptionFrameworks   = "gavel.frameworks"
	PushOptionLinters      = "gavel.linters"
	PushOptionTags         = "gavel.tags"
	PushOptionChangedFiles = "gavel.changedFiles"
	PushOptionPaths        = "gavel.paths"
	PushOptionFocus        = "gavel.focus"
	PushOptionTimeout      = "gavel.timeout"
	PushOptionExtraArgs    = "gavel.extraArgs"
	PushOptionBench        = "gavel.bench"
	// PushOptionGate runs the push's jobs before the push is accepted and
	// rejects it when one fails: gavel.gate=true.
	PushOptionGate = "gavel.gate"
	// PushOptionStore stores a linked checkout's snapshot under an offload
	// ref and runs nothing, for a later push to link: gavel.store=true.
	PushOptionStore = "gavel.store"
	// PushOptionLink checks a stored snapshot out beside the pushed source,
	// once per linked checkout: gavel.link=<path>=<repo>@<sha> (job.Link).
	PushOptionLink = "gavel.link"
)

// PushKinds are the job kinds a push server runs: the ones a push may name
// with gavel.kind, and the ones it runs for a push that names none.
type PushKinds struct {
	Known []string
	// Default runs when the push names no kind; empty makes gavel.kind required.
	Default []string
}

// BuiltinPushKinds runs gavel test then gavel lint.
var BuiltinPushKinds = PushKinds{Known: []string{job.KindTest, job.KindLint}, Default: []string{job.KindTest, job.KindLint}}

// isBuiltinKind is whether gavel itself knows which selectors kind reads.
func isBuiltinKind(kind string) bool { return kind == job.KindTest || kind == job.KindLint }

// PushRequest is what a push's gavel.* options ask the push server to run.
type PushRequest struct {
	// Kinds are the jobs to run, in order: the server's defaults unless the
	// push names them with gavel.kind.
	Kinds []string
	// Gate runs the jobs in pre-receive, rejecting the push when one fails.
	Gate bool
	// Steered is whether any option chose kinds or selectors.
	Steered bool
	// Store keeps the pushed offload refs for a later push to link and runs nothing.
	Store bool
	// Links are the stored snapshots to check out beside the pushed source.
	Links []job.Link
	// selectors holds every selector option; Jobs splits them by kind.
	selectors job.Job
}

// ParsePushOptions reads a push's options against the kinds the server runs.
// An unknown gavel.* option or kind, a repeated single-valued option, or a
// selector for a kind the push does not run fails, so a typo never runs a
// broader job than the pusher asked for.
func ParsePushOptions(options []string, kinds PushKinds) (PushRequest, error) {
	var req PushRequest
	scalars := map[string]bool{}
	setOnce := func(name string, target *string, value string) error {
		if scalars[name] {
			return fmt.Errorf("push option %s is given more than once", name)
		}
		scalars[name] = true
		*target = value
		return nil
	}
	for _, option := range options {
		name, value, ok := strings.Cut(option, "=")
		if !strings.HasPrefix(name, PushOptionPrefix) || option == "" {
			continue
		}
		if !ok {
			return PushRequest{}, fmt.Errorf("push option %q: want %s=<value>", option, name)
		}
		var err error
		s := &req.selectors
		switch name {
		case PushOptionKind:
			if !slices.Contains(kinds.Known, value) {
				return PushRequest{}, fmt.Errorf("push option %s=%q: this server runs %s", name, value, strings.Join(kinds.Known, ", "))
			}
			if !slices.Contains(req.Kinds, value) {
				req.Kinds = append(req.Kinds, value)
			}
		case PushOptionFrameworks:
			s.Frameworks = append(s.Frameworks, value)
		case PushOptionLinters:
			s.Linters = append(s.Linters, value)
		case PushOptionTags:
			s.Tags = append(s.Tags, value)
		case PushOptionChangedFiles:
			s.ChangedFiles = append(s.ChangedFiles, value)
		case PushOptionPaths:
			s.Paths = append(s.Paths, value)
		case PushOptionExtraArgs:
			s.ExtraArgs = append(s.ExtraArgs, value)
		case PushOptionFocus:
			err = setOnce(name, &s.Focus, value)
		case PushOptionTimeout:
			err = setOnce(name, &s.Timeout, value)
		case PushOptionBench:
			err = setOnce(name, &s.Bench, value)
		case PushOptionGate, PushOptionStore:
			var raw string
			target := map[string]*bool{PushOptionGate: &req.Gate, PushOptionStore: &req.Store}[name]
			if err = setOnce(name, &raw, value); err == nil {
				*target, err = parsePushBool(name, raw)
			}
			if err != nil {
				return PushRequest{}, err
			}
			continue
		case PushOptionLink:
			link, err := job.ParseLink(value)
			if err != nil {
				return PushRequest{}, fmt.Errorf("push option %s: %w", name, err)
			}
			if slices.ContainsFunc(req.Links, func(l job.Link) bool { return l.Path == link.Path }) {
				return PushRequest{}, fmt.Errorf("push option %s links %s more than once", name, link.Path)
			}
			req.Links = append(req.Links, link)
			continue
		default:
			return PushRequest{}, fmt.Errorf("unknown push option %s (known: %s)", name, strings.Join(knownPushOptions, ", "))
		}
		if err != nil {
			return PushRequest{}, err
		}
		req.Steered = true
	}
	if req.Store {
		if req.Steered || req.Gate || len(req.Links) > 0 {
			return PushRequest{}, fmt.Errorf("push option %s=true stores a snapshot and runs nothing: it takes no kinds, selectors, %s or %s", PushOptionStore, PushOptionGate, PushOptionLink)
		}
		return req, nil
	}
	if len(req.Kinds) == 0 {
		if len(kinds.Default) == 0 {
			return PushRequest{}, fmt.Errorf("push option %s is required: this server runs %s", PushOptionKind, strings.Join(kinds.Known, ", "))
		}
		req.Kinds = slices.Clone(kinds.Default)
	}
	for _, j := range req.Jobs() {
		validate := j.ValidateValues
		if isBuiltinKind(j.Kind) {
			validate = j.Validate
		}
		if err := validate(); err != nil {
			return PushRequest{}, fmt.Errorf("push options: %w", err)
		}
	}
	return req, req.checkKindSelectors()
}

var knownPushOptions = []string{
	PushOptionKind, PushOptionFrameworks, PushOptionLinters, PushOptionTags, PushOptionChangedFiles, PushOptionPaths,
	PushOptionFocus, PushOptionTimeout, PushOptionExtraArgs, PushOptionBench, PushOptionGate, PushOptionStore, PushOptionLink,
}

func parsePushBool(name, value string) (bool, error) {
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, fmt.Errorf("push option %s=%q: must be true or false", name, value)
}

// checkKindSelectors refuses a selector that only the kind the push does not
// run reads. A server-defined kind gets every selector, so it reads them all.
func (r PushRequest) checkKindSelectors() error {
	s := r.selectors
	runs := func(kind string) bool {
		return slices.ContainsFunc(r.Kinds, func(k string) bool { return k == kind || !isBuiltinKind(k) })
	}
	switch {
	case !runs(job.KindTest) && (len(s.Frameworks) > 0 || s.Focus != "" || len(s.ExtraArgs) > 0 || s.Bench != ""):
		return fmt.Errorf("push options %s, %s, %s and %s select tests, but the push runs only %v: add -o %s=%s",
			PushOptionFrameworks, PushOptionFocus, PushOptionExtraArgs, PushOptionBench, r.Kinds, PushOptionKind, job.KindTest)
	case !runs(job.KindLint) && len(s.Linters) > 0:
		return fmt.Errorf("push option %s selects linters, but the push runs only %v: add -o %s=%s",
			PushOptionLinters, r.Kinds, PushOptionKind, job.KindLint)
	}
	return nil
}

// Jobs are the push's jobs in Kinds order, each with the selectors its kind
// reads: a server-defined kind gets them all. Their SHA and Ref are unset: the
// push server fills in each ref update.
func (r PushRequest) Jobs() []job.Job {
	s := r.selectors
	jobs := make([]job.Job, 0, len(r.Kinds))
	for _, kind := range r.Kinds {
		j := job.Job{Kind: kind, Tags: s.Tags, ChangedFiles: s.ChangedFiles, Paths: s.Paths, Timeout: s.Timeout}
		if kind != job.KindLint {
			j.Frameworks, j.Focus, j.ExtraArgs, j.Bench = s.Frameworks, s.Focus, s.ExtraArgs, s.Bench
		}
		if kind != job.KindTest {
			j.Linters = s.Linters
		}
		jobs = append(jobs, j)
	}
	return jobs
}
