package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("fixtures eval", func() {
	run := func(stdin string, args ...string) (string, error) {
		cmd := &cobra.Command{Use: "fixtures"}
		cmd.AddCommand(newFixturesEvalCmd())
		cmd.SetIn(strings.NewReader(stdin))
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"eval"}, args...))
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		err := cmd.Execute()
		return out.String(), err
	}
	It("evaluates CEL Script over YAML with fixture helpers", func() {
		path := filepath.Join(GinkgoT().TempDir(), "summary.cel")
		Expect(os.WriteFile(path, []byte("let ms = rows.map(r, r.elapsed)\nreturn [ms.stats().p95, has_color(stdout)]"), 0600)).To(Succeed())
		out, err := run("rows: [{elapsed: 3}, {elapsed: 7}]\nstdout: plain", "--file", path, "--data", "-", "--json")
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(MatchJSON("[7,false]"))
	})
	It("treats false as a result and emits JSON strings quoted", func() {
		Expect(run(`{"rows":[]}`, "size(rows)>0", "--data", "-")).To(Equal("false\n"))
		Expect(run("", "'hello'", "--json")).To(MatchJSON(`"hello"`))
	})
	DescribeTable("rejects invalid input", func(input string, args []string) {
		_, err := run(input, args...)
		Expect(err).To(HaveOccurred())
	}, Entry("missing expression", "", []string{}),
		Entry("multiple sources", "", []string{"true", "--file", "-"}),
		Entry("double stdin", "", []string{"--data", "-", "--file", "-"}),
		Entry("non-object data", "[1]", []string{"--data", "-", "true"}),
		Entry("empty data", "", []string{"--data", "-", "true"}),
		Entry("invalid syntax", "", []string{"let x ="}))
})
