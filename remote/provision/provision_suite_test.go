package provision

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestProvision(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Provision Suite")
}

func ctx() context.Context { return context.Background() }

// fakeRunner records every argv and answers `ssh -G` with sshG, and other
// commands from errs, else replies, keyed by the longest substring of the
// command's last argument.
type fakeRunner struct {
	calls  [][]string
	stdins []string
	// interactive are the calls run attached to the terminal.
	interactive [][]string
	sshG        string
	replies     map[string]string
	errs        map[string]error
	onRun       func(name string, args []string)
}

// longestKey is the longest key of m contained in command, or "".
func longestKey[V any](m map[string]V, command string) string {
	best := ""
	for key := range m {
		if strings.Contains(command, key) && len(key) > len(best) {
			best = key
		}
	}
	return best
}

func (f *fakeRunner) Run(_ context.Context, cmd Command) ([]byte, error) {
	name, args := cmd.Name, cmd.Args
	f.calls = append(f.calls, append([]string{name}, args...))
	input := ""
	if cmd.Stdin != nil {
		data, err := io.ReadAll(cmd.Stdin)
		Expect(err).NotTo(HaveOccurred())
		input = string(data)
	}
	f.stdins = append(f.stdins, input)
	if cmd.Interactive {
		f.interactive = append(f.interactive, f.calls[len(f.calls)-1])
	}
	if f.onRun != nil {
		f.onRun(name, args)
	}
	if name == "ssh" && slices.Contains(args, "-G") {
		return []byte(f.sshG), nil
	}
	if len(args) == 0 {
		return nil, nil
	}
	command := args[len(args)-1]
	if key := longestKey(f.errs, command); key != "" {
		return nil, f.errs[key]
	}
	if key := longestKey(f.replies, command); key != "" {
		return []byte(f.replies[key]), nil
	}
	return nil, nil
}

// fakeStore reads runners from home and records the writes.
type fakeStore struct {
	home     map[string]verify.RemoteRunner
	upserted map[string]verify.RemoteRunner
	removed  []string
}

func (*fakeStore) Path() string { return "~/.gavel.yaml" }

func (f *fakeStore) Read(name string) (verify.RemoteRunner, bool, error) {
	runner, ok := f.home[name]
	return runner, ok, nil
}

func (f *fakeStore) Upsert(name string, runner verify.RemoteRunner) error {
	if f.upserted == nil {
		f.upserted = map[string]verify.RemoteRunner{}
	}
	f.upserted[name] = runner
	return nil
}

func (f *fakeStore) Remove(name string) error {
	f.removed = append(f.removed, name)
	return nil
}

// fakeHandshaker takes delay per call, refuses the first refusals
// connections, then answers a runner whose url names a host in byHost with
// its info, else the next of sequence, and once that is drained, info or err.
// onCall runs at the start of each call.
type fakeHandshaker struct {
	mu       sync.Mutex
	info     remote.RunnerInfo
	err      error
	refusals int
	sequence []remote.RunnerInfo
	byHost   map[string]remote.RunnerInfo
	delay    time.Duration
	onCall   func()
	runners  []verify.RemoteRunner
}

func (f *fakeHandshaker) Handshake(_ context.Context, runner verify.RemoteRunner) (remote.RunnerInfo, error) {
	time.Sleep(f.delay)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.onCall != nil {
		f.onCall()
	}
	f.runners = append(f.runners, runner)
	for host, info := range f.byHost {
		if strings.Contains(runner.URL(), "@"+host+":") {
			return info, nil
		}
	}
	if f.refusals > 0 {
		f.refusals--
		return remote.RunnerInfo{}, fmt.Errorf("connect builder.lan:2222: %w", syscall.ECONNREFUSED)
	}
	if len(f.sequence) > 0 {
		next := f.sequence[0]
		f.sequence = f.sequence[1:]
		return next, nil
	}
	return f.info, f.err
}
