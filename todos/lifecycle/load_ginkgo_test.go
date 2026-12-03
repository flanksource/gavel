package lifecycle_test

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/lifecycle"
	lifecycle1 "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func stepNames(def lifecycle.Lifecycle) []string {
	var names []string
	for _, step := range def.Steps {
		names = append(names, step.Name)
	}
	return names
}

var _ = Describe("Load", func() {
	var workDir string
	BeforeEach(func() {
		workDir = GinkgoT().TempDir()
	})

	It("returns the default when nothing is configured", func() {
		def, err := lifecycle1.LoadWith(verify.LifecycleConfig{}, workDir)
		Expect(err).NotTo(HaveOccurred())
		want, err := lifecycle1.Default()
		Expect(err).NotTo(HaveOccurred())
		Expect(def).To(Equal(want))
	})

	It("replaces a default step of the same name and keeps the order", func() {
		override := verify.LifecycleConfig{Steps: []map[string]any{{
			"name": "run", "prompt": "file:prompts/custom-run.prompt", "events": []string{"completed"},
			"outcomes": []map[string]any{{"status": "completed", "when": "run.state == 'succeeded'"}, {"status": "failed", "when": "true"}},
		}}}
		def, err := lifecycle1.LoadWith(override, workDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(stepNames(def)).To(Equal([]string{"triage", "plan", "verify", "run", "triage.new"}))
		run, _ := def.Step("run")
		Expect(run.Prompt).To(Equal("file:prompts/custom-run.prompt"))
		Expect(run.When).To(BeEmpty(), "an override replaces the step wholesale")
		Expect(run.Outcomes).To(HaveLen(2))
		_, err = lifecycle.New(def)
		Expect(err).NotTo(HaveOccurred())
	})

	It("appends a new step and its subject declarations", func() {
		override := verify.LifecycleConfig{
			Subject: map[string]string{"owner": "string"},
			Steps: []map[string]any{{
				"name": "handoff", "prompt": "file:prompts/handoff.prompt", "events": []string{"handed-off"},
				"when":     "subject.owner != '' && subject.status == 'verified'",
				"outcomes": []map[string]any{{"status": "completed", "when": "true"}},
			}},
		}
		def, err := lifecycle1.LoadWith(override, workDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(stepNames(def)).To(Equal([]string{"triage", "plan", "verify", "run", "triage.new", "handoff"}))
		Expect(def.Subject).To(HaveKeyWithValue("owner", "string"))
		Expect(def.Subject).To(HaveKeyWithValue("status", "string"))
		_, err = lifecycle.New(def)
		Expect(err).NotTo(HaveOccurred())
	})

	It("loads an override from a file relative to the work dir", func() {
		Expect(os.MkdirAll(filepath.Join(workDir, ".gavel"), 0o755)).To(Succeed())
		doc := "name: acme\nsteps:\n  - name: plan\n    prompt: file:plan.prompt\n    events: [new]\n    outcomes:\n      - { status: review, when: \"true\" }\n"
		Expect(os.WriteFile(filepath.Join(workDir, ".gavel", "lifecycle.yaml"), []byte(doc), 0o644)).To(Succeed())
		def, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: ".gavel/lifecycle.yaml"}, workDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(def.Name).To(Equal("acme"))
		plan, _ := def.Step("plan")
		Expect(plan.Prompt).To(Equal("file:plan.prompt"))
	})

	It("refuses an override file that walks out of the work dir", func() {
		const escaping = "../../../etc/passwd"

		_, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: escaping}, workDir)

		Expect(err).To(MatchError(ContainSubstring("todos.lifecycle file")))
		Expect(err).To(MatchError(ContainSubstring(escaping)))
		Expect(err).To(MatchError(ContainSubstring(workDir)))
	})

	It("refuses an absolute override file outside the work dir", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "lifecycle.yaml")
		Expect(os.WriteFile(outside, []byte("name: acme\n"), 0o600)).To(Succeed())

		_, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: outside}, workDir)

		Expect(err).To(MatchError(ContainSubstring(outside)))
	})

	It("refuses an override file that is a symlink out of the work dir", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "lifecycle.yaml")
		Expect(os.WriteFile(outside, []byte("name: acme\n"), 0o600)).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(workDir, "lifecycle.yaml"))).To(Succeed())

		_, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: "lifecycle.yaml"}, workDir)

		Expect(err).To(MatchError(ContainSubstring("todos.lifecycle file")))
		Expect(err).To(MatchError(ContainSubstring("escapes")))
	})

	It("fails on an override file that does not exist", func() {
		_, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: "missing.yaml"}, workDir)
		Expect(err).To(MatchError(ContainSubstring("todos.lifecycle file")))
	})

	It("refuses a file override that also declares steps inline", func() {
		Expect(os.MkdirAll(filepath.Join(workDir, ".gavel"), 0o755)).To(Succeed())
		doc := "name: acme\nsteps:\n  - name: plan\n    prompt: todos.plan\n    events: [new]\n    outcomes:\n      - { status: review, when: \"true\" }\n"
		Expect(os.WriteFile(filepath.Join(workDir, ".gavel", "lifecycle.yaml"), []byte(doc), 0o644)).To(Succeed())
		override := verify.LifecycleConfig{
			File:  ".gavel/lifecycle.yaml",
			Steps: []map[string]any{{"name": "run", "prompt": "todos.run", "outcomes": []map[string]any{{"status": "pending", "when": "true"}}}},
		}

		_, err := lifecycle1.LoadWith(override, workDir)

		Expect(err).To(MatchError(ContainSubstring("mutually exclusive")))
		Expect(err).To(MatchError(ContainSubstring(".gavel/lifecycle.yaml")))
	})

	It("still rejects missing outcomes when an unknown key was ignored", func() {
		override := verify.LifecycleConfig{Steps: []map[string]any{{
			"name": "run", "prompt": "todos.run", "events": []string{"completed"}, "outcome": []map[string]any{{"status": "pending", "when": "true"}},
		}}}
		_, err := lifecycle1.LoadWith(override, workDir)
		Expect(err).To(MatchError(ContainSubstring("step run: at least one outcome is required")))
	})

	It("warns about unknown inline fields and retains valid transitions", func() {
		var warnings bytes.Buffer
		logger.SetOutput(&warnings)
		DeferCleanup(func() { logger.SetOutput(nil) })
		override := verify.LifecycleConfig{Steps: []map[string]any{{
			"name": "run", "prompt": "todos.run", "events": []string{"completed"}, "futureSetting": true,
			"outcomes": []map[string]any{{"status": "pending", "when": "true"}},
		}}}
		def, err := lifecycle1.LoadWith(override, workDir)
		Expect(err).NotTo(HaveOccurred())
		run, ok := def.Step("run")
		Expect(ok).To(BeTrue())
		Expect(run.Outcomes).To(Equal([]lifecycle.Outcome{{Status: "pending", When: "true"}}))
		Expect(warnings.String()).To(ContainSubstring("lifecycle: unknown field steps[0].futureSetting"))
	})

	It("names the lifecycle file and field in transition warnings", func() {
		var warnings bytes.Buffer
		logger.SetOutput(&warnings)
		DeferCleanup(func() { logger.SetOutput(nil) })
		path := filepath.Join(workDir, "lifecycle.yaml")
		Expect(os.WriteFile(path, []byte("futureSetting: true\n"), 0o600)).To(Succeed())
		_, err := lifecycle1.LoadWith(verify.LifecycleConfig{File: path}, workDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(warnings.String()).To(ContainSubstring(path + ": unknown field futureSetting"))
	})

	It("fails on an override step with no outcomes", func() {
		override := verify.LifecycleConfig{Steps: []map[string]any{{"name": "run", "prompt": "todos.run", "events": []string{"completed"}}}}
		_, err := lifecycle1.LoadWith(override, workDir)
		Expect(err).To(MatchError(ContainSubstring("step run: at least one outcome is required")))
	})

	It("Parse rejects a document without a verify step", func() {
		doc := "name: bare\nsubject:\n  status: string\nsteps:\n  - name: run\n    prompt: todos.run\n    events: [completed]\n    outcomes:\n      - { status: pending, when: \"true\" }\n"
		_, err := lifecycle1.Parse([]byte(doc))
		Expect(err).To(MatchError(ContainSubstring(`has no "verify" step`)))
	})
})
