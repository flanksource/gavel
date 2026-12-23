package modelkeys

import (
	"context"
	"fmt"
	"strings"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/secret"
	"github.com/google/uuid"
)

// PersonalKinds are the keys a user adds for their own runs, billed to them instead of the
// organization: a plan that belongs to one person, which no organization may share, or their own
// API key. A user has at most one per provider.
var PersonalKinds = []Kind{
	{Name: "claude-code-oauth-token", Provider: "anthropic", ProviderLabel: "Anthropic", Label: "Claude subscription",
		Host: "api.anthropic.com", Header: "Authorization", Prefix: "Bearer ", Env: "CLAUDE_CODE_OAUTH_TOKEN", KeyPrefix: "sk-ant-oat"},
	// Any Console key, as for an organization.
	{Name: "anthropic-api-key", Provider: "anthropic", ProviderLabel: "Anthropic", Label: "Anthropic API key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-"},
}

// PersonalKindNamed returns the personal kind called name.
func PersonalKindNamed(name string) (Kind, bool) {
	for _, kind := range PersonalKinds {
		if kind.Name == name {
			return kind, true
		}
	}
	return Kind{}, false
}

// KindOf returns the kind of key, personal or the organization's.
func KindOf(key Summary) (Kind, bool) {
	if key.Personal {
		return PersonalKindNamed(key.Kind)
	}
	return KindNamed(key.Kind)
}

// personalColumns are the columns a personal Summary scans, from user_model_keys k joined to its
// runs' use runs.
const personalColumns = `k.id, k.provider, k.kind, true AS in_use, true AS personal, k.updated_at, k.user_id AS updated_by,
	runs.runs_this_month, runs.last_used_at
	FROM user_model_keys k CROSS JOIN LATERAL (
		SELECT count(*) FILTER (WHERE created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC') AS runs_this_month,
			max(created_at) AS last_used_at
		FROM sandbox_run_model_keys WHERE user_key_id = k.id
	) runs`

// SetPersonal stores value, a key of kind, as user's personal key of its provider, replacing the
// one they had, and returns it.
func (s Store) SetPersonal(ctx context.Context, user uuid.UUID, kind, value string) (Summary, error) {
	k, ok := PersonalKindNamed(kind)
	if !ok {
		return Summary{}, unknownKind(kind, PersonalKinds)
	}
	_, ciphertext, err := seal(ctx, k, personalOwner(user, k.Provider), fmt.Sprintf("user %s's", user), value)
	if err != nil {
		return Summary{}, err
	}
	if err := s.DB.WithContext(ctx).Exec(`
		INSERT INTO user_model_keys (user_id, provider, kind, ciphertext, updated_at) VALUES (?, ?, ?, ?, now())
		ON CONFLICT (user_id, provider) DO UPDATE SET kind = EXCLUDED.kind, ciphertext = EXCLUDED.ciphertext,
			updated_at = EXCLUDED.updated_at`,
		user, k.Provider, k.Name, ciphertext).Error; err != nil {
		return Summary{}, fmt.Errorf("save user %s's %s key: %w", user, k.Provider, err)
	}
	key, err := s.PersonalInUse(ctx, user, k.Provider)
	if err != nil {
		return Summary{}, err
	}
	return *key, nil
}

// ListPersonal returns user's personal keys without their values, by provider.
func (s Store) ListPersonal(ctx context.Context, user uuid.UUID) ([]Summary, error) {
	keys := []Summary{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+personalColumns+` WHERE k.user_id = ? ORDER BY k.provider`, user).
		Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read user %s's personal model keys: %w", user, err)
	}
	return named(keys), nil
}

// PersonalInUse returns user's personal key of provider, or nil without one.
func (s Store) PersonalInUse(ctx context.Context, user uuid.UUID, provider string) (*Summary, error) {
	var keys []Summary
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+personalColumns+` WHERE k.user_id = ? AND k.provider = ?`, user, provider).
		Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read user %s's personal %s key: %w", user, provider, err)
	}
	if len(keys) == 0 {
		return nil, nil
	}
	return &named(keys)[0], nil
}

// DeletePersonal removes user's personal key id. Runs that started with it get no key from then on.
func (s Store) DeletePersonal(ctx context.Context, user, id uuid.UUID) error {
	result := s.DB.WithContext(ctx).Exec(`DELETE FROM user_model_keys WHERE user_id = ? AND id = ?`, user, id)
	if result.Error != nil {
		return fmt.Errorf("delete user %s's personal model key %s: %w", user, id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%w: you have no personal model key %s", ErrNotFound, id)
	}
	return nil
}

// personalRunValue decrypts the personal key id that run started with, only while it belongs to
// the user who started run.
func (s Store) personalRunValue(ctx context.Context, run, id uuid.UUID) (string, error) {
	var rows []struct {
		UserID     uuid.UUID
		Provider   string
		Ciphertext []byte
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT k.user_id, k.provider, k.ciphertext FROM user_model_keys k
		JOIN sandbox_runs r ON r.user_id = k.user_id WHERE k.id = ? AND r.id = ?`, id, run).Scan(&rows).Error; err != nil {
		return "", fmt.Errorf("read run %s's personal model key: %w", run, err)
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("%w: run %s's personal model key isn't its user's", ErrNotFound, run)
	}
	row := rows[0]
	decrypted, err := secret.Decrypt(dbcontext.NewContext(ctx), secret.Ciphertext(row.Ciphertext))
	if err != nil {
		return "", fmt.Errorf("can't decrypt user %s's personal %s key; GAVEL_SECRET_KEY changed since it was set, so they must set it again: %w", row.UserID, row.Provider, err)
	}
	value, ok := strings.CutPrefix(decrypted.PlainText(), personalOwner(row.UserID, row.Provider))
	decrypted.Clear()
	if !ok {
		return "", fmt.Errorf("user %s's personal %s key was encrypted for someone else; they must set it again", row.UserID, row.Provider)
	}
	return value, nil
}

// named gives each personal key its kind's label as its name.
func named(keys []Summary) []Summary {
	for i := range keys {
		if k, ok := PersonalKindNamed(keys[i].Kind); ok {
			keys[i].Name = k.Label
		}
	}
	return keys
}

// personalOwner is encrypted in front of a personal key, so a ciphertext copied into another
// user's row, or an organization's, isn't used there.
func personalOwner(user uuid.UUID, provider string) string {
	return "user:" + user.String() + "/" + provider + "\x00"
}
