package entity

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPREntity(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "pr entity")
}
