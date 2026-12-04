package externalissues

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRefs(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "externalissues refs") }

var _ = Describe("ExtractKeys", func() {
	DescribeTable("finds issue keys in commit text",
		func(text string, want []string) {
			Expect(ExtractKeys(text)).To(Equal(want))
		},
		Entry("subject", "OBGLC-101 fix premium rounding", []string{"OBGLC-101"}),
		Entry("body", "fix rounding\n\nRefs: OBRA-7", []string{"OBRA-7"}),
		Entry("multiple, sorted and de-duplicated", "OBRA-7 OBGLC-101 and again OBRA-7, OBGLC-9", []string{"OBGLC-101", "OBGLC-9", "OBRA-7"}),
		Entry("trailer lines", "msg\n\nJira: ABC-12\nFixes: ABC_D2-3", []string{"ABC-12", "ABC_D2-3"}),
		Entry("punctuation and brackets", "[ABC-1](http://x) (ABC-2).", []string{"ABC-1", "ABC-2"}),
		Entry("lowercase is not a key", "abc-12 fixed", []string{}),
		Entry("prefixed by letters is not a key", "fooABC-1", []string{}),
		Entry("prefixed by underscore is not a key", "foo_ABC-1", []string{}),
		Entry("suffixed by a letter is not a key", "ABC-12a", []string{}),
		Entry("suffixed by an underscore, as in a branch-style subject", "Merged PR 26273: OBGLC-176_UAT_Security", []string{"OBGLC-176"}),
		Entry("adjacent keys separated by one character", "ABC-1,ABC-2 ABC-3", []string{"ABC-1", "ABC-2", "ABC-3"}),
		Entry("at the end of the text", "fixes ABC-4", []string{"ABC-4"}),
		Entry("leading zero number is not a key", "ABC-012", []string{}),
		Entry("zero number is not a key", "ABC-0", []string{}),
		Entry("encoding UTF-8", "convert to UTF-8 and UTF-16", []string{}),
		Entry("encoding ISO-8859-1", "decode ISO-8859-1", []string{}),
		Entry("hash SHA-256", "use SHA-256 not SHA-1", []string{}),
		Entry("exclusion does not hide real keys", "UTF-8 for OBGLC-5", []string{"OBGLC-5"}),
		Entry("empty text", "", []string{}),
	)

	DescribeTable("every excluded project is rejected", func(project string) {
		Expect(ExtractKeys(project + "-1")).To(BeEmpty())
		Expect(IsIssueKey(project + "-1")).To(BeFalse())
	}, func() []TableEntry {
		var entries []TableEntry
		for _, p := range NotIssueKeyProjects {
			entries = append(entries, Entry(p, p))
		}
		return entries
	}())
})

var _ = Describe("IsIssueKey", func() {
	DescribeTable("accepts exactly one key",
		func(key string, want bool) { Expect(IsIssueKey(key)).To(Equal(want)) },
		Entry("valid", "OBGLC-101", true),
		Entry("lowercase", "obglc-101", false),
		Entry("embedded in text", "see OBGLC-101", false),
		Entry("two keys", "OBGLC-1 OBGLC-2", false),
		Entry("empty", "", false),
		Entry("excluded project", "UTF-8", false),
	)
})

var _ = Describe("PortedFrom", func() {
	const (
		sha1  = "0123456789abcdef0123456789abcdef01234567"
		sha2  = "89abcde"
		sha3  = "fedcba9876543210fedcba9876543210fedcba98"
		extra = "\n\nSome body text about deadbeef not in a trailer"
	)
	DescribeTable("extracts shas from trailers",
		func(message string, want []string) {
			Expect(PortedFrom(message)).To(Equal(want))
		},
		Entry("both trailers in order",
			"subject\n\nCherry-picked-from: "+sha1+"\nOriginally-committed-as: "+sha2+extra,
			[]string{sha1, sha2}),
		Entry("repo@sha form", "s\n\nOriginally-committed-as: envs/main@"+sha2, []string{sha2}),
		Entry("url form", "s\n\nCherry-picked-from: https://dev.azure.com/org/_git/repo/commit/"+sha3, []string{sha3}),
		Entry("de-duplicated across trailers", "s\n\nCherry-picked-from: "+sha2+"\nOriginally-committed-as: repo@"+sha2, []string{sha2}),
		Entry("case-insensitive trailer name, lower-cased sha", "s\n\ncherry-picked-from: 89ABCDE", []string{sha2}),
		Entry("no trailers", "subject only"+extra, []string{}),
		Entry("too-short token ignored", "s\n\nCherry-picked-from: abc123", []string{}),
	)
})
