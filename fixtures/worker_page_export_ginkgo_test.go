package fixtures

import (
	"context"
	"errors"
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type pageExportFunc func(ctx context.Context, req PageExportRequest) ([]byte, error)

func (f pageExportFunc) ExportPage(ctx context.Context, req PageExportRequest) ([]byte, error) {
	return f(ctx, req)
}

var _ = Describe("fixture worker page export relay", func() {
	var (
		exporter PageExporter
		request  = PageExportRequest{Runtime: "facet@1.2.0", Dir: "/fixtures/report", Entry: "Report.tsx",
			Files: map[string]string{"Report.tsx": "export default () => null"}, Data: map[string]any{"title": "Q3"}, Format: "pdf"}
	)

	start := func(host relayHost) {
		ctx, cancel := context.WithCancel(context.Background())
		answers, parent := io.Pipe()
		relay := newPromptRelay(ctx, parent, host)
		prompter, err := startWorkerPrompter(ctx, relay.handle, answers)
		Expect(err).NotTo(HaveOccurred())
		exporter = prompter.pageExporter()
		DeferCleanup(func() {
			cancel()
			Expect(relay.close()).To(Succeed())
			Expect(parent.Close()).To(Succeed())
		})
	}

	It("renders the worker's request with the parent's exporter and returns its document", func() {
		var got PageExportRequest
		start(relayHost{PageExporter: pageExportFunc(func(_ context.Context, req PageExportRequest) ([]byte, error) {
			got = req
			return []byte("%PDF-1.7 report"), nil
		})})

		document, err := exporter.ExportPage(context.Background(), request)

		Expect(err).NotTo(HaveOccurred())
		Expect(document).To(Equal([]byte("%PDF-1.7 report")))
		Expect(got).To(Equal(request))
	})

	It("returns the parent exporter's error to the worker", func() {
		start(relayHost{PageExporter: pageExportFunc(func(context.Context, PageExportRequest) ([]byte, error) {
			return nil, errors.New("runtime facet@1.2.0 is not installed")
		})})

		_, err := exporter.ExportPage(context.Background(), request)

		Expect(err).To(MatchError("runtime facet@1.2.0 is not installed"))
	})

	It("ends the parent's export when the worker gives up on it", func() {
		started, ended := make(chan struct{}), make(chan error, 1)
		start(relayHost{PageExporter: pageExportFunc(func(ctx context.Context, _ PageExportRequest) ([]byte, error) {
			close(started)
			<-ctx.Done()
			ended <- ctx.Err()
			return nil, ctx.Err()
		})})
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			<-started
			cancel()
		}()

		_, err := exporter.ExportPage(ctx, request)

		Expect(err).To(MatchError(context.Canceled))
		Eventually(ended).Should(Receive(MatchError(context.Canceled)))
	})
})
