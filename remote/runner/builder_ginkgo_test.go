package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/slots"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func isLost(err error) string {
	var loss *router.LostError
	if errors.As(err, &loss) {
		return loss.Stage
	}
	return ""
}

// connectBuilder opens a session on f, whose workspace lasts ttl without a renewal.
func connectBuilder(f *fakeBuilder, ttl time.Duration) *Session {
	GinkgoHelper()
	ctx := context.Background()
	session, err := Connect(ctx, f.resolver(localRepo()), "builder")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = session.Close(ctx) })
	session.runner.(*builder).timing = builderTiming{renewal: 30 * time.Millisecond, ttl: ttl, pushPause: 5 * time.Millisecond, pushLimit: 5 * time.Second, cancel: 5 * time.Second, shutdownPause: 5 * time.Millisecond}
	return session
}

var testJob = job.Job{Kind: job.KindTest, Frameworks: []string{"go"}}

func syncBuilder(session *Session) error {
	prepare := job.PreparationFor(testJob)
	return session.Sync(context.Background(), JobSource{Root: session.runner.(*builder).keys.opts.WorkDir, Prepare: &prepare})
}

var _ = Describe("a gavel-proxy builder", func() {

	contract := func(serve func(*fakeBuilder)) {
		var f *fakeBuilder
		ctx := context.Background()
		synced := func() *Session {
			GinkgoHelper()
			session := connectBuilder(f, 300*time.Millisecond)
			Expect(syncBuilder(session)).To(Succeed())
			return session
		}

		BeforeEach(func() {
			f = startBuilder()
			serve(f)
		})

		It("runs jobs at the same time in copies of one workspace that is prepared once, and keeps it renewed", func() {
			f.set(func() { f.busyPushes = 2 })
			session := synced()
			Expect(f.pushes[:2]).To(Equal([]string{"busy", "busy"}))
			Expect(f.pushes[2:]).To(ConsistOf(HavePrefix("refs/gavel/offload/")), "one snapshot, on a ref of its own")
			Expect(f.prepared).To(Equal([]job.Preparation{{Protocol: job.ProtocolVersion, Tests: true, Frameworks: []string{"go"}, Env: map[string]string{"STAGE": "test"}}}))

			var jobs sync.WaitGroup
			var ids sync.Map
			uis := make(chan UI, 2)
			for range 2 {
				jobs.Go(func() {
					defer GinkgoRecover()
					var stderr bytes.Buffer
					routed := testJob
					routed.Slots = 4
					snapshot, code, err := session.Run(ctx, routed, RunJobOptions{Stderr: &stderr,
						OnJob: func(started testui.BuilderJob) { ids.Store(started.Job, started) },
						OnUI:  func(ui UI) { uis <- ui }})
					Expect(err).NotTo(HaveOccurred())
					Expect([]any{snapshot.Tests, code}).To(Equal([]any{builderResult.Tests, 2}))
					// What a job writes to its home, the other one does not see.
					Expect(stderr.String()).To(ContainSubstring(`running tests on 4 slots in a home that is "prepared\n"`))
				})
			}
			Eventually(f.running).Should(Equal(2))
			var first, second UI
			Eventually(uis, "10s").Should(Receive(&first))
			Eventually(uis, "10s").Should(Receive(&second))
			Expect([]bool{first.URL == second.URL, first.Token == second.Token}).To(Equal([]bool{false, false}), "each job has a UI of its own")
			_, _, err := session.Run(ctx, job.Job{Kind: job.KindTest, Slots: 4}, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(job.ErrBusy), "the builder has two slots")

			before := func() int { f.mu.Lock(); defer f.mu.Unlock(); return f.renewals }()
			Eventually(func() int { f.mu.Lock(); defer f.mu.Unlock(); return f.renewals }).Should(BeNumerically(">", before+2))
			f.finishJobs()
			jobs.Wait()
			Expect(f.jobs).To(And(HaveLen(2), HaveEach(HaveField("Prepared", true))))
			Expect(f.prepared).To(HaveLen(1))
			count := 0
			ids.Range(func(_, started any) bool {
				count++
				Expect(started.(testui.BuilderJob)).To(And(HaveField("Runner", "builder"), HaveField("Kind", job.KindTest)))
				return true
			})
			Expect(count).To(Equal(2))
			Expect(session.Close(ctx)).To(Succeed())
			Expect(f.sessions).To(BeEmpty(), "the workspace is released")
		})

		DescribeTable("says each change of what it does, and that a job runs only once it does", func(tells bool, waits string) {
			f.set(func() { f.tells, f.used = tells, f.limit })
			f.finishJobs()
			local := localRepo()
			var mu sync.Mutex
			var said []string
			say := func(text string) {
				mu.Lock()
				defer mu.Unlock()
				said = append(said, text)
			}
			latest := func() string {
				mu.Lock()
				defer mu.Unlock()
				return said[len(said)-1]
			}
			ended := make(chan error, 1)
			say("start")
			go func() {
				_, _, err := RunJob(ctx, f.resolver(local), "builder", testJob, RunJobOptions{GitRoot: local, Stderr: &remote.LineWriter{Emit: say},
					OnPhase: func(phase remote.Phase) { say(phase.Sentence("builder")) }})
				ended <- err
			}()
			Eventually(latest, "10s").Should(Equal(waits))
			f.set(func() { f.used = 0 })
			Eventually(ended, "20s").Should(Receive(BeNil()))
			want := []string{"start", "Connecting to builder", "Sending your changes to builder", waits, "Preparing the workspace on builder", "Running on builder"}
			Expect(said[:len(want)]).To(Equal(want))
			if f.runner.SSH.UsesAPI() {
				Expect(said[len(want)]).To(MatchRegexp(`^to follow it again: gavel remote attach job\d+ --runner builder$`))
			}
			Expect(said).NotTo(ContainElement(ContainSubstring("free job slot")))
		},
			Entry("on a builder that tells the place in line", true, "Waiting for builder: 2 of 2 slots busy, you're next"),
			Entry("on an older one", false, "Waiting for a free slot on builder"),
		)

		It("reaches the job's UI with the UI's own token, from this process and from a browser", func() {
			session := synced()
			get := func(c *http.Client, url string, headers map[string]string) string {
				GinkgoHelper()
				r, err := http.NewRequest(http.MethodGet, url, nil)
				Expect(err).NotTo(HaveOccurred())
				for name, value := range headers {
					r.Header.Set(name, value)
				}
				res, err := c.Do(r)
				Expect(err).NotTo(HaveOccurred())
				body, err := io.ReadAll(res.Body)
				Expect(errors.Join(err, res.Body.Close())).To(Succeed())
				return string(body)
			}
			var bodies []string
			_, _, err := session.Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter, OnUI: func(ui UI) {
				defer GinkgoRecover()
				token := map[string]string{"Authorization": "Bearer " + ui.Token}
				bodies = append(bodies, get(ui.Client, ui.URL+"/api/tests", token),
					get(http.DefaultClient, ui.URL+"/api/tests?token="+ui.Token, map[string]string{"Cookie": "theme=dark"}),
					strings.Split(get(http.DefaultClient, ui.URL+"/", nil), ":")[0])
				f.finishJobs()
			}})
			Expect(err).NotTo(HaveOccurred())
			Expect(bodies).To(Equal([]string{"live UI /api/tests cookie=", "live UI /api/tests cookie=theme=dark", "unauthorized"}))
		})

		It("counts a job slot as the CPUs a job gets there", func() {
			f.set(func() { f.used = 1 })
			status, err := connectBuilder(f, time.Minute).Load(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{*status.Slots, status.JobSlots, status.CPUs, status.OS, status.Arch}).To(Equal([]any{slots.Availability{Limit: 8, Free: 4}, 4, 9, "linux", "arm64"}))
		})

		DescribeTable("loses the job when its workspace is gone", func(lose func(*fakeBuilder), want string) {
			session := synced()
			failed := make(chan error, 1)
			go func() {
				_, _, err := session.Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
				failed <- err
			}()
			Eventually(f.running).Should(Equal(1))
			lose(f)
			var err error
			Eventually(failed, "10s").Should(Receive(&err))
			Expect(isLost(err)).To(Equal(StageRun), "%v", err)
			Expect(err).To(MatchError(ContainSubstring(want)))
			_, _, err = session.Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
			Expect(isLost(err)).To(Equal(StageRun), "the session takes no more jobs: %v", err)
		},
			Entry("because it expired", (*fakeBuilder).loseWorkspaces, "workspace"),
			Entry("because no renewal got through for as long as it lasts without one", func(f *fakeBuilder) {
				f.set(func() { f.renewError = "disk full" })
			}, "renewing it failed for 300ms: "),
		)

		It("cancels the job on the builder when the caller does", func() {
			session := synced()
			cancelled, cancel := context.WithCancel(ctx)
			failed := make(chan error, 1)
			go func() {
				_, _, err := session.Run(cancelled, testJob, RunJobOptions{Stderr: GinkgoWriter})
				failed <- err
			}()
			Eventually(f.running).Should(Equal(1))
			cancel()
			var err error
			Eventually(failed, "10s").Should(Receive(&err))
			Expect(err).To(MatchError(context.Canceled))
			Expect(isLost(err)).To(BeEmpty())
			Eventually(f.running, "10s").Should(BeZero())
		})

		It("cancels a job whose result cannot be handled here, and reports that", func() {
			f.finishJobs()
			_, _, err := synced().Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter, OnResult: func(*testui.Snapshot) error { return errors.New("disk full") }})
			Expect(err).To(MatchError(ContainSubstring("handle result: disk full")))
			Eventually(f.running, "10s").Should(BeZero())
		})

		It("fails the sync, and gives the workspace back, when the preparation fails", func() {
			f.set(func() { f.failing = "generate" })
			err := syncBuilder(connectBuilder(f, time.Minute))
			Expect(err).To(MatchError(ContainSubstring("preparing the workspace failed in the step generate with exit code 1:\n")))
			Expect(isLost(err)).To(BeEmpty())
			Expect(f.sessions).To(BeEmpty())
		})

		It("keeps a result whose job then ends without an exit code, with a warning", func() {
			f.set(func() { ended := refuse(builderapi.ReasonInternal, "delete the fork: device busy"); f.ended = &ended })
			f.finishJobs()
			var stderr bytes.Buffer
			snapshot, code, err := synced().Run(ctx, testJob, RunJobOptions{Stderr: &stderr})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{snapshot.Tests, code}).To(Equal([]any{builderResult.Tests, 0}))
			Expect(stderr.String()).To(ContainSubstring("warning: the job's result is in, but remote runner builder: the builder failed, its log says why: the job did not finish: "))
		})

		It("drops a result whose job then reaches its time limit", func() {
			f.set(func() { ended := refuse(builderapi.ReasonTimeout, "timed out"); f.ended = &ended })
			f.finishJobs()
			_, _, err := synced().Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(ContainSubstring("the builder stopped the job at its time limit")))
		})

		DescribeTable("a job that the builder does not start", func(refused builderapi.Frame, stage, want string) {
			f.set(func() { f.refused = &refused })
			_, _, err := synced().Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
			Expect(isLost(err)).To(Equal(stage), "%v", err)
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
			Entry("loses the builder when that is its own failure", refuse(builderapi.ReasonInternal, "fork: no space left"), StageRun, "fork: no space left"),
			Entry("loses the builder when it does not say why", refuse("", "a step failed"), StageRun, "a step failed"),
			Entry("loses the builder when it has no gavel", refuse(builderapi.ReasonBadCommand, "exec: gavel: not found"), StageRun, "its image for jobs lacks a command"),
			Entry("fails alone when the request is wrong", refuse(builderapi.ReasonInvalid, "links are absolute"), "", "links are absolute"),
		)

		It("gives up a push that others hold up for too long", func() {
			f.set(func() { f.busyPushes = 1000 })
			session := connectBuilder(f, time.Minute)
			session.runner.(*builder).timing.pushLimit = 50 * time.Millisecond
			Expect(syncBuilder(session)).To(MatchError(ContainSubstring("it took no push to acme/app for 50ms, try again later: ")))
		})
	}

	Describe("over ssh", func() {
		Context("with a workspace", func() { contract(func(*fakeBuilder) {}) })

		It("takes jobs though its config does not say that it is a builder", func() {
			f := startBuilder()
			f.finishJobs()
			f.runner.SSH.Proxy = false
			local := localRepo()
			snapshot, code, err := RunJob(context.Background(), f.resolver(local), "builder", testJob, RunJobOptions{GitRoot: local, Stderr: GinkgoWriter})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{snapshot.Tests, code, len(f.prepared)}).To(Equal([]any{builderResult.Tests, 2, 1}))
		})

		It("says how to update a builder that is too old", func() {
			f := startBuilder()
			f.finishJobs()
			f.set(func() { f.outdated = true })
			_, err := Connect(context.Background(), f.resolver(localRepo()), "builder")
			Expect(err).To(MatchError(ContainSubstring("it is too old for this gavel: run gavel remote update builder, or upgrade its Helm release if it runs on Kubernetes")))
		})
	})

	Describe("over its HTTPS API", func() {
		Context("with a workspace", func() { contract(func(f *fakeBuilder) { f.serveAPI() }) })

		It("lists a running job and lets another command follow it, while it runs and after", func() {
			ctx, f := context.Background(), startBuilder()
			f.serveAPI()
			local := localRepo()
			resolver, ids, ended := f.resolver(local), make(chan string, 1), make(chan error, 1)
			go func() {
				_, _, err := RunJob(ctx, resolver, "builder", testJob, RunJobOptions{GitRoot: local, Stderr: GinkgoWriter, OnJob: func(started testui.BuilderJob) { ids <- started.Job }})
				ended <- err
			}()
			var id string
			Eventually(ids, "10s").Should(Receive(&id))
			room, err := f.resolver(local).BuilderRoom(ctx, "builder")
			Expect(err).NotTo(HaveOccurred())
			Expect(room.Slots).To(Equal(builderapi.Slots{Limit: 2, Used: 1}))
			Expect(room.Jobs).To(ConsistOf(HaveField("ID", id)))

			brief, leave := context.WithTimeout(ctx, 200*time.Millisecond)
			defer leave()
			_, _, err = f.resolver(local).AttachJob(brief, "builder", id, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(context.DeadlineExceeded))
			Expect(f.running()).To(Equal(1), "leaving does not cancel it")

			attached := make(chan *testui.Snapshot, 1)
			go func() {
				defer GinkgoRecover()
				snapshot, code, err := f.resolver(local).AttachJob(ctx, "builder", id, RunJobOptions{Stderr: GinkgoWriter})
				Expect(err).NotTo(HaveOccurred())
				Expect(code).To(Equal(2))
				attached <- snapshot
			}()
			f.finishJobs()
			Eventually(ended, "10s").Should(Receive(BeNil()))
			Eventually(attached, "10s").Should(Receive(HaveField("Tests", builderResult.Tests)))

			again, code, err := f.resolver(local).AttachJob(ctx, "builder", id, RunJobOptions{Stderr: GinkgoWriter,
				OnUI: func(ui UI) { defer GinkgoRecover(); Fail("a job that has ended has no UI: " + ui.URL) }})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{again.Tests, code}).To(Equal([]any{builderResult.Tests, 2}))

			_, _, err = f.resolver(local).AttachJob(ctx, "builder", "nope", RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(ContainSubstring("no job nope among your")))
			f.runner.SSH.API = ""
			_, _, err = f.resolver(local).AttachJob(ctx, "builder", id, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(ContainSubstring("over ssh a job ends with the command that started it")))
		})

		Context("on an unreliable network", func() {
			var f *fakeBuilder
			var api *fakeAPI
			var session *Session
			ctx := context.Background()
			type outcome struct {
				Snapshot *testui.Snapshot
				Err      error
			}
			start := func(opts RunJobOptions) chan outcome {
				ended := make(chan outcome, 1)
				opts.Stderr = GinkgoWriter
				go func() {
					snapshot, _, err := session.Run(ctx, testJob, opts)
					ended <- outcome{snapshot, err}
				}()
				return ended
			}
			open := func() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.sessions) }

			BeforeEach(func() {
				f = startBuilder()
				api = f.serveAPI()
				session = connectBuilder(f, 10*time.Second)
				Expect(syncBuilder(session)).To(Succeed())
			})

			It("keeps the workspace and its jobs through a cut that is shorter than its lease", func() {
				followed := make(chan UI, 1)
				ended := start(RunJobOptions{OnUI: func(ui UI) { followed <- ui }})
				Eventually(followed, "10s").Should(Receive())
				api.cut(true)
				f.finishJobs()
				_, err := session.Load(ctx)
				Expect(err).To(MatchError(router.ErrAway))
				Expect(isLost(err)).To(BeEmpty())
				Consistently(ended, "300ms").ShouldNot(Receive())
				api.cut(false)
				var got outcome
				Eventually(ended, "10s").Should(Receive(&got))
				Expect(got.Err).NotTo(HaveOccurred())
				Expect(got.Snapshot.Tests).To(Equal(builderResult.Tests))
				_, err = session.Load(ctx)
				Expect(err).NotTo(HaveOccurred())
			})

			It("keeps a result though telling the job so fails at first", func() {
				api.lose(lostExchange{method: http.MethodPost, end: "/shutdown", times: 2})
				f.finishJobs()
				var got outcome
				Eventually(start(RunJobOptions{}), "10s").Should(Receive(&got))
				Expect(got.Err).NotTo(HaveOccurred())
				Expect(got.Snapshot.Tests).To(Equal(builderResult.Tests))
				Eventually(f.running, "10s").Should(BeZero())
			})

			It("gives the workspace back once a lost builder's last known job has ended", func() {
				first := start(RunJobOptions{})
				Eventually(f.running, "10s").Should(Equal(1))
				api.lose(lostExchange{method: http.MethodPost, end: "/api/v1/job", times: 1, carriedOut: true})
				var got outcome
				Eventually(start(RunJobOptions{}), "10s").Should(Receive(&got))
				Expect(isLost(got.Err)).To(Equal(StageRun), "%v", got.Err)
				Expect([]int{open(), f.running()}).To(Equal([]int{1, 2}), "the job without an answer runs too")
				_, _, err := session.Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
				Expect(isLost(err)).To(Equal(StageRun), "%v", err)
				f.finishJobs()
				Eventually(first, "10s").Should(Receive(HaveField("Err", BeNil())))
				Eventually(open, "10s").Should(BeZero())
				Eventually(f.running, "10s").Should(BeZero())
			})

			It("treats too much input in flight as a busy builder", func() {
				api.refusal = &client.Failure{Code: client.CodeLimited, Message: "too much input of your jobs waits"}
				_, _, err := session.Run(ctx, testJob, RunJobOptions{Stderr: GinkgoWriter})
				Expect(err).To(And(MatchError(job.ErrBusy), MatchError(ContainSubstring("too much input of your jobs waits"))))
			})

			It("asks the builder for no page without the UI's token", func() {
				var status int
				ended := start(RunJobOptions{OnUI: func(ui UI) {
					defer GinkgoRecover()
					res, err := http.Get(ui.URL + "/?token=guessed")
					Expect(err).NotTo(HaveOccurred())
					status = res.StatusCode
					Expect(res.Body.Close()).To(Succeed())
					f.finishJobs()
				}})
				Eventually(ended, "10s").Should(Receive(HaveField("Err", BeNil())))
				Expect([]int{status, int(api.uiRequests.Load())}).To(Equal([]int{http.StatusUnauthorized, 0}))
			})
		})

		It("is not reached over ssh when the API does not answer", func() {
			f := startBuilder()
			f.finishJobs()
			f.runner.SSH.API = "https://127.0.0.1:1"
			_, err := Connect(context.Background(), f.resolver(localRepo()), "builder")
			Expect(isLost(err)).To(Equal(StageConnect), "%v", err)
			Expect(err).To(MatchError(ContainSubstring(client.ErrUnreachable.Error())))
		})
	})

	DescribeTable("ends a job as its final state says", func(final client.Job, lost bool, want string) {
		w := builderWorkspace{builder: &builder{name: "builder"}}
		exit := w.jobExit(final)
		if want == "" {
			Expect(exit).To(Equal(execExit{code: 3}))
			return
		}
		Expect([]any{isGone(exit.err), exit.err.Error()}).To(Equal([]any{lost, "remote runner builder: " + want}))
	},
		Entry("an exit code", client.Job{State: client.StateFailed, ExitCode: new(3)}, false, ""),
		Entry("an end without a code, though it ran", client.Job{State: client.StateFailed, Started: new(time.Now()), Reason: "killed"}, false, "the job did not finish: killed"),
		Entry("no start, without a code", client.Job{State: client.StateFailed, Reason: "a step failed"}, true, "the job did not finish: a step failed"),
		Entry("no start of a wrong request", client.Job{State: client.StateFailed, FailureCode: client.CodeInvalid, Reason: "links are absolute"}, false, "the job did not finish: links are absolute"),
		Entry("a failure of the builder", client.Job{State: client.StateFailed, Started: new(time.Now()), FailureCode: client.CodeInternal, Reason: "see its API log"}, true, "the builder failed, its log says why: the job did not finish: see its API log"),
		Entry("a builder without gavel", client.Job{State: client.StateFailed, Started: new(time.Now()), FailureCode: builderapi.ReasonBadCommand, Reason: "exec: gavel: not found"}, true,
			"its image for jobs lacks a command, or cannot run it, which its administrator can change: the job did not finish: exec: gavel: not found"),
		Entry("no access", client.Job{State: client.StateFailed, FailureCode: builderapi.ReasonDenied, Reason: "no grant"}, false,
			"your ssh key is not allowed to do this, ask the builder's administrator for access: the job did not finish: no grant"),
		Entry("no room", client.Job{State: client.StateFailed, FailureCode: builderapi.ReasonBusy, Reason: "draining"}, false, job.ErrBusy.Error()+": the job did not finish: draining"),
		Entry("too long a line", client.Job{State: client.StateFailed, Started: new(time.Now()), FailureCode: client.CodeTooLarge, Reason: client.ErrLineTooLong.Error()}, false,
			"the job did not finish: the command wrote a line longer than 64 MiB, and a job's result is one line. Name fewer paths or, with --failed, fewer failed tests, or run them here"),
		Entry("a builder that restarted", client.Job{State: client.StateInterrupted, Reason: "the API restarted"}, true, "the builder ended the job: the API restarted"),
		Entry("a workspace that ended", client.Job{State: client.StateStopped, Reason: "expired"}, true, "the builder ended the job: expired"),
		Entry("its time limit", client.Job{State: client.StateTimedOut}, false, "the builder stopped the job at its time limit, which only its administrator can raise"),
		Entry("a cancel", client.Job{State: client.StateCanceled, Reason: "canceled by its owner"}, false, "the job was canceled on the builder: canceled by its owner"),
	)

	DescribeTable("reports what its client fails with", func(err error, lost bool, want string) {
		got := builderError("builder", err)
		Expect([]any{isGone(got), got.Error()}).To(Equal([]any{lost, "remote runner builder: " + want}))
	},
		Entry("a key without access", client.Failure{Code: builderapi.ReasonDenied, Message: "no grant"}, false,
			"your ssh key is not allowed to do this, ask the builder's administrator for access: no grant"),
		Entry("a lost connection", fmt.Errorf("%w: EOF", client.ErrUnreachable), true, "the builder cannot be reached: EOF"),
		Entry("an older builder", fmt.Errorf("%w: links are too new", builderapi.ErrOutdated), false,
			"it is too old for this gavel: run gavel remote update builder, or upgrade its Helm release if it runs on Kubernetes: the builder is too old for this client, update it: links are too new"),
		Entry("a workspace whose preparation lacks a command", fmt.Errorf("make a workspace of acme/app: %w", client.Failure{Code: builderapi.ReasonBadCommand, Message: "the command cannot be started: exec: \"npm\": executable file not found in $PATH"}), false,
			"its image for jobs lacks a command, or cannot run it, which its administrator can change: make a workspace of acme/app: the command cannot be started: exec: \"npm\": executable file not found in $PATH"),
		Entry("too large a job", client.Failure{Code: client.CodeTooLarge, Message: "the job's input is 40000000 bytes long, and a builder takes at most 33554432"}, false,
			"the job's input is 40000000 bytes long, and a builder takes at most 33554432. Name fewer paths or, with --failed, fewer failed tests, or run them here"),
		Entry("a restart", client.Failure{Code: client.CodeStopping, Message: "stopping"}, true, "stopping"),
	)
})
