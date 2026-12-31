package client

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
)

// Push runs git against a port of this machine, because git cannot use this program's SSH connection. git's own
// protocol is the same over a socket as over SSH.
func (c *sshClient) Push(ctx context.Context, p Push) error {
	if err := p.validate(); err != nil {
		return err
	}
	r, err := newRelay(ctx)
	if err != nil {
		return err
	}
	pushing, stop := context.WithCancel(ctx)
	defer stop()
	// This address stays out of the arguments of every process: unlike HTTP, git needs no helper for it.
	path := "/" + r.secret + "/" + p.Repo
	var serving sync.WaitGroup
	serving.Go(func() {
		r.serveGit(pushing, path, func(ctx context.Context, conn net.Conn) error { return c.receive(ctx, p.Repo, conn) })
	})
	err = r.push(ctx, p, destination{url: "git://" + r.listener.Addr().String() + path, shown: "ssh://" + c.address + "/" + p.Repo,
		settings: [][2]string{{"protocol.git.allow", "always"}}})
	stop()
	closed := r.listener.Close()
	serving.Wait()
	return errors.Join(err, closed)
}

// receive takes a push from conn, which has git at its other end.
func (c *sshClient) receive(ctx context.Context, repo string, conn net.Conn) error {
	stderr := &cappedBuffer{}
	code, err := c.do(ctx, workspace.Request{Op: "receive", Repo: repo}, workspace.Streams{Stdin: conn, Stdout: conn, Stderr: stderr})
	if err == nil && code != 0 {
		err = fmt.Errorf("the builder's git ended with status %d: %s", code, stderr)
	}
	return err
}

// serveGit hands every connection that asks for path to receive, until the listener closes.
func (r *relay) serveGit(ctx context.Context, path string, receive func(context.Context, net.Conn) error) {
	var connections sync.WaitGroup
	defer connections.Wait()
	for {
		conn, err := r.listener.Accept()
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				r.fail(fmt.Errorf("relay git to the builder: %w", err))
			}
			return
		}
		connections.Go(func() {
			defer conn.Close()
			stop := context.AfterFunc(ctx, func() { conn.Close() })
			defer stop()
			// Another program's connection is no reason to fail the push.
			if asked, err := readGitRequest(conn); err != nil || subtle.ConstantTimeCompare([]byte(asked), []byte("git-receive-pack "+path)) != 1 {
				return
			}
			if err := receive(ctx, conn); err != nil {
				r.fail(err)
			}
		})
	}
}

// readGitRequest reads the first packet of git's protocol: its length as four hexadecimal digits, a command, and
// parameters after a NUL.
func readGitRequest(conn net.Conn) (string, error) {
	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return "", err
	}
	size := make([]byte, 4)
	if _, err := io.ReadFull(conn, size); err != nil {
		return "", err
	}
	length, err := strconv.ParseUint(string(size), 16, 16)
	if err != nil || length <= 4 {
		return "", fmt.Errorf("invalid packet length %q", size)
	}
	request := make([]byte, length-4)
	if _, err := io.ReadFull(conn, request); err != nil {
		return "", err
	}
	command, _, _ := strings.Cut(string(request), "\x00")
	return command, conn.SetReadDeadline(time.Time{})
}
