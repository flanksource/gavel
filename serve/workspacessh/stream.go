package workspacessh

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/sandbox"
	"github.com/gliderlabs/ssh"
	"golang.org/x/sync/errgroup"
)

type frame struct {
	Data          []byte
	Width, Height int
	Signal        string
}

func stream(ctx context.Context, sess ssh.Session, env *substrate.Env, argv []string) (int, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	process := substrate.Process{Command: argv, Cwd: sandbox.WorkspaceCheckout, Env: maps.Clone(sandbox.WorkspaceEnv), Stdin: true}
	terminal, windows, tty := sess.Pty()
	if tty {
		process.Command = []string{"/usr/local/bin/gavel", "runner", "workspace-pty", argv[0]}
		process.Env["TERM"] = terminal.Term
		process.Env["SHELL"] = argv[0]
	}
	proc, err := env.Start(ctx, process)
	if err != nil {
		return 1, err
	}
	var output errgroup.Group
	copyOutput := func(w io.Writer, r io.ReadCloser) error {
		_, err := io.Copy(w, r)
		err = errors.Join(err, r.Close())
		if err != nil {
			cancel(err)
		}
		return err
	}
	output.Go(func() error { return copyOutput(sess, proc.Stdout(ctx)) })
	output.Go(func() error { return copyOutput(sess.Stderr(), proc.Stderr(ctx)) })
	go func() {
		input := proc.Input(ctx)
		var err error
		if tty {
			err = terminalInput(ctx, sess, input, terminal.Window, windows)
		} else {
			_, err = io.Copy(input, sess)
		}
		if err = errors.Join(err, input.Close()); err != nil {
			cancel(err)
		}
	}()
	code, err := proc.Wait(ctx)
	if err != nil {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer stop()
		err = errors.Join(err, context.Cause(ctx), proc.Kill(cleanup))
		cancel(err)
	}
	return code, errors.Join(err, output.Wait())
}

func terminalInput(ctx context.Context, sess ssh.Session, w io.Writer, initial ssh.Window, windows <-chan ssh.Window) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	enc := json.NewEncoder(w)
	if err := enc.Encode(frame{Width: initial.Width, Height: initial.Height}); err != nil {
		return err
	}
	frames := make(chan frame)
	done := make(chan error, 1)
	signals := make(chan ssh.Signal, 4)
	sess.Signals(signals)
	defer sess.Signals(nil)
	go func() {
		buf := make([]byte, 8192)
		for {
			n, err := sess.Read(buf)
			if n > 0 {
				select {
				case frames <- frame{Data: append([]byte(nil), buf[:n]...)}:
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				done <- err
				return
			}
		}
	}()
	for {
		var f frame
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-done:
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		case f = <-frames:
		case win, ok := <-windows:
			if !ok {
				return nil
			}
			f = frame{Width: win.Width, Height: win.Height}
		case sig := <-signals:
			f.Signal = string(sig)
		}
		if err := enc.Encode(f); err != nil {
			return err
		}
	}
}
