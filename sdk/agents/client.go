// Package agents connects an application to Gavel agent sessions.
package agents

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	EventError       = "error"
	EventResult      = "result"
	EventInterrupted = "interrupted"
	EventSystem      = "system"
	EventToolUse     = "tool_use"
	maxResponseSize  = 1 << 20
	// Path is gavel's API for apps, as its OAuth metadata names it.
	Path      = "/api/agent-sessions"
	linkPath  = Path + "/link"
	turnsPath = Path + "/turns"

	// maxEventSize bounds one event. A tool result can be a whole report.
	maxEventSize = 16 << 20
)

// Origin is raw without a trailing slash, when it is an https address or a
// server on this machine.
func Origin(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || strings.Trim(parsed.Path, "/") != "" {
		return "", fmt.Errorf("%q must be an address with no path", raw)
	}
	local := parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1"
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !local) {
		return "", fmt.Errorf("%q must use https", raw)
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

// Client calls gavel as one person.
type Client struct {
	URL, Name string
	HTTP      *http.Client
	Token     string
}

// Error is gavel refusing a request, in its own words.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// Named is an organization or a workspace in gavel.
type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LinkApproved is the status of a link its person has approved.
const LinkApproved = "approved"

// CodeNotLinked is gavel's answer when the person has no link to this app.
const (
	CodeNotLinked      = "not_linked"
	CodeLinkPending    = "link_pending"
	CodeNoPersonalKey  = "no_personal_key"
	CodeExpired        = "session_expired"
	CodeUnknownSession = "unknown_session"
)

// Link ties this app to one of the person's gavel workspaces. Only they can
// approve it, on a page of gavel's.
type Link struct {
	Status       string `json:"status"`
	Organization *Named `json:"organization"`
	Workspace    *Named `json:"workspace"`
	ApprovalURL  string `json:"approvalURL"`
	// PersonalKey says whether gavel holds the person's own Claude credential.
	PersonalKey    bool   `json:"personalKey"`
	PersonalKeyURL string `json:"personalKeyURL"`
	MCPAuth        string `json:"mcpAuth,omitempty"`
	MCPSignedIn    bool   `json:"mcpSignedIn,omitempty"`
}

func (l Link) Approved() bool { return l.Status == LinkApproved && l.Workspace != nil }

// RequestLink asks for a link whose agents get the tools of the MCP server at
// mcpURL. One that is approved for that address stays approved.
func (c Client) RequestLink(ctx context.Context, mcpURL string) (Link, error) {
	if strings.TrimSpace(c.Name) == "" {
		return Link{}, errors.New("missing Gavel app name")
	}
	return c.link(ctx, http.MethodPut, map[string]string{"name": c.Name, "mcpUrl": mcpURL})
}

func (c Client) Link(ctx context.Context) (Link, error) { return c.link(ctx, http.MethodGet, nil) }

func (c Client) link(ctx context.Context, method string, body any) (Link, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return Link{}, err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := c.request(ctx, method, linkPath, reader)
	if err != nil {
		return Link{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	client := *c.HTTP
	client.CheckRedirect = refuseRedirect
	response, err := client.Do(request)
	if err != nil {
		return Link{}, fmt.Errorf("reach gavel: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Link{}, refusal(response)
	}
	var link Link
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&link); err != nil {
		return Link{}, fmt.Errorf("read the gavel link: %w", err)
	}
	// The browser is sent there, so it must be gavel.
	if !strings.HasPrefix(link.ApprovalURL, strings.TrimRight(c.URL, "/")+"/") {
		return Link{}, fmt.Errorf("gavel names an approval page elsewhere: %q", link.ApprovalURL)
	}
	return link, nil
}

// Turn is one chat message for an agent to answer.
type Turn struct {
	// SessionID continues the agent session of an earlier turn.
	SessionID  string  `json:"sessionId,omitempty"`
	Model      string  `json:"model,omitempty"`
	System     string  `json:"system,omitempty"`
	Prompt     string  `json:"prompt"`
	MaxCostUSD float64 `json:"maxCostUsd,omitempty"`
	// MCPToken lets gavel call the app's MCP server for this turn. It goes to the
	// address the person approved, so nothing here can send it elsewhere.
	MCPToken string `json:"mcpToken"`
}

type Event struct {
	Kind             string          `json:"kind"`
	Text             string          `json:"text"`
	Tool             string          `json:"tool"`
	Input            map[string]any  `json:"input"`
	ToolCallID       string          `json:"toolCallId"`
	ParentToolCallID string          `json:"parentToolCallId"`
	Success          bool            `json:"success"`
	Error            string          `json:"error"`
	Reason           string          `json:"reason"`
	SessionID        string          `json:"sessionId"`
	Model            string          `json:"model"`
	Usage            json.RawMessage `json:"usage"`
	CostUSD          float64         `json:"costUsd"`
}

func terminal(kind string) bool {
	return kind == EventResult || kind == EventError || kind == EventInterrupted
}

// Stream starts a turn and returns its events, the last of which ends it. The
// turn stops when ctx does: closing the connection is how gavel is told.
func (c Client) Stream(ctx context.Context, turn Turn) (<-chan Event, error) {
	body, err := json.Marshal(turn)
	if err != nil {
		return nil, fmt.Errorf("encode the turn: %w", err)
	}
	request, err := c.request(ctx, http.MethodPost, turnsPath, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/event-stream")
	// A turn lasts as long as the agent works, so only ctx ends it.
	response, err := (&http.Client{Transport: c.HTTP.Transport, CheckRedirect: refuseRedirect}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("reach gavel: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		defer func() { _ = response.Body.Close() }()
		return nil, refusal(response)
	}
	events := make(chan Event)
	go func() {
		defer close(events)
		defer func() { _ = response.Body.Close() }()
		send := func(event Event) bool {
			select {
			case events <- event:
				return true
			case <-ctx.Done():
				return false
			}
		}
		if err := readEvents(response.Body, send); err != nil && ctx.Err() == nil {
			send(Event{Kind: EventError, Error: fmt.Sprintf("the connection to gavel was lost: %v", err)})
		}
	}()
	return events, nil
}

var errStreamEnded = errors.New("it ended before the agent finished")

// readEvents passes on each event up to the one that ends the turn. send
// returning false means nobody is listening any more.
func readEvents(body io.Reader, send func(Event) bool) error {
	lines := bufio.NewScanner(body)
	lines.Buffer(make([]byte, 0, 64<<10), maxEventSize)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		var event Event
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return fmt.Errorf("it sent an event that cannot be read: %w", err)
		}
		if !send(event) || terminal(event.Kind) {
			return nil
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return errStreamEnded
}

func (c Client) request(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	if c.HTTP == nil || c.Token == "" {
		return nil, errors.New("a Gavel client requires an HTTP client and token")
	}
	origin, err := Origin(c.URL)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, origin+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.Token)
	return request, nil
}

// refuseRedirect keeps the turn, whose body carries a token, at the address it
// was meant for.
func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func refusal(response *http.Response) error {
	var body struct {
		Code    string `json:"error"`
		Message string `json:"message"`
	}
	// An answer that is not gavel's, such as a proxy's page, still has a status.
	_ = json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&body)
	refused := &Error{Status: response.StatusCode, Code: body.Code, Message: body.Message}
	if refused.Message == "" {
		refused.Message = fmt.Sprintf("gavel answered HTTP %d", response.StatusCode)
	}
	return refused
}
