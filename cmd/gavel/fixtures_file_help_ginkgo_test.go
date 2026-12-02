package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

const paramsFixture = `kind: Fixture
name: Queue recon
# Summarises one queue per environment.
# Read-only.
params:
  type: object
  required: [env, queue]
  properties:
    queue:
      type: string
      title: Queue
      enum: [Orders.Out, Refunds.Out]
    env:
      type: string
      title: Environment
      default: uat
    incremental:
      type: boolean
      title: Incremental
      default: true
    days:
      type: integer
      title: Window
      minimum: 1
      maximum: 30
    profile:
      type: string
      title: Clashes with gavel's --profile
steps:
  # not part of the description
  - id: hello
    exec: echo hi
`

var _ = Describe("fixture file help", func() {
	var info fixtureFileInfo

	BeforeEach(func() {
		path := filepath.Join(GinkgoT().TempDir(), "recon.fixture.yaml")
		Expect(os.WriteFile(path, []byte(paramsFixture), 0o600)).To(Succeed())
		var err error
		info, err = loadFixtureFileInfo(path)
		Expect(err).NotTo(HaveOccurred())
	})

	It("reads the title, header comment, params in authored order and steps", func() {
		Expect(info.Title).To(Equal("Queue recon"))
		Expect(info.Comment).To(Equal([]string{"Summarises one queue per environment.", "Read-only."}))
		names := []string{}
		for _, p := range info.Params {
			names = append(names, p.Name)
		}
		Expect(names).To(Equal([]string{"queue", "env", "incremental", "days", "profile"}))
		Expect(info.Steps).To(Equal([]fixtureStepInfo{{ID: "hello", Kind: "exec"}}))
	})

	It("registers params as flags, leaving names gavel owns to --param", func() {
		cmd := &cobra.Command{Use: "fixtures"}
		cmd.Flags().Bool("profile", false, "")
		files := []fixtureFileInfo{info}
		addFixtureParamFlags(cmd.Flags(), func(name string) bool { return name == "profile" }, files)
		Expect(cmd.Flags().Parse([]string{"--queue", "Refunds.Out", "--incremental=false", "--days", "7"})).To(Succeed())

		saved := fixtureFiles
		fixtureFiles = files
		DeferCleanup(func() { fixtureFiles = saved })
		Expect(fixtureParamFlagValues(cmd)).To(Equal([]string{"queue=Refunds.Out", "incremental=false", "days=7"}))

		help := fixtureFileHelp(files[0]).String()
		for _, want := range []string{
			"Queue recon",
			"Summarises one queue per environment.",
			"recon.fixture.yaml --queue Orders.Out --env uat",
			"--queue <Orders.Out|Refunds.Out>",
			"--incremental[=true|false]",
			"--days <integer 1..30>",
			"--param profile=<string>",
			"(required; default uat)",
			"hello",
		} {
			Expect(help).To(ContainSubstring(want))
		}
		Expect(help).NotTo(ContainSubstring("not part of the description"))
		Expect(help).NotTo(ContainSubstring("MARKDOWN FRONTMATTER"))
	})
})
