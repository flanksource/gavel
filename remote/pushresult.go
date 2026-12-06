package remote

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PushResultPrefix starts the one machine-readable line a push prints for each
// job it ran, and for a push it refused before running any: the prefix, then
// a PushResult as single-line JSON. git shows it as "remote: gavel-result {...}".
const PushResultPrefix = "gavel-result "

// The statuses a PushResult reports.
const (
	PushPassed   = "passed"
	PushFailed   = "failed"
	PushRejected = "rejected" // refused before any job ran: an invalid option or configuration
)

// PushResultFileEnv names the file a job's command may write one JSON object
// to; the push reports it as the result's detail.
const PushResultFileEnv = "GAVEL_RESULT_FILE"

// MaxPushResultDetail bounds a result's detail, which travels as one sideband line.
const MaxPushResultDetail = 32 << 10

// PushResult is one job's outcome on one pushed ref.
type PushResult struct {
	RunID      string          `json:"runId,omitempty"`
	Kind       string          `json:"kind,omitempty"`
	Ref        string          `json:"ref,omitempty"`
	SHA        string          `json:"sha,omitempty"`
	Status     string          `json:"status"`
	ExitCode   *int            `json:"exitCode,omitempty"`
	DurationMs int64           `json:"durationMs,omitempty"`
	Detail     json.RawMessage `json:"detail,omitempty"`
	Error      string          `json:"error,omitempty"`
}

// Line is the result as the line a push prints, newline included.
func (r PushResult) Line() (string, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return "", fmt.Errorf("encode push result: %w", err)
	}
	return PushResultPrefix + string(data) + "\n", nil
}

// ParsePushResult reads a result from one line of push output, with or without
// git's "remote: " prefix. ok is false for any other line.
func ParsePushResult(line string) (result PushResult, ok bool, err error) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "remote:"))
	data, ok := strings.CutPrefix(line, PushResultPrefix)
	if !ok {
		return PushResult{}, false, nil
	}
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return PushResult{}, true, fmt.Errorf("decode push result %q: %w", data, err)
	}
	return result, true, nil
}

// DecodePushResultDetail checks a job's result file: one JSON object, at most
// MaxPushResultDetail bytes, compacted to a single line.
func DecodePushResultDetail(data []byte) (json.RawMessage, error) {
	if len(data) > MaxPushResultDetail {
		return nil, fmt.Errorf("result file is %d bytes; at most %d fit on the result line", len(data), MaxPushResultDetail)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, fmt.Errorf("result file is not one JSON object: %w", err)
	}
	if object == nil {
		return nil, fmt.Errorf("result file is not one JSON object: got null")
	}
	compact, err := json.Marshal(object)
	if err != nil {
		return nil, fmt.Errorf("compact result file: %w", err)
	}
	return compact, nil
}
