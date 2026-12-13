package parsers

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const ginkgoMetadataPrefix = "GAVEL_GINKGO_V1:"

// PackageIncompleteTest names the failure ParseGoTestBatch reports for a
// package go test started but never sent its pass or fail for.
const PackageIncompleteTest = "Package incomplete"

// PackageFailedTest names the failure ParseGoTestBatch reports for a package
// go test failed while none of its tests did.
const PackageFailedTest = "Package failed"

// GoTestOutputText is what a `go test -json` stream printed, as text: each
// output event's Output, in order, without gavel's Ginkgo metadata frames.
// A line that is not an event (stderr merged in, a kill message) is kept as is.
func GoTestOutputText(raw string) string {
	var out strings.Builder
	for _, line := range strings.SplitAfter(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var event goTestEvent
		if json.Unmarshal([]byte(line), &event) != nil {
			out.WriteString(line)
			continue
		}
		if event.Action == "output" && !strings.HasPrefix(strings.TrimSpace(event.Output), ginkgoMetadataPrefix) {
			out.WriteString(event.Output)
		}
	}
	return out.String()
}

type goPackageStream struct {
	goOutput      bytes.Buffer
	chunks        map[int]string
	chunkCount    int
	cached        bool
	finished      bool
	failed        bool
	metadataError error
	// tested is set once go test reports the package itself; streams built
	// only from build-output/build-fail events are dependencies of a test.
	tested      bool
	buildOutput strings.Builder
	failedBuild string
	// packageOutput holds output events with no Test: the only place go test
	// reports why a package failed without running tests (e.g. bad flags).
	packageOutput []string
}

const packageOutputLimit = 20

func (s *goPackageStream) packageFailureMessage() string {
	const prefix = "go test reported package failure"
	output := strings.TrimSpace(strings.Join(s.packageOutput, ""))
	if output == "" {
		return prefix
	}
	return prefix + ":\n" + output
}

// ParseGoTestBatch separates interleaved go test -json events by package and
// combines native Go results with Ginkgo reports carried in cached stdout.
func ParseGoTestBatch(output io.Reader, workDir string, ginkgoPackages map[string]bool) (map[string]TestSuiteResults, error) {
	streams := map[string]*goPackageStream{}
	reader := bufio.NewReader(output)
	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var event goTestEvent
			if decodeErr := json.Unmarshal(line, &event); decodeErr != nil {
				return nil, fmt.Errorf("decode go test event: %w", decodeErr)
			}
			pkg := event.getPackage()
			if pkg == "" {
				return nil, fmt.Errorf("go test event without package: %s", strings.TrimSpace(string(line)))
			}
			stream := streams[pkg]
			if stream == nil {
				stream = &goPackageStream{chunks: map[int]string{}}
				streams[pkg] = stream
			}
			if event.Action == "output" && strings.HasPrefix(strings.TrimSpace(event.Output), ginkgoMetadataPrefix) {
				if stream.metadataError == nil {
					stream.metadataError = stream.addChunk(strings.TrimSpace(event.Output))
				}
			} else {
				stream.goOutput.Write(line)
			}
			if event.Action == "output" && event.Test == "" && strings.Contains(event.Output, "(cached)") {
				stream.cached = true
			}
			if event.Test == "" && (event.Action == "pass" || event.Action == "fail" || event.Action == "build-fail" || event.Action == "skip") {
				stream.finished = true
				stream.failed = event.Action == "fail" || event.Action == "build-fail"
			}
			if event.Package != "" {
				stream.tested = true
			}
			if event.Action == "output" && event.Test == "" && len(stream.packageOutput) < packageOutputLimit && !strings.HasPrefix(strings.TrimSpace(event.Output), ginkgoMetadataPrefix) {
				stream.packageOutput = append(stream.packageOutput, event.Output)
			}
			if event.Action == "build-output" {
				stream.buildOutput.WriteString(event.Output)
			}
			if event.Action == "fail" && event.FailedBuild != "" {
				stream.failedBuild = (&goTestEvent{ImportPath: event.FailedBuild}).getPackage()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	results := make(map[string]TestSuiteResults, len(streams))
	goParser := NewGoTestJSON(workDir)
	ginkgoParser := NewGinkgoJSON(workDir)
	for pkg, stream := range streams {
		goTests, err := goParser.Parse(bytes.NewReader(stream.goOutput.Bytes()))
		if err != nil {
			return nil, fmt.Errorf("parse Go results for %s: %w", pkg, err)
		}
		for i := range goTests {
			goTests[i].Cached = stream.cached
		}
		var suites TestSuiteResults
		if len(goTests) > 0 {
			suites = append(suites, TestResults{Framework: GoTest, Tests: goTests})
		}
		if ginkgo := stream.ginkgoResults(pkg, ginkgoPackages[pkg], ginkgoParser); ginkgo != nil {
			suites = append(suites, *ginkgo)
		}
		failedTests := 0
		for _, suite := range suites {
			failedTests += suite.Sum().Failed
		}
		// go test reports a broken dependency's compiler output under the
		// dependency's import path and only names it in FailedBuild on each
		// package whose build it broke; attach that output to those packages.
		if dep := streams[stream.failedBuild]; dep != nil && stream.failedBuild != pkg && failedTests == 0 {
			suites = append(suites, TestResults{Framework: GoTest, Tests: Tests{{Name: "Build Failed", Package: pkg, Failed: true, Message: "build failed in " + stream.failedBuild + ":\n" + dep.buildOutput.String()}}})
			failedTests++
		}
		if stream.failed && failedTests == 0 {
			suites = append(suites, TestResults{Framework: GoTest, Tests: Tests{{Name: PackageFailedTest, Package: pkg, Failed: true, Message: stream.packageFailureMessage()}}})
		}
		if !stream.finished {
			suites = append(suites, TestResults{Framework: GoTest, Incomplete: true, Tests: Tests{{Name: PackageIncompleteTest, Package: pkg, Failed: true, Message: "go test did not emit a terminal package event"}}})
		}
		for i := range suites {
			suites[i].Stdout = stream.goOutput.String()
			if stream.failed {
				suites[i].ExitCode = 1
			}
		}
		results[pkg] = suites
	}
	for _, stream := range streams {
		if dep := streams[stream.failedBuild]; dep != nil && !dep.tested {
			delete(results, stream.failedBuild)
		}
	}
	return results, nil
}

func (s *goPackageStream) ginkgoResults(pkg string, required bool, parser *GinkgoJSON) *TestResults {
	err := s.metadataError
	var tests Tests
	if err == nil && s.chunkCount > 0 {
		var report []byte
		report, err = s.report()
		if err == nil {
			tests, err = parser.Parse(bytes.NewReader(report))
		}
	} else if err == nil && required && s.finished && !s.failed {
		err = fmt.Errorf("passed without Ginkgo metadata")
	}
	if err != nil {
		return &TestResults{Framework: Ginkgo, ExitCode: 1, Tests: Tests{{
			Name: "Ginkgo metadata", Package: pkg, Framework: Ginkgo, Failed: true, Cached: s.cached,
			Message: fmt.Sprintf("package %s: %v", pkg, err),
		}}}
	}
	if s.chunkCount == 0 {
		return nil
	}
	for i := range tests {
		tests[i].Cached = s.cached
	}
	return &TestResults{Framework: Ginkgo, Tests: tests}
}

func (s *goPackageStream) addChunk(output string) error {
	frame := strings.TrimPrefix(output, ginkgoMetadataPrefix)
	parts := strings.SplitN(frame, ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid Ginkgo metadata frame")
	}
	position := strings.SplitN(parts[0], "/", 2)
	if len(position) != 2 {
		return fmt.Errorf("invalid Ginkgo metadata position")
	}
	index, indexErr := strconv.Atoi(position[0])
	count, countErr := strconv.Atoi(position[1])
	if indexErr != nil || countErr != nil || count < 1 || index < 0 || index >= count {
		return fmt.Errorf("invalid Ginkgo metadata chunk %q", parts[0])
	}
	if s.chunkCount != 0 && s.chunkCount != count {
		return fmt.Errorf("inconsistent Ginkgo metadata chunk count")
	}
	if _, exists := s.chunks[index]; exists {
		return fmt.Errorf("duplicate Ginkgo metadata chunk %d", index)
	}
	s.chunkCount = count
	s.chunks[index] = parts[1]
	return nil
}

func (s *goPackageStream) report() ([]byte, error) {
	if len(s.chunks) != s.chunkCount {
		return nil, fmt.Errorf("incomplete Ginkgo metadata: received %d of %d chunks", len(s.chunks), s.chunkCount)
	}
	var encoded strings.Builder
	for i := 0; i < s.chunkCount; i++ {
		encoded.WriteString(s.chunks[i])
	}
	data, err := base64.StdEncoding.DecodeString(encoded.String())
	if err != nil {
		return nil, fmt.Errorf("decode Ginkgo metadata: %w", err)
	}
	return data, nil
}
