package target

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

// rshModeEnv makes the test binary act as `gavel __target-rsh`: "local" runs
// the remote command on this host, "docker" in the named docker target. Run
// as `<test binary> __target-glob ...` it acts as GlobCommand, so it stands in
// for a target's gavel binary.
const rshModeEnv = "GAVEL_TARGET_TEST_RSH"

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == GlobCommand {
		if err := RunGlobCommand(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	mode := os.Getenv(rshModeEnv)
	if mode == "" {
		os.Exit(m.Run())
	}
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "test rsh: want <target> <command...>, got %q\n", os.Args[1:])
		os.Exit(2)
	}
	var e Execer = localExec{}
	if mode == "docker" {
		e = newDocker(os.Args[1], verify.DockerTarget{}, "")
	}
	code, err := RSH(context.Background(), e, os.Args[2:], os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(255)
	}
	os.Exit(code)
}

func TestTarget(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "remote/target")
}

// localExec is a target that is this host: it runs commands locally.
type localExec struct{}

func (localExec) Exec(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	cmd := exec.CommandContext(ctx, req.Argv[0], req.Argv[1:]...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = req.Dir, req.Stdin, req.Stdout, req.Stderr
	cmd.Env = append(os.Environ(), "COPYFILE_DISABLE=1")
	for _, pair := range sortedEnv(req.Env) {
		cmd.Env = append(cmd.Env, pair)
	}
	err := cmd.Run()
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}
	return 0, err
}

// testRSH is the rsh argv reaching targets through this test binary.
func testRSH(mode string) []string {
	GinkgoT().Setenv(rshModeEnv, mode)
	return []string{os.Args[0]}
}
