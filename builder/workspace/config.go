package workspace

import "fmt"

// Config controls interactive sessions in the workspace guest.
type Config struct {
	Shell string `yaml:"shell" json:"shell"`
}

func DefaultConfig() Config {
	return Config{Shell: "bash"}
}

func (c Config) Validate() error {
	switch c.Shell {
	case "bash", "zsh":
		return nil
	default:
		return fmt.Errorf("workspace.shell must be bash or zsh, got %q", c.Shell)
	}
}
