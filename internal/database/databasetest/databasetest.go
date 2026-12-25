// Package databasetest gives tests databases that already hold Captain's and
// Gavel's schema, so that not every test pays for a migration.
package databasetest

import (
	"context"

	"github.com/flanksource/commons-db/dbtest"

	"github.com/flanksource/gavel/internal/database"
)

// Migrated names a test database cloned from a migrated template. The first test
// to ask for it migrates the template with database.Migrate; the others copy it,
// so they open it without database.WithMigrations. Choose the tenancy mode before
// asking: local and hosted mode have a template each.
//
// Tests of the migrations themselves start from an empty database instead.
func Migrated(name string) dbtest.Options {
	return dbtest.Options{Name: name, Provisioner: provisioner{}}
}

type provisioner struct{}

func (provisioner) Fingerprint(context.Context) (string, error) { return database.SchemaFingerprint() }

func (provisioner) PrepareTemplate(ctx context.Context, dsn string) error {
	return database.Migrate(ctx, dsn)
}

func (provisioner) PrepareInstance(context.Context, string) error { return nil }
