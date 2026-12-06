package statecache

import (
	"context"

	captaindb "github.com/flanksource/captain/pkg/database"
)

const SessionPageSize = 100

func SessionSummaries(ctx context.Context, db *captaindb.DB, filter captaindb.SessionListFilter) (captaindb.SessionListPage, error) {
	if !IsReader(ctx) {
		return db.ListSessionSummaries(ctx, filter)
	}
	return ReadOne(ctx, SingleRequest[captaindb.SessionListPage]{
		Domain: Session, Group: "captain-session-list", Key: Identity(filter),
		Load: func(ctx context.Context) (captaindb.SessionListPage, string, error) {
			page, err := db.ListSessionSummaries(ctx, filter)
			return page, Identity(page), err
		},
	})
}
