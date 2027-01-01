package serve

import (
	"bufio"
	"fmt"
	"path"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/gliderlabs/ssh"
)

func (p *runnerProxy) handleExec(sess ssh.Session, fingerprint string) {
	in := bufio.NewReaderSize(sess, proxyHeaderSize)
	var req remote.ExecRequest
	if err := readProxyHeader(in, &req); err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		_ = sess.Exit(1)
		return
	}
	wire, location, err := proxyExecRequest(req)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		_ = sess.Exit(remote.ExecRefusedExitCode)
		return
	}
	wire.Fingerprint = fingerprint
	switch wire.Op {
	case "release":
		wire.Success = p.releasedJobSucceeded(proxyJobKey{fingerprint: fingerprint, repo: wire.Repo, id: wire.ID})
		_ = sess.Exit(p.sessionCall(sess, wire, nil))
	case "exec":
		if location.kind == jobsDir && wire.Argv[1] != "__dial" {
			p.handleJobExec(sess, wire, in, proxyJobKey{fingerprint: fingerprint, repo: location.repo, id: location.id})
			return
		}
		_ = sess.Exit(p.sessionCall(sess, wire, in))
	default:
		_ = sess.Exit(p.sessionCall(sess, wire, nil))
	}
}

func proxyExecRequest(req remote.ExecRequest) (proxyRequest, proxyLocation, error) {
	if err := req.Validate(); err != nil {
		return proxyRequest{}, proxyLocation{}, err
	}
	sub := req.Argv[1]
	if sub == WorkspaceCommand {
		if req.Dir != "" || len(req.Env) != 0 {
			return proxyRequest{}, proxyLocation{}, fmt.Errorf("gavel %s does not accept a dir or environment in proxy mode", sub)
		}
		wire, err := proxyWorkspaceRequest(req.Argv[2:])
		return wire, proxyLocation{}, err
	}
	if i, ok := execPathOperand[sub]; ok && len(req.Argv) > i {
		operand := req.Argv[i]
		if !path.IsAbs(operand) {
			operand = path.Join(req.Dir, operand)
		}
		location, err := proxyLocationFor(operand)
		if err != nil {
			return proxyRequest{}, proxyLocation{}, fmt.Errorf("gavel %s operand: %w", sub, err)
		}
		if req.Dir == "" {
			req.Dir = location.root
		}
		if req.Dir != location.root && !strings.HasPrefix(req.Dir, location.root+"/") {
			return proxyRequest{}, proxyLocation{}, fmt.Errorf("gavel %s directory operand must be inside the request's proxy workspace", sub)
		}
		req.Argv[i] = operand
	}
	location, err := proxyLocationFor(req.Dir)
	if err != nil {
		return proxyRequest{}, proxyLocation{}, fmt.Errorf("gavel %s: %w", sub, err)
	}
	return proxyRequest{Op: "exec", Dir: req.Dir, Argv: req.Argv, Env: req.Env}, location, nil
}

type proxyLocation struct {
	repo, kind, id, root string
}

func proxyLocationFor(dir string) (proxyLocation, error) {
	parts := strings.Split(dir, "/")
	if len(parts) < 7 || parts[0] != "" || parts[1] != "proxy" || parts[6] != "src" || path.Clean(dir) != dir {
		return proxyLocation{}, fmt.Errorf("directory %q must be inside a proxy workspace or job", dir)
	}
	repo := parts[2] + "/" + parts[3]
	if clean, err := checkedProxyRepo(repo); err != nil || clean != repo {
		return proxyLocation{}, fmt.Errorf("invalid repository in proxy workspace path %q", dir)
	}
	kind, id := parts[4], parts[5]
	if (kind != jobsDir || !jobIDPattern.MatchString(id)) && (kind != workspacesDir || !WorkspaceNamePattern.MatchString(id)) {
		return proxyLocation{}, fmt.Errorf("invalid proxy workspace or job path %q", dir)
	}
	return proxyLocation{repo: repo, kind: kind, id: id, root: strings.Join(parts[:7], "/")}, nil
}

// proxyLinksVersion is the gavel-proxy workspace protocol that reads Links.
const proxyLinksVersion = 2

func proxyWorkspaceRequest(args []string) (proxyRequest, error) {
	a, err := parseWorkspaceArgs(args)
	if err != nil {
		return proxyRequest{}, err
	}
	verb, pos, base := a.verb, a.positional, a.base
	req := proxyRequest{Op: verb, Base: base, Links: a.links, Select: a.selection}
	n := len(pos)
	switch {
	case verb == "list" && n <= 1 && base == nil:
		if n == 0 {
			return req, nil
		}
	case (verb == "open" || verb == "rm") && n == 2 && base == nil:
		req.Name = pos[1]
	case verb == "sync" && n == 3:
		req.Name, req.Ref = pos[1], pos[2]
	case verb == "job" && n == 2:
		req.Ref = pos[1]
	case verb == "release" && n == 2 && base == nil:
		req.ID = pos[1]
		if !jobIDPattern.MatchString(req.ID) {
			return proxyRequest{}, fmt.Errorf("invalid proxy job ID %q", req.ID)
		}
	default:
		return proxyRequest{}, fmt.Errorf("%s (got %q)", workspaceUsage, args)
	}
	if verb == "open" || verb == "rm" || verb == "sync" {
		if !WorkspaceNamePattern.MatchString(req.Name) {
			return proxyRequest{}, fmt.Errorf("workspace name %q must match %s", req.Name, WorkspaceNamePattern)
		}
	}
	if verb == "sync" || verb == "job" {
		if err := checkedOffloadRef(req.Ref); err != nil {
			return proxyRequest{}, err
		}
	} else if len(req.Links) > 0 {
		return proxyRequest{}, fmt.Errorf("gavel %s %s takes no --link", WorkspaceCommand, verb)
	}
	if len(req.Links) > 0 {
		// A broker older than linked checkouts refuses the version rather
		// than dropping Links.
		req.Version = proxyLinksVersion
	}
	req.Repo, err = checkedProxyRepo(pos[0])
	return req, err
}
