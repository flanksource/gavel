package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
)

func workspaceSSH(name string) (*verify.SSHRunner, error) {
	cfg, err := configuredRunner(name)
	if err == nil && cfg.Proxy != nil {
		return &cfg.Proxy.SSHRunner, nil
	}
	if err != nil || cfg.SSH == nil {
		return nil, err
	}
	endpoint, err := url.Parse(cfg.SSH.URL)
	if err != nil {
		return nil, err
	}
	if endpoint.User.Username() != "ws" {
		return nil, nil
	}
	return cfg.SSH, nil
}

func workspaceRequest(ctx context.Context, cfg verify.SSHRunner, req remoteExecRequest) (workspaceauth.Request, error) {
	_, _, fallback, err := cfg.Parse()
	if err != nil {
		return workspaceauth.Request{}, err
	}
	key, err := runner.ResolveWorkspaceKey(ctx, runner.WorkspaceKeyOptions{Hosted: true, WorkDir: ".", Name: req.workspace, FallbackRepo: fallback})
	if err != nil {
		return workspaceauth.Request{}, err
	}
	r := workspaceauth.Request{Op: req.verb, Name: key.Name, Repo: key.Repo, Ref: req.ref}
	if req.verb == "exec" {
		if req.tty {
			return r, errors.New("use remote shell for interactive workspace sessions")
		}
		r.Argv = req.argv
	}
	if req.verb == "shell" && req.workspace == "" && req.ref == "" {
		branch, err := exec.CommandContext(ctx, "git", "branch", "--show-current").Output()
		if err != nil {
			return r, fmt.Errorf("resolve workspace branch: %w", err)
		}
		r.Ref = strings.TrimSpace(string(branch))
		if r.Ref == "" {
			return r, errors.New("detached checkout requires an explicit --ref")
		}
	}
	return r, nil
}

func workspaceSession(ctx context.Context, cfg verify.SSHRunner, r workspaceauth.Request) (err error) {
	client, err := remote.DialRunner(ctx, cfg)
	if err != nil {
		return err
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	info, err := remote.ClientHandshake(client)
	if err != nil {
		return err
	}
	if !info.WorkspaceSSH {
		return errors.New("server does not support hosted workspace SSH")
	}
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	session.Stdout, session.Stderr = os.Stdout, os.Stderr
	if r.Op == "shell" || r.Op == "exec" {
		session.Stdin = os.Stdin
	}
	if r.Op == "shell" {
		sizes, restore, terminalErr := openLocalTerminal()
		if terminalErr != nil {
			return terminalErr
		}
		defer func() { err = errors.Join(err, restore()) }()
		size := <-sizes
		if err := session.RequestPty(os.Getenv("TERM"), int(size.Height), int(size.Width), ssh.TerminalModes{}); err != nil {
			return err
		}
		go func() {
			for size := range sizes {
				if err := session.WindowChange(int(size.Height), int(size.Width)); err != nil {
					return
				}
			}
		}()
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return session.Run("workspace-v1 " + base64.RawURLEncoding.EncodeToString(data))
}

func workspaceExec(ctx context.Context, cfg verify.SSHRunner, req remoteExecRequest) error {
	r, err := workspaceRequest(ctx, cfg, req)
	if err != nil {
		return err
	}
	err = workspaceSession(ctx, cfg, r)
	var exit *ssh.ExitError
	if errors.As(err, &exit) {
		os.Exit(exit.ExitStatus())
	}
	return err
}
