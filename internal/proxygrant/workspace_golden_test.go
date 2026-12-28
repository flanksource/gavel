package proxygrant

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// testdata/workspace_grants.json is the cross-repo contract with gavel-proxy, whose auth/testdata
// holds the same file: the JWT header and claims gavel signs, which gavel-proxy's test signs with a
// key of its own and reads back through its verifier. It holds no keys or tokens. Change both copies
// together.
type goldenGrants struct {
	Issuer   string          `json:"issuer"`
	Audience string          `json:"audience"`
	Header   json.RawMessage `json:"header"`
	Grants   []struct {
		Name   string          `json:"name"`
		Claims json.RawMessage `json:"claims"`
	} `json:"grants"`
}

var _ = Describe("Golden workspace grants shared with gavel-proxy", func() {
	It("signs the fixture's header and claims, which gavel-proxy decodes", func() {
		data, err := os.ReadFile(filepath.Join("testdata", "workspace_grants.json"))
		Expect(err).NotTo(HaveOccurred())
		var fixture goldenGrants
		Expect(json.Unmarshal(data, &fixture)).To(Succeed())
		Expect(fixture.Grants).To(HaveLen(4))
		_, private, err := ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())

		for _, golden := range fixture.Grants {
			var want workspaceClaims
			Expect(json.Unmarshal(golden.Claims, &want)).To(Succeed(), golden.Name)
			raw, err := SignWorkspaceGrant(WorkspaceGrantOptions{
				Key: private, Issuer: fixture.Issuer, Audience: fixture.Audience, Now: want.IssuedAt.Time, Grant: want.WorkspaceGrant,
			})
			Expect(err).NotTo(HaveOccurred(), golden.Name)
			Expect(decodeSegment(raw, 0)).To(MatchJSON(fixture.Header), golden.Name)

			var signed map[string]any
			Expect(json.Unmarshal([]byte(decodeSegment(raw, 1)), &signed)).To(Succeed(), golden.Name)
			Expect(uuid.Validate(signed["jti"].(string))).To(Succeed(), golden.Name)
			signed["jti"] = want.ID
			claims, err := json.Marshal(signed)
			Expect(err).NotTo(HaveOccurred())
			Expect(claims).To(MatchJSON(golden.Claims), golden.Name)
		}
	})
})

func decodeSegment(raw string, index int) string {
	parts := strings.Split(raw, ".")
	Expect(parts).To(HaveLen(3))
	segment, err := base64.RawURLEncoding.DecodeString(parts[index])
	Expect(err).NotTo(HaveOccurred())
	return string(segment)
}
