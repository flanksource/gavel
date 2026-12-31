package aiuse

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAIUse(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "AI use Suite")
}
