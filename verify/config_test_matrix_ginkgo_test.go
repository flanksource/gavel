package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("test cells", func() {
	load := func(yaml string) (GavelConfig, error) {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, ".gavel.yaml")
		Expect(os.WriteFile(path, []byte(yaml), 0o600)).To(Succeed())
		return LoadSingleGavelConfig(path)
	}
	names := func(config GavelConfig) []string {
		GinkgoHelper()
		cells, err := config.Test.Cells()
		Expect(err).NotTo(HaveOccurred())
		var names []string
		for _, cell := range cells {
			names = append(names, cell.Name)
		}
		return names
	}

	axes := func(count int) string {
		var axes []string
		for i := range count {
			axes = append(axes, fmt.Sprintf("K%d: [x]", i))
		}
		return strings.Join(axes, ", ")
	}

	It("has none without a matrix, partitions or shards", func() {
		config, err := load("test: {timeout: 5m, shards: 1}")
		Expect(err).NotTo(HaveOccurred())
		Expect(names(config)).To(BeNil())
	})

	It("multiplies the axes, drops the excluded combinations and adds the included ones", func() {
		config, err := load(`
test:
  matrix:
    axes: {DB: [postgres, sqlite], RACE: ["0", "1"]}
    exclude: [{DB: sqlite, RACE: "1"}]
    include: [{DB: mysql}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(names(config)).To(Equal([]string{"DB=postgres,RACE=0", "DB=postgres,RACE=1", "DB=sqlite,RACE=0", "DB=mysql"}))
	})

	It("lets exclusions overlap", func() {
		config, err := load(`
test:
  matrix:
    axes: {DB: [postgres, sqlite], RACE: ["0", "1"]}
    exclude: [{DB: sqlite}, {DB: sqlite, RACE: "1"}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(names(config)).To(Equal([]string{"DB=postgres,RACE=0", "DB=postgres,RACE=1"}))
	})

	It("splits each combination into partitions and shards", func() {
		config, err := load(`
test:
  shards: 2
  matrix: {axes: {DB: [postgres]}}
  partitions:
    - {name: e2e, paths: [./e2e], shards: 1, env: {DB: overridden, E2E: "1"}}
    - {name: unit}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(names(config)).To(Equal([]string{"DB=postgres,partition=e2e", "DB=postgres,partition=unit,shard=1/2", "DB=postgres,partition=unit,shard=2/2"}))

		e2e, err := config.Test.Cell("DB=postgres,partition=e2e")
		Expect(err).NotTo(HaveOccurred())
		Expect(e2e.Env()).To(Equal(map[string]string{"DB": "postgres", "E2E": "1"}))
		Expect(e2e.Claimed).To(BeEmpty())
		Expect(e2e.Partition.Paths).To(HaveExactElements(HaveSuffix("/e2e")))
		Expect(filepath.IsAbs(e2e.Partition.Paths[0])).To(BeTrue())

		unit, err := config.Test.Cell("DB=postgres,partition=unit,shard=2/2")
		Expect(err).NotTo(HaveOccurred())
		Expect(unit.Claimed["go test"]).To(Equal(e2e.Partition.Paths), "a partition without paths leaves the others theirs")

		_, err = config.Test.Cell("DB=oracle")
		Expect(err).To(MatchError(ContainSubstring("DB=postgres,partition=e2e")))
	})

	DescribeTable("refuses", func(yaml, message string) {
		config, err := load(yaml)
		if err == nil {
			_, err = config.Test.Cells()
		}
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("an unquoted version, which YAML would shorten", "test: {matrix: {axes: {GO: [1.20]}}}", "cannot unmarshal number"),
		Entry("an axis outside axes", "test: {matrix: {DB: [a]}}", "axes go under test.matrix.axes"),
		Entry("an axis without values", "test: {matrix: {axes: {DB: []}}}", "has no values"),
		Entry("an axis that is no variable name", "test: {matrix: {axes: {db-kind: [a]}}}", "not an environment variable name"),
		Entry("a value that would break the cell's name", `test: {matrix: {axes: {DB: ["a,b"]}}}`, "comma"),
		Entry("an exclusion that matches nothing", "test: {matrix: {axes: {DB: [a]}, exclude: [{DB: b}]}}", "matches no combination"),
		Entry("an exclusion of an unknown axis", "test: {matrix: {axes: {DB: [a]}, exclude: [{OS: b}]}}", "not one of test.matrix.axes"),
		Entry("an exclusion of everything", "test: {matrix: {axes: {DB: [a]}, exclude: [{DB: a}]}}", "leaves no combination"),
		Entry("a combination listed twice", "test: {matrix: {axes: {DB: [a]}, include: [{DB: a}]}}", "twice"),
		Entry("a partition without a name", "test: {partitions: [{paths: [a]}]}", "name"),
		Entry("two partitions of one name", "test: {partitions: [{name: a}, {name: a}]}", "twice"),
		Entry("negative shards", "test: {shards: -1}", "negative"),
		Entry("too many cells", "test: {shards: 101}", "more than 100 cells"),
		Entry("too many axes", "test: {matrix: {axes: {"+axes(51)+"}}}", "has 51 axes, more than 50"),
	)
})
