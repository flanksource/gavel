package fixturerun

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("launch commands", func() {
	It("serves the fixture's UI on the runner's loopback, its params from the private file", func() {
		Expect(UIArgv(UIOptions{Gavel: "/opt/gavel", Fixture: "/src/a.fixture.yaml", ParamsFile: "/priv/params.json"})).To(Equal(
			[]string{"/opt/gavel", "fixtures", "--ui", "--addr", "127.0.0.1", "--params", "/priv/params.json", "/src/a.fixture.yaml"}))
		Expect(UIArgv(UIOptions{Gavel: "gavel", Fixture: "a.yaml"})).To(Equal(
			[]string{"gavel", "fixtures", "--ui", "--addr", "127.0.0.1", "a.yaml"}))
	})

	It("starts the supervisor with the run's record dir, id and private dir before the fixture command", func() {
		Expect(SuperviseArgv(SuperviseOptions{Gavel: "/opt/gavel", Dir: "/src/.gavel/remote-runs", ID: "r1", Private: "/priv",
			Argv: []string{"/opt/gavel", "fixtures", "a.yaml"}})).To(Equal([]string{
			"/opt/gavel", Command, "supervise", "--dir", "/src/.gavel/remote-runs", "--id", "r1", "--private", "/priv",
			"--", "/opt/gavel", "fixtures", "a.yaml"}))
	})

	DescribeTable("ParseUIPort reads the port the UI banner announces",
		func(line string, port int, ok bool) {
			got, found := ParseUIPort(line)
			Expect(found).To(Equal(ok))
			Expect(got).To(Equal(port))
		},
		Entry("local bind", "Test UI at http://localhost:41234", 41234, true),
		Entry("with a token", "Test UI at http://localhost:41234?token=abc", 41234, true),
		Entry("with a network url", "Test UI at http://localhost:5000 (network: http://10.0.0.2:5000)", 5000, true),
		Entry("other output", "running fixture at http://example.com/", 0, false),
	)
})
