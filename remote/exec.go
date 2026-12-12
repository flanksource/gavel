package remote

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/flanksource/gavel/verify"
)

// ExecCommand is the session command that runs one of the runner's own gavel
// subcommands. The session's stdin starts with one ExecRequest JSON line; the
// rest of it is the subcommand's stdin. stdout, stderr and the exit status
// are the subcommand's.
const ExecCommand = "gavel-exec"

// ExecSubcommands are the gavel subcommands ExecCommand runs: a runner is a
// gavel endpoint, never a shell. The allowlist limits the protocol surface;
// it is not a sandbox. An authorized key executes code on the runner: a
// fixture's exec steps and the tests a job runs are that key's code, run as
// the server's user.
var ExecSubcommands = []string{"__fixture-worker", "__run-job", "__dial", "__remote-glob", "__tar", "__workspace"}

// ExecRefusedExitCode is the exit status of a refused ExecRequest, as a shell
// reports a command it cannot execute.
const ExecRefusedExitCode = 126

// ExecRequest is the header of an ExecCommand session. Env travels here, never
// in Argv; Dir is a directory on the runner, empty for its work root.
type ExecRequest struct {
	Argv []string          `json:"argv"`
	Env  map[string]string `json:"env,omitempty"`
	Dir  string            `json:"dir,omitempty"`
}

// Validate refuses an argv that is not `gavel <allowlisted subcommand>` and
// an env name a runner reserves.
func (r ExecRequest) Validate() error {
	if len(r.Argv) < 2 || r.Argv[0] != "gavel" || !slices.Contains(ExecSubcommands, r.Argv[1]) {
		return fmt.Errorf("%s runs gavel subcommands only: %s (got %q)", ExecCommand, strings.Join(ExecSubcommands, ", "), r.Argv)
	}
	for name := range r.Env {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("%s env: %w", ExecCommand, err)
		}
	}
	return nil
}

// WriteExecRequest writes req as the session's header line.
func WriteExecRequest(w io.Writer, req ExecRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("encode %s request: %w", ExecCommand, err)
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

// ReadExecRequest reads the header line from r, leaving the rest of the
// session's stdin buffered in r.
func ReadExecRequest(r *bufio.Reader) (ExecRequest, error) {
	line, err := r.ReadBytes('\n')
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return ExecRequest{}, fmt.Errorf("read %s request: %w", ExecCommand, err)
	}
	var req ExecRequest
	if err := json.Unmarshal(line, &req); err != nil {
		return ExecRequest{}, fmt.Errorf("decode %s request: %w", ExecCommand, err)
	}
	return req, nil
}
