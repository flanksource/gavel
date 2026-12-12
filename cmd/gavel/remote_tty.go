package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"github.com/flanksource/gavel/remote/targetapi"
)

// requireLocalTerminal fails unless stdin and stdout are a terminal.
func requireLocalTerminal() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("stdin and stdout are not a terminal")
	}
	return nil
}

// openLocalTerminal puts the terminal on stdin in raw mode and delivers the
// size of the one on stdout, first now and then on every SIGWINCH, until
// restore puts the terminal back.
func openLocalTerminal() (<-chan targetapi.TerminalSize, func() error, error) {
	if err := requireLocalTerminal(); err != nil {
		return nil, nil, err
	}
	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	if _, _, err := term.GetSize(out); err != nil {
		return nil, nil, fmt.Errorf("read the terminal size: %w", err)
	}
	state, err := term.MakeRaw(in)
	if err != nil {
		return nil, nil, fmt.Errorf("put the terminal in raw mode: %w", err)
	}
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	sizes, done := make(chan targetapi.TerminalSize), make(chan struct{})
	go func() {
		defer close(sizes)
		for {
			// A size that cannot be read mid-session keeps the last one.
			if width, height, err := term.GetSize(out); err == nil {
				select {
				case sizes <- targetapi.TerminalSize{Width: uint16(width), Height: uint16(height)}:
				case <-done:
					return
				}
			}
			select {
			case <-winch:
			case <-done:
				return
			}
		}
	}()
	restore := func() error {
		signal.Stop(winch)
		close(done)
		return term.Restore(in, state)
	}
	return sizes, restore, nil
}
