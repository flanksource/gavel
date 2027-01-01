package events

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/commons-db/connection"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
)

type pgnotifyConfig struct {
	// Connection is a Postgres connection: a reference, or one written inline.
	Connection any    `json:"connection"`
	Channel    string `json:"channel"`
}

type pgnotify struct {
	name        string
	channel     string
	reference   any
	connections *dbconn.Connections
}

var channelName = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

func openPGNotify(ctx context.Context, source fixtures.EventSource, host Host) (Source, error) {
	var config pgnotifyConfig
	if err := decodeConfig(source, &config); err != nil {
		return nil, err
	}
	switch {
	case config.Connection == nil || config.Connection == "":
		return nil, errors.New("connection is required")
	case !channelName.MatchString(config.Channel):
		return nil, fmt.Errorf("channel %q must be lower-case letters, digits and _, and not start with a digit", config.Channel)
	}
	connections, err := host.connections(context.WithoutCancel(ctx))
	if err != nil {
		return nil, err
	}
	p := &pgnotify{name: source.ID, channel: config.Channel, reference: config.Connection, connections: connections}
	_, err = p.resolve()
	return p, err
}

func (p *pgnotify) resolve() (*dbconn.Resolved, error) {
	resolved, err := p.connections.Resolve(p.reference)
	if err != nil {
		return nil, err
	}
	if resolved.Connection.Type != models.ConnectionTypePostgres {
		return nil, fmt.Errorf("connection %s is %s, not postgres", resolved.Connection.Name, resolved.Connection.Type)
	}
	return resolved, nil
}

// Subscribe listens on the channel. Postgres keeps no notifications, so those
// sent while nothing listens are lost, and each gap is logged.
func (p *pgnotify) Subscribe(ctx context.Context, _ string, emit Emit) error {
	resolved, err := p.resolve()
	if err != nil {
		return err
	}
	var postgres connection.SQLConnection
	if err := postgres.FromModel(*resolved.Connection); err != nil {
		return err
	}
	pool, err := postgres.Client(resolved.Context)
	if err != nil {
		return fmt.Errorf("open the connection: %w", err)
	}
	defer func() { _ = pool.Close() }()
	listener, err := database.Listen(ctx, pool, p.channel)
	if err != nil {
		return err
	}
	return listener.Run(ctx, func(payload string) error {
		return emit(ctx, Message{Params: map[string]string{"channel": p.channel}, Content: payload})
	}, func() error {
		logger.Warnf("event source %s: reconnected to %s: notifications sent meanwhile are lost", p.name, p.channel)
		return nil
	})
}
