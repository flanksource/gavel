package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
)

// maxGitOutput is how much of git's output an error repeats.
const maxGitOutput = 2 << 10

var offloadRef = regexp.MustCompile("^refs/gavel/offload/[a-zA-Z0-9_-]{1,128}$")

func (p Push) validate() error {
	owner, name, ok := strings.Cut(p.Repo, "/")
	if !ok || !workspace.ValidName(owner) || !workspace.ValidName(name) {
		return invalid(fmt.Sprintf("want a repository as owner/name, got %.200q", p.Repo))
	}
	if !workspace.CommitPattern.MatchString(p.Commit) || !offloadRef.MatchString(p.Ref) {
		return invalid(fmt.Sprintf("want a full commit and a refs/gavel/offload/ ref to push, got %.80q and %.200q", p.Commit, p.Ref))
	}
	return nil
}

// relay is where git connects on this machine. It lets only that git through, because every user of the machine can
// reach the port, and remembers why the builder refused a push, which git itself tells badly.
type relay struct {
	listener net.Listener
	secret   string

	mu  sync.Mutex
	err error
}

func newRelay(ctx context.Context) (*relay, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("open a port for git: %w", err)
	}
	return &relay{listener: listener, secret: randomHex(32)}, nil
}

func randomHex(n int) string {
	data := make([]byte, n)
	rand.Read(data)
	return hex.EncodeToString(data)
}

func (r *relay) fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// A request is canceled when git leaves, and git says why it did.
	if r.err == nil && !errors.Is(err, context.Canceled) {
		r.err = err
	}
}

func (r *relay) failure() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

// destination is the relay as git sees it. shown is what the user sees instead of url.
type destination struct {
	url, shown string
	// settings are git's, besides those of every push.
	settings [][2]string
}

// push runs git. The relay's address reaches it through its environment, which other users cannot read.
func (r *relay) push(ctx context.Context, p Push, to destination) error {
	// No remote of the repository has this name.
	name := "builder-" + randomHex(4)
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "--no-follow-tags", "--no-signed", "--recurse-submodules=no",
		"--", name, p.Commit+":"+p.Ref)
	cmd.Dir = p.Dir
	cmd.Env = gitEnvironment(os.Environ(), append([][2]string{
		{"remote." + name + ".url", to.url}, {"remote." + name + ".pushurl", to.url},
		// The longest match wins, so no other setting rewrites the address.
		{"url." + to.url + ".insteadOf", to.url},
		{"credential.helper", ""}, {"core.hooksPath", os.DevNull},
		// An empty value drops those that a configuration file adds.
		{"push.pushOption", ""}, {"push.negotiate", "false"},
	}, to.settings...))
	out := &gitOutput{next: p.Progress, hide: strings.NewReplacer(to.url, to.shown, r.secret, "...")}
	cmd.Stdout, cmd.Stderr = out, out
	// git's helpers keep the output open for as long as they live.
	cmd.WaitDelay = 5 * time.Second
	err := cmd.Run()
	flushed := out.flush()
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil && r.failure() != nil:
		return fmt.Errorf("push to %s: %w", to.shown, r.failure())
	case err != nil:
		return fmt.Errorf("push to %s: git: %w: %s", to.shown, err, bytes.TrimSpace(out.tail))
	}
	return flushed
}

// keptGit are the only variables of git that say where its own files are, and not which repository to use.
var keptGit = map[string]bool{"GIT_EXEC_PATH": true, "GIT_CONFIG_GLOBAL": true, "GIT_CONFIG_SYSTEM": true, "GIT_CONFIG_NOSYSTEM": true}

func gitEnvironment(environ []string, settings [][2]string) []string {
	var out []string
	for _, entry := range environ {
		// A trace would print the relay's secret.
		if name, _, _ := strings.Cut(entry, "="); !strings.HasPrefix(name, "GIT_") || keptGit[name] {
			out = append(out, entry)
		}
	}
	out = append(out, "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_PROXY_COMMAND=", "GIT_CONFIG_COUNT="+strconv.Itoa(len(settings)))
	for i, setting := range settings {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, setting[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, setting[1]))
	}
	return out
}

// gitOutput passes git's output on in whole lines, so that hide finds the relay's address in them.
type gitOutput struct {
	next io.Writer
	hide *strings.Replacer
	line []byte
	tail []byte
}

func (o *gitOutput) Write(p []byte) (int, error) {
	o.line = append(o.line, p...)
	// Progress ends its lines with a carriage return.
	end := bytes.LastIndexAny(o.line, "\r\n") + 1
	if end == 0 {
		return len(p), nil
	}
	whole := o.hide.Replace(string(o.line[:end]))
	o.line = append(o.line[:0], o.line[end:]...)
	return len(p), o.pass(whole)
}

func (o *gitOutput) flush() error {
	rest := o.hide.Replace(string(o.line))
	o.line = nil
	return o.pass(rest)
}

func (o *gitOutput) pass(text string) error {
	o.tail = append(o.tail, text...)
	o.tail = o.tail[max(0, len(o.tail)-maxGitOutput):]
	if o.next == nil || text == "" {
		return nil
	}
	_, err := io.WriteString(o.next, text)
	return err
}
