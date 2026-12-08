package ui

import (
	"fmt"
	"net/http"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/formatters"
)

func writeExportResponse(w http.ResponseWriter, _ *http.Request, report *exportReport, format string) {
	manager := formatters.NewFormatManager(formatters.ManagerOptions{NoColor: true})
	output, err := manager.FormatWithOptions(formatters.FormatOptions{Format: format}, report)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to format export: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", clicky.FormatToContentType(format))
	_, _ = w.Write([]byte(output))
}
