package listcache

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestListcache(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "listcache")
}
