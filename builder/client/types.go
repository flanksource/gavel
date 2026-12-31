// Package client talks to a gavel-proxy builder as an ordinary user, over its HTTPS API (DialAPI) or its SSH listener
// (DialSSH). Either way known_hosts says which builder is meant, and an SSH key says who asks. SSHCommand describes
// what an SSH listener has to serve.
//
// The types here are the API's contract: the server in internal/api answers with them.
package client

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/clicky/sse"

	"github.com/flanksource/gavel/builder/workspace"
)

const (
	// APIPrefix is the path the entities are served under, and GitPrefix the one git pushes to.
	APIPrefix = "/api/v1"
	GitPrefix = "/git/"
	// DefaultPort is where a builder's API listens unless configured otherwise.
	DefaultPort = 2224

	// ChallengePath takes a ChallengeRequest and answers with a Challenge. LoginPath takes a Login and answers
	// with a Token, which every other request carries as "Authorization: Bearer <token>".
	ChallengePath = APIPrefix + "/login/challenge"
	LoginPath     = APIPrefix + "/login"
	// EventsPath is the sse.Hub that carries every event stream on one connection.
	EventsPath = APIPrefix + "/events"
)

// The API never forwards its own Authorization and Cookie headers to a job's web server. A client sends what is
// meant for the job in these, and the job receives them as Authorization and Cookie.
const (
	JobAuthorizationHeader = "Gavel-Job-Authorization"
	JobCookieHeader        = "Gavel-Job-Cookie"
)

// Codes of a Failure besides workspace.ReasonBusy, ReasonGone, ReasonDenied, ReasonTimeout, ReasonBadCommand and
// ReasonOutdated, which stand for the errors of that package.
const (
	CodeInvalid      = workspace.ReasonInvalid
	CodeTooLarge     = "too large"              // more than MaxJobInput, MaxCommand or MaxLastInput, or a line of output that is too long
	CodeUnauthorized = "unauthorized"           // log in, or log in again
	CodeLimited      = "limited"                // too many requests, streams or jobs of one key or address, or too much input of its jobs
	CodeConflict     = "conflict"               // not in the job's or workspace's present state
	CodeUnreachable  = "unreachable"            // the job does not listen on that port
	CodeStopping     = "stopping"               // the API is shutting down, or the builder behind it is away
	CodeInternal     = workspace.ReasonInternal // see the API's log
)

// Failure is the JSON body of every refused request, and the data of an EventError. As an error of a Client it is also
// the error of package workspace that its Code stands for.
type Failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Builder is the machine and the room it has for the caller's organization.
type Builder struct {
	// Version is the API's, and empty over SSH.
	Version  string             `json:"version"`
	Capacity workspace.Capacity `json:"capacity"`
	// Jobs are the user's in every repository that have not ended, oldest first. Nil is a builder that does not tell them:
	// one over SSH, or older than this field.
	Jobs []Job `json:"jobs"`
}

// Workspace is one session: a prepared checkout that jobs run in snapshots of.
type Workspace struct {
	ID   string `json:"id"`
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
	// Dir is the checkout's path on the builder, which a job's arguments may name.
	Dir     string    `json:"dir"`
	Expires time.Time `json:"expires"`
}

// CreateWorkspace asks for a session of a commit already pushed to Ref.
type CreateWorkspace struct {
	Repo   string               `json:"repo"`
	Ref    string               `json:"ref"`
	SHA    string               `json:"sha"`
	Base   *workspace.Base      `json:"base,omitempty"`
	Links  []workspace.Link     `json:"links,omitempty"`
	Select *workspace.Selection `json:"select,omitempty"`
	// Queue waits for the job slot that the preparation needs. Otherwise a full builder refuses the workspace with
	// workspace.ErrBusy.
	Queue bool `json:"queue,omitempty"`
	// OnQueue is called with the place in line while the workspace waits for that slot, and with Over once it has it.
	OnQueue func(workspace.Queue) `json:"-"`
}

// POST /api/v1/workspace takes a CreateWorkspace and answers with an event stream, because preparing a workspace
// can take minutes: any number of EventProgress and EventQueue, then either one EventWorkspace or one EventError. A request that
// is refused before there is any progress gets an HTTP status and a Failure instead. Closing the connection before
// EventWorkspace abandons the workspace.
const (
	EventProgress  = "progress"  // Data is one line of the preparation's output
	EventQueue     = "queue"     // Data is a workspace.Queue
	EventWorkspace = "workspace" // Data is a Workspace
	EventError     = "error"     // Data is a Failure
)

// States of a job. The last six are final.
const (
	StateQueued      = "queued"
	StatePreparing   = "preparing"
	StateRunning     = "running"
	StateSuccess     = "success"
	StateFailed      = "failed"
	StateStopped     = "stopped"
	StateCanceled    = "canceled"
	StateTimedOut    = "timed out"
	StateInterrupted = "interrupted"
)

// Job is one command in a snapshot of a workspace.
type Job struct {
	ID        string `json:"id"`
	Repo      string `json:"repo"`
	Workspace string `json:"workspace"`
	SHA       string `json:"sha,omitempty"`
	// Command is the arguments, and Description the command to show to people: for `gavel __run-job --stdio` the one
	// that its input asks for, and Command for any other. Neither has the environment, or what looks like a secret.
	Command     string `json:"command,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state"`
	// Queue is the place in line of a job in StateQueued, once the builder has told it. Each change is another EventState.
	Queue *workspace.Queue `json:"queue,omitempty"`
	// Reason is for people. FailureCode says why a job is StateFailed without an ExitCode, as the Code of a Failure:
	// workspace.ReasonBadCommand if its command could not be started, CodeInternal if the builder failed, and otherwise
	// what the builder refused. A job that ended in any other way has none, since State says it, and neither has one
	// from a builder that does not send it.
	Reason      string     `json:"reason,omitempty"`
	FailureCode string     `json:"failureCode,omitempty"`
	ExitCode    *int       `json:"exitCode,omitempty"`
	Created     time.Time  `json:"created"`
	Started     *time.Time `json:"started,omitempty"`
	Finished    *time.Time `json:"finished,omitempty"`
	// Usage is what the job uses now, or used in all once it has ended. Nil until it is measured.
	Usage *Usage `json:"usage,omitempty"`
	// AI is what its AI steps used so far, by model. Empty when it has none or its gavel does not tell.
	AI []AIUsage `json:"ai,omitempty"`
	// Trace says that the builder records what the job does (Telltale). Its dashboard shows the recording on the job's page.
	Trace bool `json:"trace,omitempty"`
}

// Usage is measured in the job's own control group.
type Usage struct {
	// CPUPercent is of one core, lately; it is 0 for a job that has ended.
	CPUPercent      float64 `json:"cpuPercent,omitempty"`
	CPUSeconds      float64 `json:"cpuSeconds"`
	MemoryBytes     uint64  `json:"memoryBytes,omitempty"`
	MemoryPeakBytes uint64  `json:"memoryPeakBytes,omitempty"`
}

// AIUsage is what the calls to one model used. The token counts do not overlap.
type AIUsage struct {
	Model            string  `json:"model"`
	InputTokens      int     `json:"inputTokens"`
	OutputTokens     int     `json:"outputTokens"` // with reasoning
	CacheReadTokens  int     `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens int     `json:"cacheWriteTokens,omitempty"`
	CostUSD          float64 `json:"costUsd,omitempty"`
}

// Done reports whether the job has ended.
func (j Job) Done() bool { return j.Finished != nil }

// CreateJob runs a command in a snapshot of Workspace.
type CreateJob struct {
	Repo      string            `json:"repo"`
	Workspace string            `json:"workspace"`
	Argv      []string          `json:"argv"`
	Env       map[string]string `json:"env,omitempty"`
	// Stdin is sent to the command as one line of JSON. Its input stays open until Shutdown, Cancel or the
	// end of the session.
	Stdin json.RawMessage `json:"stdin,omitempty"`
	// Queue waits for a free slot. Otherwise a full builder refuses the job with workspace.ErrBusy.
	Queue bool `json:"queue,omitempty"`
	// InWorkspace runs the command in the workspace itself, so that later jobs start with what it leaves
	// there. Nothing else can run in the workspace meanwhile. It always waits for a free slot, without Queue.
	InWorkspace bool `json:"inWorkspace,omitempty"`
}

// Names of a job's events.
const (
	EventState  = "state"  // Data is a Job
	EventStdout = "stdout" // Data is one line, unchanged
	EventStderr = "stderr" // Data is one line, unchanged
	// EventTruncated replaces output that was dropped because the job wrote more than is kept. Data is a
	// Truncated, and its Sequence is that of the last event it stands for, so the next one follows on.
	EventTruncated = "truncated"
	// EventDone is the last event. Data is the final Job.
	EventDone = "done"
)

// Event is one thing that happened in a job. Its Sequence starts at 1 and has no gaps.
type Event struct {
	Sequence int64
	Name     string
	Data     []byte
}

// Truncated counts the output lines that were dropped.
type Truncated struct {
	Events int64 `json:"events"`
	Bytes  int64 `json:"bytes"`
}

// encodedSuffix marks an event whose data is base64, since a server-sent event can carry neither a carriage return
// nor text that is not UTF-8 unchanged.
const encodedSuffix = "+base64"

// Wire is how the event is sent.
func (e Event) Wire() entity.StreamEvent {
	out := entity.StreamEvent{ID: strconv.FormatInt(e.Sequence, 10), Name: e.Name, Data: e.Data}
	if !utf8.Valid(e.Data) || bytes.ContainsAny(e.Data, "\r\n") {
		out.Name, out.Data = e.Name+encodedSuffix, base64.StdEncoding.EncodeToString(e.Data)
	}
	return out
}

// ParseEvent reads what Wire sent.
func ParseEvent(in sse.Event) (Event, error) {
	sequence, err := strconv.ParseInt(in.ID, 10, 64)
	if err != nil || sequence < 1 {
		return Event{}, fmt.Errorf("event %q has no sequence number: %q", in.Name, in.ID)
	}
	name, encoded := strings.CutSuffix(in.Name, encodedSuffix)
	if !encoded {
		return Event{Sequence: sequence, Name: name, Data: []byte(in.Data)}, nil
	}
	data, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		return Event{}, fmt.Errorf("decode event %d: %w", sequence, err)
	}
	return Event{Sequence: sequence, Name: name, Data: data}, nil
}

// Artifact is a file a job left behind.
type Artifact struct {
	ID      string    `json:"id"`
	Job     string    `json:"job"`
	Repo    string    `json:"repo"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name"`
	Size    int64     `json:"bytes"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
}

// ChallengeRequest names the SSH key to log in with, in authorized_keys form.
type ChallengeRequest struct {
	PublicKey string `json:"publicKey"`
}

// Challenge is what the server sends before a login, for the key in the request.
type Challenge struct {
	Nonce   string    `json:"nonce"`
	Expires time.Time `json:"expires"`
	// HostKey is the builder's SSH host key in authorized_keys form, and HostSignature its signature of
	// LoginProof.HostText in SSH wire format. A client checks both before it signs anything.
	HostKey       string `json:"hostKey"`
	HostSignature []byte `json:"hostSignature"`
}

// Login answers a Challenge. Signature is an SSH signature of LoginProof.LoginText in wire format. An RSA key must
// sign with rsa-sha2-256 or rsa-sha2-512.
type Login struct {
	PublicKey string `json:"publicKey"`
	Nonce     string `json:"nonce"`
	Signature []byte `json:"signature"`
}

// Token authorizes requests until it expires.
type Token struct {
	Token   string    `json:"token"`
	Expires time.Time `json:"expires"`
}
