package fixturerun

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFixtureRun(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "remote/fixturerun")
}
