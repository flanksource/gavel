package connectionuse

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/flanksource/commons-db/connection/plugin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

func TestConnectionUse(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Connection use")
}

var _ = Describe("a use of a connection", func() {
	DescribeTable("reads the same from YAML and JSON", func(document string, want Use) {
		var fromYAML, fromJSON Use
		Expect(yaml.Unmarshal([]byte(document), &fromYAML)).To(Succeed())
		Expect(fromYAML).To(Equal(want))
		encoded, err := json.Marshal(fromYAML)
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(encoded, &fromJSON)).To(Succeed())
		Expect(fromJSON).To(Equal(want))
	},
		Entry("a name alone", `search`, Use{Connection: "search"}),
		Entry("a mode and variables", `{connection: hub, mode: proxied, env: {HUB_TOKEN: password}}`,
			Use{Connection: "hub", Mode: plugin.ModeProxied, Env: map[string]string{"HUB_TOKEN": "password"}}),
		Entry("a temporary credential", `{connection: k8s, access: temporary, ttl: 30m, scope: {namespace: uat}}`,
			Use{Connection: "k8s", Access: Access{Access: AccessTemporary, TTL: "30m", Scope: map[string]any{"namespace": "uat"}}}),
	)

	DescribeTable("refuses", func(document, why string) {
		var use Use
		Expect(yaml.Unmarshal([]byte(document), &use)).To(MatchError(ContainSubstring(why)))
	},
		Entry("no connection", `{mode: direct}`, "a connection is a name"),
		Entry("an unknown field", `{connection: hub, token: x}`, `"token"`),
		Entry("an unknown mode", `{connection: hub, mode: hidden}`, "mode must be"),
		Entry("an unknown access", `{connection: hub, access: forever}`, "access must be"),
		Entry("a scope on the stored credential", `{connection: hub, scope: {namespace: uat}}`, "access: temporary"),
		Entry("a ttl that is not a duration", `{connection: hub, access: temporary, ttl: soon}`, `ttl "soon"`),
		Entry("a ttl of nothing", `{connection: hub, access: temporary, ttl: 0s}`, `ttl "0s"`),
	)

	It("needs a ttl only for a temporary credential of a user without a timeout", func() {
		temporary := Use{Connection: "k8s", Access: Access{Access: AccessTemporary}}
		Expect(RequireTTL([]Use{{Connection: "hub"}, temporary}, "a hook")).To(MatchError(ContainSubstring("how long a hook runs")))
		temporary.TTL = "30m"
		Expect(RequireTTL([]Use{{Connection: "hub"}, temporary}, "a hook")).To(Succeed())
		Expect(temporary.Lifetime()).To(Equal(30 * time.Minute))
	})
})
