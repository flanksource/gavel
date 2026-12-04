// Tests the runner image's Dockerfile against go.mod: every module go.mod replaces with a directory
// of the repository is in the build before `go mod download`, which reads its go.mod.
package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/modfile"
)

// copiedBeforeDownload are the sources the runner Dockerfile's build stage copies before it runs
// `go mod download`.
func copiedBeforeDownload(t *testing.T, dockerfile string) []string {
	t.Helper()
	var copied []string
	for line := range strings.SplitSeq(dockerfile, "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) >= 3 && fields[0] == "RUN" && strings.Join(fields[1:], " ") == "go mod download":
			return copied
		case len(fields) >= 3 && fields[0] == "COPY" && !strings.HasPrefix(fields[1], "--"):
			copied = append(copied, fields[1:len(fields)-1]...)
		}
	}
	t.Fatal("sandbox/runner.Dockerfile never runs `go mod download`")
	return nil
}

func TestTheRunnerImageCopiesEveryLocalModuleBeforeDownloadingModules(t *testing.T) {
	gomod, err := os.ReadFile("../go.mod")
	require.NoError(t, err)
	parsed, err := modfile.Parse("go.mod", gomod, nil)
	require.NoError(t, err)
	dockerfile, err := os.ReadFile("runner.Dockerfile")
	require.NoError(t, err)
	copied := copiedBeforeDownload(t, string(dockerfile))

	var local []string
	for _, replace := range parsed.Replace {
		if modfile.IsDirectoryPath(replace.New.Path) {
			local = append(local, filepath.Clean(replace.New.Path))
		}
	}
	require.NotEmpty(t, local, "go.mod replaces no module with a directory, so this test checks nothing")
	for _, dir := range local {
		assert.Contains(t, copied, filepath.Join(dir, "go.mod"),
			"go.mod replaces a module with %s, so `go mod download` reads %s/go.mod: copy it before", dir, dir)
	}
}
