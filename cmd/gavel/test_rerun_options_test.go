package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func TestRerunMergeOptionsRequiresACompletedUnfocusedRun(t *testing.T) {
	const workDir = "/workspace"
	for _, tc := range []struct {
		name  string
		req   testui.RerunRequest
		base  testrunner.RunOptions
		err   error
		whole bool
	}{
		{name: "package request", req: testui.RerunRequest{PackagePaths: []string{"./pkg"}}, whole: true},
		{name: "focused test request", req: testui.RerunRequest{TestName: "TestOne", Framework: "go test"}},
		{name: "inherited focus", base: testrunner.RunOptions{Focus: "TestOne"}},
		{name: "previous failures", base: testrunner.RunOptions{Failed: "results.json"}},
		{name: "failed execution", err: errors.New("test process stopped")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := prepareRerunOptions(tc.base, tc.req, fixtureRerun{}, nil)
			got := rerunMergeOptions(tc.req, opts, workDir, tc.err)
			if want := (testui.RerunMergeOptions{WholePackages: tc.whole, WorkDir: workDir}); got != want {
				t.Fatalf("merge options = %+v, want %+v", got, want)
			}
		})
	}
}

func TestPrepareRerunOptionsDisablesRecursiveDiscovery(t *testing.T) {
	base := testrunner.RunOptions{
		Lint:            true,
		Recursive:       true,
		PassThroughArgs: []string{"--label-filter", "smoke"},
	}

	got := prepareRerunOptions(base, testui.RerunRequest{
		PackagePaths: []string{"./git"},
		WorkDir:      "/tmp/submodule",
		Framework:    "ginkgo",
	}, fixtureRerun{}, nil)

	if got.Lint {
		t.Fatalf("Lint should be disabled for reruns")
	}
	if got.Recursive {
		t.Fatalf("Recursive discovery should be disabled for explicit rerun packages")
	}
	if len(got.StartingPaths) != 1 || got.StartingPaths[0] != "./git" {
		t.Fatalf("unexpected rerun package paths: %#v", got.StartingPaths)
	}
	if got.WorkDir != "/tmp/submodule" {
		t.Fatalf("unexpected rerun workdir: %q", got.WorkDir)
	}
	if len(got.PassThroughArgs) != 0 {
		t.Fatalf("rerun should clear original pass-through args: %#v", got.PassThroughArgs)
	}
}

func TestPrepareRerunOptionsKeepsTheCell(t *testing.T) {
	base := testrunner.RunOptions{WorkDir: "/repo", Shard: "2/3"}
	got := prepareRerunOptions(base, testui.RerunRequest{PackagePaths: []string{"./gen"}, WorkDir: "/repo/tools", Cell: "partition=slow"}, fixtureRerun{}, nil)
	if want := (testrunner.RerunSource{WorkDir: "/repo", Cell: "partition=slow"}); got.Rerun != want {
		t.Fatalf("rerun source = %+v, want %+v", got.Rerun, want)
	}
	if got.Shard != "" {
		t.Fatalf("a chosen test must not be dealt out to shards again: %q", got.Shard)
	}
	if whole := prepareRerunOptions(base, testui.RerunRequest{}, fixtureRerun{}, nil); whole.Shard != base.Shard {
		t.Fatalf("a rerun of the whole shard keeps it, got %q", whole.Shard)
	}
}

func TestTestsOfCellAreItsNodesChildren(t *testing.T) {
	tests := []parsers.Test{{Cell: "DB=a", Children: []parsers.Test{{Name: "a"}}}, {Cell: "DB=b", Children: []parsers.Test{{Name: "b"}}}}
	if got := testsOfCell(tests, "DB=b"); len(got) != 1 || got[0].Name != "b" {
		t.Fatalf("tests of DB=b = %+v", got)
	}
	if got := testsOfCell(tests, ""); len(got) != 2 {
		t.Fatalf("tests of no cell = %+v", got)
	}
}

const resumeFixtureFile = "checks/purge.fixture.yaml"

// fixtureStepTest is a fixture step test as the run reports it: its Detail is
// the fixtures.ResultDetail record.
func fixtureStepTest(t *testing.T, file string, detail map[string]any, status func(*parsers.Test)) parsers.Test {
	t.Helper()
	raw, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	step := detail["step"].(map[string]any)
	test := parsers.Test{Name: step["id"].(string), Framework: parsers.Fixture, File: file, Detail: json.RawMessage(raw)}
	status(&test)
	return test
}

func markStepPassed(test *parsers.Test) { test.Passed = true }
func markStepFailed(test *parsers.Test) { test.Failed = true }

func stepDetail(id, kind string, extra map[string]any) map[string]any {
	detail := map[string]any{"step": map[string]any{"id": id, "kind": kind}, "outputs": map[string]any{}, "exports": map[string]any{}, "background": false}
	for key, value := range extra {
		detail[key] = value
	}
	return detail
}

// resumeRun is a last run of purge.fixture.yaml: params, a lookup that
// exported CLUSTER_URL, then stage, with another file's step alongside.
func resumeRun(t *testing.T, lookup func(*parsers.Test), paramsState string) []parsers.Test {
	params := stepDetail(fixtures.ParamsStepID, fixtures.FormKind, map[string]any{
		"outputs": map[string]any{"db": "lab", "values": map[string]any{"db": "lab"}},
		"form":    map[string]any{"state": paramsState, "values": map[string]any{"db": "lab"}},
	})
	lookupDetail := stepDetail("lookup", "query", map[string]any{
		"outputs": map[string]any{"cluster": "east"},
		"exports": map[string]any{"CLUSTER_URL": map[string]any{"value": "https://east.example", "step": "lookup"}},
	})
	return []parsers.Test{{Name: "purge", Framework: parsers.Fixture, File: resumeFixtureFile, Children: []parsers.Test{
		fixtureStepTest(t, resumeFixtureFile, params, markStepPassed),
		fixtureStepTest(t, resumeFixtureFile, lookupDetail, lookup),
	}}, fixtureStepTest(t, "other.fixture.yaml", stepDetail("lookup", "query", nil), markStepPassed)}
}

func TestResumeFixtureReusesEveryStepHoweverItEnded(t *testing.T) {
	exports := map[string]fixtures.ExportRecord{"CLUSTER_URL": {Value: "https://east.example", Step: "lookup"}}
	lookup := func(prior fixtures.PriorStep) fixtures.PriorStep {
		prior.Outputs, prior.Exports = map[string]any{"cluster": "east"}, exports
		return prior
	}
	answers := map[string]any{"db": "lab"}
	for _, tc := range []struct {
		name   string
		lookup func(*parsers.Test)
		state  string
		prior  fixtures.PriorStep
		params map[string]any
	}{
		{"passed", markStepPassed, form.FormAnswered, lookup(fixtures.PriorStep{}), answers},
		{"warned", func(test *parsers.Test) { test.Warned = true }, form.FormAnswered, lookup(fixtures.PriorStep{}), answers},
		{"failed", markStepFailed, form.FormAnswered, lookup(fixtures.PriorStep{Failed: true}), answers},
		{"skipped", func(test *parsers.Test) { test.Skipped = true }, form.FormAnswered, lookup(fixtures.PriorStep{Skipped: true}), answers},
		{"never finished", func(*parsers.Test) {}, form.FormAnswered, lookup(fixtures.PriorStep{Failed: true}), answers},
		{"supplied params", markStepPassed, form.FormSupplied, lookup(fixtures.PriorStep{}), answers},
		{"unanswered params", markStepPassed, form.FormUnanswered, lookup(fixtures.PriorStep{}), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resumeFixture(resumeRun(t, tc.lookup, tc.state), fixtureResumeRequest{File: resumeFixtureFile, FromStep: "stage"})
			if err != nil {
				t.Fatal(err)
			}
			want := fixtureRerun{Resume: &fixtures.Resume{FromStep: "stage", Prior: map[string]fixtures.PriorStep{"lookup": tc.prior}}, Params: tc.params}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("resume = %#v\nwant %#v", got, want)
			}
		})
	}
}

func TestResumeFixtureAsksAgainForAPasswordTheRunDidNotSave(t *testing.T) {
	params := stepDetail(fixtures.ParamsStepID, fixtures.FormKind, map[string]any{
		"form": map[string]any{"state": form.FormAnswered, "values": map[string]any{"db": "lab", "password": fixtures.Redacted}},
	})
	tests := []parsers.Test{fixtureStepTest(t, resumeFixtureFile, params, markStepPassed)}

	got, err := resumeFixture(tests, fixtureResumeRequest{File: resumeFixtureFile, FromStep: "stage"})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"db": "lab"}; !reflect.DeepEqual(got.Params, want) {
		t.Fatalf("params = %#v, want %#v", got.Params, want)
	}
}

func TestResumeFixtureReusesAForeachStepsItemsNotItsLastItem(t *testing.T) {
	items := []any{map[string]any{"json": map[string]any{"service": "east"}}, map[string]any{"json": map[string]any{"service": "west"}}}
	broker := fixtureStepTest(t, resumeFixtureFile, stepDetail("broker", "exec", map[string]any{"outputs": map[string]any{"items": items, "count": len(items)}}), markStepPassed)
	for _, item := range items {
		broker.Children = append(broker.Children, fixtureStepTest(t, resumeFixtureFile, stepDetail("broker", "exec", map[string]any{"outputs": item}), markStepPassed))
	}
	tests := []parsers.Test{{Name: "recon", Framework: parsers.Fixture, File: resumeFixtureFile, Children: []parsers.Test{broker}}}

	got, err := resumeFixture(tests, fixtureResumeRequest{File: resumeFixtureFile, FromStep: "report"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]fixtures.PriorStep{"broker": {Outputs: map[string]any{"items": items, "count": float64(len(items))}}}
	if !reflect.DeepEqual(got.Resume.Prior, want) {
		t.Fatalf("prior = %#v\nwant %#v", got.Resume.Prior, want)
	}
}

func TestResumeFixtureKeepsAFailureFailedAcrossResumes(t *testing.T) {
	detail := stepDetail("lookup", "query", map[string]any{"reused": fixtures.ReusedStep{Step: "lookup", From: "stage"}})
	for _, tc := range []struct {
		name   string
		status func(*parsers.Test)
		failed bool
	}{
		{"reused as failed", func(test *parsers.Test) { test.Warned = true }, true},
		{"reused as passed", markStepPassed, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tests := []parsers.Test{fixtureStepTest(t, resumeFixtureFile, detail, tc.status)}
			got, err := resumeFixture(tests, fixtureResumeRequest{File: resumeFixtureFile, FromStep: "stage"})
			if err != nil {
				t.Fatal(err)
			}
			if failed := got.Resume.Prior["lookup"].Failed; failed != tc.failed {
				t.Fatalf("failed = %v, want %v", failed, tc.failed)
			}
		})
	}
}

func TestResumeFixtureRerunRefusesOnlyAStepTheFileDoesNotHave(t *testing.T) {
	workDir := t.TempDir()
	const file = "purge.fixture.yaml"
	document := "kind: Fixture\nsteps:\n  - {id: lookup, kind: exec, script: exit 0}\n  - {id: stage, kind: exec, script: exit 0}\n"
	if err := os.WriteFile(filepath.Join(workDir, file), []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := resumeFixtureRerun(nil, testui.RerunRequest{Fixture: file, FromStep: "stage"}, workDir); err != nil {
		t.Fatalf("a run that never reached the step: %v", err)
	}
	_, err := resumeFixtureRerun(nil, testui.RerunRequest{Fixture: file, FromStep: "deploy"}, workDir)

	var refusal testui.BadRerunRequest
	if !errors.As(err, &refusal) {
		t.Fatalf("err = %v, want a BadRerunRequest", err)
	}
	if want := `no step "deploy" to resume from; steps: lookup, stage`; !strings.Contains(refusal.Reason, want) {
		t.Fatalf("reason = %q, want it to contain %q", refusal.Reason, want)
	}
}

func TestResumeFixtureRerunPrefillsTheFormsTheLastRunAnswered(t *testing.T) {
	const workDir = "/work"
	approval := func(id, state string, values map[string]any) parsers.Test {
		return fixtureStepTest(t, "gates.fixture.yaml", stepDetail(id, fixtures.FormKind, map[string]any{
			"form": map[string]any{"state": state, "values": values},
		}), markStepPassed)
	}
	for _, tc := range []struct {
		name  string
		state string
		want  map[string]fixtures.FormPrefill
	}{
		{"answered params", form.FormAnswered, map[string]fixtures.FormPrefill{
			"/work/checks/purge.fixture.yaml": {fixtures.ParamsStepID: {"db": "lab"}},
			"/work/gates.fixture.yaml":        {"approve": {"expected": float64(5)}},
		}},
		{"supplied params", form.FormSupplied, map[string]fixtures.FormPrefill{
			"/work/checks/purge.fixture.yaml": {fixtures.ParamsStepID: {"db": "lab"}},
			"/work/gates.fixture.yaml":        {"approve": {"expected": float64(5)}},
		}},
		{"unanswered params", form.FormUnanswered, map[string]fixtures.FormPrefill{
			"/work/gates.fixture.yaml": {"approve": {"expected": float64(5)}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tests := append(resumeRun(t, markStepPassed, tc.state),
				approval("approve", form.FormAnswered, map[string]any{"expected": 5}),
				approval("reject", form.FormRejected, map[string]any{}))

			got, err := resumeFixtureRerun(tests, testui.RerunRequest{}, workDir)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Prefill, tc.want) {
				t.Fatalf("prefill = %#v\nwant %#v", got.Prefill, tc.want)
			}
			if got.Resume != nil {
				t.Fatalf("a whole rerun resumes at %q", got.Resume.FromStep)
			}
			if opts := prepareRerunOptions(testrunner.RunOptions{}, testui.RerunRequest{}, got, nil); !reflect.DeepEqual(opts.FixturePrefill, tc.want) {
				t.Fatalf("rerun prefill = %#v\nwant %#v", opts.FixturePrefill, tc.want)
			}
		})
	}
}

func TestPrepareRerunOptionsDropsTheFirstRunsResume(t *testing.T) {
	base := testrunner.RunOptions{FixtureResume: &fixtures.Resume{FromStep: "stage"}}

	if got := prepareRerunOptions(base, testui.RerunRequest{}, fixtureRerun{}, nil); got.FixtureResume != nil {
		t.Fatalf("a whole rerun resumes at %q", got.FixtureResume.FromStep)
	}
}

func TestPrepareRerunOptionsScopesAResumeToItsFixtureWithoutTouchingTheRun(t *testing.T) {
	runner := &fixtures.RunnerOptions{Paths: []string{"a.fixture.yaml", resumeFixtureFile}}
	base := testrunner.RunOptions{FixtureRunner: runner, FixtureFiles: []string{"**/*.fixture.yaml"}}
	rerun := fixtureRerun{Resume: &fixtures.Resume{FromStep: "stage"}, Params: map[string]any{"db": "lab"}}

	got := prepareRerunOptions(base, testui.RerunRequest{Fixture: resumeFixtureFile, FromStep: "stage"}, rerun, nil)

	if got.FixtureResume != rerun.Resume || !reflect.DeepEqual(got.FixtureParams, rerun.Params) {
		t.Fatalf("resume = %#v params = %#v", got.FixtureResume, got.FixtureParams)
	}
	if !reflect.DeepEqual(got.FixtureRunner.Paths, []string{resumeFixtureFile}) || !reflect.DeepEqual(got.FixtureFiles, []string{resumeFixtureFile}) {
		t.Fatalf("rerun paths = %v files = %v, want only %s", got.FixtureRunner.Paths, got.FixtureFiles, resumeFixtureFile)
	}
	if !got.FixturesOnly {
		t.Fatalf("a resumed rerun runs only its fixture")
	}
	if !reflect.DeepEqual(runner.Paths, []string{"a.fixture.yaml", resumeFixtureFile}) {
		t.Fatalf("the run's own fixture runner was mutated: %v", runner.Paths)
	}
}
