// The approvals section of ~/.gavel.yaml: where, besides the dashboard, a person may answer an
// agent that waits for approval.
package verify

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/types"

	"github.com/flanksource/gavel/duo"
)

// ApprovalsConfig configures who is asked when an agent waits for approval.
type ApprovalsConfig struct {
	// Duo asks on a person's phone with a Duo Push; nil asks on the dashboard alone.
	Duo *DuoConfig `yaml:"duo,omitempty" json:"duo,omitempty"`
}

// DuoConfig is one Duo Auth API application and the person it pushes to.
type DuoConfig struct {
	Host           string       `yaml:"host,omitempty" json:"host,omitempty"`
	IntegrationKey string       `yaml:"integrationKey,omitempty" json:"integrationKey,omitempty"`
	SecretKey      types.EnvVar `yaml:"secretKey,omitempty" json:"secretKey,omitempty"`
	User           string       `yaml:"user,omitempty" json:"user,omitempty"`
}

func (c DuoConfig) validate() error {
	for _, field := range []struct {
		name  string
		empty bool
	}{
		{"host", c.Host == ""}, {"integrationKey", c.IntegrationKey == ""},
		{"secretKey", c.SecretKey.IsEmpty()}, {"user", c.User == ""},
	} {
		if field.empty {
			return fmt.Errorf("approvals.duo.%s is required", field.name)
		}
	}
	if err := duo.ValidateHost(c.Host); err != nil {
		return fmt.Errorf("approvals.duo.host: %w", err)
	}
	return nil
}

// Approver reads the secret key and returns the approver c describes.
func (c DuoConfig) Approver(ctx context.Context) (duo.Approver, error) {
	secret, err := dbcontext.GetEnvValueFromCache(dbcontext.NewContext(ctx), c.SecretKey, "")
	if err != nil {
		return duo.Approver{}, fmt.Errorf("read approvals.duo.secretKey: %w", err)
	}
	client := duo.Client{Host: c.Host, IntegrationKey: c.IntegrationKey, SecretKey: secret}
	if err := client.Validate(); err != nil {
		return duo.Approver{}, err
	}
	return duo.Approver{Client: client, User: c.User}, nil
}

// LoadGlobalDuo is the approvals.duo section of ~/.gavel.yaml, or nil when it has none.
func LoadGlobalDuo() (*DuoConfig, error) {
	config, err := LoadGlobalGavelConfig()
	if err != nil {
		return nil, err
	}
	if config.Approvals.Duo == nil {
		return nil, nil
	}
	if err := config.Approvals.Duo.validate(); err != nil {
		home, _ := os.UserHomeDir()
		return nil, fmt.Errorf("%s: %w", filepath.Join(home, GavelConfigFileName), err)
	}
	return config.Approvals.Duo, nil
}
