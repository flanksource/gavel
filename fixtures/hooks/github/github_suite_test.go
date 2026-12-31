package github

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGithubHook(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "GitHub File Commands Hook Suite")
}
