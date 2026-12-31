package fixtureargs_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFixtureArgs(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Fixture Args Suite")
}
