package linkeddeps_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLinkedDeps(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "LinkedDeps Suite")
}
