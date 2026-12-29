package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// refRepo is a Go module whose main branch passes, and whose origin has a branch, never fetched,
// that breaks a test and changes .gavel.yaml.
type refRepo struct{ upstream, clone string }

func newRefRepo() refRepo {
	GinkgoHelper()
	tmp, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	r := refRepo{upstream: filepath.Join(tmp, "upstream"), clone: filepath.Join(tmp, "clone")}
	Expect(os.Mkdir(r.upstream, 0o755)).To(Succeed())
	r.git(r.upstream, "init", "-q", "-b", "main")
	r.commit("base", map[string]string{
		"go.mod":      "module example.com/refs\n\ngo 1.25\n",
		"one_test.go": "package refs\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\n",
		".gavel.yaml": "test: {matrix: {axes: {DB: [postgres, sqlite]}}}\n",
	})
	r.git(tmp, "clone", "-q", r.upstream, r.clone)
	r.git(r.upstream, "checkout", "-q", "-b", "broken")
	r.commit("broken", map[string]string{
		"one_test.go": "package refs\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOne(t *testing.T) {\n\tif os.Getenv(\"DB\") == \"sqlite\" {\n\t\tt.Fatal(\"broken on sqlite\")\n\t}\n}\n",
	})
	r.git(r.upstream, "checkout", "-q", "-b", "reconfigured")
	r.commit("reconfigured", map[string]string{".gavel.yaml": "test: {hooks: {pre: [{run: 'true'}]}}\n"})
	return r
}

func (r refRepo) git(dir string, args ...string) string {
	GinkgoHelper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
	return string(out)
}

func (r refRepo) commit(message string, files map[string]string) {
	GinkgoHelper()
	for name, content := range files {
		Expect(os.WriteFile(filepath.Join(r.upstream, name), []byte(content), 0o644)).To(Succeed())
	}
	r.git(r.upstream, "add", "-A")
	r.git(r.upstream, "commit", "-q", "-m", message)
}

// gavel is the command line args as a process in the clone.
func (r refRepo) gavel(env []string, args ...string) *exec.Cmd {
	GinkgoHelper()
	exe, err := os.Executable()
	Expect(err).NotTo(HaveOccurred())
	cmd := exec.Command(exe, args...)
	cmd.Dir = r.clone
	cmd.Env = append(append(os.Environ(), asGavelEnv+"=1", "GAVEL_DB_DISABLE=on"), env...)
	return cmd
}

func (r refRepo) run(env []string, args ...string) (string, string, int) {
	GinkgoHelper()
	cmd := r.gavel(env, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		Expect(err).To(BeAssignableToTypeOf(&exec.ExitError{}))
	}
	return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
}

func (r refRepo) expectNothingLeft() {
	GinkgoHelper()
	entries, err := os.ReadDir(filepath.Dir(r.clone))
	Expect(err).NotTo(HaveOccurred())
	Expect(entries).To(HaveLen(2))
	Expect(r.git(r.clone, "status", "--porcelain")).To(BeEmpty())
}

var _ = Describe("runs on a git ref", func() {
	var repo refRepo
	BeforeEach(func() { repo = newRefRepo() })

	It("verifies HEAD without the uncommitted changes", func() {
		path := filepath.Join(repo.clone, "one_test.go")
		committed, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(path, []byte("package refs\n\nfunc broken( {\n"), 0o644)).To(Succeed())
		stdout, stderr, code := repo.run(nil, "verify")
		Expect(code).To(Equal(0), stdout+stderr)
		Expect(stdout).To(And(ContainSubstring("passed: 2"), ContainSubstring("Lint summary")))
		Expect(os.WriteFile(path, committed, 0o644)).To(Succeed())
		repo.expectNothingLeft()
	})

	It("fails for a branch that was never fetched, with paths in the caller's checkout", func() {
		stdout, stderr, code := repo.run(nil, "test", "--ref", "broken", "--format", "json")
		Expect(code).To(Equal(1), stdout+stderr)
		var snapshot testui.Snapshot
		Expect(json.Unmarshal([]byte(stdout), &snapshot)).To(Succeed(), stdout)
		Expect(snapshot.Git.Root).To(Equal(repo.clone))
		Expect(stdout).NotTo(ContainSubstring(filepath.Join(filepath.Dir(repo.clone), ".clone-") + `/one_test.go"`))
		cells := map[string]bool{}
		for _, test := range snapshot.Tests {
			cells[test.Cell] = test.Failed
		}
		Expect(cells).To(Equal(map[string]bool{"DB=postgres": false, "DB=sqlite": true}))
		repo.expectNothingLeft()
	})

	It("lints a ref", func() {
		stdout, stderr, code := repo.run(nil, "lint", "--ref", "broken")
		Expect(code).To(Equal(0), stdout+stderr)
		repo.expectNothingLeft()
	})

	It("lints a ref with one named linter", func() {
		repo.git(repo.upstream, "checkout", "-q", "-b", "unparsable", "main")
		repo.commit("unparsable", map[string]string{"config.json": "{"})
		local := filepath.Join(repo.clone, "config.json")
		Expect(os.WriteFile(local, []byte("{}\n"), 0o644)).To(Succeed())
		stdout, stderr, code := repo.run(nil, "lint", "json", "--ref", "unparsable", "config.json")
		Expect(code).To(Equal(1), stdout+stderr)
		_, stderr, code = repo.run(nil, "lint", "json", "--ref", "unparsable", "--fix")
		Expect(code).NotTo(Equal(0))
		Expect(stderr).To(ContainSubstring("can't be combined with --fix"))
		Expect(os.Remove(local)).To(Succeed())
		repo.expectNothingLeft()
	})

	DescribeTable("runs the ref's files when a path is absolute", func(pattern string) {
		_, stderr, code := repo.run(nil, "test", "--ref", "broken", repo.clone+pattern)
		Expect(code).To(Equal(1), stderr)
		repo.expectNothingLeft()
	}, Entry("a directory", ""), Entry("a pattern", "/..."))

	It("verifies with linters when .gavel.yaml turns them off for tests", func() {
		Expect(os.WriteFile(filepath.Join(repo.clone, ".gavel.yaml"), []byte("test: {options: {lint: false}}\n"), 0o644)).To(Succeed())
		repo.git(repo.clone, "commit", "-qam", "no lint")
		stdout, stderr, code := repo.run(nil, "verify")
		Expect(code).To(Equal(0), stdout+stderr)
		Expect(stdout).To(ContainSubstring("Lint summary"))
	})

	DescribeTable("leaves out what .gavel.yaml says about changes and fixes", func(config string, args ...string) {
		Expect(os.WriteFile(filepath.Join(repo.clone, ".gavel.yaml"), []byte(config), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo.clone, "bad.json"), []byte("{\n"), 0o644)).To(Succeed())
		repo.git(repo.clone, "add", "-A")
		repo.git(repo.clone, "commit", "-qm", "options")
		stdout, stderr, code := repo.run(nil, args...)
		Expect(code).NotTo(Equal(0), stdout+stderr)
		Expect(stdout).To(ContainSubstring("bad.json"), stderr)
		if args[0] == "verify" {
			Expect(stdout).To(ContainSubstring("passed: 1"), stderr)
		}
		repo.expectNothingLeft()
	},
		Entry("tests", "test: {options: {changed: true}}\n", "verify"),
		Entry("linters of a verify", "lint: {options: {changed: true}}\n", "verify"),
		Entry("changed files", "lint: {options: {changed: true}}\n", "lint", "--ref", "HEAD"),
		Entry("AI fixes", "lint: {options: {ai-fix: true, 'yes': true}}\n", "lint", "--ref", "HEAD"),
	)

	It("checks the host configuration of a commit that a later one reverted", func() {
		config := filepath.Join(repo.clone, ".gavel.yaml")
		original, err := os.ReadFile(config)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(config, []byte("test: {hooks: {pre: [{run: 'true'}]}}\n"), 0o644)).To(Succeed())
		repo.git(repo.clone, "commit", "-qam", "add a hook")
		Expect(os.WriteFile(config, original, 0o644)).To(Succeed())
		repo.git(repo.clone, "commit", "-qam", "drop the hook")
		_, stderr, code := repo.run([]string{operationSurfaceEnv + "=mcp"}, "verify", "--ref", "HEAD~1")
		Expect(code).NotTo(Equal(0))
		Expect(stderr).To(ContainSubstring("a human must run `gavel verify`"))
		repo.expectNothingLeft()
	})

	It("points lint results into the caller's checkout", func() {
		value, err := runOnRef(context.Background(), refRun{Command: "lint", Ref: "HEAD", WorkDir: repo.clone,
			Run: func(_ context.Context, dir string, _ []string) (any, error) {
				return []*linters.LinterResult{{WorkDir: dir, Violations: []models.Violation{{File: filepath.Join(dir, "one_test.go")}}}}, nil
			}})
		Expect(err).NotTo(HaveOccurred())
		Expect(value).To(HaveExactElements(And(
			HaveField("WorkDir", repo.clone),
			HaveField("Violations", HaveExactElements(HaveField("File", filepath.Join(repo.clone, "one_test.go")))),
		)))
	})

	It("removes the checkout when it is stopped before the run starts", func() {
		marker := filepath.Join(GinkgoT().TempDir(), "checking-out")
		repo.git(repo.clone, "config", "filter.slow.smudge", "touch "+marker+"; sleep 60; cat")
		Expect(os.WriteFile(filepath.Join(repo.clone, ".git", "info", "attributes"), []byte("* filter=slow\n"), 0o644)).To(Succeed())
		cmd := repo.gavel(nil, "verify")
		Expect(cmd.Start()).To(Succeed())
		Eventually(marker, "20s").Should(BeAnExistingFile())
		interrupted := time.Now()
		Expect(cmd.Process.Signal(os.Interrupt)).To(Succeed())
		Expect(cmd.Wait()).NotTo(Succeed())
		Expect(time.Since(interrupted)).To(BeNumerically("<", mcpStopDelay), "an MCP server kills a call that takes longer to stop")
		Expect(os.Remove(filepath.Join(repo.clone, ".git", "info", "attributes"))).To(Succeed())
		repo.expectNothingLeft()
	})

	DescribeTable("refuses", func(env []string, message string, args ...string) {
		_, stderr, code := repo.run(env, args...)
		Expect(code).NotTo(Equal(0))
		Expect(stderr).To(ContainSubstring(message))
		repo.expectNothingLeft()
	},
		Entry("options about the working tree", nil, "can't be combined with --changed, --failed", "test", "--ref", "HEAD", "--changed", "--failed"),
		Entry("a fix nobody could keep", nil, "can't be combined with --fix", "lint", "--ref", "HEAD", "--fix"),
		Entry("a ref nobody has", nil, "fetching it from origin failed too", "verify", "--ref", "nowhere"),
		Entry("a path outside the repository", nil, "is outside the repository", "test", "--ref", "HEAD", "../upstream"),
		Entry("an absolute path outside the repository", nil, "is outside the repository", "lint", "--ref", "HEAD", os.TempDir()),
		Entry("an agent's run of a ref with its own host configuration", []string{operationSurfaceEnv + "=mcp"}, "a human must run `gavel verify`", "verify", "--ref", "reconfigured"),
	)

	It("answers MCP tool calls with each run's own result", func() {
		server := repo.gavel(nil, "mcp", "serve")
		stdin, err := server.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		stdout, err := server.StdoutPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(server.Start()).To(Succeed())
		defer func() {
			_ = stdin.Close()
			_ = server.Process.Kill()
			_ = server.Wait()
		}()
		lines := bufio.NewScanner(stdout)
		lines.Buffer(nil, 16<<20)
		type result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		}
		request := func(id int, method, params string) result {
			GinkgoHelper()
			_, err := fmt.Fprintf(stdin, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`+"\n", id, method, params)
			Expect(err).NotTo(HaveOccurred())
			for lines.Scan() {
				var response struct {
					ID     int    `json:"id"`
					Result result `json:"result"`
				}
				if json.Unmarshal(lines.Bytes(), &response) == nil && response.ID == id {
					return response.Result
				}
			}
			Fail("the server closed its output")
			return result{}
		}
		request(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}`)
		call := func(id int, params string) (bool, string) {
			GinkgoHelper()
			result := request(id, "tools/call", params)
			Expect(result.Content).NotTo(BeEmpty())
			return result.IsError, result.Content[0].Text
		}

		failed, text := call(2, `{"name":"verify","arguments":{"ref":"broken"}}`)
		Expect(failed).To(BeTrue(), text)
		Expect(text).To(And(ContainSubstring("in DB=sqlite"), ContainSubstring("broken on sqlite"), Not(ContainSubstring("in DB=postgres"))))
		failed, text = call(3, `{"name":"test","arguments":{"cell":"DB=sqlite"}}`)
		Expect(failed).To(BeFalse(), text)
		Expect(text).To(ContainSubstring("passed: 1"))
		failed, text = call(4, `{"name":"verify","arguments":{"ref":"reconfigured"}}`)
		Expect(failed).To(BeTrue(), text)
		Expect(text).To(ContainSubstring("a human must run"))
		repo.expectNothingLeft()
	})
})

var _ = Describe("commandLine", func() {
	var command *cobra.Command
	BeforeEach(func() {
		root := &cobra.Command{Use: "gavel"}
		root.PersistentFlags().String("format", "", "")
		root.PersistentFlags().Bool("no-color", false, "")
		command = &cobra.Command{Use: "test [flags]"}
		command.Flags().StringSlice("tags", nil, "")
		command.Flags().String("ref", "", "")
		command.Flags().Bool("prepare", true, "")
		root.AddCommand(command)
	})
	set := func(name, value string) {
		GinkgoHelper()
		flag := command.Flag(name)
		Expect(flag.Value.Set(value)).To(Succeed())
		flag.Changed = true
	}

	It("repeats the flags a tool call set, as pflag reads them back", func() {
		set("tags", `a,"b,c"`)
		set("ref", "--x y")
		set("prepare", "false")
		set("no-color", "true")
		set("format", "markdown")
		args, err := commandLine(command.CommandPath(), command, []string{"./pkg"})
		Expect(err).NotTo(HaveOccurred())
		Expect(args[0]).To(Equal("test"))
		Expect(args[1:]).To(ConsistOf("--tags=a", `--tags="b,c"`, "--ref=--x y", "--prepare=false", "--no-color=true", "./pkg"))
		Expect(strings.Join(args, " ")).To(HaveSuffix(" ./pkg"))
	})

	It("refuses an option among the paths", func() {
		_, err := commandLine(command.CommandPath(), command, []string{"--ui"})
		Expect(err).To(MatchError(ContainSubstring(`"--ui" is an option`)))
	})
})
