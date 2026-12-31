package serve

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/slots"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gstruct"
	gossh "golang.org/x/crypto/ssh"
)

type recordedProxyRequest struct {
	Op, Fingerprint, Repo, Name, Ref, ID, Dir, SHA string
	Argv                                           []string
	Env                                            map[string]string
	Success, Apply, Force                          bool
	Base                                           *job.SourceBase
	stdin                                          string
}

var _ = Describe("SSH runner proxy", func() {
	const (
		repo         = "acme/app"
		jobID        = "job-1"
		jobDir       = "/proxy/acme/app/jobs/job-1/src"
		workspaceDir = "/proxy/acme/app/workspaces/main/src"
	)

	var (
		fixture           runFixture
		server            *Server
		clientFingerprint string
		recordings        chan recordedProxyRequest
	)

	execRequest := func(header remote.ExecRequest, stdin string) (string, string, int) {
		var data strings.Builder
		Expect(remote.WriteExecRequest(&data, header)).To(Succeed())
		data.WriteString(stdin)
		return fixture.runRaw(remote.ExecCommand, data.String())
	}
	command := func(args ...string) (string, string, int) {
		return execRequest(remote.ExecRequest{Argv: append([]string{"gavel", WorkspaceCommand}, args...)}, "")
	}
	nextRequest := func() recordedProxyRequest {
		var req recordedProxyRequest
		Eventually(recordings).Should(Receive(&req))
		Expect(req.Fingerprint).To(Equal(clientFingerprint))
		return req
	}

	BeforeEach(func() {
		fixture = newRunFixture()
		clientFingerprint = gossh.FingerprintSHA256(fixture.signer.PublicKey())
		recordings = make(chan recordedProxyRequest, 12)
		listener := proxyTestListener()
		go recordProxyRequests(listener, recordings)
		server = fixture.newServer(Options{
			ProxySocket: listener.Addr().String(),
			RepoDir:     filepath.Join(GinkgoT().TempDir(), "host-repos"),
			WorkRoot:    filepath.Join(GinkgoT().TempDir(), "host-work"),
		})
		fixture.start(server)
	})

	It("streams git receive on the proxy with the verified SSH key and uses no local repository", func() {
		input := "\x00\xffgit pack data"
		_, session := fixture.openSession()
		stdin, err := session.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		stdout, err := session.StdoutPipe()
		Expect(err).NotTo(HaveOccurred())
		var stderr strings.Builder
		session.Stderr = &stderr
		Expect(session.Start("git-receive-pack '/" + repo + "'")).To(Succeed())
		greeting := make([]byte, len("receive stdout"))
		_, err = io.ReadFull(stdout, greeting)
		Expect(err).NotTo(HaveOccurred())
		_, err = io.WriteString(stdin, input)
		Expect(err).NotTo(HaveOccurred())
		Expect(stdin.Close()).To(Succeed())
		var exit *gossh.ExitError
		Expect(errors.As(session.Wait(), &exit)).To(BeTrue())
		Expect(exit.ExitStatus()).To(Equal(3))

		Expect([]any{string(greeting), stderr.String()}).To(Equal([]any{"receive stdout", "receive stderr"}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "receive", Fingerprint: clientFingerprint, Repo: repo, stdin: input}))
		_, err = os.Stat(server.opts.RepoDir)
		Expect(err).To(MatchError(os.ErrNotExist))
		_, err = os.Stat(server.opts.WorkRoot)
		Expect(err).To(MatchError(os.ErrNotExist))
		Expect(server.stopWorkspaceGC).To(BeNil())
	})

	It("forwards named workspace operations and uses a virtual workspace for tar", func() {
		stdout, stderr, code := command("open", repo, "main")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{workspaceDir + "\n", "", 0}))
		Expect(nextRequest()).To(gstruct.MatchFields(gstruct.IgnoreExtras, gstruct.Fields{"Op": Equal("open"), "Repo": Equal(repo), "Name": Equal("main")}))

		base := strings.Repeat("a", 40)
		ref := remote.OffloadRefPrefix + "snapshot"
		stdout, stderr, code = command("sync", repo, "main", ref, "--base", base, "--main", base)
		Expect([]any{stdout, stderr, code}).To(Equal([]any{workspaceDir + "\n", "", 0}))
		Expect(nextRequest()).To(gstruct.MatchFields(gstruct.IgnoreExtras, gstruct.Fields{
			"Op": Equal("sync"), "Ref": Equal(ref), "Base": gstruct.PointTo(Equal(job.SourceBase{SHA: base, Main: base})),
		}))

		argv := []string{"gavel", "__tar", "extract-file", workspaceDir, "data.txt", "644"}
		env := map[string]string{"FOO": "value"}
		stdout, stderr, code = execRequest(remote.ExecRequest{Argv: argv, Env: env}, "payload")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"", "", 0}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "exec", Fingerprint: clientFingerprint, Dir: workspaceDir, Argv: argv, Env: env, stdin: "payload"}))

		stdout, stderr, code = command("list")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"", "", 0}))
		Expect(nextRequest()).To(gstruct.MatchFields(gstruct.IgnoreExtras, gstruct.Fields{"Op": Equal("list"), "Repo": BeEmpty()}))

		_, _, code = command("rm", repo, "main")
		Expect(code).To(BeZero())
		Expect(nextRequest()).To(gstruct.MatchFields(gstruct.IgnoreExtras, gstruct.Fields{"Op": Equal("rm"), "Repo": Equal(repo), "Name": Equal("main")}))
	})

	DescribeTable("publishes only a successful job observed by the SSH runner",
		func(mode string, success bool) {
			stdout, stderr, code := command("job", repo, remote.OffloadRefPrefix+"snapshot")
			Expect([]any{stdout, stderr, code}).To(Equal([]any{jobID + "\t" + jobDir + "\n", "", 0}))
			Expect(nextRequest().Op).To(Equal("job"))

			if mode != "never-ran" {
				input := "{\"protocol\":3,\"kind\":\"test\"}\n"
				if mode != "without-ack" {
					input += "{\"cmd\":\"shutdown\"}\n"
				}
				_, _, _ = execRequest(remote.ExecRequest{Argv: []string{"gavel", "__run-job", "--stdio"}, Dir: jobDir, Env: map[string]string{"OUTCOME": mode}}, input)
				Expect(nextRequest().Op).To(Equal("exec"))
			}
			_, _, code = command("release", repo, jobID)
			Expect(code).To(BeZero())
			Expect(nextRequest()).To(Equal(recordedProxyRequest{
				Op: "release", Fingerprint: clientFingerprint, Repo: repo, ID: jobID, Success: success,
			}))
		},
		Entry("completed", "success", true),
		Entry("nonzero exit", "failure", false),
		Entry("missing terminal frame", "incomplete", false),
		Entry("missing acknowledgment", "without-ack", false),
		Entry("no execution", "never-ran", false),
	)

	It("serves a builder client's requests with the verified key, and cancels one on a signal", func() {
		stdout, stderr, code := fixture.runRaw(client.SSHCommand, `{"Version":2,"Op":"list"}`+"\n")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{`{"Code":0,"Done":true}` + "\n", "", 0}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "list", Fingerprint: clientFingerprint}))

		_, session := fixture.openSession()
		stdin, err := session.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		defer stdin.Close()
		Expect(session.Start(client.SSHCommand)).To(Succeed())
		// The signal comes before the server can wait for one. The input never ends, so the broker gets past reading it only
		// once the request is canceled, and nobody is left to answer.
		Expect(session.Signal(gossh.SIGTERM)).To(Succeed())
		_, err = io.WriteString(stdin, `{"Version":3,"Op":"exec","Dir":"`+jobDir+`","Argv":["gavel"],"Env":{"OUTCOME":"incomplete"}}`+"\n")
		Expect(err).To(Or(BeNil(), MatchError(io.EOF)), "the signal may already have ended the session")
		Expect(session.Wait()).To(HaveOccurred())
	})

	It("reports the free slots of a builder as gavel counts them, or that its gavel-proxy cannot", func() {
		stdout, stderr, code := command("status", StatusSlotsFlag, repo)
		Expect([]any{stderr, code}).To(Equal([]any{"", 0}))
		var status RunnerStatus
		Expect(json.Unmarshal([]byte(stdout), &status)).To(Succeed())
		Expect(status).To(Equal(RunnerStatus{OS: "linux", Arch: "amd64", CPUs: 12, JobSlots: 4, Slots: &slots.Availability{Limit: 12, Free: 4},
			Memory: &Capacity{Capacity: 64, Used: 16, Available: 48}, Bases: []string{"abc"}}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "capacity", Fingerprint: clientFingerprint, Repo: repo}))

		_, stderr, code = command("status", StatusSlotsFlag, "acme/old")
		Expect(code).To(Equal(1))
		Expect(stderr).To(ContainSubstring("the gavel-proxy here cannot report its free job slots: update gavel-proxy, not gavel"))
	})

	It("has no leases, which only jobs through the builder's client need", func() {
		_, stderr, code := command("lease", repo, remote.OffloadRefPrefix+"snapshot")
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr).To(ContainSubstring("a gavel-proxy builder has no leases: update the gavel that asks for one"))
		Expect(recordings).To(BeEmpty())
	})

	It("runs a command in a temporary workspace with the client's input, verified key and exit code", func() {
		sha := strings.Repeat("a", 40)
		ref := remote.OffloadRefPrefix + "snapshot"
		stdout, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"run","Repo":"acme/app","Ref":"`+ref+`","SHA":"`+sha+`","Argv":["go","test","./..."],"Env":{"FOO":"bar"},"Fingerprint":"spoofed"}`+"\ncommand input")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"command output", "", 5}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{
			Op: "run", Fingerprint: clientFingerprint, Repo: repo, Ref: ref, SHA: sha,
			Argv: []string{"go", "test", "./..."}, Env: map[string]string{"FOO": "bar"}, stdin: "command input",
		}))
	})

	It("accepts the run header of a client that sends no environment", func() {
		_, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"run","Repo":"acme/app","Ref":"refs/gavel/offload/a","SHA":"abc","Argv":["true"],"Env":null}`+"\n")
		Expect([]any{stderr, code}).To(Equal([]any{"", 5}))
		Expect(nextRequest().Argv).To(Equal([]string{"true"}))
	})

	DescribeTable("forwards template operations with the verified key", func(op string) {
		_, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"`+op+`","Repo":"acme/app","ID":"generation"}`+"\n")
		Expect([]any{stderr, code}).To(Equal([]any{"", 0}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: op, Repo: repo, ID: "generation", Fingerprint: clientFingerprint}))
	}, Entry("inspect", "inspect"), Entry("preview", "preview"), Entry("promote", "promote"))

	It("refuses a command on any operation but run", func() {
		_, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"warm","Repo":"acme/app","Argv":["sh"]}`+"\n")
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr).To(ContainSubstring(`operation "warm" does not accept a commit, command or environment`))
		Expect(recordings).To(BeEmpty())
	})

	It("allows only repository-scoped admin operations and replaces a supplied fingerprint", func() {
		stdout, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"status","Repo":"acme/app","Fingerprint":"spoofed"}`+"\n")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"proxy status\n", "", 0}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "status", Fingerprint: clientFingerprint, Repo: repo}))

		_, stderr, code = fixture.runRaw(proxyCommand, `{"Op":"release","Repo":"acme/app","ID":"job-1"}`+"\n")
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr).To(ContainSubstring(`unsupported gavel-proxy operation "release"`))
		Expect(recordings).To(BeEmpty())
	})

	DescribeTable("forwards repository artifact requests with the verified key", func(op string) {
		stdout, stderr, code := fixture.runRaw(proxyCommand, `{"Op":"`+op+`","Repo":"acme/app","ID":"reference","Fingerprint":"untrusted"}`+"\n")
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"artifact bytes", "", 0}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: op, Repo: repo, ID: "reference", Fingerprint: clientFingerprint}))
	}, Entry("list", "artifact-list"), Entry("download", "artifact-get"), Entry("trends", "artifact-trends"))

	It("runs doctor against the requested commit in a job lease and releases it without publishing", func() {
		sha := strings.Repeat("a", 40)
		ref := remote.OffloadRefPrefix + "doctor"
		env := map[string]string{"FOO": "bar"}
		var input strings.Builder
		Expect(json.NewEncoder(&input).Encode(remote.DoctorJob{
			Protocol: job.ProtocolVersion, SHA: sha, Ref: ref, Fix: true, Frameworks: []string{"go"}, Env: env,
		})).To(Succeed())
		stdout, stderr, code := fixture.runRaw(remote.DoctorCommand+" "+repo, input.String())
		Expect([]any{stdout, stderr, code}).To(Equal([]any{"{\"event\":\"doctor\",\"report\":{\"ok\":false}}\n", "", 4}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "job", Fingerprint: clientFingerprint, Repo: repo, Ref: ref, SHA: sha}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{
			Op: "doctor", Fingerprint: clientFingerprint, Dir: jobDir, Env: env,
			Argv: []string{"gavel", "doctor", "--work-dir", jobDir, "--format", "json", "--no-color", "--fix", "--framework=go"},
		}))
		Expect(nextRequest()).To(Equal(recordedProxyRequest{Op: "release", Fingerprint: clientFingerprint, Repo: repo, ID: jobID}))
	})

	It("rejects normal gavel commands and unscoped paths without forwarding them", func() {
		_, stderr, code := execRequest(remote.ExecRequest{Argv: []string{"gavel", "ssh", "serve"}, Dir: jobDir}, "")
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr).To(ContainSubstring("gavel subcommands only"))

		_, stderr, code = execRequest(remote.ExecRequest{Argv: []string{"gavel", "__tar", "create", "/etc"}}, "")
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr).To(ContainSubstring("proxy workspace"))
		Expect(recordings).To(BeEmpty())
	})
})

func proxyTestListener() *net.UnixListener {
	Expect(os.MkdirAll("../.tmp", 0o700)).To(Succeed())
	dir, err := os.MkdirTemp("../.tmp", "sock-")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(safefs.SafeRemove, dir, safefs.RemoveContext{AllowedRoot: "../.tmp"})
	address, err := filepath.Abs(filepath.Join(dir, "p"))
	Expect(err).NotTo(HaveOccurred())
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: address, Net: "unix"})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(listener.Close)
	return listener
}

func recordProxyRequests(listener *net.UnixListener, requests chan<- recordedProxyRequest) {
	defer GinkgoRecover()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			return
		}
		go recordProxyRequest(conn, requests)
	}
}

func recordProxyRequest(conn *net.UnixConn, requests chan<- recordedProxyRequest) {
	defer GinkgoRecover()
	defer conn.Close()
	Expect(conn.SetDeadline(time.Now().Add(5 * time.Second))).To(Succeed())
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if errors.Is(err, io.EOF) {
		return // canceled before it was sent
	}
	Expect(err).NotTo(HaveOccurred())
	var req recordedProxyRequest
	Expect(json.Unmarshal(line, &req)).To(Succeed())
	response := json.NewEncoder(conn)
	if req.Op == "receive" {
		Expect(response.Encode(map[string][]byte{"Stdout": []byte("receive stdout"), "Stderr": []byte("receive stderr")})).To(Succeed())
	}
	stdin, err := io.ReadAll(reader)
	Expect(err).NotTo(HaveOccurred())
	req.stdin = string(stdin)
	requests <- req

	frame := map[string]any{"Done": true, "Code": 0}
	switch req.Op {
	case "receive":
		frame["Code"] = 3
	case "open", "sync":
		frame["Stdout"] = []byte("/proxy/acme/app/workspaces/main/src\n")
	case "job":
		frame["Stdout"] = []byte("job-1\t/proxy/acme/app/jobs/job-1/src\n")
	case "capacity":
		if req.Repo == "acme/old" {
			frame["Code"], frame["Error"] = 1, "unsupported workspace protocol version"
			break
		}
		capacity, err := json.Marshal(workspace.Capacity{Org: "acme", Slots: workspace.Slots{Limit: 3, Used: 2}, CPUs: 12, OS: "linux", Arch: "amd64",
			Host: workspace.Host{CPUs: 16, MemoryBytes: 64, MemoryAvailableBytes: 48}, Bases: []string{"abc"}})
		Expect(err).NotTo(HaveOccurred())
		frame["Stdout"] = capacity
	case "doctor":
		frame["Stdout"] = []byte(`{"ok":false}`)
		frame["Code"] = 4
	case "artifact-get", "artifact-list", "artifact-trends":
		frame["Stdout"] = []byte("artifact bytes")
	case "status":
		frame["Stdout"] = []byte("proxy status\n")
	case "run":
		frame["Stdout"] = []byte("command output")
		frame["Code"] = 5
	case "exec":
		switch req.Env["OUTCOME"] {
		case "failure":
			frame["Code"] = 1
		case "incomplete":
			return
		}
	}
	Expect(response.Encode(frame)).To(Succeed())
}
