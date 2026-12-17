package runner

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// RSHCommand is the hidden gavel command rsync and git reach a runner
// through: `gavel __remote-rsh <config-dir> <runner> <command...>`.
const RSHCommand = "__remote-rsh"

// RSH runs a remote-shell request the way ssh does: the command words are
// joined with spaces and run by sh in the runner, so rsync's escaped
// arguments and git's quoted repository path parse as they would over ssh.
func RSH(ctx context.Context, e Execer, command []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if len(command) == 0 {
		return 0, fmt.Errorf("%s: no remote command", RSHCommand)
	}
	return e.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"sh", "-c", strings.Join(command, " ")},
		Stdin: stdin, Stdout: stdout, Stderr: stderr})
}
