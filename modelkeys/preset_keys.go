// The LLM tokens an organization's runtime presets name: a run under a preset uses the key it
// names for a provider in place of the one the organization's runs use, or the member's own.
package modelkeys

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// presetKey is one row of org_preset_keys.
type presetKey struct {
	PresetID string
	Provider string
	KeyID    uuid.UUID
}

// PresetKeys are the keys, by provider, org's preset names; none when it names none.
func (s Store) PresetKeys(ctx context.Context, org uuid.UUID, preset string) (map[string]uuid.UUID, error) {
	all, err := s.presetKeys(ctx, org, `AND preset_id = ?`, preset)
	if err != nil {
		return nil, err
	}
	keys := all[preset]
	if keys == nil {
		keys = map[string]uuid.UUID{}
	}
	return keys, nil
}

// AllPresetKeys are the keys, by provider, each of org's presets names, by preset.
func (s Store) AllPresetKeys(ctx context.Context, org uuid.UUID) (map[string]map[string]uuid.UUID, error) {
	return s.presetKeys(ctx, org, ``)
}

func (s Store) presetKeys(ctx context.Context, org uuid.UUID, where string, args ...any) (map[string]map[string]uuid.UUID, error) {
	var rows []presetKey
	if err := s.DB.WithContext(ctx).Raw(`SELECT preset_id, provider, key_id FROM org_preset_keys WHERE org_id = ? `+where,
		append([]any{org}, args...)...).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("read the model keys organization %s's presets name: %w", org, err)
	}
	all := map[string]map[string]uuid.UUID{}
	for _, row := range rows {
		if all[row.PresetID] == nil {
			all[row.PresetID] = map[string]uuid.UUID{}
		}
		all[row.PresetID][row.Provider] = row.KeyID
	}
	return all, nil
}

// SetPresetKeys makes keys, by provider, the ones org's preset names, in place of those it named;
// each must be org's key of its provider.
func (s Store) SetPresetKeys(ctx context.Context, org uuid.UUID, preset string, keys map[string]uuid.UUID) error {
	for provider, id := range keys {
		key, err := s.Key(ctx, org, id)
		if err != nil {
			return err
		}
		if key.Provider != provider {
			return fmt.Errorf("%w: %q is %s %s key, not %s %s key", ErrInvalidKey, key.Name,
				article(ProviderLabel(key.Provider)), ProviderLabel(key.Provider), article(ProviderLabel(provider)), ProviderLabel(provider))
		}
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM org_preset_keys WHERE org_id = ? AND preset_id = ?`, org, preset).Error; err != nil {
			return fmt.Errorf("set the model keys organization %s's preset %s names: %w", org, preset, err)
		}
		for provider, id := range keys {
			if err := tx.Exec(`INSERT INTO org_preset_keys (org_id, preset_id, provider, key_id) VALUES (?, ?, ?, ?)`, org, preset, provider, id).Error; err != nil {
				return fmt.Errorf("set the model keys organization %s's preset %s names: %w", org, preset, err)
			}
		}
		return nil
	})
}

// DeletePresetKeys forgets the keys org's preset names, as when the preset is deleted.
func (s Store) DeletePresetKeys(ctx context.Context, org uuid.UUID, preset string) error {
	if err := s.DB.WithContext(ctx).Exec(`DELETE FROM org_preset_keys WHERE org_id = ? AND preset_id = ?`, org, preset).Error; err != nil {
		return fmt.Errorf("forget the model keys organization %s's preset %s names: %w", org, preset, err)
	}
	return nil
}
