package serve

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// testJobGavelEnv names the fake gavel the push's jobs run when the test
// binary stands in for gavel in a hook shim.
const testJobGavelEnv = "GAVEL_TEST_JOB_GAVEL"

// TestMain lets the test binary be the gavel a hook shim execs
// (`<test binary> ssh hook <phase>`), so pushes in these tests run the real
// shims and RunHook; the jobs themselves run the fake gavel testJobGavelEnv names.
// As `<test binary> __workspace ...` it is a runner's gavel.
func TestMain(m *testing.M) {
	if len(os.Args) >= 2 && os.Args[1] == WorkspaceCommand {
		if err := RunWorkspaceCommand(context.Background(), os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) >= 2 && os.Getenv("GAVEL_TEST_HTTPS_CHILD") == "1" && (os.Args[1] == "test" || os.Args[1] == "lint") {
		os.Exit(runHTTPSFixtureChild(os.Args[1]))
	}
	if len(os.Args) >= 4 && os.Args[1] == "ssh" && os.Args[2] == "hook" {
		shim := HookShim{GavelPath: os.Getenv(testJobGavelEnv)}
		if len(os.Args) == 6 && os.Args[4] == "--push-config" {
			shim.PushConfig = os.Args[5]
		}
		os.Exit(HookMain(context.Background(), os.Args[3], shim))
	}
	os.Exit(m.Run())
}

// testHookWriter writes the real hook shims, pointing at this test binary.
func testHookWriter(bareRepo string, shim HookShim) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	return writeHooks(bareRepo, HookShim{GavelPath: self, PushConfig: shim.PushConfig})
}

// fakeJobGavel installs a gavel that records each job in artifacts —
// <kind>.args, <kind>.files (the checkout) and <kind>.env — and exits with
// $GAVEL_TEST_EXIT, and points the hooks' jobs at it.
func fakeJobGavel(artifacts string) {
	script := filepath.Join(GinkgoT().TempDir(), "gavel")
	Expect(os.WriteFile(script, []byte(`#!/bin/sh
kind=$1
printf '%s\n' "$@" > "`+artifacts+`/$kind.args"
find . -path ./.git -prune -o -type f -print | sort > "`+artifacts+`/$kind.files"
echo "CI=$CI REF=$GAVEL_PUSH_REF GIT_DIR=$GIT_DIR" > "`+artifacts+`/$kind.env"
exit "${GAVEL_TEST_EXIT:-0}"
`), 0o755)).To(Succeed())
	GinkgoT().Setenv(testJobGavelEnv, script)
}
