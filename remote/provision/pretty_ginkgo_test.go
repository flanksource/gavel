package provision

import (
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// plain is the text rendering with clicky's non-breaking .Space() read as a space.
func plain(text api.Text) string {
	return strings.ReplaceAll(text.String(), " ", " ")
}

var _ = Describe("rendering", func() {
	const url = "ssh://me@builder.lan:2222/acme/app"
	built := remote.RunnerInfo{Version: "v1.2.3", Commit: "bbb2222", Built: "2026-12-01T10:00:00Z", Protocol: 1, OS: "linux", Arch: "amd64"}
	mixed := []StepResult{
		{Step: StepBinary, State: StateChanged, Reason: "the runner's gavel at /home/me/.gavel/bin/gavel differs",
			Commands: []string{"scp gavel me@builder.lan:/home/me/.gavel/bin/gavel.new", "ssh me@builder.lan mv -f gavel.new gavel"}},
		{Step: StepAuthorize, State: StateUnchanged, Reason: "SHA256:abc is already authorized in /home/me/.gavel/authorized_keys",
			Commands: []string{"ssh me@builder.lan gavel ssh authorize --format json -"}},
		{Step: StepHostKey, State: StateSkipped, Reason: "not selected"},
		{Step: StepInstall, State: StateChanged, Reason: "restarted the service", Commands: []string{"ssh me@builder.lan gavel ssh install --restart --format json"}},
		{Step: StepConfig, State: StateUnchanged, Reason: "remote.runners.builder in ~/.gavel.yaml is up to date"},
	}
	const mixedLines = `  ↻ binary     %s: the runner's gavel at /home/me/.gavel/bin/gavel differs
      scp gavel me@builder.lan:/home/me/.gavel/bin/gavel.new
      ssh me@builder.lan mv -f gavel.new gavel
  ✓ authorize  unchanged: SHA256:abc is already authorized in /home/me/.gavel/authorized_keys
  – host-key   skipped: not selected
  ↻ install    %s: restarted the service
      ssh me@builder.lan gavel ssh install --restart --format json
  ✓ config     unchanged: remote.runners.builder in ~/.gavel.yaml is up to date
2 %s, 2 unchanged, 1 skipped`
	lines := func(changed string) string {
		return strings.ReplaceAll(mixedLines, "%s", changed)
	}

	It("marks each step changed, unchanged or skipped, shows commands only for changes, and counts them", func() {
		result := AddResult{Name: "builder", Runner: verify.RemoteRunner{SSH: &verify.SSHRunner{URL: url}}, Info: &built, Steps: mixed,
			Binary: Binary{Source: SourceCheckout, Path: "/src/gavel/.bin/gavel_linux_amd64"}, ExampleRule: ExampleRule("builder")}
		Expect(plain(result.Pretty())).To(Equal(`Added runner builder: ` + url + `
  gavel     v1.2.3 (commit bbb2222, built 2026-12-01T10:00:00Z), protocol 1
  platform  linux/amd64
  binary    checkout /src/gavel/.bin/gavel_linux_amd64
` + lines("changed") + `
Offload to it from a repository's .gavel.yaml:
  remote: {rules: [{runner: builder, frameworks: [go]}]}`))
	})

	It("labels a dry run's changes as would change", func() {
		result := AddResult{Name: "builder", DryRun: true, Steps: mixed}
		Expect(plain(result.Pretty())).To(Equal("Dry run of gavel remote add builder: nothing was changed.\n" + lines("would change")))
	})

	DescribeTable("summarizes an update with the runner's build before and after",
		func(result UpdateResult, want string) {
			result.Name, result.URL, result.After = "builder", url, built
			Expect(plain(result.Pretty())).To(Equal(want))
		},
		Entry("replaced", UpdateResult{
			Before: &remote.RunnerInfo{Version: "v1.2.2", Commit: "aaa1111", Built: "2026-11-01T10:00:00Z", Protocol: 1},
			Binary: Binary{Source: SourceRelease, Tag: "v1.2.3", URL: "https://example.com/v1.2.3/gavel_linux_amd64.tar.gz"},
			Steps:  []StepResult{{Step: StepBinary, State: StateChanged, Reason: "differs"}},
		}, `Updated runner builder: `+url+`
  before    v1.2.2 (commit aaa1111, built 2026-11-01T10:00:00Z), protocol 1
  after     v1.2.3 (commit bbb2222, built 2026-12-01T10:00:00Z), protocol 1
  platform  linux/amd64
  binary    release v1.2.3 https://example.com/v1.2.3/gavel_linux_amd64.tar.gz
  ↻ binary     changed: differs
1 changed, 0 unchanged, 0 skipped`),
		Entry("runner unreachable before", UpdateResult{BeforeError: "connect builder.lan:2222: connection refused",
			Binary: Binary{Source: SourceFlag, Path: "/tmp/gavel"}, Steps: []StepResult{{Step: StepInstall, State: StateChanged, Reason: "started the service"}}}, `Updated runner builder: `+url+`
  before    unknown: connect builder.lan:2222: connection refused
  after     v1.2.3 (commit bbb2222, built 2026-12-01T10:00:00Z), protocol 1
  platform  linux/amd64
  binary    --binary /tmp/gavel
  ↻ install    changed: started the service
1 changed, 0 unchanged, 0 skipped`),
		Entry("already up to date", UpdateResult{Before: &built, Binary: Binary{Source: SourceFlag, Path: "/tmp/gavel"},
			Steps: []StepResult{{Step: StepBinary, State: StateUnchanged, Reason: "matches"}, {Step: StepAuthorize, State: StateSkipped, Reason: "not selected"}}},
			`Runner builder is already up to date: `+url+`
  gavel     v1.2.3 (commit bbb2222, built 2026-12-01T10:00:00Z), protocol 1
  platform  linux/amd64
  binary    --binary /tmp/gavel
  ✓ binary     unchanged: matches
  – authorize  skipped: not selected
0 changed, 1 unchanged, 1 skipped`),
	)

	DescribeTable("renders a build with only the commit and build date the runner reports",
		func(info remote.RunnerInfo, want string) {
			info.Version, info.Protocol = "v1.2.3", 1
			Expect(plain(buildText(info))).To(Equal(want))
		},
		Entry("both", remote.RunnerInfo{Commit: "bbb2222", Built: "2026-12-01T10:00:00Z"}, "v1.2.3 (commit bbb2222, built 2026-12-01T10:00:00Z), protocol 1"),
		Entry("commit only", remote.RunnerInfo{Commit: "bbb2222"}, "v1.2.3 (commit bbb2222), protocol 1"),
		Entry("neither, from an older runner", remote.RunnerInfo{}, "v1.2.3, protocol 1"),
	)

	It("keeps each step's state in JSON", func() {
		out, err := clicky.Format(RemoveResult{Name: "builder", DryRun: true, Steps: mixed[4:]}, clicky.FormatOptions{Format: "json"})
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(MatchJSON(`{"name": "builder", "uninstalled": false, "dryRun": true, "steps": [
			{"step": "config", "title": "", "state": "unchanged", "reason": "remote.runners.builder in ~/.gavel.yaml is up to date"}]}`))
	})

	It("renders status as a table with a marker per runner", func() {
		report := StatusReport{
			{Name: "a", Kind: "ssh", URL: url, Version: "v1.2.3", Commit: "bbb2222", Built: "2026-12-01T10:00:00Z", Protocol: 1, Platform: "linux/amd64", Match: MatchOK},
			{Name: "b", Kind: "ssh", URL: url, Version: "v1.2.2", Match: MatchVersion, Hint: "local v1.2.3: run gavel remote update b"},
			{Name: "c", Kind: "ssh", URL: url, Match: MatchProtocol},
			{Name: "d", Kind: "ssh", URL: url, Match: MatchNotAuthorized, Error: remote.ErrNotAuthorized.Error()},
			{Name: "e", Kind: "ssh", URL: url, Match: MatchUnreachable, Error: "connection refused"},
			{Name: "f", Kind: "docker", State: StateRunning, Ref: "gavel-runner-f", Platform: "linux/arm64", Sync: "rsync"},
			{Name: "g", Kind: "kubernetes", State: StateAbsent},
			{Name: "h", Kind: "https", State: StateConfigured, URL: "https://ci.example/gavel"},
		}
		markers := make([]string, 0, len(report))
		for _, row := range report {
			markers = append(markers, plain(row.Row()["status"].(api.Text)))
		}
		Expect(markers).To(Equal([]string{"✓ match", "⚠️ version mismatch", "✗ protocol mismatch", "🔒 not authorized", "✗ unreachable",
			"✓ running", "absent", "configured"}))
		Expect(plain(report.Pretty())).To(And(
			MatchRegexp(`Status +│Runner│Kind +│Version│Commit +│Built +│Protocol│OS\/Arch +│Sync`),
			MatchRegexp(`│✓ match +│a +│ssh +│v1.2.3 │bbb2222│2026-12-01T10:00:00Z│1 +│linux\/amd64│`),
			MatchRegexp(`│✓ running +│f +│docker +│ +│ +│ +│ +│linux\/arm64│rsync│`),
			HaveSuffix("\na "+url+"\nb "+url+": local v1.2.3: run gavel remote update b\nc "+url+
				"\nd "+url+": "+remote.ErrNotAuthorized.Error()+"\ne "+url+": connection refused\nf gavel-runner-f\nh https://ci.example/gavel"),
		))
	})
})
