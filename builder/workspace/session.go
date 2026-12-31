package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SessionProtocolVersion 3 adds Session, Fork, NoWait and GitHTTP, and the capacity op. A request that uses one
// must carry it, so an older broker refuses the request instead of dropping the field.
const SessionProtocolVersion = 3

// SessionTTL is how long a session lasts without a renewal, and SessionRenewal how often its client renews it.
const (
	SessionTTL     = 2 * time.Minute
	SessionRenewal = 30 * time.Second
)

// Values of Request.GitHTTP, the two halves of a push over git's smart HTTP protocol.
const (
	GitAdvertise = "advertise"
	GitReceive   = "receive"
)

// Values of Frame.Reason, for the failures a caller acts on.
const (
	ReasonBusy   = "busy"
	ReasonGone   = "gone"
	ReasonDenied = "denied"
	// ReasonTimeout ends a command that reached its job's time limit.
	ReasonTimeout = "timeout"
	// ReasonInvalid refuses a request that can never succeed as it is.
	ReasonInvalid = "invalid"
	// ReasonBadCommand is for a command that the job's image does not have or cannot run.
	ReasonBadCommand = "bad command"
	// ReasonInternal is for what is not the request's fault, as far as the builder can tell.
	ReasonInternal = "internal"
	// ReasonOutdated is for a builder that does not know the request's protocol. See Frame.FailureReason.
	ReasonOutdated = "outdated"
)

// Values of Frame.State. A request that waits for a job slot has none until it gets one.
const (
	// StatePreparing means the request has its job slot, and its files are being prepared.
	StatePreparing = "preparing"
	// StateRunning means its command starts.
	StateRunning = "running"
)

var (
	// ErrBusy means the request can succeed later: every job slot is in use or a command still runs in the
	// workspace and the request does not wait, or another push to the repository has not ended.
	ErrBusy = errors.New("the builder is busy")
	// ErrGone means the workspace has expired or was released.
	ErrGone = errors.New("the workspace is gone")
	// ErrDenied means the key may not do this in the repository.
	ErrDenied = errors.New("access denied")
	// ErrTimeout means the job reached its time limit.
	ErrTimeout = errors.New("the job reached its time limit")
	// ErrInvalid means the request itself is wrong.
	ErrInvalid = errors.New("invalid request")
	// ErrBadCommand means that the command could not be started. It is an ErrInvalid too.
	ErrBadCommand = fmt.Errorf("%w: its command cannot be started", ErrInvalid)
	// ErrInternal means that the builder itself failed.
	ErrInternal = errors.New("the builder itself failed")
	// ErrUnavailable means the builder's socket could not be reached, or that it broke off before the last frame.
	ErrUnavailable = errors.New("the builder does not answer")
	// ErrOutdated means that the builder, or a part of it, is older than its client and has to be updated.
	ErrOutdated = errors.New("the builder is too old for this client, update it")
)

// RequiredVersion is the oldest protocol that has every field r uses.
func (r Request) RequiredVersion() int {
	if r.Session || r.Fork || r.NoWait || r.GitHTTP != "" || r.Op == "capacity" {
		return SessionProtocolVersion
	}
	return ProtocolVersion
}

// version is the oldest protocol for r with these streams. A builder only names jobs and their states to a client
// that asks for them with version 3.
func (s Streams) version(r Request) int {
	if s.OnJob != nil || s.OnState != nil {
		return SessionProtocolVersion
	}
	return r.RequiredVersion()
}

// FailureReason is Reason, or ReasonOutdated for a broker that does not know the request's protocol. Brokers released
// before that reason only have these texts for it.
func (f Frame) FailureReason() string {
	if f.Reason != "" && f.Reason != ReasonInvalid {
		return f.Reason
	}
	if strings.HasPrefix(f.Error, "unsupported workspace protocol version") || f.Error == "unknown workspace operation" {
		return ReasonOutdated
	}
	return f.Reason
}

// verbatim is the kind of error it wraps, in the words of the broker alone.
type verbatim struct {
	kind error
	text string
}

func (e verbatim) Error() string { return e.text }

func (e verbatim) Unwrap() error { return e.kind }

func (f Frame) err() error {
	if f.Error == "" {
		return nil
	}
	switch f.FailureReason() {
	case ReasonOutdated:
		return verbatim{ErrOutdated, f.Error}
	case ReasonBadCommand:
		return verbatim{ErrBadCommand, f.Error}
	case ReasonInternal:
		return verbatim{ErrInternal, f.Error}
	case ReasonBusy:
		return fmt.Errorf("%w: %s", ErrBusy, f.Error)
	case ReasonGone:
		return fmt.Errorf("%w: %s", ErrGone, f.Error)
	case ReasonDenied:
		return fmt.Errorf("%w: %s", ErrDenied, f.Error)
	case ReasonTimeout:
		return fmt.Errorf("%w: %s", ErrTimeout, f.Error)
	case ReasonInvalid:
		return fmt.Errorf("%w: %s", ErrInvalid, f.Error)
	}
	return errors.New(f.Error)
}

// ReasonOf is the Frame.Reason that a Client's error stands for, or "" if the broker gave none.
func ReasonOf(err error) string {
	for _, known := range []struct {
		error
		reason string
	}{
		// Before ErrInvalid, which it is too.
		{ErrBadCommand, ReasonBadCommand},
		{ErrInvalid, ReasonInvalid}, {ErrBusy, ReasonBusy}, {ErrGone, ReasonGone}, {ErrDenied, ReasonDenied},
		{ErrTimeout, ReasonTimeout}, {ErrOutdated, ReasonOutdated}, {ErrInternal, ReasonInternal},
	} {
		if errors.Is(err, known.error) {
			return known.reason
		}
	}
	return ""
}

// Capacity is the room a builder has for jobs of the caller's organization.
type Capacity struct {
	Org      string `json:"org"`
	Protocol int    `json:"protocol"`
	Slots    Slots  `json:"slots"`
	// CPUs and MemoryBytes are what the organization's jobs share. Zero has no limit of its own.
	CPUs        float64 `json:"cpus,omitempty"`
	MemoryBytes int64   `json:"memoryBytes,omitempty"`
	// JobTimeoutSeconds ends a job.
	JobTimeoutSeconds int64  `json:"jobTimeoutSeconds,omitempty"`
	Host              Host   `json:"host"`
	OS                string `json:"os"`
	Arch              string `json:"arch"`
	// Bases are commits of the repository the builder holds, so a push on top of one is small.
	Bases []string `json:"bases,omitempty"`
}

// Slots counts jobs, not CPUs.
type Slots struct {
	Limit  int `json:"limit"`
	Used   int `json:"used"`
	Queued int `json:"queued"`
}

// Free is how many more jobs could start now, after those already waiting.
func (s Slots) Free() int { return max(0, s.Limit-s.Used-s.Queued) }

// Queue is where a request waits for a job slot of its organization.
type Queue struct {
	// Ahead is how many requests are before this one, 0 for the next in line.
	Ahead int `json:"ahead"`
	// Limit is how many jobs the organization may run at once.
	Limit int `json:"limit"`
	// Over says that the request has its slot, and is the last of its Queues.
	Over bool `json:"over,omitempty"`
}

// Host is the whole builder, shared with other organizations.
type Host struct {
	CPUs                 int     `json:"cpus"`
	Load1                float64 `json:"load1"`
	MemoryBytes          uint64  `json:"memoryBytes"`
	MemoryAvailableBytes uint64  `json:"memoryAvailableBytes"`
}

func (c Client) Capacity(ctx context.Context, repo string) (Capacity, error) {
	var stdout bytes.Buffer
	if err := c.call(ctx, Request{Op: "capacity", Repo: repo}, Streams{Stdout: &stdout}); err != nil {
		return Capacity{}, err
	}
	var capacity Capacity
	if err := json.Unmarshal(stdout.Bytes(), &capacity); err != nil {
		return Capacity{}, fmt.Errorf("decode builder capacity: %w", err)
	}
	return capacity, nil
}
