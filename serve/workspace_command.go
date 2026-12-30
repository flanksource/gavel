package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote/job"
)

// WorkspaceCommand is the hidden gavel command a runner's client manages its
// workspaces with: through gavel-exec, in the work root, on an ssh runner, and
// through the container's exec on a docker or kubernetes one.
//
//	gavel __workspace open <repo> <name>                                  prints the workspace's src
//	gavel __workspace sync <repo> <name> <ref> [--base <sha> [--main <sha>]]  prints the workspace's src
//	gavel __workspace lease <repo> <ref> [--base <sha> [--main <sha>]]    prints a pool worktree's src and holds it until stdin ends
//	gavel __workspace job <repo> <ref> [--base <sha> [--main <sha>]]      prints <job-id>\t<src>
//	gavel __workspace release <repo> <job-id>
//	gavel __workspace list [<repo>]                                       prints one WorkspaceInfo JSON per line
//	gavel __workspace rm <repo> <name>
//	gavel __workspace status [<repo>]                                     prints one RunnerStatus JSON, with repo's retained bases
//	gavel __workspace status --slots [<repo>]                             leaves out all but the platform, CPUs, slots and bases, and does not pause to sample CPU use
//	gavel __workspace gc                                             removes what has expired; a server does so itself
//	gavel __workspace hold <src> <argv...>                                runs argv holding src's workspace; refused through gavel-exec, which holds it already
//
// The server's directories come from RepoDirEnv and WorkRootEnv, and whose
// worktrees lease may hand out from ClientEnv.
const WorkspaceCommand = "__workspace"

const holdVerb = "hold"

// StatusSlotsFlag has status answer only what placing a job needs, at once.
const StatusSlotsFlag = "--slots"

const workspaceUsage = "usage: gavel " + WorkspaceCommand + " open <repo> <name> | sync <repo> <name> <ref> [--base <sha> [--main <sha>]] | " +
	"lease <repo> <ref> [--base <sha> [--main <sha>]] | job <repo> <ref> [--base <sha> [--main <sha>]] | release <repo> <job-id> | " +
	"list [<repo>] | rm <repo> <name> | status [" + StatusSlotsFlag + "] [<repo>] | gc | " + holdVerb + " <src> <argv...>"

// RunWorkspaceCommand is WorkspaceCommand: args follow it. A lease reads this
// process's stdin.
func RunWorkspaceCommand(ctx context.Context, args []string, stdout io.Writer) error {
	w, err := workspacesFromEnv()
	if err != nil {
		return err
	}
	if len(args) >= 3 && args[0] == holdVerb {
		return w.hold(args[1], args[2:])
	}
	slotsOnly := len(args) > 1 && args[0] == "status" && args[1] == StatusSlotsFlag
	if slotsOnly {
		args = append([]string{args[0]}, args[2:]...)
	}
	verb, positional, base, err := parseWorkspaceArgs(args)
	if err != nil {
		return err
	}
	n := len(positional)
	switch {
	case verb == "open" && n == 2 && base == nil:
		src, err := w.open(positional[0], positional[1])
		return printWorkspaceLine(stdout, src, err)
	case verb == "sync" && n == 3:
		src, err := w.sync(ctx, workspaceSync{Repo: positional[0], Name: positional[1], Ref: positional[2], Base: base})
		return printWorkspaceLine(stdout, src, err)
	case verb == "lease" && n == 2:
		return w.serveLease(ctx, workspaceLease{Repo: positional[0], Ref: positional[1], Base: base, Client: os.Getenv(ClientEnv)}, os.Stdin, stdout)
	case verb == "job" && n == 2:
		id, src, err := w.job(ctx, positional[0], positional[1], base)
		return printWorkspaceLine(stdout, id+"\t"+src, err)
	case verb == "release" && n == 2 && base == nil:
		return w.release(ctx, positional[0], positional[1])
	case verb == "list" && n <= 1 && base == nil:
		return w.printList(stdout, strings.Join(positional, ""))
	case verb == "rm" && n == 2 && base == nil:
		return w.remove(ctx, positional[0], positional[1])
	case verb == "status" && n <= 1 && base == nil:
		status, err := w.status(ctx, statusRequest{Repo: strings.Join(positional, ""), SlotsOnly: slotsOnly})
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(status)
	case verb == "gc" && n == 0 && base == nil:
		return w.collect(ctx, time.Now())
	}
	return fmt.Errorf("%s (got %q)", workspaceUsage, args)
}

// parseWorkspaceArgs splits args into the verb, its positional arguments
// and the snapshot base --base and --main name.
func parseWorkspaceArgs(args []string) (verb string, positional []string, base *job.SourceBase, err error) {
	if len(args) == 0 {
		return "", nil, nil, errors.New(workspaceUsage)
	}
	var sb job.SourceBase
	flags := map[string]*string{"--base": &sb.SHA, "--main": &sb.Main}
	for i := 1; i < len(args); i++ {
		value, isFlag := flags[args[i]]
		switch {
		case isFlag && i+1 < len(args):
			*value, i = args[i+1], i+1
		case isFlag || strings.HasPrefix(args[i], "-"):
			return "", nil, nil, fmt.Errorf("gavel %s: flag %q needs a value or is unknown (want --base, --main)", WorkspaceCommand, args[i])
		default:
			positional = append(positional, args[i])
		}
	}
	if sb.Main != "" && sb.SHA == "" {
		return "", nil, nil, fmt.Errorf("gavel %s: --main needs --base", WorkspaceCommand)
	}
	if sb.SHA != "" {
		base = &sb
	}
	return args[0], positional, base, nil
}

func printWorkspaceLine(stdout io.Writer, line string, err error) error {
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, line)
	return err
}

func (w workspaces) printList(stdout io.Writer, repo string) error {
	infos, err := w.list(repo)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(stdout)
	for _, info := range infos {
		if err := enc.Encode(info); err != nil {
			return err
		}
	}
	return nil
}
