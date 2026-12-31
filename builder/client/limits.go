package client

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Limits of a job, over either transport. More than that is refused with CodeTooLarge.
const (
	// MaxJobInput bounds CreateJob.Stdin, as one line without its end.
	MaxJobInput = 32 << 20
	// MaxCommand bounds the arguments and the environment of a job together, as JSON. The builder takes no longer
	// request than 1 MiB, and the rest is for what else is in it.
	MaxCommand = 1<<20 - 16<<10
	// MaxLastInput bounds the last input that Client.Shutdown sends, as one line without its end.
	MaxLastInput = 1<<20 - 1<<10
)

// Check refuses a job that is too large for any builder. Both transports ask it before they send the job, and the API
// asks it again.
func (r CreateJob) Check() error {
	command, err := json.Marshal(struct {
		Argv []string          `json:"argv"`
		Env  map[string]string `json:"env"`
	}{r.Argv, r.Env})
	if err != nil {
		return invalid("a job's command and environment must be text: " + err.Error())
	}
	if err := within("command with its environment", len(command), MaxCommand); err != nil {
		return err
	}
	return within("input", len(r.Stdin), MaxJobInput)
}

func within(what string, size, limit int) error {
	if size <= limit {
		return nil
	}
	return Failure{Code: CodeTooLarge, Message: fmt.Sprintf("the job's %s is %d bytes long, and a builder takes at most %d", what, size, limit)}
}

// ready is the job as both transports send it, with its input on one line.
func (r CreateJob) ready() (CreateJob, error) {
	line, err := jsonLine(r.Stdin)
	if err != nil {
		return r, err
	}
	r.Stdin = line
	return r, r.Check()
}

func lastLine(document []byte) ([]byte, error) {
	line, err := jsonLine(document)
	if err != nil {
		return nil, err
	}
	return line, within("last input", len(line), MaxLastInput)
}

// jsonLine makes one line, without its end, of a JSON document, and nothing of null.
func jsonLine(document []byte) ([]byte, error) {
	var out bytes.Buffer
	if text := bytes.TrimSpace(document); len(text) == 0 || string(text) == "null" {
		return nil, nil
	}
	if err := json.Compact(&out, document); err != nil {
		return nil, invalid("a job's input must be JSON: " + err.Error())
	}
	return out.Bytes(), nil
}
