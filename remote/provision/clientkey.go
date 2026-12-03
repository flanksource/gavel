package provision

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	"golang.org/x/crypto/ssh"
)

// Prompter asks the user a yes/no question, or one with a free-form answer.
type Prompter interface {
	Confirm(question string) (bool, error)
	Ask(question string) (string, error)
}

// TerminalPrompter asks on Out and reads one answer line from In; an empty
// answer is yes.
type TerminalPrompter struct {
	In  io.Reader
	Out io.Writer
}

// Ask prints question and returns the trimmed answer line.
func (t TerminalPrompter) Ask(question string) (string, error) {
	if _, err := fmt.Fprint(t.Out, question+" "); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(t.In).ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", fmt.Errorf("read answer: %w", err)
	}
	return strings.TrimSpace(line), nil
}

func (t TerminalPrompter) Confirm(question string) (bool, error) {
	answer, err := t.Ask(question)
	if err != nil {
		return false, err
	}
	switch strings.ToLower(answer) {
	case "", "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("answer %q: want y or n", answer)
	}
}

const createKeyQuestion = "No SSH key the runner accepts. Create ~/.ssh/id_ed25519 with ssh-keygen -t ed25519? [Y/n]"

// resolveClientKey is add's pre-flight, run before any ssh call and before the
// steps render, so a prompt never fights the live renderer. Without a key the
// runner accepts it creates ~/.ssh/id_ed25519: with --create-key at once and
// without a passphrase, else after asking, letting ssh-keygen ask for one. A
// dry run never creates a key: with --create-key it plans one.
func (p *Provisioner) resolveClientKey(ctx context.Context, opts AddOptions) (ClientKey, error) {
	key, cause := FindClientKey(ctx, p.Runner, p.LocalHome, opts.Identity)
	if !errors.Is(cause, ErrNoClientKey) || opts.Identity != "" {
		return key, cause
	}
	path := filepath.Join(p.LocalHome, ".ssh", "id_ed25519")
	if err := refuseExistingKey(path, cause); err != nil {
		return ClientKey{}, err
	}
	switch {
	case opts.DryRun && opts.CreateKey:
		return ClientKey{Identity: path, Planned: true}, nil
	case opts.DryRun:
		return ClientKey{}, cause
	case opts.CreateKey:
		return p.createUnprotectedKey(ctx, path)
	case p.Prompter == nil:
		return ClientKey{}, fmt.Errorf("%w; or rerun with --create-key", cause)
	}
	return p.offerKey(ctx, path, cause)
}

// refuseExistingKey fails when path exists: its .pub would have been picked,
// so the key is unusable, and ssh-keygen must never overwrite it.
func refuseExistingKey(path string, cause error) error {
	_, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	return fmt.Errorf("%w; %s exists without a usable %s.pub and is never overwritten: recreate the public key with ssh-keygen -y -f %s, or pass --identity",
		cause, path, path, path)
}

// offerKey prints why no key is usable and asks to create one; ssh-keygen
// then runs on the terminal so the user picks a passphrase.
func (p *Provisioner) offerKey(ctx context.Context, path string, cause error) (ClientKey, error) {
	if _, err := fmt.Fprintln(p.Stderr, cause); err != nil {
		return ClientKey{}, err
	}
	create, err := p.Prompter.Confirm(createKeyQuestion)
	if err != nil {
		return ClientKey{}, fmt.Errorf("ask to create %s: %w", path, err)
	}
	if !create {
		return ClientKey{}, cause
	}
	argv, err := keygenArgs(path)
	if err != nil {
		return ClientKey{}, err
	}
	if _, err := p.Runner.Run(ctx, Command{Name: "ssh-keygen", Args: argv, Interactive: true}); err != nil {
		return ClientKey{}, err
	}
	if err := p.loadIntoAgent(ctx, path); err != nil {
		return ClientKey{}, err
	}
	return FindClientKey(ctx, p.Runner, p.LocalHome, path)
}

// createUnprotectedKey creates the key with no passphrase, since no terminal
// is there to type one, and warns how to add one.
func (p *Provisioner) createUnprotectedKey(ctx context.Context, path string) (ClientKey, error) {
	argv, err := keygenArgs(path)
	if err != nil {
		return ClientKey{}, err
	}
	if _, err := p.Runner.Run(ctx, Command{Name: "ssh-keygen", Args: append(argv, "-N", "")}); err != nil {
		return ClientKey{}, err
	}
	if _, err := fmt.Fprintf(p.Stderr, "warning: created %s without a passphrase (--create-key); add one with ssh-keygen -p -f %s, then load it with %s\n",
		path, path, strings.Join(remote.AgentLoadCommand(path), " ")); err != nil {
		return ClientKey{}, err
	}
	return FindClientKey(ctx, p.Runner, p.LocalHome, path)
}

// keygenArgs is the ssh-keygen argv creating an ed25519 key at path, commented gavel@<hostname>.
func keygenArgs(path string) ([]string, error) {
	host, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("hostname for the %s comment: %w", path, err)
	}
	return []string{"-t", "ed25519", "-f", path, "-C", "gavel@" + host}, nil
}

// loadIntoAgent runs ssh-add on the terminal for a passphrase-protected key,
// so add's handshake can sign with it.
func (p *Provisioner) loadIntoAgent(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the created key: %w", err)
	}
	_, err = ssh.ParseRawPrivateKey(data)
	var locked *ssh.PassphraseMissingError
	if !errors.As(err, &locked) {
		return err
	}
	load := remote.AgentLoadCommand(path)
	if _, err := p.Runner.Run(ctx, Command{Name: load[0], Args: load[1:], Interactive: true}); err != nil {
		return fmt.Errorf("%w: %s is passphrase-protected and not loaded in ssh-agent: run %s", err, path, strings.Join(load, " "))
	}
	return nil
}
