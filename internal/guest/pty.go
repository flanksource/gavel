package guest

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
	"golang.org/x/sys/unix"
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
	stream, err := terminalStream(master)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return 1, err
	}
	defer stream.Close()
	defer context.AfterFunc(ctx, func() { _ = stream.Close() })()
	input, output := make(chan error, 1), make(chan error, 1)
	go func() { input <- readTerminal(frames, stream, cmd.Process) }()
	go func() {
		_, err := io.Copy(out, stream)
		if errors.Is(err, syscall.EIO) {
			err = nil
		}
		output <- err
	}()
	select {
	case err = <-input:
		if err != nil {
			_ = cmd.Process.Kill()
			_ = stream.Close()
		}
		err = errors.Join(err, <-output)
	case err = <-output:
		if err != nil {
			_ = cmd.Process.Kill()
		}
	}

	wait := cmd.Wait()
	if ctx.Err() != nil {
		return 1, ctx.Err()
	}
	if err != nil {
		return 1, err
	}
	var exit *exec.ExitError
	if errors.As(wait, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, wait
}

// Resize calls File.Fd. Set nonblocking mode before NewFile so Go keeps
// the descriptor pollable across resizes and Close interrupts pending reads.
func terminalStream(master *os.File) (*os.File, error) {
	fd, err := unix.FcntlInt(master.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		_ = unix.Close(fd)
		return nil, err
	}
	return os.NewFile(uintptr(fd), master.Name()), nil
}

func readTerminal(frames *bufio.Scanner, stream *os.File, child *os.Process) error {
	for frames.Scan() {
		var f frame
		if err := json.Unmarshal(frames.Bytes(), &f); err != nil {
			return err
		}
		switch {
		case len(f.Data) > 0:
			if _, err := stream.Write(f.Data); err != nil {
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
			if err := pty.Setsize(stream, size); err != nil {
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
