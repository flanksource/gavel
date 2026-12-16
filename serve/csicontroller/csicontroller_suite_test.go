package csicontroller

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestCSIController(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Workspace CSI controller")
}
