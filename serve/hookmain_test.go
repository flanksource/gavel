package serve

import (
	"context"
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
func TestMain(m *testing.M) {
	if len(os.Args) == 4 && os.Args[1] == "ssh" && os.Args[2] == "hook" {
		os.Exit(HookMain(context.Background(), os.Args[3], os.Getenv(testJobGavelEnv)))
	}
	os.Exit(m.Run())
}

// testHookWriter writes the real hook shims, pointing at this test binary.
func testHookWriter(bareRepo, _ string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	return writeHooks(bareRepo, self)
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
