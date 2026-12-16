package workspacessh

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"

	"github.com/creack/pty"
)

type frame struct {
	Data          []byte
	Width, Height int
	Signal        string
}

func (f frame) size() (*pty.Winsize, error) {
	if f.Width < 1 || f.Width > 65535 || f.Height < 1 || f.Height > 65535 {
		return nil, errors.New("invalid terminal size")
	}
	return &pty.Winsize{Rows: uint16(f.Height), Cols: uint16(f.Width)}, nil
}

// Terminal runs inside the guest. Only input is framed. Output remains the raw PTY stream.
func Terminal(ctx context.Context, shell string, in io.ReadCloser, out io.Writer) (int, error) {
	if shell != "/bin/bash" && shell != "/bin/zsh" {
		return 1, errors.New("unsupported workspace shell")
	}
	stop := context.AfterFunc(ctx, func() { _ = in.Close() })
	defer stop()
	frames := bufio.NewScanner(in)
	frames.Buffer(make([]byte, 64<<10), 1<<20)
	var first frame
	if !frames.Scan() || json.Unmarshal(frames.Bytes(), &first) != nil {
		if ctx.Err() != nil {
			return 1, ctx.Err()
		}
		if frames.Err() != nil {
			return 1, frames.Err()
		}
		return 1, errors.New("expected initial terminal size")
	}
	size, err := first.size()
	if err != nil {
		return 1, err
	}
	cmd := exec.CommandContext(ctx, shell, "-i")
	master, err := pty.StartWithSize(cmd, size)
	if err != nil {
		return 1, err
	}
	defer master.Close()
	input, output := make(chan error, 1), make(chan error, 1)
	go func() { input <- readTerminal(frames, master, cmd.Process) }()
	go func() {
		_, err := io.Copy(out, master)
		if errors.Is(err, syscall.EIO) {
			err = nil
		}
		output <- err
	}()
	select {
	case err = <-input:
		if err != nil {
			_ = cmd.Process.Kill()
		}
		err = errors.Join(err, <-output)
	case err = <-output:
		if err != nil {
			_ = cmd.Process.Kill()
		}
	}

	wait := cmd.Wait()
	if err != nil {
		return 1, err
	}
	var exit *exec.ExitError
	if errors.As(wait, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, wait
}

func readTerminal(frames *bufio.Scanner, master *os.File, child *os.Process) error {
	for frames.Scan() {
		var f frame
		if err := json.Unmarshal(frames.Bytes(), &f); err != nil {
			return err
		}
		switch {
		case len(f.Data) > 0:
			if _, err := master.Write(f.Data); err != nil {
				return err
			}
		case f.Signal != "":
			sig, ok := map[string]syscall.Signal{"INT": syscall.SIGINT, "TERM": syscall.SIGTERM, "HUP": syscall.SIGHUP, "QUIT": syscall.SIGQUIT}[f.Signal]
			if !ok {
				return fmt.Errorf("unsupported terminal signal %q", f.Signal)
			}
			if err := child.Signal(sig); err != nil {
				return err
			}
		default:
			size, err := f.size()
			if err != nil {
				return err
			}
			if err := pty.Setsize(master, size); err != nil {
				return err
			}
		}
	}
	if err := frames.Err(); err != nil {
		return err
	}
	err := child.Signal(syscall.SIGHUP)
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
