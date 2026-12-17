package proxygrant

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestProxyGrant(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Workspace grants")
}
