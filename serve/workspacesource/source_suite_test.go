package workspacesource

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWorkspaceSource(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Workspace source")
}
