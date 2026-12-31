package services_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/flanksource/gavel/fixtures"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func processAlive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// hookedEnv is a step hook whose runs only add HOOKED=hook to the attempt.
type hookedEnv struct{}

func (hookedEnv) Name() string            { return "services-hooked-env" }
func (hookedEnv) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (hookedEnv) Before(context.Context, *fixtures.StepContext, json.RawMessage) (fixtures.HookRun, error) {
	return hookedEnv{}, nil
}
func (hookedEnv) Env() map[string]string { return map[string]string{"HOOKED": "hook"} }
func (hookedEnv) After(context.Context, *fixtures.StepContext, *fixtures.StepOutcome) error {
	return nil
}

var _ = Describe("services kind: exec entries", func() {
	It("lets the attempt's hook env win over an entry's own env, as exec does", func() {
		DeferCleanup(fixtures.DefaultHooks.Replace(hookedEnv{}))
		dir := GinkgoT().TempDir()
		seen := filepath.Join(dir, "seen")
		document := fmt.Sprintf(`kind: Fixture
hooks: [{kind: services-hooked-env}]
steps:
  - id: stack
    kind: services
    services:
      api:
        exec: 'printf %%s "$HOOKED" > %s; exec %s --addr 127.0.0.1:{{.port}}'
        env: {HOOKED: entry}
        ready: {http: "http://127.0.0.1:{{.port}}/healthz"}
`, seen, svcBin)
		root, err := fixtures.ParseFixtureDocuments(filepath.Join(dir, "hooked.fixture.yaml"), []byte(document), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), root.Children, fixtures.RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).NotTo(BeEmpty())
		Expect(results[0].Error).To(BeEmpty())
		Expect(os.ReadFile(seen)).To(Equal([]byte("hook")))
	})

	It("accepts a runtime's SIGTERM exit code only when teardown requested it", func() {
		step := newStep("runtime", fmt.Sprintf(`{"services":{"jvm":{"exec":"exec %s --term-exit 143 --addr 127.0.0.1:{{.port}}","ready":{"http":"http://127.0.0.1:{{.port}}/healthz"}}}}`, svcBin))
		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Cleanup(context.Background())).To(Succeed())
	})
	It("reports a runtime that exited with 143 before teardown", func() {
		step := newStep("runtime", fmt.Sprintf(`{"services":{"jvm":{"exec":"exec %s --term-exit 143 --addr 127.0.0.1:{{.port}}","ready":{"http":"http://127.0.0.1:{{.port}}/healthz"}}}}`, svcBin))
		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		pid := entryOutputs(outcome, "jvm")["pid"].(int)
		Expect(syscall.Kill(pid, syscall.SIGTERM)).To(Succeed())
		Eventually(func() bool { return processAlive(pid) }).Should(BeFalse())
		Expect(outcome.Cleanup(context.Background())).To(MatchError(ContainSubstring("143")))
	})
	It("starts an exec entry on an allocated port, waits for http readiness and exports API_URL/API_PORT", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"api": {
			"exec": "%s --label api --addr 127.0.0.1:{{.port}}",
			"ready": {"http": "http://127.0.0.1:{{.port}}/healthz", "status": 200}
		}}}`, svcBin))

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())

		api := entryOutputs(outcome, "api")
		port, ok := api["port"].(int)
		Expect(ok).To(BeTrue(), "port is %T", api["port"])
		expectedURL := "http://127.0.0.1:" + strconv.Itoa(port)
		Expect(api).To(HaveKeyWithValue("url", expectedURL))
		Expect(api["pid"]).To(BeNumerically(">", 0))
		Expect(api["log"]).To(HavePrefix(step.TmpDir))
		Expect(outcome.Outputs["api"]).To(Equal(api), "top-level per-name alias")

		resp, err := http.Get(expectedURL + "/")
		Expect(err).NotTo(HaveOccurred())
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		Expect(string(body)).To(Equal("api"))

		Expect(outcome.Exports).To(Equal(map[string]string{"API_URL": expectedURL, "API_PORT": strconv.Itoa(port)}))
		Expect(envValue(step, "API_URL")).To(Equal(expectedURL))
		Expect(step.Scope.Env.Origin("API_URL")).To(Equal("stack"))

		pid := api["pid"].(int)
		Expect(outcome.Cleanup(context.Background())).To(Succeed())
		Expect(processAlive(pid)).To(BeFalse(), "service process group is gone after cleanup")
	})

	It("leaves shell parameters in exec to the shell while expanding $NAME in the ready URL", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"api": {
			"exec": "for label in api; do %s --label \"$label\" --addr 127.0.0.1:{{.port}}; done; exit $?",
			"ready": {"http": "http://$SVC_HOST:{{.port}}/healthz", "status": 200}
		}}}`, svcBin))
		Expect(step.Scope.Env.Export("seed", "SVC_HOST", "127.0.0.1", false)).To(Succeed())

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(outcome.Cleanup(context.Background())).To(Succeed()) })

		resp, err := http.Get(entryOutputs(outcome, "api")["url"].(string) + "/")
		Expect(err).NotTo(HaveOccurred())
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		Expect(string(body)).To(Equal("api"), "the shell expanded the loop variable $label")
	})

	It("fails a non-shell value naming an unset variable instead of rendering it empty", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"api": {
			"exec": "%s --label api --addr 127.0.0.1:{{.port}}",
			"ready": {"http": "http://$MISSING_HOST:{{.port}}/healthz"}
		}}}`, svcBin))

		_, err := execute(step)
		Expect(err).To(MatchError(ContainSubstring("MISSING_HOST")))
	})

	It("waits for a tcp readiness probe while the service delays listening", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"slow": {
			"exec": "%s --label slow --delay 600ms --addr 127.0.0.1:{{.port}}",
			"ready": {"tcp": "127.0.0.1:{{.port}}"},
			"wait": {"interval": "50ms", "timeout": "10s"}
		}}}`, svcBin))

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		log, err := os.ReadFile(entryOutputs(outcome, "slow")["log"].(string))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(log)).To(ContainSubstring("slow listening on"))
	})

	It("fails a readiness timeout with the service log tail and stops the process", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"stuck": {
			"exec": "%s --label stuck-widget --delay 1h --addr 127.0.0.1:{{.port}}",
			"ready": {"tcp": "127.0.0.1:{{.port}}"},
			"wait": {"interval": "50ms", "timeout": "500ms"}
		}}}`, svcBin))

		outcome, err := execute(step)
		Expect(err).To(MatchError(And(
			ContainSubstring(`service "stuck" not ready after 500ms`),
			ContainSubstring("stuck-widget booting"),
		)))
		stuck := entryOutputs(outcome, "stuck")
		Expect(stuck).To(HaveKeyWithValue("ready", false))
		readiness, ok := stuck["wait"].(map[string]any)
		Expect(ok).To(BeTrue(), "outputs.stuck.wait must be plain data CEL can navigate, got %T", stuck["wait"])
		Expect(readiness).To(HaveKeyWithValue("outcome", fixtures.WaitTimeout))
		Expect(readiness).To(HaveKeyWithValue("error", ContainSubstring("not ready after 500ms")))
		Expect(readiness["policy"]).To(HaveKeyWithValue("interval", "50ms"), "durations keep their Go duration strings")
		Expect(readiness["policy"]).To(HaveKeyWithValue("timeout", "500ms"))
		Expect(readiness).NotTo(HaveKey("observations"))
		Expect(readiness["durationMs"]).To(BeNumerically(">=", 500))
		Expect(readiness["outputs"]).To(HaveKeyWithValue("ready", false))
		Eventually(func() string {
			out, _ := os.ReadFile(filepath.Join(step.TmpDir, "services", "stuck.log"))
			return string(out)
		}).Should(ContainSubstring("stuck-widget booting"))
	})

	It("fails fast when the service exits before it is ready", func() {
		step := newStep("stack", `{"services": {"dies": {
			"exec": "echo dying-loudly; exit 3",
			"ready": {"tcp": "127.0.0.1:1"},
			"wait": {"interval": "50ms", "timeout": "30s"}
		}}}`)

		start := time.Now()
		_, err := execute(step)
		Expect(err).To(MatchError(And(ContainSubstring("exited"), ContainSubstring("dying-loudly"))))
		Expect(time.Since(start)).To(BeNumerically("<", 10*time.Second))
	})

	It("kills a service process group whose child ignores TERM", func() {
		dir := GinkgoT().TempDir()
		childPIDFile := filepath.Join(dir, "child.pid")
		readyFile := filepath.Join(dir, "child-ready")
		// The child writes readyFile and the shell writes childPIDFile, in either order, so the
		// service is ready only once both exist.
		step := newStep("stack", fmt.Sprintf(`{"services": {"stubborn": {
			"exec": "sh -c 'trap \"\" TERM; echo ready > %s; sleep 60' & echo $! > %s; wait",
			"ready": {"exec": "test -s %s && test -s %s"},
			"wait": {"interval": "50ms", "timeout": "5s"}
		}}}`, readyFile, childPIDFile, readyFile, childPIDFile))
		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		pidText, err := os.ReadFile(childPIDFile)
		Expect(err).NotTo(HaveOccurred())
		childPID, err := strconv.Atoi(strings.TrimSpace(string(pidText)))
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Cleanup(context.Background())).To(MatchError(ContainSubstring("required SIGKILL")))
		Eventually(func() bool { return processAlive(childPID) }, 5*time.Second).Should(BeFalse())
	})

	It("tears entries down in reverse declaration order", func() {
		termFile := filepath.Join(GinkgoT().TempDir(), "order.log")
		entry := func(label string) string {
			return fmt.Sprintf(`"%s": {"exec": "%s --label %s --term-file %s --addr 127.0.0.1:{{.port}}",
				"ready": {"tcp": "127.0.0.1:{{.port}}"}}`, label, svcBin, label, termFile)
		}
		step := newStep("stack", `{"services": {`+entry("zeta")+`,`+entry("alpha")+`,`+entry("mid")+`}}`)

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Cleanup(context.Background())).To(Succeed())

		order, err := os.ReadFile(termFile)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(string(order))).To(Equal([]string{"mid", "alpha", "zeta"}))
	})

	It("waits for the service, not just its shell wrapper, before teardown returns", func() {
		termFile := filepath.Join(GinkgoT().TempDir(), "order.log")
		// The trailing `; true` keeps sh as the parent, so SIGTERM ends sh at once
		// while the service is still in its term delay.
		step := newStep("stack", fmt.Sprintf(`{"services": {"slow": {
			"exec": "%s --label slow --term-delay 300ms --term-file %s --addr 127.0.0.1:{{.port}}; true",
			"ready": {"tcp": "127.0.0.1:{{.port}}"}}}}`, svcBin, termFile))

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Cleanup(context.Background())).To(Succeed())

		order, err := os.ReadFile(termFile)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(string(order))).To(Equal([]string{"slow"}))
	})

	It("gives a service what its env reads with valueFrom, and leaves it out of the outputs", func() {
		bin := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(bin, "op"), []byte("#!/bin/sh\nprintf hunter2\n"), 0o700)).To(Succeed())
		GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		GinkgoT().Setenv("OP_SERVICE_ACCOUNT_TOKEN", "test")
		step := newStep("stack", fmt.Sprintf(`{"services": {"api": {
			"exec": "%s --addr 127.0.0.1:{{.port}}",
			"env": {"UPSTREAM": {"valueFrom": {"onePassword": "op://v/api/key"}}, "PLAIN": "1"},
			"ready": {"tcp": "127.0.0.1:{{.port}}"}
		}}}`, svcBin))

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		api := entryOutputs(outcome, "api")
		Expect(api["env"]).To(Equal(map[string]any{"PLAIN": "1"}))
		Expect(os.ReadFile(api["log"].(string))).To(ContainSubstring("upstream=\"hunter2\""))
	})

	It("renders later entries against earlier entries' outputs in declaration order", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {
			"zeta": {"exec": "%[1]s --label zeta --addr 127.0.0.1:{{.port}}", "ready": {"tcp": "127.0.0.1:{{.port}}"}},
			"alpha": {
				"exec": "%[1]s --label alpha --addr 127.0.0.1:{{.port}}",
				"env": {"UPSTREAM": "{{.services.zeta.url}}"},
				"ready": {"exec": "curl -sf http://127.0.0.1:{{.port}}/healthz"},
				"export": {"*": "{{.outputs.env}}", "ALPHA_LOG": "{{.outputs.log}}"}
			}
		}}`, svcBin))

		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())
		zetaURL := entryOutputs(outcome, "zeta")["url"]
		alpha := entryOutputs(outcome, "alpha")
		Expect(alpha["env"]).To(Equal(map[string]any{"UPSTREAM": zetaURL}))
		Expect(envValue(step, "UPSTREAM")).To(Equal(zetaURL))
		Expect(envValue(step, "ALPHA_LOG")).To(Equal(alpha["log"]))

		log, err := os.ReadFile(alpha["log"].(string))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(log)).To(ContainSubstring(fmt.Sprintf("upstream=%q", zetaURL)))
	})

	It("rejects a reference to an entry declared later in the step", func() {
		step := newStep("stack", `{"services": {
			"first": {"exec": "sleep 60", "env": {"X": "{{.services.second.url}}"}, "ready": {"exec": "true"}},
			"second": {"exec": "sleep 60", "ready": {"exec": "true"}}
		}}`)
		_, err := execute(step)
		Expect(err).To(MatchError(ContainSubstring(`entry "first" references services.second, which is not declared before it`)))
	})

	It("reports readiness through Observe and flips it when the service dies", func() {
		step := newStep("stack", fmt.Sprintf(`{"services": {"api": {
			"exec": "%s --label api --addr 127.0.0.1:{{.port}}",
			"ready": {"http": "http://127.0.0.1:{{.port}}/healthz"}
		}}}`, svcBin))
		outcome, err := execute(step)
		Expect(err).NotTo(HaveOccurred())

		observer, ok := servicesKind().(fixtures.Observer)
		Expect(ok).To(BeTrue(), "services implements fixtures.Observer")
		observed, err := observer.Observe(context.Background(), step, outcome.Handle)
		Expect(err).NotTo(HaveOccurred())
		Expect(observed["ready"]).To(BeTrue())
		Expect(entryOutputs(fixtures.StepOutcome{Outputs: observed}, "api")["http"]).To(Equal(map[string]any{"status": 200}))

		Expect(syscall.Kill(-entryOutputs(outcome, "api")["pid"].(int), syscall.SIGKILL)).To(Succeed())
		Eventually(func() any {
			observed, err := observer.Observe(context.Background(), step, outcome.Handle)
			Expect(err).NotTo(HaveOccurred())
			return observed["ready"]
		}).Should(BeFalse())
		Expect(outcome.Cleanup(context.Background())).To(MatchError(ContainSubstring("signal: killed")))
	})
})
