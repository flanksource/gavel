// Tests LoadGlobalDuo: the home config's Duo section alone, and an error naming what it lacks.
package verify

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/commons-db/types"
	"github.com/flanksource/gavel/duo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const duoSection = `approvals:
  duo:
    host: api-1234abcd.duosecurity.com
    integrationKey: DIEXAMPLE
    secretKey: {value: example-secret}
    user: ada
`

func TestLoadGlobalDuo(t *testing.T) {
	home, repo := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.Mkdir(filepath.Join(repo, ".git"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(repo, ".gavel.yaml"), []byte(duoSection), 0o600))
	t.Chdir(repo)

	config, err := LoadGlobalDuo()
	require.NoError(t, err)
	assert.Nil(t, config, "a repository's section is not read")

	require.NoError(t, os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte(duoSection), 0o600))
	config, err = LoadGlobalDuo()
	require.NoError(t, err)
	assert.Equal(t, &DuoConfig{Host: "api-1234abcd.duosecurity.com", IntegrationKey: "DIEXAMPLE",
		SecretKey: types.EnvVar{ValueStatic: "example-secret"}, User: "ada"}, config)

	approver, err := config.Approver(t.Context())
	require.NoError(t, err)
	assert.Equal(t, duo.Approver{User: "ada", Client: duo.Client{
		Host: "api-1234abcd.duosecurity.com", IntegrationKey: "DIEXAMPLE", SecretKey: "example-secret"}}, approver)
}

func TestLoadGlobalDuoNamesWhatIsMissing(t *testing.T) {
	complete := DuoConfig{Host: "api-1234abcd.duosecurity.com", IntegrationKey: "DIEXAMPLE",
		SecretKey: types.EnvVar{ValueStatic: "example-secret"}, User: "ada"}
	require.NoError(t, complete.validate())
	for field, clear := range map[string]func(*DuoConfig){
		"host":           func(c *DuoConfig) { c.Host = "" },
		"integrationKey": func(c *DuoConfig) { c.IntegrationKey = "" },
		"secretKey":      func(c *DuoConfig) { c.SecretKey = types.EnvVar{} },
		"user":           func(c *DuoConfig) { c.User = "" },
	} {
		config := complete
		clear(&config)
		assert.EqualError(t, config.validate(), "approvals.duo."+field+" is required")
	}
	complete.Host = "https://api-1234abcd.duosecurity.com"
	assert.ErrorContains(t, complete.validate(), "approvals.duo.host: ")

	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("approvals:\n  duo:\n    user: ada\n"), 0o600))
	_, err := LoadGlobalDuo()
	assert.EqualError(t, err, filepath.Join(home, ".gavel.yaml")+": approvals.duo.host is required")
}
