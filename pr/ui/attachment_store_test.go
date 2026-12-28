package ui

import (
	"context"
	"net/http"
	"testing"

	"github.com/flanksource/commons-db/artifact"
	artifactschema "github.com/flanksource/commons-db/artifact/schema"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/artifacts"
)

// withAttachmentStore gives req an artifact store over a database of its own holding only the
// artifacts table, for a handler test that uploads attachments but is not about them.
func withAttachmentStore(tb testing.TB, req *http.Request) *http.Request {
	tb.Helper()
	db, cleanup, err := dbtest.Open(dbtest.Options{Name: "gavel_prui_attachment_store"})
	if err != nil {
		tb.Fatalf("open the attachment database: %v", err)
	}
	tb.Cleanup(func() {
		if err := cleanup(); err != nil {
			tb.Errorf("drop the attachment database: %v", err)
		}
	})
	if err := artifactschema.Migrate(context.Background(), db.DSN()); err != nil {
		tb.Fatalf("migrate the attachment database: %v", err)
	}
	store, err := artifacts.Open(artifacts.Options{DB: db.Gorm(), Blobs: blob.Local(tb.TempDir())})
	if err != nil {
		tb.Fatalf("open the attachment store: %v", err)
	}
	return req.WithContext(artifact.WithStore(req.Context(), store))
}
