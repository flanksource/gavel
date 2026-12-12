package serve

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/traces"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("HTTPS push origin", func() {
	DescribeTable("selects the origin for a push run",
		func(configured, host, forwardedProto, want string, directTLS bool) {
			server, err := newHTTPRunServer(GinkgoT().TempDir(), configured)
			Expect(err).NotTo(HaveOccurred())
			request := httptest.NewRequest(http.MethodPost, "/project.git/git-receive-pack", nil)
			request.Host = host
			request.Header.Set("X-Forwarded-Proto", forwardedProto)
			request.Header.Set("X-Forwarded-Host", "ignored.example.com")
			if directTLS {
				request.TLS = &tls.ConnectionState{}
			}
			Expect(server.publicOrigin(request)).To(Equal(want))
		},
		Entry("uses the TLS request host and port", "", "builder.example.com:8443", "", "https://builder.example.com:8443", true),
		Entry("uses the preserved host behind a TLS proxy", "", "builder.example.com", "https", "https://builder.example.com", false),
		Entry("keeps plain HTTP pushes without a run origin", "", "builder.example.com", "http", "", false),
		Entry("prefers a configured origin", "https://runs.example.com/", "builder.example.com", "https", "https://runs.example.com", false),
	)

	It("rejects a Host containing credentials or a path", func() {
		server, err := newHTTPRunServer(GinkgoT().TempDir(), "")
		Expect(err).NotTo(HaveOccurred())
		request := httptest.NewRequest(http.MethodPost, "https://builder.example.com/project.git/git-receive-pack", nil)
		for _, host := range []string{"", "builder.example.com@other.example.com", "builder.example.com/path"} {
			request.Host = host
			_, err := server.publicOrigin(request)
			Expect(err).To(MatchError("invalid Host for HTTPS push run URL"))
		}
	})
})

var _ = Describe("HTTPS push run serving", func() {
	It("announces a live test URL through Git, authorizes SSE, and reopens the trace store after gated failure", func(ctx SpecContext) {
		gate := filepath.Join(GinkgoT().TempDir(), "finish")
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_CHILD", "1")
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_FINISH", gate)
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_EXIT", "1")
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_DETAIL", `{"build":"123"}`)
		tls, opts, cert := httpsRunFixture(false)
		clientDir, sha := committedRepo("package main\n")
		push := exec.CommandContext(ctx, "git", "-c", "http.sslCAInfo="+cert, "-c", "http.extraHeader=Authorization: Bearer "+httpTestToken,
			"push", "-o", "gavel.kind=test", "-o", "gavel.gate=true", tls.URL+"/project.git", "HEAD:main")
		push.Dir = clientDir
		stderr, err := push.StderrPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(push.Start()).To(Succeed())
		lines, results := make(chan remote.PushRun, 1), make(chan remote.PushResult, 1)
		go func() {
			scan := bufio.NewScanner(stderr)
			for scan.Scan() {
				if run, ok, err := remote.ParsePushRun(scan.Text()); ok && err == nil {
					lines <- run
				}
				if result, ok, err := remote.ParsePushResult(scan.Text()); ok && err == nil {
					results <- result
				}
			}
			close(lines)
			close(results)
		}()
		DeferCleanup(func() {
			if push.ProcessState == nil {
				_ = push.Process.Kill()
				_ = push.Wait()
			}
		})

		var announcement remote.PushRun
		Eventually(lines).WithTimeout(15 * time.Second).Should(Receive(&announcement))
		base, token, err := announcement.Endpoint()
		Expect(err).NotTo(HaveOccurred())
		Expect(base).To(HavePrefix(tls.URL + remote.HTTPRunPrefix))
		Expect(announcement.Kind).To(Equal(job.KindTest))
		Eventually(func(g Gomega) {
			response := getHTTPSRun(ctx, tls.Client(), base+"/api/tests", token)
			defer response.Body.Close()
			g.Expect(response.StatusCode).To(Equal(http.StatusOK))
			var live testui.Snapshot
			g.Expect(json.NewDecoder(response.Body).Decode(&live)).To(Succeed())
			g.Expect(live.Status.Running).To(BeTrue())
			g.Expect(live.Status.Traces).NotTo(BeNil())
			g.Expect(live.Status.Traces.Process).NotTo(BeNil())
		}).WithTimeout(10 * time.Second).Should(Succeed())
		response := getHTTPSRun(ctx, tls.Client(), base+"/api/tests", "unrelated-token")
		Expect(response.StatusCode).To(Equal(http.StatusUnauthorized))
		Expect(response.Body.Close()).To(Succeed())

		browser := *tls.Client()
		browser.Jar, err = cookiejar.New(nil)
		Expect(err).NotTo(HaveOccurred())
		response = getHTTPSRun(ctx, &browser, announcement.URL, "")
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(response.Request.URL.RawQuery).To(BeEmpty())
		Expect(response.Body.Close()).To(Succeed())
		response = getHTTPSRun(ctx, &browser, base+"/api/tests/stream", "")
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		line, err := bufio.NewReader(response.Body).ReadString('\n')
		Expect(err).NotTo(HaveOccurred())
		Expect(line).To(ContainSubstring(`"running":true`))
		Expect(response.Body.Close()).To(Succeed())

		Expect(os.WriteFile(gate, []byte("done"), 0o600)).To(Succeed())
		Eventually(results).WithTimeout(15 * time.Second).Should(Receive(SatisfyAll(
			HaveField("RunID", announcement.ID), HaveField("Status", remote.PushFailed), HaveField("SHA", sha),
			HaveField("Detail", Equal(json.RawMessage(`{"build":"123"}`))))))
		Expect(push.Wait()).NotTo(Succeed(), "a gated failure declines the Git update")
		restarted, err := NewServer(opts)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(restarted.Close)
		r := httptest.NewRequest(http.MethodGet, strings.TrimPrefix(base, tls.URL)+"/api/tests", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		restarted.http.Handler.ServeHTTP(w, r)
		Expect(w.Code).To(Equal(http.StatusOK))
		var replay testui.Snapshot
		Expect(json.Unmarshal(w.Body.Bytes(), &replay)).To(Succeed())
		Expect(replay.Status.Running).To(BeFalse())
		Expect(replay.Metadata.ExitCode).To(HaveValue(Equal(1)))
		Expect(replay.Tests).To(ConsistOf(SatisfyAll(HaveField("Name", "TestOnBuilder"), HaveField("Passed", true))))
		Expect(replay.Status.Traces.Process).NotTo(BeNil())
	}, SpecTimeout(time.Minute))

	It("runs a private HTTPS lint push with tag following enabled and removes only its temporary ref", func(ctx SpecContext) {
		GinkgoT().Setenv("LC_ALL", "C")
		gate := filepath.Join(GinkgoT().TempDir(), "finish")
		Expect(os.WriteFile(gate, []byte("done"), 0o600)).To(Succeed())
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_CHILD", "1")
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_FINISH", gate)
		tls, opts, cert := httpsRunFixture(true)
		clientDir, sha := committedRepo("package main\n")
		gitIn(clientDir, "config", "push.followTags", "true")
		gitIn(clientDir, "-c", "tag.gpgsign=false", "tag", "-a", "v1.0.0", "-m", "release")
		GinkgoT().Setenv("GIT_CONFIG_COUNT", "2")
		GinkgoT().Setenv("GIT_CONFIG_KEY_0", "http.sslCAInfo")
		GinkgoT().Setenv("GIT_CONFIG_VALUE_0", cert)
		GinkgoT().Setenv("GIT_CONFIG_KEY_1", "http.extraHeader")
		GinkgoT().Setenv("GIT_CONFIG_VALUE_1", "Authorization: Bearer "+httpTestToken)
		var announced, runToken string
		var gitLog strings.Builder
		var sawProgressWhilePushing bool
		var pushResults []error
		snapshot, code, err := remote.Run(ctx, remote.RunOptions{ClientVersion: testVersion, Name: "builder", GitRoot: clientDir,
			Runner: verify.RemoteRunner{URL: tls.URL + "/project.git"}, Stderr: &gitLog, HTTPClient: tls.Client(),
			Job: remote.Job{Kind: remote.KindLint, SHA: sha, Base: &remote.SourceBase{SHA: sha, Main: sha}, Linters: []string{"yaml"}},
			OnUI: func(base, token string) {
				announced, runToken = base, token
				sawProgressWhilePushing = len(pushResults) == 0 && strings.Contains(gitLog.String(), "Writing objects:")
			},
			OnPushDone: func(err error) { pushResults = append(pushResults, err) },
			OnResult: func(*testui.Snapshot) error {
				Expect(pushResults).To(Equal([]error{nil}))
				return nil
			},
		})
		Expect(err).NotTo(HaveOccurred(), "%s", gitLog.String())
		Expect(code).To(BeZero(), "%s", gitLog.String())
		Expect(sawProgressWhilePushing).To(BeTrue(), "%s", gitLog.String())
		Expect(gitLog.String()).NotTo(ContainSubstring("remote: gavel-run "))
		Expect(gitLog.String()).NotTo(ContainSubstring("remote: gavel-result "))
		Expect(runToken).NotTo(BeEmpty())
		Expect(gitLog.String()).NotTo(ContainSubstring(runToken))
		Expect(announced).To(HavePrefix(tls.URL + remote.HTTPRunPrefix))
		Expect(snapshot.Metadata.Kind).To(Equal(remote.KindLint))
		bareRepo := filepath.Join(opts.RepoDir, "project.git")
		refs := exec.CommandContext(ctx, "git", "--git-dir", bareRepo, "for-each-ref", "--format=%(refname)", remote.HTTPSRunRefPrefix)
		left, err := refs.Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(left)).To(BeEmpty())
		Expect(strings.Fields(gitIn(bareRepo, "for-each-ref", "--format=%(objectname)", remote.BaseRefPrefix+"main"))).To(Equal([]string{sha}))
	}, SpecTimeout(time.Minute))

	DescribeTable("keeps child diagnostics separate from control records and persists the finalized result",
		func(ctx SpecContext, detail, wantError string, wantCode int) {
			gate := filepath.Join(GinkgoT().TempDir(), "finish")
			Expect(os.WriteFile(gate, nil, 0o600)).To(Succeed())
			GinkgoT().Setenv("GAVEL_TEST_HTTPS_CHILD", "1")
			GinkgoT().Setenv("GAVEL_TEST_HTTPS_FINISH", gate)
			GinkgoT().Setenv("GAVEL_TEST_HTTPS_LOG", "gavel-run stdout diagnostic\r gavel-result progress diagnostic\n")
			GinkgoT().Setenv("GAVEL_TEST_HTTPS_DETAIL", detail)
			tls, _, cert := httpsRunFixture(false)
			clientDir, sha := committedRepo("package main\n")
			GinkgoT().Setenv("GIT_CONFIG_COUNT", "2")
			GinkgoT().Setenv("GIT_CONFIG_KEY_0", "http.sslCAInfo")
			GinkgoT().Setenv("GIT_CONFIG_VALUE_0", cert)
			GinkgoT().Setenv("GIT_CONFIG_KEY_1", "http.extraHeader")
			GinkgoT().Setenv("GIT_CONFIG_VALUE_1", "Authorization: Bearer "+httpTestToken)
			var log bytes.Buffer
			var saved *testui.Snapshot
			snap, code, err := remote.Run(ctx, remote.RunOptions{ClientVersion: testVersion, Name: "builder", GitRoot: clientDir,
				Runner: verify.RemoteRunner{URL: tls.URL + "/project.git"}, Stderr: &log, HTTPClient: tls.Client(),
				Job:      remote.Job{Kind: remote.KindTest, SHA: sha},
				OnResult: func(snap *testui.Snapshot) error { saved = snap; return nil },
			})
			Expect(err).NotTo(HaveOccurred(), log.String())
			Expect(code).To(Equal(wantCode))
			Expect(saved).To(BeIdenticalTo(snap))
			Expect(log.String()).To(And(ContainSubstring("gavel-run stdout diagnostic"), ContainSubstring("gavel-result progress diagnostic"),
				ContainSubstring("gavel-result stderr diagnostic")))
			if wantError == "" {
				Expect(snap.Error).To(BeEmpty())
				Expect(snap.Metadata.ExitCode).To(BeNil())
			} else {
				Expect(snap.Error).To(ContainSubstring(wantError))
				Expect(snap.Metadata.ExitCode).To(HaveValue(Equal(wantCode)))
			}
		},
		Entry("missing result file", "", "", 0, SpecTimeout(time.Minute)),
		Entry("malformed result file", "[1]", "result file is not one JSON object", 1, SpecTimeout(time.Minute)),
		Entry("null result file", "null", "result file is not one JSON object", 1, SpecTimeout(time.Minute)),
	)
})

func httpsRunFixture(throughProxy bool) (*httptest.Server, Options, string) {
	self, err := os.Executable()
	Expect(err).NotTo(HaveOccurred())
	GinkgoT().Setenv(testJobGavelEnv, self)
	tls := httptest.NewUnstartedServer(nil)
	opts := Options{RepoDir: GinkgoT().TempDir(), DisableSSH: true, HTTPListen: "127.0.0.1:0", HTTPToken: httpTestToken,
		HookWriter: testHookWriter}
	server, err := NewServer(opts)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(server.Close)
	tls.Config.Handler = server.http.Handler
	if throughProxy {
		tls.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.Clone(r.Context())
			r.TLS = nil
			r.Header.Set("X-Forwarded-Proto", "https")
			server.http.Handler.ServeHTTP(w, r)
		})
	}
	tls.StartTLS()
	DeferCleanup(tls.Close)
	cert := filepath.Join(GinkgoT().TempDir(), "ca.pem")
	Expect(os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tls.Certificate().Raw}), 0o600)).To(Succeed())
	return tls, opts, cert
}

func getHTTPSRun(ctx context.Context, client *http.Client, endpoint, token string) *http.Response {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	Expect(err).NotTo(HaveOccurred())
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	Expect(err).NotTo(HaveOccurred())
	return response
}

func runHTTPSFixtureChild(kind string) int {
	if err := serveHTTPSFixtureChild(kind); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if os.Getenv("GAVEL_TEST_HTTPS_EXIT") == "1" {
		return 1
	}
	return 0
}

func serveHTTPSFixtureChild(kind string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	if logs := os.Getenv("GAVEL_TEST_HTTPS_LOG"); logs != "" {
		if _, err := fmt.Fprint(os.Stdout, logs); err != nil {
			return err
		}
		if _, err := fmt.Fprint(os.Stderr, "gavel-result stderr diagnostic"); err != nil {
			return err
		}
	}
	if detail := os.Getenv("GAVEL_TEST_HTTPS_DETAIL"); detail != "" {
		if err := os.WriteFile(os.Getenv(remote.PushResultFileEnv), []byte(detail), 0o600); err != nil {
			return err
		}
	}
	state := os.Getenv(remote.PushRunStateEnv)
	started := time.Now().UTC()
	host, err := traces.Open(state, traces.RunID(started))
	if err != nil {
		return err
	}
	defer host.Close(context.Background())
	process, err := host.StartProcessTrace(traces.ProcessTraceOptions{RootPID: os.Getpid()})
	if err != nil {
		return err
	}
	listener, err := testui.InheritListener(job.UIListenerFD)
	if err != nil {
		return err
	}
	srv, _, _, err := testui.Listen(testui.ListenOptions{Listener: listener, Writer: io.Discard, ReadOnly: true, BasePath: os.Getenv(remote.PushRunBaseEnv), Token: os.Getenv(testui.TokenEnv)})
	if err != nil {
		return err
	}
	srv.BeginRun(kind)
	refs := process.Refs()
	srv.SetTraceRun(testui.TraceRun{RunID: host.RunID(), WorkDir: state}, &refs)
	srv.ServeTraces(host.RunID(), http.NotFoundHandler(), nil)
	gate := os.Getenv("GAVEL_TEST_HTTPS_FINISH")
	for ctx.Err() == nil {
		if _, err := os.Stat(gate); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := process.CheckpointTree(ctx); err != nil {
		return err
	}
	snap := testui.Snapshot{Metadata: &testui.SnapshotMetadata{RunID: host.RunID(), ProcessTrace: &refs, StateRoot: state, Kind: kind, Started: started},
		Tests: []parsers.Test{{Name: "TestOnBuilder", Passed: true}}}
	if _, err := snapshots.SavePerRun(state, &snap, started, ""); err != nil {
		return err
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	result := os.NewFile(job.ResultFD, "result")
	if err := snapshots.EncodeZstd(result, data); err != nil {
		return err
	}
	if err := result.Close(); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}
