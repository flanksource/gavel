//go:build gavel_embed_assets

package webassets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

var embedded = fs.FS(embeddedFiles())

func embeddedFiles() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return files
}
