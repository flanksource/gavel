package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
)

// scriptedWorker is a worker that writes events.
type scriptedWorker struct{ events []workerEvent }

func (scriptedWorker) openAnswers() (io.WriteCloser, error) {
	return os.OpenFile(os.DevNull, os.O_WRONLY, 0)
}
func (scriptedWorker) kill() error { return nil }

func (w scriptedWorker) run(_ context.Context, wire workerWire) error {
	encoder := json.NewEncoder(wire.events)
	var errs []error
	for _, event := range w.events {
		event.Version = workerProtocolVersion
		errs = append(errs, encoder.Encode(event))
	}
	return errors.Join(errs...)
}

var _ = Describe("AI steps in a worker", func() {
	It("are counted once by the run that started it, whatever it says how often", func() {
		used := func(input int) []client.AIUsage { return []client.AIUsage{{Model: "a", InputTokens: input}} }
		meter := &aiuse.Meter{}
		ctx := aiuse.With(context.Background(), meter)
		for range 2 {
			_, err := (&Runner{}).runWorker(ctx, nil, scriptedWorker{events: []workerEvent{
				{Kind: "progress"}, {Kind: "progress", AI: used(5)}, {Kind: "progress", AI: used(9)}, {Kind: "result", AI: used(9)}}})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(meter.Usage()).To(Equal(used(18)))
	})
})
