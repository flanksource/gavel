package editorui

import (
	"io/fs"

	"github.com/flanksource/gavel/internal/webassets"
)

func Assets() fs.FS {
	return webassets.Files("editor")
}
