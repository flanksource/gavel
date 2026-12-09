//go:build !gavel_embed_assets

package webassets

import "io/fs"

var embedded fs.FS
