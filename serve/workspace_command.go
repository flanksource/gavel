package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote/job"
)

// WorkspaceCommand is the hidden gavel command an ssh runner's client
// manages its workspaces with, through gavel-exec, in the work root:
//
//	gavel __workspace open <repo> <name>                                  prints the workspace's src
//	gavel __workspace sync <repo> <name> <ref> [--base <sha> [--main <sha>]] [--link <link>]...  prints the workspace's src
//	gavel __workspace job <repo> <ref> [--base <sha> [--main <sha>]] [--link <link>]...      prints <job-id>\t<src>
//	gavel __workspace release <repo> <job-id>
//	gavel __workspace list [<repo>]                                       prints one WorkspaceInfo JSON per line
//	gavel __workspace rm <repo> <name>
//	gavel __workspace status                                              prints one RunnerStatus JSON
//
// A <link> is job.Link's "<path>=<repo>@<sha>": the stored snapshot sha of
// repo, checked out at <path> relative to src (checkoutLinks).
//
// The server's directories come from RepoDirEnv and WorkRootEnv.
const WorkspaceCommand = "__workspace"

const workspaceUsage = "usage: gavel " + WorkspaceCommand + " open <repo> <name> | sync <repo> <name> <ref> [--base <sha> [--main <sha>]] [--link <path>=<repo>@<sha>]... | " +
	"job <repo> <ref> [--base <sha> [--main <sha>]] [--link <path>=<repo>@<sha>]... [--target <framework|linter>]... [--toolchain <name>]... | release <repo> <job-id> | list [<repo>] | rm <repo> <name> | status"

// RunWorkspaceCommand is WorkspaceCommand: args follow it.
func RunWorkspaceCommand(ctx context.Context, args []string, stdout io.Writer) error {
	w, err := workspacesFromEnv()
	if err != nil {
		return err
	}
	a, err := parseWorkspaceArgs(args)
	if err != nil {
		return err
	}
	p, n, plain := a.positional, len(a.positional), a.base == nil && len(a.links) == 0
	switch {
	case a.verb == "open" && n == 2 && plain:
		src, err := w.open(p[0], p[1])
		return printWorkspaceLine(stdout, src, err)
	case a.verb == "sync" && n == 3:
		src, err := w.sync(ctx, workspaceSync{Repo: p[0], Name: p[1], Ref: p[2], Base: a.base, Links: a.links})
		return printWorkspaceLine(stdout, src, err)
	case a.verb == "job" && n == 2:
		id, src, err := w.job(ctx, workspaceJob{Repo: p[0], Ref: p[1], Base: a.base, Links: a.links})
		return printWorkspaceLine(stdout, id+"\t"+src, err)
	case a.verb == "release" && n == 2 && plain:
		return w.release(ctx, p[0], p[1])
	case a.verb == "list" && n <= 1 && plain:
		return w.printList(stdout, strings.Join(p, ""))
	case a.verb == "rm" && n == 2 && plain:
		return w.remove(ctx, p[0], p[1])
	case a.verb == "status" && n == 0 && plain:
		status, err := w.status(ctx)
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(status)
	}
	return fmt.Errorf("%s (got %q)", workspaceUsage, args)
}

// workspaceArgs are a WorkspaceCommand's verb, its positional arguments, the
// snapshot base --base and --main name and the repeated --link values.
type workspaceArgs struct {
	verb       string
	positional []string
	base       *job.SourceBase
	links      []job.Link
	selection  *job.Selection
}

func parseWorkspaceArgs(args []string) (workspaceArgs, error) {
	if len(args) == 0 {
		return workspaceArgs{}, errors.New(workspaceUsage)
	}
	a := workspaceArgs{verb: args[0]}
	var sb job.SourceBase
	flags := map[string]*string{"--base": &sb.SHA, "--main": &sb.Main}
	for i := 1; i < len(args); i++ {
		value, isFlag := flags[args[i]]
		isLink := args[i] == "--link"
		switch {
		case isLink && i+1 < len(args):
			if err := a.addLink(args[i+1]); err != nil {
				return workspaceArgs{}, err
			}
			i++
		case (args[i] == "--target" || args[i] == "--toolchain") && i+1 < len(args):
			a.selectName(args[i], args[i+1])
			i++
		case isFlag && i+1 < len(args):
			*value, i = args[i+1], i+1
		case isFlag || isLink || strings.HasPrefix(args[i], "-"):
			return workspaceArgs{}, fmt.Errorf("gavel %s: flag %q needs a value or is unknown (want --base, --main, --link, --target, --toolchain)", WorkspaceCommand, args[i])
		default:
			a.positional = append(a.positional, args[i])
		}
	}
	if sb.Main != "" && sb.SHA == "" {
		return workspaceArgs{}, fmt.Errorf("gavel %s: --main needs --base", WorkspaceCommand)
	}
	if sb.SHA != "" {
		a.base = &sb
	}
	if err := a.selection.Validate(); err != nil {
		return workspaceArgs{}, fmt.Errorf("gavel %s: %w", WorkspaceCommand, err)
	}
	if a.selection != nil && a.verb != "job" {
		return workspaceArgs{}, fmt.Errorf("gavel %s %s takes no --target or --toolchain", WorkspaceCommand, a.verb)
	}
	return a, nil
}

func (a *workspaceArgs) selectName(flag, name string) {
	if a.selection == nil {
		a.selection = &job.Selection{}
	}
	if flag == "--target" {
		a.selection.Targets = append(a.selection.Targets, name)
		return
	}
	a.selection.Toolchains = append(a.selection.Toolchains, name)
}

func (a *workspaceArgs) addLink(value string) error {
	l, err := job.ParseLink(value)
	if err != nil {
		return fmt.Errorf("gavel %s --link: %w", WorkspaceCommand, err)
	}
	if slices.ContainsFunc(a.links, func(have job.Link) bool { return have.Path == l.Path }) {
		return fmt.Errorf("gavel %s --link links %s more than once", WorkspaceCommand, l.Path)
	}
	a.links = append(a.links, l)
	return nil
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
