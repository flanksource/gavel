package fixtures

import (
	"context"
	"fmt"
)

// Page export relay across the worker protocol: a `kind: facet` runtime-mode
// step in an isolated worker exports through workerPageExporter, which emits a
// `page_export` event to the parent and blocks on the document the parent
// writes back to the worker's answer descriptor. The parent's promptRelay
// renders it with the run's PageExporter; a worker that gives up on an export
// (its step timed out) emits `page_export_cancel`, which ends the parent's.

const (
	workerEventPageExport       = "page_export"
	workerEventPageExportCancel = "page_export_cancel"
)

// workerPageExporter is the PageExporter a worker's steps export through.
type workerPageExporter struct{ relay *workerPrompter }

func (w *workerPrompter) pageExporter() PageExporter { return workerPageExporter{relay: w} }

func (e workerPageExporter) ExportPage(ctx context.Context, req PageExportRequest) ([]byte, error) {
	answer, err := e.relay.call(ctx,
		func(id string) workerEvent {
			return workerEvent{Version: workerProtocolVersion, Kind: workerEventPageExport, PageExportID: id, PageExport: &req}
		},
		func(id string) workerEvent {
			return workerEvent{Version: workerProtocolVersion, Kind: workerEventPageExportCancel, PageExportID: id}
		})
	if err != nil {
		return nil, err
	}
	return answer.PageExport, nil
}

// export renders the event's page with the run's PageExporter and writes the
// document back.
func (r *promptRelay) export(event workerEvent) error {
	if r.host.PageExporter == nil {
		return fmt.Errorf("fixture worker asked page export %s, but the run has no page exporter", event.PageExportID)
	}
	if event.PageExport == nil || event.PageExportID == "" {
		return fmt.Errorf("fixture worker sent a page export event without a request or id")
	}
	req := *event.PageExport
	r.serve(event.PageExportID, func(ctx context.Context) workerAnswer {
		reply := workerAnswer{Version: workerProtocolVersion, PageExportID: event.PageExportID}
		if document, err := r.host.PageExporter.ExportPage(ctx, req); err != nil {
			reply.Error = err.Error()
		} else {
			reply.PageExport = document
		}
		return reply
	})
	return nil
}
