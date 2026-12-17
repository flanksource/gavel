//go:build gavel_embed_assets

package assetembedtest

import (
	"os"
	"testing"

	"github.com/flanksource/clicky"
	prui "github.com/flanksource/gavel/pr/ui"
	"github.com/spf13/cobra"
)

// TestMain gives the dashboard the process entity tree a binary builds once.
func TestMain(m *testing.M) {
	if err := prui.RegisterEntities(); err != nil {
		panic(err)
	}
	root := &cobra.Command{Use: "gavel"}
	clicky.GenerateCLI(root)
	prui.SetEntityRoot(root)
	os.Exit(m.Run())
}
