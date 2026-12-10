package target

import (
	"bytes"
	"context"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/targetapi"
)

// recordingExec runs commands locally and keeps every argv it ran.
type recordingExec struct{ argvs *[][]string }

func (r recordingExec) Exec(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	*r.argvs = append(*r.argvs, req.Argv)
	return localExec{}.Exec(ctx, req)
}

var _ = Describe("env off the command line", func() {
	secret := map[string]string{"TOKEN": "s3cret 'quoted' $HOME", "MULTI": "line one\nline two"}

	It("writes a docker env file only its owner reads, removed afterwards", func() {
		path, remove, err := writeEnvFile(map[string]string{"TOKEN": "s3cret", "A": "1"})
		Expect(err).NotTo(HaveOccurred())
		info, err := os.Stat(path)
		Expect(err).NotTo(HaveOccurred())
		content, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{string(content), info.Mode().Perm()}).To(Equal([]any{"A=1\nTOKEN=s3cret\n", os.FileMode(0o600)}))
		remove()
		Expect(path).NotTo(BeAnExistingFile())
	})

	It("refuses a value docker --env-file cannot carry", func() {
		_, _, err := writeEnvFile(map[string]string{"MULTI": "a\nb"})
		Expect(err).To(MatchError("env MULTI holds a newline, which docker --env-file cannot carry"))
	})

	It("passes a pod exec its env through a sourced file, never its argv, and removes the file", func() {
		var argvs [][]string
		envDir, workDir := GinkgoT().TempDir(), GinkgoT().TempDir()
		var stdout bytes.Buffer
		code, err := execWithEnvFile(context.Background(), recordingExec{&argvs}, targetapi.ExecRequest{
			Argv: []string{"sh", "-c", `printf '%s|%s|%s' "$TOKEN" "$MULTI" "$PWD"`}, Dir: workDir, Env: secret, Stdout: &stdout, Stderr: GinkgoWriter,
		}, envDir)
		Expect([]any{code, err, stdout.String()}).To(Equal([]any{0, nil, "s3cret 'quoted' $HOME|line one\nline two|" + workDir}))
		Expect(os.ReadDir(envDir)).To(BeEmpty())
		Expect(argvs).To(HaveLen(2))
		for _, argv := range argvs {
			Expect(strings.Join(argv, " ")).NotTo(Or(ContainSubstring("s3cret"), ContainSubstring("line two")))
		}
	})
})
