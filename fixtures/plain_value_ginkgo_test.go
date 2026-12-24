package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PlainValue", func() {
	It("keeps whole numbers as int64 and decimals as float64, at any depth", func() {
		type row struct {
			XmlBytes int64   `json:"XmlBytes"`
			Ratio    float64 `json:"Ratio"`
			Ref      *string `json:"Ref"`
		}
		plain, err := PlainValue([]any{row{XmlBytes: 10946006, Ratio: 1.5}, map[string]any{"nested": []any{uint32(7), 2.25}}})
		Expect(err).ToNot(HaveOccurred())
		Expect(plain).To(Equal([]any{
			map[string]any{"XmlBytes": int64(10946006), "Ratio": 1.5, "Ref": nil},
			map[string]any{"nested": []any{int64(7), 2.25}},
		}))
	})

	It("fails on a whole number too large for int64 rather than rounding it", func() {
		_, err := PlainValue(map[string]any{"n": uint64(18446744073709551615)})
		Expect(err).To(MatchError(ContainSubstring("18446744073709551615")))
	})
})
