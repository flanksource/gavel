// Package modelkeys stores each organization's model API keys, named, several per provider with one
// in use by its runs, encrypted by commons-db's secret keeper, and describes how a sandbox job's
// requests carry them: the host, header and env of each kind.
package modelkeys

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/secret"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// maxKeyBytes bounds a key; real ones are a few hundred bytes at most.
const maxKeyBytes = 4096

// maxNameLength bounds a key's name, in characters.
const maxNameLength = 100

// OpenRouterSelector prefixes the vendor/model in a hosted step's configuration.
const OpenRouterSelector = "openrouter/"

// OpenRouterModelPrefix keeps Captain on the Claude transport across resolution and the
// remote job's JSON round trip. Without it Captain infers the vendor from the model slug.
const OpenRouterModelPrefix = "claude-" + OpenRouterSelector

var (
	// ErrInvalidKey rejects a name, kind or key the store can't keep or the egress gateway couldn't inject.
	ErrInvalidKey = errors.New("invalid model key")
	// ErrNotFound means the org has no such key.
	ErrNotFound = errors.New("model key not found")
	// ErrInUse refuses deleting the key runs use while the provider has others, without naming the one they use instead.
	ErrInUse = errors.New("model key in use")
)

// Kind is a kind of model key: which provider it is for, and how a request carries it. The
// egress gateway puts Prefix and the key into Header on requests to Host; the job's client reads
// a placeholder from Env, so it sends the header.
type Kind struct {
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Label    string `json:"label"`
	Host     string `json:"host"`
	Header   string `json:"header"`
	Prefix   string `json:"prefix,omitempty"`
	Env      string `json:"env"`
	// KeyPrefix is how every key of this kind starts.
	KeyPrefix string `json:"keyPrefix"`
	// Check is whether gavel can ask the provider if a key of this kind works.
	Check bool `json:"check"`
}

// Kinds are the keys an org can add. An org has any number of keys of each, one per provider in use.
var Kinds = []Kind{
	{Name: "anthropic-api-key", Provider: "anthropic", Label: "Anthropic API key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-api", Check: true},
	// A personal key acts as its Console user. Gavel sends no anthropic-workspace-id header, so
	// only one scoped to a single workspace works.
	{Name: "anthropic-personal-key", Provider: "anthropic", Label: "Anthropic personal key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-usr", Check: true},
	// A service account key acts as a Console service account, for shared runs that shouldn't
	// depend on one person; like a personal key, only one scoped to a single workspace works.
	{Name: "anthropic-service-account-key", Provider: "anthropic", Label: "Anthropic service account key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-svc", Check: true},
	{Name: "claude-code-oauth-token", Provider: "anthropic", Label: "Claude Code OAuth token",
		Host: "api.anthropic.com", Header: "Authorization", Prefix: "Bearer ", Env: "CLAUDE_CODE_OAUTH_TOKEN", KeyPrefix: "sk-ant-oat"},
	{Name: "openrouter-api-key", Provider: "openrouter", Label: "OpenRouter API key",
		Host: "openrouter.ai", Header: "Authorization", Prefix: "Bearer ", Env: "ANTHROPIC_AUTH_TOKEN", KeyPrefix: "sk-or-v1-", Check: true},
}

// KindNamed returns the kind called name.
func KindNamed(name string) (Kind, bool) {
	for _, kind := range Kinds {
		if kind.Name == name {
			return kind, true
		}
	}
	return Kind{}, false
}

// Summary describes a stored key without its value.
type Summary struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Provider string    `json:"provider"`
	Kind     string    `json:"kind"`
	Hint     string    `json:"hint"`
	// InUse is whether the organization's runs use the key, the one of its provider they do.
	InUse     bool       `json:"inUse"`
	UpdatedAt time.Time  `json:"updatedAt"`
	UpdatedBy *uuid.UUID `json:"updatedBy"`
	// UpdatedByName is the name, or else the email, of the user who last set it.
	UpdatedByName string `json:"updatedByName,omitempty"`
	// RunsThisMonth is how many runs started with the key since the first of the month, UTC, and
	// LastUsedAt when the last one did.
	RunsThisMonth int        `json:"runsThisMonth"`
	LastUsedAt    *time.Time `json:"lastUsedAt,omitempty"`
}

// NewKey is a key to add: its name, kind and value, and whether runs use it from now on. A
// provider's first key is the one runs use whatever InUse says.
type NewKey struct {
	Name  string
	Kind  string
	Value string
	InUse bool
}

// KeyEdit renames a key and, given a Value, replaces it with Value, a key of Kind.
type KeyEdit struct {
	Name  string
	Kind  string
	Value string
}

// KeeperConnection is the secret keeper model keys are encrypted with: a local key
// derived from GAVEL_SECRET_KEY, so it can't be mistaken for another value derived from it.
func KeeperConnection(gavelSecret []byte) string {
	mac := hmac.New(sha256.New, gavelSecret)
	mac.Write([]byte("gavel-model-keys"))
	return "local_kms://" + base64.URLEncoding.EncodeToString(mac.Sum(nil))
}

// Store reads and writes org_model_keys, encrypting with commons-db's secret keeper, which
// secret.KMSConnection configures.
type Store struct {
	DB *gorm.DB
}

// summaryColumns are the columns a Summary scans, from org_model_keys k joined to its user u and
// its runs' use runs.
const summaryColumns = `k.id, k.name, k.provider, k.kind, k.hint, k.in_use, k.updated_at, k.updated_by,
	COALESCE(NULLIF(u.name, ''), u.email, '') AS updated_by_name, runs.runs_this_month, runs.last_used_at`

// summaryFrom is the FROM clause of summaryColumns.
const summaryFrom = `org_model_keys k LEFT JOIN users u ON u.id = k.updated_by
	CROSS JOIN LATERAL (
		SELECT count(*) FILTER (WHERE created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC') AS runs_this_month,
			max(created_at) AS last_used_at
		FROM sandbox_run_model_keys WHERE key_id = k.id
	) runs`

// Add validates key and stores it encrypted as one of org's keys, returning it. Runs use it once
// it asks to be used or is its provider's first key.
func (s Store) Add(ctx context.Context, org uuid.UUID, user *uuid.UUID, key NewKey) (Summary, error) {
	name, err := validName(key.Name)
	if err != nil {
		return Summary{}, err
	}
	k, value, ciphertext, err := encrypt(ctx, org, key.Kind, key.Value)
	if err != nil {
		return Summary{}, err
	}
	var added struct{ ID uuid.UUID }
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.nameFree(tx, org, name, uuid.Nil); err != nil {
			return err
		}
		var inUse int64
		if err := tx.Raw(`SELECT count(*) FROM org_model_keys WHERE org_id = ? AND provider = ? AND in_use`, org, k.Provider).
			Scan(&inUse).Error; err != nil {
			return fmt.Errorf("read organization %s's %s key in use: %w", org, k.Provider, err)
		}
		use := key.InUse || inUse == 0
		if use {
			if err := tx.Exec(`UPDATE org_model_keys SET in_use = false WHERE org_id = ? AND provider = ? AND in_use`, org, k.Provider).Error; err != nil {
				return fmt.Errorf("set organization %s's %s keys aside: %w", org, k.Provider, err)
			}
		}
		if err := tx.Raw(`
			INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint, name, in_use, updated_by, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, now()) RETURNING id`,
			org, k.Provider, k.Name, ciphertext, value[len(value)-4:], name, use, user).Scan(&added).Error; err != nil {
			return fmt.Errorf("save organization %s's %s key %q: %w", org, k.Provider, name, err)
		}
		return nil
	})
	if err != nil {
		return Summary{}, err
	}
	return s.get(ctx, org, added.ID)
}

// Edit renames org's key id and, given a value, replaces it, returning it.
func (s Store) Edit(ctx context.Context, org uuid.UUID, user *uuid.UUID, id uuid.UUID, edit KeyEdit) (Summary, error) {
	name, err := validName(edit.Name)
	if err != nil {
		return Summary{}, err
	}
	current, err := s.get(ctx, org, id)
	if err != nil {
		return Summary{}, err
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.nameFree(tx, org, name, id); err != nil {
			return err
		}
		if edit.Value == "" {
			return tx.Exec(`UPDATE org_model_keys SET name = ? WHERE id = ?`, name, id).Error
		}
		k, value, ciphertext, err := encrypt(ctx, org, edit.Kind, edit.Value)
		if err != nil {
			return err
		}
		if k.Provider != current.Provider {
			return fmt.Errorf("%w: %s %s isn't a %s key", ErrInvalidKey, article(k.Label), k.Label, current.Provider)
		}
		if err := tx.Exec(`UPDATE org_model_keys SET name = ?, kind = ?, ciphertext = ?, hint = ?, updated_by = ?, updated_at = now()
			WHERE id = ?`, name, k.Name, ciphertext, value[len(value)-4:], user, id).Error; err != nil {
			return fmt.Errorf("save organization %s's %s key %q: %w", org, k.Provider, name, err)
		}
		return nil
	})
	if err != nil {
		return Summary{}, err
	}
	return s.get(ctx, org, id)
}

// Use makes org's key id the one its runs use, setting its provider's other keys aside.
func (s Store) Use(ctx context.Context, org, id uuid.UUID) error {
	key, err := s.get(ctx, org, id)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return use(tx, org, key)
	})
}

// use sets org's other keys of key's provider aside and key in use, in two statements, since the
// one-in-use index is checked row by row.
func use(tx *gorm.DB, org uuid.UUID, key Summary) error {
	if err := tx.Exec(`UPDATE org_model_keys SET in_use = false WHERE org_id = ? AND provider = ? AND in_use AND id <> ?`,
		org, key.Provider, key.ID).Error; err != nil {
		return fmt.Errorf("set organization %s's %s keys aside: %w", org, key.Provider, err)
	}
	if err := tx.Exec(`UPDATE org_model_keys SET in_use = true WHERE id = ?`, key.ID).Error; err != nil {
		return fmt.Errorf("use organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
	}
	return nil
}

// nameFree refuses name when another of org's keys than id has it.
func (s Store) nameFree(tx *gorm.DB, org uuid.UUID, name string, id uuid.UUID) error {
	var taken int64
	if err := tx.Raw(`SELECT count(*) FROM org_model_keys WHERE org_id = ? AND name = ? AND id <> ?`, org, name, id).Scan(&taken).Error; err != nil {
		return fmt.Errorf("read organization %s's model key names: %w", org, err)
	}
	if taken > 0 {
		return fmt.Errorf("%w: the organization has a key named %q", ErrInvalidKey, name)
	}
	return nil
}

// validName trims name and refuses an empty or overlong one.
func validName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", fmt.Errorf("%w: the key has no name", ErrInvalidKey)
	case len([]rune(name)) > maxNameLength:
		return "", fmt.Errorf("%w: the name is longer than %d characters", ErrInvalidKey, maxNameLength)
	}
	return name, nil
}

// encrypt validates value, trimmed, as a key of kind and encrypts it for org's provider of kind.
func encrypt(ctx context.Context, org uuid.UUID, kind, value string) (Kind, string, []byte, error) {
	k, ok := KindNamed(kind)
	if !ok {
		names := make([]string, len(Kinds))
		for i, known := range Kinds {
			names[i] = known.Name
		}
		return Kind{}, "", nil, fmt.Errorf("%w: unknown kind %q; kinds are %s", ErrInvalidKey, kind, strings.Join(names, ", "))
	}
	value = strings.TrimSpace(value)
	if err := validate(k, value); err != nil {
		return Kind{}, "", nil, err
	}
	ciphertext, err := secret.Encrypt(dbcontext.NewContext(ctx), secret.Sensitive(owner(org, k.Provider)+value))
	if err != nil {
		return Kind{}, "", nil, fmt.Errorf("encrypt organization %s's %s key: %w", org, k.Provider, err)
	}
	return k, value, []byte(ciphertext), nil
}

// validate refuses a value the gateway couldn't put into a header, or one that isn't of kind.
func validate(kind Kind, value string) error {
	switch {
	case value == "":
		return fmt.Errorf("%w: the key is empty", ErrInvalidKey)
	case len(value) > maxKeyBytes:
		return fmt.Errorf("%w: the key is longer than %d bytes", ErrInvalidKey, maxKeyBytes)
	case strings.IndexFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0:
		return fmt.Errorf("%w: the key contains whitespace or a control character", ErrInvalidKey)
	case !strings.HasPrefix(value, kind.KeyPrefix):
		return fmt.Errorf("%w: %s %s starts with %q", ErrInvalidKey, article(kind.Label), kind.Label, kind.KeyPrefix)
	}
	return nil
}

func article(label string) string {
	if strings.ContainsRune("AEIOU", rune(label[0])) {
		return "an"
	}
	return "a"
}

// Delete removes org's key id. Deleting the key runs use while its provider has others needs
// takeOver, another of them, which runs use from then on.
func (s Store) Delete(ctx context.Context, org, id uuid.UUID, takeOver *uuid.UUID) error {
	key, err := s.get(ctx, org, id)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if key.InUse {
			var others int64
			if err := tx.Raw(`SELECT count(*) FROM org_model_keys WHERE org_id = ? AND provider = ? AND id <> ?`, org, key.Provider, id).
				Scan(&others).Error; err != nil {
				return fmt.Errorf("read organization %s's %s keys: %w", org, key.Provider, err)
			}
			switch {
			case others > 0 && takeOver == nil:
				return fmt.Errorf("%w: runs use %q; name the key they use instead", ErrInUse, key.Name)
			case takeOver != nil && *takeOver == id:
				return fmt.Errorf("%w: the key runs use instead can't be the key deleted", ErrInvalidKey)
			case takeOver != nil:
				next, err := s.get(ctx, org, *takeOver)
				if err != nil {
					return err
				}
				if next.Provider != key.Provider {
					return fmt.Errorf("%w: %q is a %s key, not a %s key", ErrInvalidKey, next.Name, next.Provider, key.Provider)
				}
				if err := tx.Exec(`DELETE FROM org_model_keys WHERE id = ?`, id).Error; err != nil {
					return fmt.Errorf("delete organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
				}
				return use(tx, org, next)
			}
		}
		if err := tx.Exec(`DELETE FROM org_model_keys WHERE id = ?`, id).Error; err != nil {
			return fmt.Errorf("delete organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
		}
		return nil
	})
}

// List returns org's keys without their values: by provider, the key in use first, then the
// spares by name.
func (s Store) List(ctx context.Context, org uuid.UUID) ([]Summary, error) {
	keys := []Summary{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+summaryColumns+` FROM `+summaryFrom+`
		WHERE k.org_id = ? ORDER BY k.provider, k.in_use DESC, k.name`, org).Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read organization %s's model keys: %w", org, err)
	}
	return keys, nil
}

// InUse returns the keys org's runs use, one per provider that has any.
func (s Store) InUse(ctx context.Context, org uuid.UUID) ([]Summary, error) {
	keys := []Summary{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+summaryColumns+` FROM `+summaryFrom+`
		WHERE k.org_id = ? AND k.in_use ORDER BY k.provider`, org).Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read the model keys organization %s's runs use: %w", org, err)
	}
	return keys, nil
}

// get returns org's key id.
func (s Store) get(ctx context.Context, org, id uuid.UUID) (Summary, error) {
	var keys []Summary
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+summaryColumns+` FROM `+summaryFrom+` WHERE k.org_id = ? AND k.id = ?`, org, id).
		Scan(&keys).Error; err != nil {
		return Summary{}, fmt.Errorf("read organization %s's model key %s: %w", org, id, err)
	}
	if len(keys) == 0 {
		return Summary{}, fmt.Errorf("%w: organization %s has no model key %s", ErrNotFound, org, id)
	}
	return keys[0], nil
}

// Value decrypts org's key id.
func (s Store) Value(ctx context.Context, org, id uuid.UUID) (string, error) {
	var rows []struct {
		Provider   string
		Ciphertext []byte
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT provider, ciphertext FROM org_model_keys WHERE org_id = ? AND id = ?`, org, id).
		Scan(&rows).Error; err != nil {
		return "", fmt.Errorf("read organization %s's model key %s: %w", org, id, err)
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("%w: organization %s has no model key %s", ErrNotFound, org, id)
	}
	provider := rows[0].Provider
	decrypted, err := secret.Decrypt(dbcontext.NewContext(ctx), secret.Ciphertext(rows[0].Ciphertext))
	if err != nil {
		return "", fmt.Errorf("can't decrypt organization %s's %s key %s; GAVEL_SECRET_KEY changed since it was set, so an organization admin must set it again: %w", org, provider, id, err)
	}
	value, ok := strings.CutPrefix(decrypted.PlainText(), owner(org, provider))
	decrypted.Clear()
	if !ok {
		return "", fmt.Errorf("organization %s's %s key %s was encrypted for another organization or provider; an organization admin must set it again", org, provider, id)
	}
	return value, nil
}

// ValueInUse decrypts the key of provider org's runs use.
func (s Store) ValueInUse(ctx context.Context, org uuid.UUID, provider string) (string, error) {
	var rows []struct{ ID uuid.UUID }
	if err := s.DB.WithContext(ctx).Raw(`SELECT id FROM org_model_keys WHERE org_id = ? AND provider = ? AND in_use`, org, provider).
		Scan(&rows).Error; err != nil {
		return "", fmt.Errorf("read organization %s's %s key in use: %w", org, provider, err)
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("%w: organization %s has no %s key", ErrNotFound, org, provider)
	}
	return s.Value(ctx, org, rows[0].ID)
}

// Pin records keys as the ones run started with, one per provider, at the time run was recorded.
func (s Store) Pin(ctx context.Context, run uuid.UUID, keys []Summary) error {
	for _, key := range keys {
		if err := s.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_model_keys (run_id, provider, key_id, created_at)
			SELECT id, ?, ?, created_at FROM sandbox_runs WHERE id = ?`, key.Provider, key.ID, run).Error; err != nil {
			return fmt.Errorf("record run %s's %s key %q: %w", run, key.Provider, key.Name, err)
		}
	}
	return nil
}

// RunValue decrypts the key of provider org's run started with or, without one or once it was
// deleted, the one org's runs use.
func (s Store) RunValue(ctx context.Context, org, run uuid.UUID, provider string) (string, error) {
	var rows []struct{ KeyID *uuid.UUID }
	if err := s.DB.WithContext(ctx).Raw(`SELECT key_id FROM sandbox_run_model_keys WHERE run_id = ? AND provider = ?`, run, provider).
		Scan(&rows).Error; err != nil {
		return "", fmt.Errorf("read run %s's %s key: %w", run, provider, err)
	}
	if len(rows) == 1 && rows[0].KeyID != nil {
		return s.Value(ctx, org, *rows[0].KeyID)
	}
	return s.ValueInUse(ctx, org, provider)
}

// owner is encrypted in front of a key and checked on decrypting, so a ciphertext copied into
// another org's row or another provider's isn't used there.
func owner(org uuid.UUID, provider string) string {
	return org.String() + "/" + provider + "\x00"
}
