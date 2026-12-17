package sandbox

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStickyProxy(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Sticky proxy") }

var _ = It("delivers lease loss to a late run handler", func(ctx SpecContext) {
	s := &StickySandboxes{}
	id := uuid.New()
	l, err := s.acquire(ctx, id, nil)
	Expect(err).NotTo(HaveOccurred())
	defer l.Release()
	lost := errors.New("renewal failed")
	s.stopRun(id, lost)
	var reason error
	l.OnStop(func(err error) { reason = err })
	Expect(reason).To(MatchError(lost))
})
