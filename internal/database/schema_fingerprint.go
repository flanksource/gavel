package database

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"runtime/debug"

	"github.com/flanksource/captain/migrations"
	"github.com/flanksource/gavel/tenant"
)

// SchemaFingerprint identifies the database that Migrate makes of an empty one:
// Captain's and Gavel's schema files, the tenancy mode, the delete guards and the
// versions of the modules that apply them. Tests that share a migrated database
// (internal/database/databasetest) key it by this.
func SchemaFingerprint() (string, error) {
	captain, err := migrations.Bundle(migrations.DefaultSchema)
	if err != nil {
		return "", fmt.Errorf("read Captain schema: %w", err)
	}
	gavel := schemaFS
	if tenant.Hosted() {
		gavel = hostedSchemaFS
	}
	hash := sha256.New()
	_, _ = fmt.Fprintf(hash, "hosted=%t guards=%+v\n", tenant.Hosted(), captainDeleteGuards)
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, module := range info.Deps {
			_, _ = fmt.Fprintf(hash, "%s %s %+v\n", module.Path, module.Version, module.Replace)
		}
	}
	for _, files := range []fs.FS{captain.FS, gavel} {
		if err := hashFiles(hash, files); err != nil {
			return "", fmt.Errorf("fingerprint schema: %w", err)
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func hashFiles(hash io.Writer, files fs.FS) error {
	return fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		_, _ = fmt.Fprintf(hash, "%s %d\n%s", path, len(data), data)
		return err
	})
}
