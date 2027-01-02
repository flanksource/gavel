package duo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	// maxInfo is Duo's limit on a push's encoded details.
	maxInfo = 20_000
	// pushTimeout is longer than the 60 seconds Duo gives a person to answer a push.
	pushTimeout = 90 * time.Second
	// statusTimeoutCode is Duo's answer to a status request that saw no change in time, and to an
	// unknown transaction.
	statusTimeoutCode = 40002
)

// ErrTooLong reports details that don't fit in a push. They are never cut: a person must not
// approve a request they were shown part of.
var ErrTooLong = errors.New("the request is too long to show in a Duo push")

// Field is one labelled detail of a push, shown in the order given.
type Field struct{ Name, Value string }

// Push is what the phone shows.
type Push struct {
	// Title is the line in the notification itself, which a locked phone shows.
	Title string
	// Details are shown in Duo Mobile when the notification is opened.
	Details []Field
}

func (p Push) info() (string, error) {
	pairs := make([]string, 0, len(p.Details))
	for _, field := range p.Details {
		pairs = append(pairs, url.QueryEscape(visible(field.Name))+"="+url.QueryEscape(visible(field.Value)))
	}
	info := strings.Join(pairs, "&")
	if len(info) >= maxInfo {
		return "", ErrTooLong
	}
	return info, nil
}

// visible writes out the characters of text a phone would not draw, such as control characters and
// changes of text direction. Line breaks and tabs stay.
func visible(text string) string {
	var out strings.Builder
	for _, r := range text {
		if r == '\n' || r == '\t' || unicode.IsGraphic(r) {
			out.WriteRune(r)
			continue
		}
		out.WriteString(strings.Trim(strconv.QuoteRuneToASCII(r), "'"))
	}
	return out.String()
}

// Answer is what came of a push.
type Answer string

const (
	// Approved means the person pressed Approve on the push.
	Approved Answer = "approved"
	// Denied means the person pressed Deny, or reported the push as fraudulent.
	Denied Answer = "denied"
	// Unanswered means nobody decided: the push timed out, didn't arrive, or Duo decided by itself.
	Unanswered Answer = "unanswered"
)

type status struct {
	Result  string `json:"result"`
	Status  string `json:"status"`
	Message string `json:"status_msg"`
}

// answer reads a finished transaction. Only a press on the phone counts as a decision: an allow for
// any other reason, such as a user set to bypass Duo, approves nothing.
func (s status) answer() Answer {
	switch {
	case s.Result == "allow" && s.Status == "allow":
		return Approved
	case s.Result == "deny" && (s.Status == "deny" || s.Status == "fraud"):
		return Denied
	}
	return Unanswered
}

// Send pushes to user's phone and waits for the answer. Reason is Duo's own account of it.
func (c Client) Send(ctx context.Context, user string, push Push) (answer Answer, reason string, err error) {
	info, err := push.info()
	if err != nil {
		return Unanswered, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()

	// Duo may allow or deny user without asking, by its policy. Neither is that person's answer.
	var ready status
	if err := c.call(ctx, http.MethodPost, "/auth/v2/preauth", nil, map[string]string{"username": user}, &ready); err != nil {
		return Unanswered, "", err
	}
	if ready.Result != "auth" {
		return Unanswered, "", fmt.Errorf("duo can't push to user %q: it answered %q (%s)", user, ready.Result, ready.Message)
	}
	request := map[string]string{"username": user, "factor": "push", "device": "auto", "async": "1", "type": visible(push.Title)}
	if info != "" {
		request["pushinfo"] = info
	}
	var started struct {
		Transaction string `json:"txid"`
	}
	if err := c.call(ctx, http.MethodPost, "/auth/v2/auth", nil, request, &started); err != nil {
		return Unanswered, "", err
	}
	if started.Transaction == "" {
		return Unanswered, "", fmt.Errorf("duo started a push to user %q without a transaction ID", user)
	}
	return c.wait(ctx, started.Transaction)
}

// wait follows one push to its end. Duo holds each status request until the status changes.
func (c Client) wait(ctx context.Context, transaction string) (Answer, string, error) {
	for {
		var current status
		err := c.call(ctx, http.MethodGet, "/auth/v2/auth_status", url.Values{"txid": {transaction}}, nil, &current)
		var refused *Error
		switch {
		case errors.As(err, &refused) && refused.Code == statusTimeoutCode:
			current.Result = "waiting"
		case err != nil:
			return Unanswered, "", err
		}
		switch current.Result {
		case "allow", "deny":
			return current.answer(), current.Message, nil
		case "waiting":
		default:
			return Unanswered, "", fmt.Errorf("duo gave the push an unknown result %q", current.Result)
		}
		select {
		case <-ctx.Done():
			return Unanswered, "", ctx.Err()
		case <-time.After(statusPause):
		}
	}
}

// statusPause keeps a server that answers at once from being asked in a tight loop.
const statusPause = 250 * time.Millisecond
