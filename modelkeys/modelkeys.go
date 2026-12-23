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
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/flanksource/captain/pkg/api"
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

// DisplayName hides the Claude transport prefix from OpenRouter selectors.
func DisplayName(name string) string {
	if slug, ok := strings.CutPrefix(name, OpenRouterModelPrefix); ok {
		return OpenRouterSelector + slug
	}
	return name
}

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
	// ProviderLabel names the provider for people.
	ProviderLabel string `json:"providerLabel"`
	Label         string `json:"label"`
	Host          string `json:"host"`
	Header        string `json:"header"`
	Prefix        string `json:"prefix,omitempty"`
	Env           string `json:"env"`
	// KeyPrefix is how every key of this kind starts.
	KeyPrefix string `json:"keyPrefix"`
}

// Kinds are the keys an org can add. An org has any number of keys of each, one per provider in use.
var Kinds = []Kind{
	// Any Console key: a legacy workspace key, a personal key or a service account key, which
	// Anthropic all take in x-api-key. Gavel sends no anthropic-workspace-id header, so scope it
	// to one workspace.
	{Name: "anthropic-api-key", Provider: "anthropic", ProviderLabel: "Anthropic", Label: "Anthropic API key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-"},
	{Name: "openai-api-key", Provider: "openai", ProviderLabel: "OpenAI", Label: "OpenAI API key",
		Host: "api.openai.com", Header: "Authorization", Prefix: "Bearer ", Env: "OPENAI_API_KEY", KeyPrefix: "sk-"},
	{Name: "openrouter-api-key", Provider: "openrouter", ProviderLabel: "OpenRouter", Label: "OpenRouter API key",
		Host: "openrouter.ai", Header: "Authorization", Prefix: "Bearer ", Env: "ANTHROPIC_AUTH_TOKEN", KeyPrefix: "sk-or-v1-"},
	// A Google AI Studio key, which Google's Gemini API takes in x-goog-api-key.
	{Name: "google-api-key", Provider: "google", ProviderLabel: "Google", Label: "Gemini API key",
		Host: "generativelanguage.googleapis.com", Header: "x-goog-api-key", Env: "GEMINI_API_KEY", KeyPrefix: "AIza"},
	{Name: "deepseek-api-key", Provider: "deepseek", ProviderLabel: "DeepSeek", Label: "DeepSeek API key",
		Host: "api.deepseek.com", Header: "Authorization", Prefix: "Bearer ", Env: "DEEPSEEK_API_KEY", KeyPrefix: "sk-"},
	// TypeSafe's keys start with nothing gavel knows of, so the check with TypeSafe tells them.
	{Name: "typesafe-api-key", Provider: "jev", ProviderLabel: "TypeSafe (Jev)", Label: "TypeSafe API key",
		Host: "api.typesafe.ai", Header: "Authorization", Prefix: "Bearer ", Env: "TYPESAFE_API_KEY"},
}

// ProviderLabel names provider for people, as its kinds do; one gavel has no kind of is named as is.
func ProviderLabel(provider string) string {
	for _, kind := range Kinds {
		if kind.Provider == provider {
			return kind.ProviderLabel
		}
	}
	return provider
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
	// Personal is whether the key is a user's own, which only the runs they start use.
	Personal bool `json:"personal,omitempty"`
	// ModelSettings are what the key's runs may call; a personal key's enable every model.
	ModelSettings
	// SessionLimits cap each run on an organization's key; zero caps nothing.
	SessionLimits SessionLimits `json:"sessionLimits,omitzero"`
	// Budget caps what the calls on an organization's key spend; zero caps nothing.
	Budget Budget `json:"budget,omitzero"`
	// BudgetUse is how much of Budget is used, as List reads it; nil without a budget.
	BudgetUse *BudgetUse `json:"budgetUse,omitempty" gorm:"-"`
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
	COALESCE(NULLIF(u.name, ''), u.email, '') AS updated_by_name, runs.runs_this_month, runs.last_used_at,
	k.models, k.default_model, k.default_effort, k.budget, k.session_limits`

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
	return s.Key(ctx, org, added.ID)
}

// Edit renames org's key id and, given a value, replaces it, returning it.
func (s Store) Edit(ctx context.Context, org uuid.UUID, user *uuid.UUID, id uuid.UUID, edit KeyEdit) (Summary, error) {
	name, err := validName(edit.Name)
	if err != nil {
		return Summary{}, err
	}
	current, err := s.Key(ctx, org, id)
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
			provider := ProviderLabel(current.Provider)
			return fmt.Errorf("%w: %s %s isn't %s %s key; add it as a key of its own", ErrInvalidKey, article(k.Label), k.Label, article(provider), provider)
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
	return s.Key(ctx, org, id)
}

// Use makes org's key id the one its runs use, setting its provider's other keys aside.
func (s Store) Use(ctx context.Context, org, id uuid.UUID) error {
	key, err := s.Key(ctx, org, id)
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
		return Kind{}, "", nil, unknownKind(kind, Kinds)
	}
	value, ciphertext, err := seal(ctx, k, owner(org, k.Provider), fmt.Sprintf("organization %s's", org), value)
	if err != nil {
		return Kind{}, "", nil, err
	}
	return k, value, ciphertext, nil
}

// unknownKind refuses kind, naming the kinds there are.
func unknownKind(kind string, kinds []Kind) error {
	names := make([]string, len(kinds))
	for i, known := range kinds {
		names[i] = known.Name
	}
	return fmt.Errorf("%w: unknown kind %q; kinds are %s", ErrInvalidKey, kind, strings.Join(names, ", "))
}

// seal validates value, trimmed, as a key of k and encrypts it behind prefix, which decrypting
// checks. whose names the key's owner in an encryption error.
func seal(ctx context.Context, k Kind, prefix, whose, value string) (string, []byte, error) {
	value = strings.TrimSpace(value)
	if err := validate(k, value); err != nil {
		return "", nil, err
	}
	ciphertext, err := secret.Encrypt(dbcontext.NewContext(ctx), secret.Sensitive(prefix+value))
	if err != nil {
		return "", nil, fmt.Errorf("encrypt %s %s key: %w", whose, k.Provider, err)
	}
	return value, []byte(ciphertext), nil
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
	// A subscription token starts with sk-ant- too, but Anthropic refuses it in x-api-key.
	case kind.Name == "anthropic-api-key" && strings.HasPrefix(value, "sk-ant-oat"):
		return fmt.Errorf("%w: a Claude subscription token isn't an Anthropic API key", ErrInvalidKey)
	}
	// A shorter prefix, such as OpenAI's sk-, also starts every key of a kind with a longer one,
	// a user's own included; the longest names what the key is. A prefix more than one provider's
	// keys start with, as sk- starts OpenAI's and DeepSeek's, names none.
	kinds := slices.Concat(Kinds, PersonalKinds)
	var match *Kind
	for _, other := range kinds {
		shared := slices.ContainsFunc(kinds, func(k Kind) bool { return k.KeyPrefix == other.KeyPrefix && k.Provider != other.Provider })
		if len(other.KeyPrefix) > len(kind.KeyPrefix) && strings.HasPrefix(value, other.KeyPrefix) && !shared &&
			(match == nil || len(other.KeyPrefix) > len(match.KeyPrefix)) {
			match = &other
		}
	}
	if match != nil {
		return fmt.Errorf("%w: it is %s %s, not %s %s", ErrInvalidKey, article(match.Label), match.Label, article(kind.Label), kind.Label)
	}
	return nil
}

func article(label string) string {
	if strings.ContainsRune("AEIOU", rune(label[0])) {
		return "an"
	}
	return "a"
}

// Delete removes org's key id. Deleting the key runs use, or one a preset names, while its provider
// has others needs takeOver, another of them, which runs and those presets use from then on. The
// presets naming the provider's only key name none of it once it is gone.
func (s Store) Delete(ctx context.Context, org, id uuid.UUID, takeOver *uuid.UUID) error {
	key, err := s.Key(ctx, org, id)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var others, presets int64
		if err := tx.Raw(`SELECT count(*) FROM org_model_keys WHERE org_id = ? AND provider = ? AND id <> ?`, org, key.Provider, id).
			Scan(&others).Error; err != nil {
			return fmt.Errorf("read organization %s's %s keys: %w", org, key.Provider, err)
		}
		if err := tx.Raw(`SELECT count(*) FROM org_preset_keys WHERE key_id = ?`, id).Scan(&presets).Error; err != nil {
			return fmt.Errorf("read the presets naming organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
		}
		switch {
		case others > 0 && takeOver == nil && key.InUse:
			return fmt.Errorf("%w: runs use %q; name the key they use instead", ErrInUse, key.Name)
		case others > 0 && takeOver == nil && presets == 1:
			return fmt.Errorf("%w: 1 preset names %q; name the key it uses instead", ErrInUse, key.Name)
		case others > 0 && takeOver == nil && presets > 1:
			return fmt.Errorf("%w: %d presets name %q; name the key they use instead", ErrInUse, presets, key.Name)
		case takeOver != nil && *takeOver == id:
			return fmt.Errorf("%w: the key runs use instead can't be the key deleted", ErrInvalidKey)
		case takeOver != nil:
			next, err := s.Key(ctx, org, *takeOver)
			if err != nil {
				return err
			}
			if next.Provider != key.Provider {
				return fmt.Errorf("%w: %q is a %s key, not a %s key", ErrInvalidKey, next.Name, next.Provider, key.Provider)
			}
			if err := tx.Exec(`UPDATE org_preset_keys SET key_id = ? WHERE key_id = ?`, next.ID, id).Error; err != nil {
				return fmt.Errorf("move the presets naming organization %s's %s key %q to %q: %w", org, key.Provider, key.Name, next.Name, err)
			}
			if err := tx.Exec(`DELETE FROM org_model_keys WHERE id = ?`, id).Error; err != nil {
				return fmt.Errorf("delete organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
			}
			if key.InUse {
				return use(tx, org, next)
			}
			return nil
		}
		if err := tx.Exec(`DELETE FROM org_model_keys WHERE id = ?`, id).Error; err != nil {
			return fmt.Errorf("delete organization %s's %s key %q: %w", org, key.Provider, key.Name, err)
		}
		return nil
	})
}

// List returns org's keys without their values, each with how much of its budget is used: by
// provider, the key in use first, then the spares by name.
func (s Store) List(ctx context.Context, org uuid.UUID) ([]Summary, error) {
	keys := []Summary{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+summaryColumns+` FROM `+summaryFrom+`
		WHERE k.org_id = ? ORDER BY k.provider, k.in_use DESC, k.name`, org).Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read organization %s's model keys: %w", org, err)
	}
	for i := range keys {
		use, err := s.BudgetUse(ctx, keys[i])
		if err != nil {
			return nil, err
		}
		keys[i].BudgetUse = use
	}
	return keys, nil
}

// InUse returns the keys org's runs use, one per provider that has any, the earliest added first.
func (s Store) InUse(ctx context.Context, org uuid.UUID) ([]Summary, error) {
	keys := []Summary{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+summaryColumns+` FROM `+summaryFrom+`
		WHERE k.org_id = ? AND k.in_use ORDER BY k.created_at, k.id`, org).Scan(&keys).Error; err != nil {
		return nil, fmt.Errorf("read the model keys organization %s's runs use: %w", org, err)
	}
	return keys, nil
}

// RunKey prefers a personal key unless a preset explicitly names a token in the dispatcher.
func (s Store) RunKey(ctx context.Context, org uuid.UUID, user *uuid.UUID, provider string) (*Summary, error) {
	if user != nil {
		key, err := s.PersonalInUse(ctx, *user, provider)
		if err != nil || key != nil {
			return key, err
		}
	}
	key, ok, err := s.InUseOf(ctx, org, provider)
	if !ok || err != nil {
		return nil, err
	}
	return &key, nil
}

// InUseOf returns the key org's runs of provider use; ok is false when org has none of provider's.
func (s Store) InUseOf(ctx context.Context, org uuid.UUID, provider string) (key Summary, ok bool, err error) {
	keys, err := s.InUse(ctx, org)
	if err != nil {
		return key, false, err
	}
	i := slices.IndexFunc(keys, func(key Summary) bool { return key.Provider == provider })
	if i < 0 {
		return key, false, nil
	}
	return keys[i], true, nil
}

// StepModel is the model a hosted step that user starts runs on in org in place of the model, of
// provider and in mode, that gavel's own prompt for it names. On user's own key of provider, which
// no organization's default governs, the prompt's model stays; else it is the default model of the
// key provider's runs in org use. When neither has a key of provider, the first other key the run
// could use whose provider runs mode stands in, user's own before org's, the earliest added first:
// its default model, or that provider's default model in mode as captain's catalog knows it.
// OpenRouter's token never stands in for another provider's. Empty keeps the prompt's model. A run
// without a user, nil, has no keys of its own.
func (s Store) StepModel(ctx context.Context, org uuid.UUID, user *uuid.UUID, provider string, mode api.RuntimeMode) (string, error) {
	keys := []Summary{}
	if user != nil {
		personal, err := s.ListPersonal(ctx, *user)
		if err != nil {
			return "", err
		}
		keys = personal
	}
	orgKeys, err := s.InUse(ctx, org)
	if err != nil {
		return "", err
	}
	keys = append(keys, orgKeys...)
	if i := slices.IndexFunc(keys, func(key Summary) bool { return key.Provider == provider }); i >= 0 {
		return keys[i].DefaultModel, nil
	}
	for _, key := range keys {
		other, ok := api.ProviderByName(key.Provider)
		if key.Provider == "openrouter" || !ok {
			continue
		}
		if _, err := other.RequireMode(mode); err != nil {
			continue
		}
		if key.DefaultModel != "" {
			return key.DefaultModel, nil
		}
		if model := api.DefaultModelFor(other, mode); model != "" {
			return model, nil
		}
	}
	return "", nil
}

// Key returns org's key id, without its value.
func (s Store) Key(ctx context.Context, org, id uuid.UUID) (Summary, error) {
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

// Pin records keys as the ones run started with, one per provider, at the time run was recorded:
// an organization's key, or the personal key of the user who started it.
func (s Store) Pin(ctx context.Context, run uuid.UUID, keys []Summary) error {
	for _, key := range keys {
		orgKey, userKey := &key.ID, (*uuid.UUID)(nil)
		if key.Personal {
			orgKey, userKey = nil, &key.ID
		}
		if err := s.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_model_keys (run_id, provider, key_id, user_key_id, personal, created_at)
			SELECT id, ?, ?, ?, ?, created_at FROM sandbox_runs WHERE id = ?`, key.Provider, orgKey, userKey, key.Personal, run).Error; err != nil {
			return fmt.Errorf("record run %s's %s key %q: %w", run, key.Provider, key.Name, err)
		}
	}
	return nil
}

// RunValue decrypts the key of provider org's run started with or, without one or once an
// organization key was deleted, the one org's runs use. A run that started with its user's
// personal key only ever gets that key: once it's deleted, the run gets none rather than being
// billed to the organization.
func (s Store) RunValue(ctx context.Context, org, run uuid.UUID, provider string) (string, error) {
	var rows []struct {
		KeyID     *uuid.UUID
		UserKeyID *uuid.UUID
		Personal  bool
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT key_id, user_key_id, personal FROM sandbox_run_model_keys WHERE run_id = ? AND provider = ?`, run, provider).
		Scan(&rows).Error; err != nil {
		return "", fmt.Errorf("read run %s's %s key: %w", run, provider, err)
	}
	switch {
	case len(rows) == 1 && rows[0].Personal && rows[0].UserKeyID == nil:
		return "", fmt.Errorf("%w: run %s started with its user's personal %s key, which they have since removed", ErrNotFound, run, provider)
	case len(rows) == 1 && rows[0].Personal:
		return s.personalRunValue(ctx, run, *rows[0].UserKeyID)
	case len(rows) == 1 && rows[0].KeyID != nil:
		return s.Value(ctx, org, *rows[0].KeyID)
	}
	return s.ValueInUse(ctx, org, provider)
}

// RunOrgKey is the organization key of provider org's run gets, as RunValue decrypts it: the key
// it started with or, without one or once that was deleted, the one org's runs use. ok is false
// for a run on its user's own key, and when org has no key of provider.
func (s Store) RunOrgKey(ctx context.Context, org, run uuid.UUID, provider string) (key Summary, ok bool, err error) {
	var rows []struct {
		KeyID    *uuid.UUID
		Personal bool
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT key_id, personal FROM sandbox_run_model_keys WHERE run_id = ? AND provider = ?`, run, provider).
		Scan(&rows).Error; err != nil {
		return Summary{}, false, fmt.Errorf("read run %s's %s key: %w", run, provider, err)
	}
	switch {
	case len(rows) == 1 && rows[0].Personal:
		return Summary{}, false, nil
	case len(rows) == 1 && rows[0].KeyID != nil:
		key, err := s.Key(ctx, org, *rows[0].KeyID)
		return key, err == nil, err
	}
	return s.InUseOf(ctx, org, provider)
}

// owner is encrypted in front of a key and checked on decrypting, so a ciphertext copied into
// another org's row or another provider's isn't used there.
func owner(org uuid.UUID, provider string) string {
	return org.String() + "/" + provider + "\x00"
}
