package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing/iotest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"

	builderapi "github.com/flanksource/gavel/builder/workspace"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// fakeBuilder is gavel-proxy's broker behind gavel's own ssh listener. This
// test binary is its gavel. Every workspace has a home directory of its own,
// and every job a copy of its workspace.
type fakeBuilder struct {
	runner verify.RemoteRunner
	host   gossh.Signer
	// hostKey is host's file, git a bare repository to push to.
	hostKey, git, socket string
	// dir has the workspaces, and finish is builderEnv's file.
	dir, finish string

	mu          sync.Mutex
	limit, used int
	// tells is whether a request that waits is told its place in line, which an
	// older builder does not.
	tells      bool
	pushes     []string // the refs pushed, and "busy" for a refused one
	busyPushes int      // how many pushes to refuse
	renewals   int
	renewError string
	// failing is the step that a preparation fails in.
	failing  string
	prepared []job.Preparation
	jobs     []job.Job
	reported builderapi.Capacity
	outdated bool
	// refused is what every job is refused with, and ended how a job ends that
	// has exited.
	refused, ended *builderapi.Frame
	next           int
	// sessions stop what runs in them when they end.
	sessions map[string]context.CancelCauseFunc
	contexts map[string]context.Context
}

// startBuilder starts a builder with two job slots.
func startBuilder() *fakeBuilder {
	GinkgoHelper()
	home := GinkgoT().TempDir()
	GinkgoT().Setenv("HOME", home)
	GinkgoT().Setenv("XDG_CACHE_HOME", home)
	Expect(os.MkdirAll("../../.tmp", 0o700)).To(Succeed())
	dir, err := os.MkdirTemp("../../.tmp", "b-")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(safefs.SafeRemove, dir, safefs.RemoveContext{AllowedRoot: "../../.tmp"})
	dir, err = filepath.Abs(dir)
	Expect(err).NotTo(HaveOccurred())
	f := &fakeBuilder{limit: 2, dir: GinkgoT().TempDir(), finish: filepath.Join(home, "finish"), socket: filepath.Join(dir, "s"), git: filepath.Join(home, "app.git"), hostKey: filepath.Join(home, "host_key"),
		reported: builderapi.Capacity{Org: "acme", Host: builderapi.Host{CPUs: 16}, CPUs: 9, OS: "linux", Arch: "arm64"},
		sessions: map[string]context.CancelCauseFunc{}, contexts: map[string]context.Context{}}
	Expect(exec.Command("git", "init", "-q", "--bare", f.git).Run()).To(Succeed())
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: f.socket, Net: "unix"})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(listener.Close)
	go func() {
		for {
			conn, err := listener.AcceptUnix()
			if err != nil {
				return
			}
			go f.handle(conn)
		}
	}()
	f.startSSH()
	return f
}

// startSSH is `gavel ssh serve` in proxy mode.
func (f *fakeBuilder) startSSH() {
	GinkgoHelper()
	keys := newSSHServe() // for its identity and known_hosts file
	host, err := serve.LoadOrGenerateHostKey(f.hostKey)
	Expect(err).NotTo(HaveOccurred())
	server, err := serve.NewServer(serve.Options{ProxySocket: f.socket, HostKeyPath: f.hostKey, Version: sshTestVersion,
		AuthorizedKeys: filepath.Join(filepath.Dir(keys.runner.SSH.Identity), "authorized_keys")})
	Expect(err).NotTo(HaveOccurred())
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	go func() { _ = server.Serve(listener) }()
	DeferCleanup(func() { _ = server.Close() })
	line := knownHostLine(listener.Addr().String(), host.PublicKey())
	Expect(os.WriteFile(keys.runner.SSH.KnownHosts, []byte(line), 0o600)).To(Succeed())
	f.host = host
	f.runner = verify.RemoteRunner{SSH: &verify.SSHRunner{Proxy: true, URL: "ssh://" + listener.Addr().String() + "/acme/app",
		Identity: keys.runner.SSH.Identity, KnownHosts: keys.runner.SSH.KnownHosts}, Env: verify.RemoteEnv{Set: map[string]string{"STAGE": "test"}}}
}

func (f *fakeBuilder) resolver(local string) *Resolver {
	return NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"builder": f.runner}},
		Options{WorkDir: local, Executable: os.Args[0], Binary: provision.BinaryOptions{LocalVersion: sshTestVersion}})
}

func (f *fakeBuilder) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

func (f *fakeBuilder) running() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.used
}

// loseWorkspaces is what a broker that restarted, or let them expire, does.
func (f *fakeBuilder) loseWorkspaces() {
	f.set(func() {
		for id, stop := range f.sessions {
			stop(errors.New("expired"))
			delete(f.sessions, id)
		}
	})
}

type fakeFrames struct {
	mu  sync.Mutex
	out *json.Encoder
}

func (o *fakeFrames) send(frame builderapi.Frame) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.out.Encode(frame)
}

func (o *fakeFrames) Write(p []byte) (int, error) {
	return len(p), o.send(builderapi.Frame{Stdout: p})
}

type fakeStderr struct{ *fakeFrames }

func (o fakeStderr) Write(p []byte) (int, error) {
	return len(p), o.send(builderapi.Frame{Stderr: p})
}

func refuse(reason, text string) builderapi.Frame {
	return builderapi.Frame{Done: true, Code: 1, Error: text, Reason: reason}
}

func (f *fakeBuilder) handle(conn *net.UnixConn) {
	defer conn.Close()
	in := bufio.NewReader(conn)
	line, err := in.ReadBytes('\n')
	var req builderapi.Request
	if err != nil || json.Unmarshal(line, &req) != nil {
		return
	}
	out := &fakeFrames{out: json.NewEncoder(conn)}
	_ = out.send(f.answer(req, in, out))
}

func (f *fakeBuilder) answer(req builderapi.Request, in io.Reader, out *fakeFrames) builderapi.Frame {
	done := builderapi.Frame{Done: true}
	f.mu.Lock()
	outdated, renewError := f.outdated, f.renewError
	f.mu.Unlock()
	if outdated && req.Version > builderapi.ProtocolVersion {
		return refuse("", "unsupported workspace protocol version 3")
	}
	switch req.Op {
	case "list":
		return done
	case "capacity":
		f.mu.Lock()
		capacity := f.reported
		capacity.Slots = builderapi.Slots{Limit: f.limit, Used: f.used}
		f.mu.Unlock()
		data, _ := json.Marshal(capacity)
		_ = out.send(builderapi.Frame{Stdout: data})
		return done
	case "receive":
		return f.receive(in, out)
	case "job":
		return f.open(req, out)
	case "release":
		f.set(func() {
			if stop := f.sessions[req.ID]; stop != nil {
				stop(errors.New("released"))
			}
			delete(f.sessions, req.ID)
		})
		return done
	}
	if len(req.Argv) == 3 && req.Argv[1] == DialCommand {
		return f.dial(req.Argv[2], in, out)
	}
	session := f.session(req)
	switch {
	case session == nil:
		return refuse(builderapi.ReasonGone, "the workspace was not found, or has expired or been released")
	case req.Op == "exec":
		return f.exec(session, req, in, out)
	case renewError != "":
		return refuse("", renewError)
	}
	f.set(func() { f.renewals++ })
	_ = out.send(builderapi.Frame{Stdout: fmt.Appendf(nil, `{"id":%q,"expires":%q}`, req.ID, time.Now().Add(time.Minute).Format(time.RFC3339Nano))})
	return done
}

// session is the context of the workspace req names by its ID or directory.
func (f *fakeBuilder) session(req builderapi.Request) context.Context {
	id := req.ID
	if parts := strings.Split(req.Dir, "/"); len(parts) == 7 {
		id = parts[5]
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sessions[id] == nil {
		return nil
	}
	return f.contexts[id]
}

func (f *fakeBuilder) open(req builderapi.Request, out *fakeFrames) builderapi.Frame {
	if exec.Command("git", "-C", f.git, "cat-file", "-e", req.SHA+"^{commit}").Run() != nil {
		return refuse(builderapi.ReasonInvalid, "commit "+req.SHA+" was not pushed")
	}
	f.await(out, f.hasSlot)
	var id string
	f.set(func() {
		f.next++
		id = fmt.Sprintf("ws%d", f.next)
		for _, dir := range []string{"home", "src"} {
			Expect(os.MkdirAll(filepath.Join(f.dir, id, dir), 0o700)).To(Succeed())
		}
		f.contexts[id], f.sessions[id] = context.WithCancelCause(context.Background())
	})
	_ = out.send(builderapi.Frame{Stdout: fmt.Appendf(nil, "%s\t/proxy/%s/jobs/%s/src\n", id, req.Repo, id)})
	return builderapi.Frame{Done: true}
}

func (f *fakeBuilder) exec(session context.Context, req builderapi.Request, in io.Reader, out *fakeFrames) builderapi.Frame {
	prepares := slices.Equal(req.Argv, []string{"gavel", PrepareCommand})
	if !prepares && !slices.Equal(req.Argv, []string{"gavel", RunJobCommand, "--stdio"}) || req.Fork == prepares || len(req.Env) != 0 {
		return refuse(builderapi.ReasonInvalid, fmt.Sprintf("not a gavel job in a fork, or a preparation in the workspace: %+v", req))
	}
	f.mu.Lock()
	refused, ended := f.refused, f.ended
	f.mu.Unlock()
	if refused != nil && !prepares {
		return *refused
	}
	if !f.admit(req, out) {
		return refuse(builderapi.ReasonBusy, "all job slots are in use")
	}
	defer f.set(func() { f.used-- })
	workspace := filepath.Join(f.dir, strings.Split(req.Dir, "/")[5])
	if !prepares {
		fork, err := os.MkdirTemp(f.dir, "fork-")
		if err == nil {
			err = exec.Command("cp", "-R", workspace+"/.", fork).Run()
		}
		if err != nil {
			return refuse("", err.Error())
		}
		workspace = fork
	}
	done := f.run(session, workspace, req.Argv[1:], in, out)
	if ended != nil && !prepares {
		return *ended
	}
	return done
}

// run is a gavel command in the src directory of workspace, whose home
// directory is next to it.
func (f *fakeBuilder) run(session context.Context, workspace string, argv []string, in io.Reader, out *fakeFrames) builderapi.Frame {
	ctx, stop := context.WithCancel(session)
	defer stop()
	go func() {
		// A client that left shows only when something is sent to it.
		for ctx.Err() == nil {
			if out.send(builderapi.Frame{}) != nil {
				stop()
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	cmd := exec.CommandContext(ctx, os.Args[0], argv...)
	home := filepath.Join(workspace, "home")
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.WaitDelay = filepath.Join(workspace, "src"), out, fakeStderr{out}, time.Second
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "GAVEL_SLOT_") }) // of this test run
	cmd.Env = append(env, "HOME="+home, "XDG_CACHE_HOME="+filepath.Join(home, ".cache"), builderEnv+"="+f.finish, failingStepEnv+"="+f.failingStep())
	// Not cmd.Stdin, which the command would have to read to its end.
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return refuse("", err.Error())
	}
	go func() {
		_, _ = io.Copy(stdin, f.recorded(argv[0], in))
		_ = stdin.Close()
	}()
	err = cmd.Run()
	if session.Err() != nil {
		return refuse(builderapi.ReasonGone, "the workspace ended: "+context.Cause(session).Error())
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) && !errors.Is(err, exec.ErrWaitDelay) {
		return refuse("", err.Error())
	}
	return builderapi.Frame{Done: true, Code: cmd.ProcessState.ExitCode()}
}

func (f *fakeBuilder) takeSlot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.used >= f.limit {
		return false
	}
	f.used++
	return true
}

// admit takes a slot for req. A request that may wait is named before.
func (f *fakeBuilder) admit(req builderapi.Request, out *fakeFrames) bool {
	if !req.NoWait {
		f.name(out)
		f.await(out, f.takeSlot)
	} else if !f.takeSlot() {
		return false
	} else {
		f.name(out)
	}
	_ = out.send(builderapi.Frame{State: builderapi.StateRunning})
	return true
}

// await says that a request waits until it is admitted.
func (f *fakeBuilder) await(out *fakeFrames, admitted func() bool) {
	if admitted() {
		return
	}
	f.mu.Lock()
	tells, limit := f.tells, f.limit
	f.mu.Unlock()
	_, _ = fmt.Fprintf(fakeStderr{out}, "Waiting for a free job slot, all %d are in use\n", limit)
	if tells {
		_ = out.send(builderapi.Frame{Queue: &builderapi.Queue{Limit: limit}})
	}
	for !admitted() {
		time.Sleep(5 * time.Millisecond)
	}
	if tells {
		_ = out.send(builderapi.Frame{Queue: &builderapi.Queue{Limit: limit, Over: true}})
	}
}

func (f *fakeBuilder) hasSlot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.used < f.limit
}

func (f *fakeBuilder) name(out *fakeFrames) {
	var id string
	f.set(func() { f.next++; id = fmt.Sprintf("job%d", f.next) })
	_ = out.send(builderapi.Frame{Job: id})
}

// recorded is a command's input, whose first line says what the client asked for.
func (f *fakeBuilder) recorded(command string, in io.Reader) io.Reader {
	stdin := bufio.NewReader(in)
	line, err := stdin.ReadBytes('\n')
	f.set(func() {
		if command == PrepareCommand {
			var what job.Preparation
			err = errors.Join(err, json.Unmarshal(line, &what))
			f.prepared = append(f.prepared, what)
			return
		}
		var sent job.Job
		err = errors.Join(err, json.Unmarshal(line, &sent))
		f.jobs = append(f.jobs, sent)
	})
	if err != nil {
		return iotest.ErrReader(err)
	}
	return io.MultiReader(bytes.NewReader(line), stdin)
}

func (f *fakeBuilder) failingStep() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failing
}

// finishJobs lets every job end with its result, now or once it runs.
func (f *fakeBuilder) finishJobs() { Expect(os.WriteFile(f.finish, nil, 0o600)).To(Succeed()) }

func (f *fakeBuilder) dial(address string, in io.Reader, out *fakeFrames) builderapi.Frame {
	if err := RunDialCommand(context.Background(), address, in, out); err != nil {
		_, _ = fakeStderr{out}.Write([]byte(err.Error()))
		return builderapi.Frame{Done: true, Code: 1}
	}
	return builderapi.Frame{Done: true}
}

// refusesPush counts a push that comes while another one has not ended.
func (f *fakeBuilder) refusesPush() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.busyPushes == 0 {
		return false
	}
	f.busyPushes--
	f.pushes = append(f.pushes, "busy")
	return true
}

func (f *fakeBuilder) receive(in io.Reader, out *fakeFrames) builderapi.Frame {
	if f.refusesPush() {
		return refuse(builderapi.ReasonBusy, "another push to the repository has not ended")
	}
	cmd := exec.Command("git", "receive-pack", f.git)
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.WaitDelay = in, out, fakeStderr{out}, time.Second
	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return refuse("", err.Error())
	}
	f.pushed()
	return builderapi.Frame{Done: true}
}

func (f *fakeBuilder) pushed() {
	refs, _ := exec.Command("git", "-C", f.git, "for-each-ref", "--format=%(refname)").Output()
	f.set(func() { f.pushes = append(f.pushes, strings.Fields(string(refs))...) })
}
