package main

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

// TestMain completes the process tree before any test reads it, as execute()
// does before the CLI runs: the entities generated into rootCmd beside the
// plain commands.
// asGavelEnv makes this test binary, started again by a spec, the gavel CLI.
const asGavelEnv = "GAVEL_TEST_AS_CLI"

func TestMain(m *testing.M) {
	if os.Getenv(asGavelEnv) != "" {
		main()
		return
	}
	// Tests must not reach the developer's own database, which the environment or
	// a saved db.json may name. One with a database of its own sets EnvDisable
	// empty, for itself or for this binary run again as its child.
	if value, set := os.LookupEnv(database.EnvDisable); !set || value != "" {
		if err := errors.Join(os.Setenv(database.EnvDisable, "off"), os.Setenv("CAPTAIN_SESSION_DB_URL", "off")); err != nil {
			panic(err)
		}
	}
	if err := mountEntityTree(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestGavelCLI(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel CLI Suite")
}

// Specs here load .gavel.yaml, which layers ~/.gavel.yaml under the workspace's,
// so without an isolated HOME they assert against the developer's own config.
var _ = BeforeEach(func() {
	GinkgoT().Setenv("HOME", GinkgoT().TempDir())
})

var _ = Describe("the suite's database", func() {
	It("is off, whatever the environment names", func() {
		db, err := database.Open(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(db.Disabled()).To(BeTrue())
	})
})

var _ = Describe("task concurrency", func() {
	It("defaults the task limit and its help text to six", func() {
		Expect(rootCmd.PersistentFlags().Lookup("max-concurrent").DefValue).To(Equal("6"))
		Expect(clicky.Flags.MaxConcurrent).To(Equal(6))
	})
})

// withRootContext gives cmd the context the root command resolves from --cwd,
// as it does before any subcommand runs.
func withRootContext(cmd *cobra.Command) *cobra.Command {
	cmd.SetContext(context.Background())
	Expect(rootCmd.PersistentPreRunE(cmd, nil)).To(Succeed())
	return cmd
}

func testWorkspaceDirs(t testing.TB, dir string) workspace.Dirs {
	t.Helper()
	dirs, err := workspace.Resolve(dir)
	if err != nil {
		t.Fatalf("resolve test workspace: %v", err)
	}
	return dirs
}
