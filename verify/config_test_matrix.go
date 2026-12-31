package verify

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// MaxTestCells caps the cells one `gavel test` configuration may expand to. Hosted gavel starts a
// sandbox job for each, so a typo in an axis must not start hundreds.
const MaxTestCells = 100

// maxTestAxes caps test.matrix.axes, which hosted gavel expands from any commit it is asked to test.
const maxTestAxes = 50

// TestMatrixConfig is `test.matrix`: the environments the whole suite is repeated in. A cell is
// one combination of axis values, and each axis is set in the test processes' environment under
// its own name.
type TestMatrixConfig struct {
	// Axes are the values each environment variable takes; the matrix is their product.
	Axes map[string][]string `yaml:"axes,omitempty" json:"axes,omitempty"`
	// Exclude drops every combination that has all the values of one of its entries.
	Exclude []map[string]string `yaml:"exclude,omitempty" json:"exclude,omitempty"`
	// Include adds combinations beyond the product, as they are.
	Include []map[string]string `yaml:"include,omitempty" json:"include,omitempty"`
}

// UnmarshalJSON refuses unknown keys, which are only warned about elsewhere: an axis written straight
// under matrix, as GitHub Actions has it, would otherwise be dropped and its combinations never run.
func (m *TestMatrixConfig) UnmarshalJSON(data []byte) error {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	for key := range keys {
		if key != "axes" && key != "exclude" && key != "include" {
			return fmt.Errorf("test.matrix.%s: axes go under test.matrix.axes", key)
		}
	}
	type plain TestMatrixConfig
	return json.Unmarshal(data, (*plain)(m))
}

// TestPartition is a named part of the suite that runs apart from the rest, with settings of its own.
type TestPartition struct {
	Name string `yaml:"name" json:"name"`
	// Paths are the packages and files the partition takes, relative to the .gavel.yaml. A
	// partition without paths takes whatever no other partition names.
	Paths      []string          `yaml:"paths,omitempty" json:"paths,omitempty"`
	Frameworks []string          `yaml:"framework,omitempty" json:"framework,omitempty"`
	Tags       []string          `yaml:"tags,omitempty" json:"tags,omitempty"`
	Env        map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
	// Shards overrides test.shards for this partition.
	Shards int `yaml:"shards,omitempty" json:"shards,omitempty"`
}

// TestCell is one independently runnable part of a configured suite: a matrix combination, a
// partition and a shard, each optional. Its Name is stable for a given configuration, so another
// machine that reads the same .gavel.yaml runs the same cell from the name alone.
type TestCell struct {
	Name string
	// Axes is the matrix combination, as environment variables.
	Axes map[string]string
	// Partition is nil when test.partitions is empty.
	Partition *TestPartition
	// Claimed are the other partitions' paths, which a partition without paths leaves to them.
	Claimed map[parsers.Framework][]string
	// Shard counts from 1 to Shards; both are 0 for an unsharded cell.
	Shard, Shards int
}

// Env is the environment the cell adds to its test processes; the matrix wins over the partition.
func (c TestCell) Env() map[string]string {
	env := map[string]string{}
	if c.Partition != nil {
		maps.Copy(env, c.Partition.Env)
	}
	maps.Copy(env, c.Axes)
	return env
}

// HasCells reports whether the configuration splits or repeats the suite at all.
func (c TestConfig) HasCells() bool {
	return len(c.Matrix.Axes) > 0 || len(c.Matrix.Include) > 0 || len(c.Partitions) > 0 || c.Shards > 1
}

// Cells expands the matrix, the partitions and the shards into every cell, in a fixed order. It is
// nil when none of them is configured.
func (c TestConfig) Cells() ([]TestCell, error) {
	if err := c.validateCells(); err != nil {
		return nil, err
	}
	if !c.HasCells() {
		return nil, nil
	}
	combinations, err := c.Matrix.combinations()
	if err != nil {
		return nil, err
	}
	if len(combinations) == 0 {
		combinations = []map[string]string{nil}
	}
	partitions := []*TestPartition{nil}
	if len(c.Partitions) > 0 {
		partitions = nil
		for i := range c.Partitions {
			partitions = append(partitions, &c.Partitions[i])
		}
	}
	claimed, err := c.claimedPaths()
	if err != nil {
		return nil, err
	}
	var cells []TestCell
	seen := map[string]bool{}
	for _, axes := range combinations {
		for _, partition := range partitions {
			shards := c.Shards
			if partition != nil && partition.Shards > 0 {
				shards = partition.Shards
			}
			for shard := 1; shard <= max(shards, 1); shard++ {
				cell := TestCell{Axes: axes, Partition: partition}
				if partition != nil && len(partition.Paths) == 0 {
					cell.Claimed = claimed
				}
				if shards > 1 {
					cell.Shard, cell.Shards = shard, shards
				}
				cell.Name = cell.name()
				if seen[cell.Name] {
					return nil, fmt.Errorf("test.matrix lists the combination %q twice", cell.Name)
				}
				seen[cell.Name] = true
				if cells = append(cells, cell); len(cells) > MaxTestCells {
					return nil, fmt.Errorf("test.matrix, test.partitions and test.shards make more than %d cells", MaxTestCells)
				}
			}
		}
	}
	return cells, nil
}

// Cell is the cell called name.
func (c TestConfig) Cell(name string) (TestCell, error) {
	cells, err := c.Cells()
	if err != nil {
		return TestCell{}, err
	}
	names := make([]string, 0, len(cells))
	for _, cell := range cells {
		if cell.Name == name {
			return cell, nil
		}
		names = append(names, cell.Name)
	}
	if len(names) == 0 {
		return TestCell{}, fmt.Errorf("no test cell %q: .gavel.yaml configures no test.matrix, test.partitions or test.shards", name)
	}
	return TestCell{}, fmt.Errorf("no test cell %q; .gavel.yaml configures %s", name, strings.Join(names, "; "))
}

// name joins the cell's combination, partition and shard: "DB=postgres,partition=unit,shard=1/3".
func (c TestCell) name() string {
	var parts []string
	for _, axis := range slices.Sorted(maps.Keys(c.Axes)) {
		parts = append(parts, axis+"="+c.Axes[axis])
	}
	if c.Partition != nil {
		parts = append(parts, "partition="+c.Partition.Name)
	}
	if c.Shards > 1 {
		parts = append(parts, fmt.Sprintf("shard=%d/%d", c.Shard, c.Shards))
	}
	if len(parts) == 0 {
		return "all"
	}
	return strings.Join(parts, ",")
}

func (c TestConfig) claimedPaths() (map[parsers.Framework][]string, error) {
	claimed := make(map[parsers.Framework][]string)
	for _, partition := range c.Partitions {
		if len(partition.Paths) == 0 {
			continue
		}
		frameworks := parsers.AllFrameworks
		if len(partition.Frameworks) > 0 {
			frameworks = nil
			for _, name := range partition.Frameworks {
				fw, err := parsers.ParseFramework(name)
				if err != nil {
					return nil, fmt.Errorf("partition %s: %w", partition.Name, err)
				}
				frameworks = append(frameworks, fw)
			}
		}
		for _, fw := range frameworks {
			claimed[fw] = append(claimed[fw], partition.Paths...)
		}
		// Fixture discovery runs alongside the selected frameworks.
		claimed[parsers.Fixture] = append(claimed[parsers.Fixture], partition.Paths...)
	}
	return claimed, nil
}

// combinations is the product of the axes without the excluded combinations, then the included ones.
func (m TestMatrixConfig) combinations() ([]map[string]string, error) {
	axes := slices.Sorted(maps.Keys(m.Axes))
	var combinations []map[string]string
	if len(axes) > 0 {
		combinations = []map[string]string{{}}
	}
	for _, axis := range axes {
		var next []map[string]string
		for _, combination := range combinations {
			for _, value := range m.Axes[axis] {
				if len(next) == MaxTestCells*10 {
					return nil, fmt.Errorf("test.matrix.axes make more than %d combinations", MaxTestCells*10)
				}
				extended := maps.Clone(combination)
				extended[axis] = value
				next = append(next, extended)
			}
		}
		combinations = next
	}
	matches := func(excluded, combination map[string]string) bool {
		for axis, value := range excluded {
			if combination[axis] != value {
				return false
			}
		}
		return true
	}
	for i, excluded := range m.Exclude {
		if !slices.ContainsFunc(combinations, func(combination map[string]string) bool { return matches(excluded, combination) }) {
			return nil, fmt.Errorf("test.matrix.exclude[%d] matches no combination", i)
		}
	}
	combinations = slices.DeleteFunc(combinations, func(combination map[string]string) bool {
		return slices.ContainsFunc(m.Exclude, func(excluded map[string]string) bool { return matches(excluded, combination) })
	})
	combinations = append(combinations, m.Include...)
	if len(axes) > 0 && len(combinations) == 0 {
		return nil, fmt.Errorf("test.matrix.exclude leaves no combination to run")
	}
	return combinations, nil
}

var (
	axisName      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	partitionName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

func (c TestConfig) validateCells() error {
	checkAxis := func(where, axis, value string) error {
		switch {
		case !axisName.MatchString(axis):
			return fmt.Errorf("%s: %q is not an environment variable name", where, axis)
		case axis == "partition" || axis == "shard":
			return fmt.Errorf("%s: %q is taken by cell names; name the axis differently", where, axis)
		case strings.ContainsAny(value, ",\x00\r\n"):
			return fmt.Errorf("%s.%s: value %q has a comma or a line break", where, axis, value)
		}
		return nil
	}
	// An axis of one value makes no more cells, but each is still copied into every combination.
	if len(c.Matrix.Axes) > maxTestAxes {
		return fmt.Errorf("test.matrix.axes has %d axes, more than %d", len(c.Matrix.Axes), maxTestAxes)
	}
	for axis, values := range c.Matrix.Axes {
		if len(values) == 0 {
			return fmt.Errorf("test.matrix.axes.%s has no values", axis)
		}
		for _, value := range values {
			if err := checkAxis("test.matrix.axes", axis, value); err != nil {
				return err
			}
		}
	}
	for where, entries := range map[string][]map[string]string{"test.matrix.include": c.Matrix.Include, "test.matrix.exclude": c.Matrix.Exclude} {
		for i, entry := range entries {
			if len(entry) == 0 {
				return fmt.Errorf("%s[%d] is empty", where, i)
			}
			for axis, value := range entry {
				if err := checkAxis(fmt.Sprintf("%s[%d]", where, i), axis, value); err != nil {
					return err
				}
				if _, known := c.Matrix.Axes[axis]; !known && where == "test.matrix.exclude" {
					return fmt.Errorf("%s[%d]: %q is not one of test.matrix.axes", where, i, axis)
				}
			}
		}
	}
	names := map[string]bool{}
	for i, partition := range c.Partitions {
		switch {
		case !partitionName.MatchString(partition.Name):
			return fmt.Errorf("test.partitions[%d]: name %q must be letters, digits, dots, dashes or underscores", i, partition.Name)
		case names[partition.Name]:
			return fmt.Errorf("test.partitions names %q twice", partition.Name)
		case partition.Shards < 0:
			return fmt.Errorf("test.partitions.%s.shards must not be negative", partition.Name)
		}
		names[partition.Name] = true
		for key := range partition.Env {
			if !axisName.MatchString(key) {
				return fmt.Errorf("test.partitions.%s.env: %q is not an environment variable name", partition.Name, key)
			}
		}
	}
	if c.Shards < 0 || c.Parallel < 0 {
		return fmt.Errorf("test.shards and test.parallel must not be negative")
	}
	return nil
}

// resolvePartitionPaths makes the partitions' paths absolute against base, the .gavel.yaml's directory.
func (c *TestConfig) resolvePartitionPaths(base string) {
	for i, partition := range c.Partitions {
		paths := make([]string, len(partition.Paths))
		for j, path := range partition.Paths {
			if !filepath.IsAbs(path) {
				path = filepath.Join(base, path)
			}
			paths[j] = path
		}
		c.Partitions[i].Paths = paths
	}
}

func testMatrixSchema() map[string]any {
	combination := mapObject("One combination of axis values.", stringProp("Axis value."))
	return object("Environments the whole suite is repeated in. Each axis is an environment variable of the test processes.", map[string]any{
		"axes":    mapObject("Axis name to its values; the matrix is the product of all axes.", stringArray("Values of the environment variable.")),
		"exclude": map[string]any{"type": "array", "description": "Combinations to drop: every one that has all the values an entry lists.", "items": combination},
		"include": map[string]any{"type": "array", "description": "Combinations to add to the product.", "items": combination},
	})
}

func testPartitionsSchema() map[string]any {
	partition := object("A named part of the suite that runs apart from the rest.", map[string]any{
		"name":      stringProp("Name of the partition, used in its cells' names."),
		"paths":     stringArray("Packages and files the partition takes, relative to this file. Omit them in one partition to give it everything the others don't name."),
		"framework": stringArray("Only these test frameworks."),
		"tags":      stringArray("Go build tags."),
		"env":       mapObject("Environment of the partition's test processes. The matrix wins over it.", stringProp("Environment value.")),
		"shards":    intProp("Split this partition into this many shards, in place of test.shards."),
	})
	partition["required"] = []string{"name"}
	return map[string]any{"type": "array", "description": "Named parts of the suite. Hosted gavel runs each as a sandbox job of its own.", "items": partition}
}
