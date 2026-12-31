// Tests the model key store against a migrated database: named keys, several per provider with one
// in use by runs, each run keeping the key it started with, encryption bound to its org and
// provider, validation, and the error a changed GAVEL_SECRET_KEY gives.
package modelkeys_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/api"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/secret"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	apiKey           = "sk-ant-api03-abcdefghijklmnop-WXYZ"
	oauthToken       = "sk-ant-oat01-qrstuvwxyz012345-9876"
	serviceKey       = "sk-ant-svc01-qrstuvwxyz012345-9876"
	openAIAPIKey     = "sk-proj-abcdefghijklmnop-LMNO"
	openRouterAPIKey = "sk-or-v1-abcdefghijklmnop-QRST"
	geminiAPIKey     = "AIzaSyAbcdefghijklmnopqrstuvwxyz012345"
	deepSeekAPIKey   = "sk-abcdefghijklmnopqrstuvwxyz012345"
	typeSafeAPIKey   = "ts-abcdefghijklmnop-UVWX"
)

type fixture struct {
	db    *gorm.DB
	store modelkeys.Store
	acme  uuid.UUID
	other uuid.UUID
	ada   uuid.UUID
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	dsn := commonsdbtest.ForT(t, databasetest.Migrated("gavel_modelkeys")).DSN()
	t.Setenv(database.EnvDSN, dsn)
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	f := fixture{db: db, acme: uuid.New(), other: uuid.New(), ada: uuid.New()}
	for _, org := range []uuid.UUID{f.acme, f.other} {
		require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Org')`, org, org.String()).Error)
	}
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, f.ada).Error)
	useKeeper(t, modelkeys.KeeperConnection([]byte("a secret of at least thirty-two bytes")))
	f.store = modelkeys.Store{DB: db}
	return f
}

// useKeeper points commons-db's secret keeper at connection for the rest of t.
func useKeeper(t *testing.T, connection string) {
	t.Helper()
	previous := secret.KMSConnection
	secret.KMSConnection = connection
	secret.InvalidateKeeper()
	t.Cleanup(func() {
		secret.KMSConnection = previous
		secret.InvalidateKeeper()
	})
}

// add adds a key named name of kind with value to org, failing t if the store refuses it.
func (f fixture) add(t *testing.T, org uuid.UUID, name, kind, value string, inUse bool) modelkeys.Summary {
	t.Helper()
	key, err := f.store.Add(t.Context(), org, &f.ada, modelkeys.NewKey{Name: name, Kind: kind, Value: value, InUse: inUse})
	require.NoError(t, err)
	return key
}

// inUse names org's keys runs use, by provider.
func (f fixture) inUse(t *testing.T, org uuid.UUID) map[string]string {
	t.Helper()
	keys, err := f.store.InUse(t.Context(), org)
	require.NoError(t, err)
	names := map[string]string{}
	for _, key := range keys {
		names[key.Provider] = key.Name
	}
	return names
}

func TestAddedKeyIsReadBackAndListedWithoutItsValue(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.db.Exec(`UPDATE users SET name = 'Ada Lovelace' WHERE id = ?`, f.ada).Error)
	added := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)

	value, err := f.store.Value(t.Context(), f.acme, added.ID)
	require.NoError(t, err)
	assert.Equal(t, apiKey, value)

	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, added.ID, keys[0].ID)
	assert.Equal(t, "Console", keys[0].Name)
	assert.Equal(t, "anthropic", keys[0].Provider)
	assert.Equal(t, "anthropic-api-key", keys[0].Kind)
	assert.Equal(t, "WXYZ", keys[0].Hint)
	assert.True(t, keys[0].InUse, "a provider's first key is the one runs use")
	assert.Equal(t, &f.ada, keys[0].UpdatedBy)
	assert.Equal(t, "Ada Lovelace", keys[0].UpdatedByName)
	assert.False(t, keys[0].UpdatedAt.IsZero())
	listed, err := json.Marshal(keys)
	require.NoError(t, err)
	assert.NotContains(t, string(listed), "abcdefghijklmnop")

	var stored struct{ Ciphertext []byte }
	require.NoError(t, f.db.Raw(`SELECT ciphertext FROM org_model_keys WHERE org_id = ?`, f.acme).Scan(&stored).Error)
	require.NotEmpty(t, stored.Ciphertext)
	assert.NotContains(t, string(stored.Ciphertext), "abcdefghijklmnop")

	others, err := f.store.List(t.Context(), f.other)
	require.NoError(t, err)
	assert.Empty(t, others)
	_, err = f.store.Value(t.Context(), f.other, added.ID)
	assert.ErrorIs(t, err, modelkeys.ErrNotFound)
}

func TestAProviderHasSeveralKeysAndRunsUseOne(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team service", "anthropic-api-key", serviceKey, false)
	console := f.add(t, f.acme, "Console fallback", "anthropic-api-key", apiKey, false)
	assert.Equal(t, map[string]string{"anthropic": "Team service"}, f.inUse(t, f.acme), "a second key is a spare")

	require.NoError(t, f.store.Use(t.Context(), f.acme, console.ID))
	assert.Equal(t, map[string]string{"anthropic": "Console fallback"}, f.inUse(t, f.acme))

	f.add(t, f.acme, "Ops", "anthropic-api-key", apiKey, true)
	assert.Equal(t, map[string]string{"anthropic": "Ops"}, f.inUse(t, f.acme), "a key added for runs takes over")

	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	names := []string{}
	for _, key := range keys {
		names = append(names, key.Name)
	}
	assert.Equal(t, []string{"Ops", "Console fallback", "Team service"}, names, "the key in use first, then the spares by name")
	assert.ErrorIs(t, f.store.Use(t.Context(), f.other, team.ID), modelkeys.ErrNotFound, "another organization's key")

	ops, ok, err := f.store.InUseOf(t.Context(), f.acme, "anthropic")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "Ops", ops.Name, "the key Anthropic's runs use")
	_, ok, err = f.store.InUseOf(t.Context(), f.acme, "openai")
	require.NoError(t, err)
	assert.False(t, ok, "no OpenAI key")
	_, ok, err = f.store.InUseOf(t.Context(), f.other, "anthropic")
	require.NoError(t, err)
	assert.False(t, ok, "another organization's")
}

func TestAStepOfGavelsOwnPromptRunsOnTheDefaultOfAKeyTheOrganizationHas(t *testing.T) {
	f := newFixture(t)
	stepModel := func(provider string, mode api.RuntimeMode) string {
		t.Helper()
		model, err := f.store.StepModel(t.Context(), f.acme, &f.ada, provider, mode)
		require.NoError(t, err)
		return model
	}
	assert.Empty(t, stepModel("anthropic", api.ModeAgent), "an organization without keys keeps the prompt's model")

	f.add(t, f.acme, "Router", "openrouter-api-key", openRouterAPIKey, true)
	assert.Empty(t, stepModel("anthropic", api.ModeAgent), "OpenRouter's token never stands in for another provider's")

	openAI := f.add(t, f.acme, "Codex", "openai-api-key", openAIAPIKey, true)
	provider, ok := api.ProviderByName("openai")
	require.True(t, ok)
	require.NotEmpty(t, api.DefaultModelFor(provider, api.ModeAgent))
	assert.Equal(t, api.DefaultModelFor(provider, api.ModeAgent), stepModel("anthropic", api.ModeAgent),
		"without an Anthropic key, OpenAI's default model in the prompt's mode, as captain knows it")
	_, err := f.store.SetModels(t.Context(), f.acme, openAI.ID, modelkeys.ModelSettings{DefaultModel: "gpt-5.5"})
	require.NoError(t, err)
	assert.Equal(t, "gpt-5.5", stepModel("anthropic", api.ModeAgent), "the OpenAI key's own default")
	assert.Equal(t, "gpt-5.5", stepModel("openai", api.ModeAPI))

	anthropic := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, true)
	assert.Empty(t, stepModel("anthropic", api.ModeAgent), "the Anthropic key names no default, so the prompt's model stays")
	_, err = f.store.SetModels(t.Context(), f.acme, anthropic.ID, modelkeys.ModelSettings{DefaultModel: "claude-haiku-5-5"})
	require.NoError(t, err)
	assert.Equal(t, "claude-haiku-5-5", stepModel("anthropic", api.ModeAgent))
}

func TestAStepOfGavelsOwnPromptRunsOnTheEarliestAddedKeyWhoseProviderRunsItsMode(t *testing.T) {
	f := newFixture(t)
	stepModel := func(provider string, mode api.RuntimeMode) string {
		t.Helper()
		model, err := f.store.StepModel(t.Context(), f.acme, nil, provider, mode)
		require.NoError(t, err)
		return model
	}
	google := f.add(t, f.acme, "Gemini", "google-api-key", geminiAPIKey, true)
	_, err := f.store.SetModels(t.Context(), f.acme, google.ID, modelkeys.ModelSettings{DefaultModel: "gemini-3.5-flash"})
	require.NoError(t, err)
	deepSeek := f.add(t, f.acme, "DeepSeek", "deepseek-api-key", deepSeekAPIKey, true)
	_, err = f.store.SetModels(t.Context(), f.acme, deepSeek.ID, modelkeys.ModelSettings{DefaultModel: "deepseek-v4-flash"})
	require.NoError(t, err)

	assert.Equal(t, "gemini-3.5-flash", stepModel("anthropic", api.ModeAPI), "Google's key was added first")
	assert.Empty(t, stepModel("anthropic", api.ModeAgent), "neither Google nor DeepSeek runs agent steps, so the prompt's model stays")
	assert.Equal(t, "deepseek-v4-flash", stepModel("deepseek", api.ModeAPI))
}

func TestAStepOfGavelsOwnPromptKeepsItsModelOnTheUsersOwnKey(t *testing.T) {
	f := newFixture(t)
	stepModel := func(user *uuid.UUID, provider string, mode api.RuntimeMode) string {
		t.Helper()
		model, err := f.store.StepModel(t.Context(), f.acme, user, provider, mode)
		require.NoError(t, err)
		return model
	}
	anthropic := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, true)
	_, err := f.store.SetModels(t.Context(), f.acme, anthropic.ID, modelkeys.ModelSettings{DefaultModel: "claude-haiku-5-5"})
	require.NoError(t, err)
	_, err = f.store.SetPersonal(t.Context(), f.ada, "claude-code-oauth-token", oauthToken)
	require.NoError(t, err)

	assert.Empty(t, stepModel(&f.ada, "anthropic", api.ModeAgent), "her runs use her own key, which the organization's default doesn't govern")
	assert.Equal(t, "claude-haiku-5-5", stepModel(nil, "anthropic", api.ModeAgent), "a run without a user uses the organization's")

	f.add(t, f.acme, "Codex", "openai-api-key", openAIAPIKey, true)
	provider, ok := api.ProviderByName("anthropic")
	require.True(t, ok)
	assert.Equal(t, api.DefaultModelFor(provider, api.ModeAPI), stepModel(&f.ada, "jev", api.ModeAPI),
		"without a key of the prompt's provider, her own key stands in first, on captain's default model")
}

func TestNoTwoKeysOfAnOrganizationShareAName(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	f.add(t, f.other, "Console", "anthropic-api-key", apiKey, false)

	_, err := f.store.Add(t.Context(), f.acme, nil, modelkeys.NewKey{Name: "Console", Kind: "anthropic-api-key", Value: apiKey})
	require.ErrorIs(t, err, modelkeys.ErrInvalidKey)
	assert.Equal(t, `invalid model key: the organization has a key named "Console"`, err.Error())
	for name, want := range map[string]string{
		"":                       "invalid model key: the key has no name",
		"  ":                     "invalid model key: the key has no name",
		strings.Repeat("n", 101): "invalid model key: the name is longer than 100 characters",
	} {
		_, err := f.store.Add(t.Context(), f.acme, nil, modelkeys.NewKey{Name: name, Kind: "anthropic-api-key", Value: apiKey})
		require.ErrorIs(t, err, modelkeys.ErrInvalidKey, name)
		assert.Equal(t, want, err.Error(), name)
	}
}

func TestEditRenamesAKeyAndReplacesItsValueOnlyWhenGivenOne(t *testing.T) {
	f := newFixture(t)
	key := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	f.add(t, f.acme, "Spare", "anthropic-api-key", apiKey, false)

	renamed, err := f.store.Edit(t.Context(), f.acme, nil, key.ID, modelkeys.KeyEdit{Name: "Team"})
	require.NoError(t, err)
	assert.Equal(t, "Team", renamed.Name)
	assert.Equal(t, "anthropic-api-key", renamed.Kind)
	assert.True(t, renamed.InUse)
	assert.Equal(t, &f.ada, renamed.UpdatedBy, "who set the key, not who renamed it")
	value, err := f.store.Value(t.Context(), f.acme, key.ID)
	require.NoError(t, err)
	assert.Equal(t, apiKey, value, "an edit without a value keeps the key")

	replaced, err := f.store.Edit(t.Context(), f.acme, nil, key.ID, modelkeys.KeyEdit{Name: "Team", Kind: "anthropic-api-key", Value: serviceKey})
	require.NoError(t, err)
	assert.Nil(t, replaced.UpdatedBy, "who replaced it")
	assert.Equal(t, "anthropic-api-key", replaced.Kind)
	assert.Equal(t, "9876", replaced.Hint)
	value, err = f.store.Value(t.Context(), f.acme, key.ID)
	require.NoError(t, err)
	assert.Equal(t, serviceKey, value)

	_, err = f.store.Edit(t.Context(), f.acme, nil, key.ID, modelkeys.KeyEdit{Name: "Spare"})
	assert.EqualError(t, err, `invalid model key: the organization has a key named "Spare"`)
	_, err = f.store.Edit(t.Context(), f.acme, nil, key.ID, modelkeys.KeyEdit{Name: "Team", Kind: "anthropic-api-key", Value: oauthToken})
	assert.EqualError(t, err, `invalid model key: a Claude subscription token isn't an Anthropic API key`)
	_, err = f.store.Edit(t.Context(), f.acme, nil, key.ID, modelkeys.KeyEdit{Name: "Team", Kind: "openai-api-key", Value: openAIAPIKey})
	assert.EqualError(t, err, "invalid model key: an OpenAI API key isn't an Anthropic key; add it as a key of its own", "a key keeps its provider")
	_, err = f.store.Edit(t.Context(), f.other, nil, key.ID, modelkeys.KeyEdit{Name: "Mine"})
	assert.ErrorIs(t, err, modelkeys.ErrNotFound)
}

func TestValueRefusesAKeyCopiedToAnotherOrg(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	var copied struct{ ID uuid.UUID }
	require.NoError(t, f.db.Raw(`INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint, name)
		SELECT ?, provider, kind, ciphertext, hint, name FROM org_model_keys WHERE org_id = ? RETURNING id`, f.other, f.acme).Scan(&copied).Error)

	_, err := f.store.Value(t.Context(), f.other, copied.ID)
	require.Error(t, err)
	assert.Equal(t, "organization "+f.other.String()+"'s anthropic key "+copied.ID.String()+" was encrypted for another organization or provider; an organization admin must set it again", err.Error())
	assert.NotContains(t, err.Error(), "abcdefghijklmnop")
}

func TestValueAfterTheKeeperChangedSaysSo(t *testing.T) {
	f := newFixture(t)
	key := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)

	useKeeper(t, modelkeys.KeeperConnection([]byte("another secret of at least thirty-two bytes")))
	_, err := f.store.Value(t.Context(), f.acme, key.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "can't decrypt organization "+f.acme.String()+"'s anthropic key "+key.ID.String()+"; GAVEL_SECRET_KEY changed since it was set, so an organization admin must set it again: ")
}

func TestAddRejectsKeysTheGatewayCantInject(t *testing.T) {
	f := newFixture(t)
	for name, test := range map[string]struct{ kind, value, want string }{
		"unknown kind":      {"gemini-api-key", "AIza1", `invalid model key: unknown kind "gemini-api-key"; kinds are anthropic-api-key, openai-api-key, openrouter-api-key, google-api-key, deepseek-api-key, typesafe-api-key`},
		"empty":             {"anthropic-api-key", "", "invalid model key: the key is empty"},
		"too long":          {"anthropic-api-key", "sk-ant-api" + strings.Repeat("a", 4096), "invalid model key: the key is longer than 4096 bytes"},
		"inner whitespace":  {"anthropic-api-key", "sk-ant-api03 abc", "invalid model key: the key contains whitespace or a control character"},
		"control":           {"anthropic-api-key", "sk-ant-api03\x00abc", "invalid model key: the key contains whitespace or a control character"},
		"wrong kind":        {"anthropic-api-key", oauthToken, `invalid model key: a Claude subscription token isn't an Anthropic API key`},
		"unsupported oauth": {"claude-code-oauth-token", oauthToken, `invalid model key: unknown kind "claude-code-oauth-token"; kinds are anthropic-api-key, openai-api-key, openrouter-api-key, google-api-key, deepseek-api-key, typesafe-api-key`},
		"not openai":        {"openai-api-key", "pk-abc", `invalid model key: an OpenAI API key starts with "sk-"`},
		"anthropic's":       {"openai-api-key", apiKey, "invalid model key: it is an Anthropic API key, not an OpenAI API key"},
		"a subscription":    {"openai-api-key", oauthToken, "invalid model key: it is a Claude subscription, not an OpenAI API key"},
		"openrouter's":      {"openai-api-key", openRouterAPIKey, "invalid model key: it is an OpenRouter API key, not an OpenAI API key"},
		"not gemini":        {"google-api-key", openAIAPIKey, `invalid model key: a Gemini API key starts with "AIza"`},
		"not deepseek":      {"deepseek-api-key", typeSafeAPIKey, `invalid model key: a DeepSeek API key starts with "sk-"`},
		"deepseek's":        {"deepseek-api-key", apiKey, "invalid model key: it is an Anthropic API key, not a DeepSeek API key"},
		"gemini's":          {"typesafe-api-key", geminiAPIKey, "invalid model key: it is a Gemini API key, not a TypeSafe API key"},
		"subscription":      {"typesafe-api-key", oauthToken, "invalid model key: it is a Claude subscription, not a TypeSafe API key"},
	} {
		_, err := f.store.Add(t.Context(), f.acme, nil, modelkeys.NewKey{Name: name, Kind: test.kind, Value: test.value})
		require.ErrorIs(t, err, modelkeys.ErrInvalidKey, name)
		assert.Equal(t, test.want, err.Error(), name)
		if test.value != "" {
			assert.NotContains(t, err.Error(), test.value, name)
		}
	}
	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestAddTakesAKeyStartingWithAPrefixMoreThanOneProvidersKeysShare(t *testing.T) {
	f := newFixture(t)
	for kind, value := range map[string]string{
		"openai-api-key":   deepSeekAPIKey,
		"deepseek-api-key": openAIAPIKey,
		"typesafe-api-key": "sk-" + typeSafeAPIKey,
	} {
		key := f.add(t, f.acme, kind, kind, value, false)
		assert.Equal(t, kind, key.Kind, "sk- starts OpenAI's and DeepSeek's keys alike, so it names neither")
	}
}

func TestAddTrimsSurroundingWhitespace(t *testing.T) {
	f := newFixture(t)
	key := f.add(t, f.acme, "  Console ", "anthropic-api-key", "  "+apiKey+"\n", false)
	assert.Equal(t, "Console", key.Name)
	value, err := f.store.Value(t.Context(), f.acme, key.ID)
	require.NoError(t, err)
	assert.Equal(t, apiKey, value)
}

func TestDeletingTheKeyRunsUseNamesTheKeyTheyUseInstead(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	console := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	other := f.add(t, f.other, "Theirs", "anthropic-api-key", apiKey, false)

	err := f.store.Delete(t.Context(), f.acme, team.ID, nil)
	require.ErrorIs(t, err, modelkeys.ErrInUse)
	assert.Equal(t, `model key in use: runs use "Team"; name the key they use instead`, err.Error())
	assert.ErrorIs(t, f.store.Delete(t.Context(), f.acme, team.ID, &team.ID), modelkeys.ErrInvalidKey, "the key itself")
	assert.ErrorIs(t, f.store.Delete(t.Context(), f.acme, team.ID, &other.ID), modelkeys.ErrNotFound, "another organization's key")

	require.NoError(t, f.store.Delete(t.Context(), f.acme, team.ID, &console.ID))
	assert.Equal(t, map[string]string{"anthropic": "Console"}, f.inUse(t, f.acme))
	_, err = f.store.Value(t.Context(), f.acme, team.ID)
	assert.ErrorIs(t, err, modelkeys.ErrNotFound)
	assert.ErrorIs(t, f.store.Delete(t.Context(), f.acme, team.ID, nil), modelkeys.ErrNotFound)

	require.NoError(t, f.store.Delete(t.Context(), f.acme, console.ID, nil), "the provider's only key")
	assert.Empty(t, f.inUse(t, f.acme))
}

func TestDeletingASpareLeavesTheKeyRunsUse(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	spare := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)

	require.NoError(t, f.store.Delete(t.Context(), f.acme, spare.ID, nil))
	assert.Equal(t, map[string]string{"anthropic": "Team"}, f.inUse(t, f.acme))
}

func TestKeeperConnectionIsALocalKeyDerivedPerSecret(t *testing.T) {
	first := modelkeys.KeeperConnection([]byte("a secret of at least thirty-two bytes"))
	encoded, ok := strings.CutPrefix(first, "local_kms://")
	require.True(t, ok, first)
	key, err := base64.URLEncoding.DecodeString(encoded)
	require.NoError(t, err)
	assert.Len(t, key, 32)
	assert.NotContains(t, first, base64.URLEncoding.EncodeToString([]byte("a secret of at least thirty-two bytes")))
	assert.Equal(t, first, modelkeys.KeeperConnection([]byte("a secret of at least thirty-two bytes")))
	assert.NotEqual(t, first, modelkeys.KeeperConnection([]byte("another secret of at least thirty-two bytes")))
}

func TestKindsDescribeHowTheGatewayInjectsEachKey(t *testing.T) {
	apiKind, ok := modelkeys.KindNamed("anthropic-api-key")
	require.True(t, ok)
	assert.Equal(t, modelkeys.Kind{
		Name: "anthropic-api-key", Provider: "anthropic", ProviderLabel: "Anthropic", Label: "Anthropic API key",
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY", KeyPrefix: "sk-ant-",
	}, apiKind)
	_, ok = modelkeys.KindNamed("claude-code-oauth-token")
	assert.False(t, ok)
	_, ok = modelkeys.KindNamed("anthropic-personal-key")
	assert.False(t, ok)
	openAIKind, ok := modelkeys.KindNamed("openai-api-key")
	require.True(t, ok)
	assert.Equal(t, modelkeys.Kind{
		Name: "openai-api-key", Provider: "openai", ProviderLabel: "OpenAI", Label: "OpenAI API key",
		Host: "api.openai.com", Header: "Authorization", Prefix: "Bearer ", Env: "OPENAI_API_KEY", KeyPrefix: "sk-",
	}, openAIKind)
	openRouterKind, ok := modelkeys.KindNamed("openrouter-api-key")
	require.True(t, ok)
	assert.Equal(t, modelkeys.Kind{
		Name: "openrouter-api-key", Provider: "openrouter", ProviderLabel: "OpenRouter", Label: "OpenRouter API key",
		Host: "openrouter.ai", Header: "Authorization", Prefix: "Bearer ", Env: "ANTHROPIC_AUTH_TOKEN", KeyPrefix: "sk-or-v1-",
	}, openRouterKind)
	for name, want := range map[string]modelkeys.Kind{
		"google-api-key": {Name: "google-api-key", Provider: "google", ProviderLabel: "Google", Label: "Gemini API key",
			Host: "generativelanguage.googleapis.com", Header: "x-goog-api-key", Env: "GEMINI_API_KEY", KeyPrefix: "AIza"},
		"deepseek-api-key": {Name: "deepseek-api-key", Provider: "deepseek", ProviderLabel: "DeepSeek", Label: "DeepSeek API key",
			Host: "api.deepseek.com", Header: "Authorization", Prefix: "Bearer ", Env: "DEEPSEEK_API_KEY", KeyPrefix: "sk-"},
		"typesafe-api-key": {Name: "typesafe-api-key", Provider: "jev", ProviderLabel: "TypeSafe (Jev)", Label: "TypeSafe API key",
			Host: "api.typesafe.ai", Header: "Authorization", Prefix: "Bearer ", Env: "TYPESAFE_API_KEY"},
	} {
		kind, ok := modelkeys.KindNamed(name)
		require.True(t, ok, name)
		assert.Equal(t, want, kind)
		provider, ok := api.ProviderByName(kind.Provider)
		require.True(t, ok, "captain runs %s", kind.Provider)
		assert.Contains(t, provider.EnvVars, kind.Env, "captain reads %s's key from it", kind.Provider)
	}
	_, ok = modelkeys.KindNamed("gemini-api-key")
	assert.False(t, ok)
}

func TestEachProviderHasItsOwnKeyRunsUse(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	platform := f.add(t, f.acme, "Platform", "openai-api-key", openAIAPIKey, false)
	assert.Equal(t, map[string]string{"anthropic": "Team", "openai": "Platform"}, f.inUse(t, f.acme),
		"an OpenAI key is the first of its provider, whatever Anthropic's")
	assert.Equal(t, "openai", platform.Provider)

	value, err := f.store.ValueInUse(t.Context(), f.acme, "openai")
	require.NoError(t, err)
	assert.Equal(t, openAIAPIKey, value)
	_, err = f.store.ValueInUse(t.Context(), f.other, "openai")
	require.ErrorIs(t, err, modelkeys.ErrNotFound)
	assert.EqualError(t, err, "model key not found: organization "+f.other.String()+" has no openai key")
}

func TestValueInUseIsTheValueOfTheKeyRunsUse(t *testing.T) {
	f := newFixture(t)
	f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	console := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)

	value, err := f.store.ValueInUse(t.Context(), f.acme, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, serviceKey, value)
	require.NoError(t, f.store.Use(t.Context(), f.acme, console.ID))
	value, err = f.store.ValueInUse(t.Context(), f.acme, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, apiKey, value)

	_, err = f.store.ValueInUse(t.Context(), f.other, "anthropic")
	require.ErrorIs(t, err, modelkeys.ErrNotFound)
	assert.Equal(t, "model key not found: organization "+f.other.String()+" has no anthropic key", err.Error())
}

// run records a sandbox run of org created at, returning its id.
func (f fixture) run(t *testing.T, org uuid.UUID, at time.Time) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, f.db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, created_at) VALUES (?, ?, 'agent', 'running', 'substrate', ?)`,
		id, org, at).Error)
	return id
}

func TestARunKeepsTheKeyItStartedWith(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	console := f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	pinned, unpinned := f.run(t, f.acme, time.Now()), f.run(t, f.acme, time.Now())
	require.NoError(t, f.store.Pin(t.Context(), pinned, []modelkeys.Summary{team}))

	require.NoError(t, f.store.Use(t.Context(), f.acme, console.ID))
	value, err := f.store.RunValue(t.Context(), f.acme, pinned, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, serviceKey, value, "the key it started with, though runs use another now")
	value, err = f.store.RunValue(t.Context(), f.acme, unpinned, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, apiKey, value, "a run with no key of its own uses the key runs use")

	require.NoError(t, f.store.Delete(t.Context(), f.acme, team.ID, nil))
	value, err = f.store.RunValue(t.Context(), f.acme, pinned, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, apiKey, value, "once its key is deleted, the key runs use")
}

func TestListCountsTheRunsThatStartedWithEachKeyThisMonth(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", serviceKey, false)
	f.add(t, f.acme, "Console", "anthropic-api-key", apiKey, false)
	now := time.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	last := now.Add(-time.Minute)
	for _, at := range []time.Time{last, month.Add(time.Second), month.Add(-time.Hour)} {
		require.NoError(t, f.store.Pin(t.Context(), f.run(t, f.acme, at), []modelkeys.Summary{team}))
	}

	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	require.Len(t, keys, 2)
	assert.Equal(t, "Team", keys[0].Name)
	assert.Equal(t, 2, keys[0].RunsThisMonth, "runs since the first of the month, UTC")
	require.NotNil(t, keys[0].LastUsedAt)
	assert.WithinDuration(t, last, *keys[0].LastUsedAt, time.Millisecond)
	assert.Equal(t, "Console", keys[1].Name)
	assert.Zero(t, keys[1].RunsThisMonth)
	assert.Nil(t, keys[1].LastUsedAt)
}
