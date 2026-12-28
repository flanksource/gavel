package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/flanksource/gavel/testrunner/parsers"
)

func TestGroupByMessageCollapsesTestsSharingAReason(t *testing.T) {
	const notRun = "not run: the run timed out before go test started this package"
	items := []parsers.Test{
		{Name: "./internal/auth", Skipped: true, Message: notRun},
		{Name: "flaky on CI", Skipped: true, Message: "skipped: needs docker"},
		{Name: "./internal/config", Skipped: true, Message: notRun},
		{Name: "no reason given", Skipped: true},
		{Name: "./pkg/api", Skipped: true, Message: notRun},
	}

	groups, rest := groupByMessage(items, 3)

	wantGroups := []messageGroup{{Message: notRun, Names: []string{"./internal/auth", "./internal/config", "./pkg/api"}}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %+v, want %+v", groups, wantGroups)
	}
	if len(rest) != 2 || rest[0].Name != "flaky on CI" || rest[1].Name != "no reason given" {
		t.Fatalf("rest = %+v, want the tests whose reason fewer than 3 share, in order", rest)
	}
}

func TestSplitByCellKeepsEachCellsTestsApart(t *testing.T) {
	items := []parsers.Test{{Name: "a"}, {Name: "a", Cell: "linux"}, {Name: "b", Cell: "linux"}, {Name: "a", Cell: "darwin"}}

	got := splitByCell(items)

	want := [][]parsers.Test{items[:1], items[1:3], items[3:]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cells = %+v, want %+v", got, want)
	}
}

func TestMessageGroupLinesNameAFewTestsAndCountTheRest(t *testing.T) {
	group := messageGroup{Message: "not run: the run timed out during the fixture build", Names: []string{"a", "b", "c", "d"}}

	got := group.lines(2)

	want := []string{"→ 4× not run: the run timed out during the fixture build", "    a, b and 2 more"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
}

func TestMessageGroupLinesTrimALongMessage(t *testing.T) {
	group := messageGroup{Message: strings.Repeat("line\n", sectionOutputLines) + "last", Names: []string{"a"}}

	got := group.lines(1)[0]

	if strings.Contains(got, "last") || !strings.HasSuffix(got, "… 1 more lines in the JSON report") {
		t.Fatalf("message was not trimmed: %q", got)
	}
}

func TestOnlyMessageKeepsTestsWithDetailsOfTheirOwnApart(t *testing.T) {
	for name, test := range map[string]parsers.Test{
		"output":         {Message: "same", Stdout: "out"},
		"detail":         {Message: "same", Detail: map[string]any{"rows": 2}},
		"failure detail": {Message: "same", FailureDetail: &parsers.FailureDetail{Actual: "3"}},
		"source line":    {Message: "same", Failed: true, File: "widget_test.go"},
	} {
		if onlyMessage(test) {
			t.Errorf("a test with %s of its own was grouped", name)
		}
	}
	if !onlyMessage(parsers.Test{Message: "same", Skipped: true}) {
		t.Error("a test with only a message was not grouped")
	}
}

func TestTrimForTerminalGroupsTheGoroutineDumpOfAKilledTest(t *testing.T) {
	stdout := "=== RUN   TestHung\nSIGQUIT: quit\nPC=0x180a3950c m=0 sigcode=0\n\n" +
		"goroutine 7 [chan receive, 1 minutes]:\nexample.com/acme/widget.TestHung(0xc000100000)\n\t/src/acme/widget/hung_test.go:12 +0x1d\n" +
		"testing.tRunner(0xc000100000, 0x1)\n\t/usr/local/go/src/testing/testing.go:1792 +0xf4\n\n" +
		"goroutine 9 [IO wait, 1 minutes]:\ninternal/poll.runtime_pollWait(0x1, 0x72)\n\t/usr/local/go/src/runtime/netpoll.go:351 +0x85\n" +
		"net/http.(*conn).serve(0xc000200000)\n\t/usr/local/go/src/net/http/server.go:2102 +0x6c\n\n" +
		"r0      0x104\nr1      0x0\nFAIL\texample.com/acme/widget\t46s\n"
	test := parsers.Test{Name: "TestHung", Package: "example.com/acme/widget", Stdout: stdout}

	got := trimForTerminal(test, 40).Stdout

	want := "=== RUN   TestHung\nSIGQUIT: quit\nPC=0x180a3950c m=0 sigcode=0\n" +
		"goroutines: 2 in 2 stacks; 1 parked in library code (1 stack) not shown\n" +
		"  1× chan receive, 1 minute\n" +
		"      example.com/acme/widget.TestHung  widget/hung_test.go:12\n" +
		"      testing.tRunner  testing/testing.go:1792\n" +
		"FAIL\texample.com/acme/widget\t46s\n"
	if got != want {
		t.Fatalf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestTrimForTerminalFindsAGoroutineDumpWithGotracebackSystemHeaders(t *testing.T) {
	stdout := "SIGQUIT: quit\n\ngoroutine 7 gp=0x24466cb4e1e0 m=nil [chan receive]:\n" +
		"example.com/acme/widget.TestHung(0xc000100000)\n\t/src/acme/widget/hung_test.go:12 +0x1d fp=0x1 sp=0x2 pc=0x3\n\nr0      0x104\n"

	got := trimForTerminal(parsers.Test{Package: "example.com/acme/widget", Stdout: stdout}, 40).Stdout

	want := "SIGQUIT: quit\ngoroutines: 1 in 1 stack\n  1× chan receive\n      example.com/acme/widget.TestHung  widget/hung_test.go:12\n"
	if got != want {
		t.Fatalf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestTrimForTerminalKeepsTheTailOfOutputAndTheHeadOfTheMessage(t *testing.T) {
	numbered := func(prefix string, n int) string {
		lines := make([]string, n)
		for i := range lines {
			lines[i] = prefix + string(rune('a'+i))
		}
		return strings.Join(lines, "\n")
	}
	test := parsers.Test{Name: "TestHung", Message: numbered("m", 5), Stdout: numbered("o", 5), Stderr: "short"}

	got := trimForTerminal(test, 2)

	want := parsers.Test{Name: "TestHung",
		Message: "ma\nmb\n… 3 more lines in the JSON report",
		Stdout:  "… 3 earlier lines in the JSON report\nod\noe",
		Stderr:  "short",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("trimForTerminal = %+v, want %+v", got, want)
	}
}

func TestTrimForTerminalLimitsStructuredFailureValuesWithoutChangingTheReport(t *testing.T) {
	original := parsers.FailureDetail{Kind: parsers.FailureKindGomega, Actual: "actual\nvalue\nmore", Expected: "expected\nvalue\nmore"}
	detail := original
	test := parsers.Test{Failed: true, FailureDetail: &detail}

	got := trimForTerminal(test, 2).FailureDetail

	want := parsers.FailureDetail{Kind: parsers.FailureKindGomega,
		Actual: "actual\nvalue\n… 1 more lines in the JSON report", Expected: "expected\nvalue\n… 1 more lines in the JSON report",
	}
	if got == nil || *got != want || *test.FailureDetail != original {
		t.Fatalf("terminal detail = %+v, want %+v, report detail = %+v, want %+v", got, want, test.FailureDetail, original)
	}
}

func TestTrimForTerminalSummarizesStructuredFailureStacks(t *testing.T) {
	const dump = "goroutine 7 [running]:\nexample.com/acme/widget.TestHung()\n\t/src/acme/widget/hung_test.go:12 +0x1d\n"
	test := parsers.Test{Package: "example.com/acme/widget", Failed: true,
		FailureDetail: &parsers.FailureDetail{Kind: parsers.FailureKindPanic, Stack: dump},
	}

	got := trimForTerminal(test, sectionOutputLines).FailureDetail.Stack

	want := "goroutines: 1 in 1 stack\n  1× running\n      example.com/acme/widget.TestHung  widget/hung_test.go:12\n"
	if got != want || test.FailureDetail.Stack != dump {
		t.Fatalf("terminal stack = %q, want %q, report stack = %q, want %q", got, want, test.FailureDetail.Stack, dump)
	}
}
