package git

import (
	"fmt"
	"strings"
)

type TransferProgress struct {
	Description string
	Done        int
	Total       int
}

// ParseTransferProgress recognizes Git's C-locale object-transfer meter,
// including progress received through the remote sideband.
func ParseTransferProgress(line string) (TransferProgress, bool) {
	description := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "remote:"))
	stage, detail, found := strings.Cut(description, ":")
	if !found {
		return TransferProgress{}, false
	}
	switch stage {
	case "Enumerating objects", "Counting objects", "Compressing objects", "Writing objects", "Receiving objects", "Resolving deltas":
	default:
		return TransferProgress{}, false
	}
	progress := TransferProgress{Description: description}
	var percent, done, total int
	if _, err := fmt.Sscanf(strings.TrimSpace(detail), "%d%% (%d/%d)", &percent, &done, &total); err == nil && done >= 0 && done <= total {
		progress.Done, progress.Total = done, total
	}
	return progress, true
}
