package remote

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const (
	HTTPSRunRefPrefix = "refs/gavel/http-run/"
	HTTPRunPrefix     = "/_gavel/runs/"
	PushRunPrefix     = "gavel-run "
	PushRunStateEnv   = "GAVEL_PUSH_RUN_STATE"
	PushRunBaseEnv    = "GAVEL_PUSH_RUN_BASE"
	PushRunRunnerEnv  = "GAVEL_PUSH_RUNNER"
)

// PushRun announces a run before its job starts. URL is a bearer credential.
type PushRun struct {
	ID   string `json:"runId"`
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

func (r PushRun) Line() (string, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return PushRunPrefix + string(data) + "\n", nil
}

func ParsePushRun(line string) (PushRun, bool, error) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "remote:"))
	data, ok := strings.CutPrefix(line, PushRunPrefix)
	if !ok {
		return PushRun{}, false, nil
	}
	var run PushRun
	if err := json.Unmarshal([]byte(data), &run); err != nil {
		return run, true, fmt.Errorf("invalid gavel-run announcement")
	}
	return run, true, nil
}

func (r PushRun) Endpoint() (base, token string, err error) {
	u, err := url.Parse(r.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" ||
		r.ID == "" || !strings.HasSuffix(strings.TrimSuffix(u.Path, "/"), HTTPRunPrefix+r.ID) {
		return "", "", fmt.Errorf("invalid HTTPS run endpoint")
	}
	token = u.Query().Get("token")
	if token == "" {
		return "", "", fmt.Errorf("HTTPS run endpoint has no token")
	}
	u.RawQuery = ""
	return strings.TrimSuffix(u.String(), "/"), token, nil
}
