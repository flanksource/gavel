package fixtures

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("exec kind inference", func() {
	DescribeTable("infers exec or eval only when kind is absent and exec or eval is present",
		func(body, wantKind, wantError string) {
			spec, err := splitStep(json.RawMessage(body))
			if wantError != "" {
				Expect(err).To(MatchError(ContainSubstring(wantError)))
				return
			}
			Expect(err).NotTo(HaveOccurred())
			Expect(spec.Kind).To(Equal(wantKind))
		},
		Entry("executable", `{"exec":"printf","args":["ready"]}`, "exec", ""),
		Entry("explicit kind", `{"kind":"probe","exec":"printf"}`, "probe", ""),
		Entry("empty explicit kind", `{"kind":"","exec":"printf"}`, "", "kind is required"),
		Entry("script alone", `{"script":"echo ready"}`, "", "kind is required"),
		Entry("no executable", `{"name":"missing"}`, "", "kind is required"),
		Entry("eval expression", `{"id":"references","eval":"[1, 2].all(x, x > 0)","cel":"value"}`, "eval", ""),
		Entry("eval with explicit kind", `{"kind":"eval","value":{"a":1}}`, "eval", ""),
		Entry("eval and exec", `{"eval":"1","exec":"printf"}`, "", "cannot infer kind from both eval and exec"),
		Entry("value alone", `{"value":{"a":1}}`, "", "kind is required"),
	)
})
