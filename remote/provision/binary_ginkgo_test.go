package provision

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	testTag   = "v1.2.3"
	testAsset = "gavel_linux_arm64.tar.gz"
)

var linuxArm64 = Platform{OS: "linux", Arch: "arm64", Home: "/home/me", HasGit: true}

func tarball(entries map[string]string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range entries {
		Expect(tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})).To(Succeed())
		_, err := tw.Write([]byte(body))
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(tw.Close()).To(Succeed())
	Expect(gz.Close()).To(Succeed())
	return buf.Bytes()
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// releaseServer serves /<tag>/<asset> and /<tag>/checksums.txt.
func releaseServer(files map[string][]byte) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	}))
	DeferCleanup(server.Close)
	return server
}

// obtainInTask runs Obtain as a clicky task, the way the binary step does, returning the task.
func obtainInTask(opts BinaryOptions) (Binary, *clickytask.Task, error) {
	DeferCleanup(clicky.ClearGlobalTasks)
	run := clicky.StartTask("obtain", func(taskCtx flanksourceContext.Context, t *clickytask.Task) (Binary, error) {
		opts.Task = t
		return Obtain(taskCtx, linuxArm64, opts)
	}, noRetry)
	binary, err := run.GetResult()
	return binary, run.Task, err
}

var _ = Describe("Obtain from a release", func() {
	var cacheDir, workDir string
	BeforeEach(func() {
		cacheDir, workDir = GinkgoT().TempDir(), GinkgoT().TempDir()
	})
	obtain := func(server *httptest.Server, localVersion string) (Binary, error) {
		binary, _, err := obtainInTask(BinaryOptions{LocalVersion: localVersion, WorkDir: workDir, CacheDir: cacheDir, BaseURL: server.URL, HTTPClient: server.Client()})
		return binary, err
	}
	serve := func(archive []byte, sum string) *httptest.Server {
		return releaseServer(map[string][]byte{
			"/" + testTag + "/" + testAsset:  archive,
			"/" + testTag + "/checksums.txt": []byte(sum + "  " + testAsset + "\n" + sha([]byte("other")) + "  gavel_darwin_arm64.tar.gz\n"),
		})
	}

	It("downloads, verifies and extracts the local version's asset into the cache", func() {
		archive := tarball(map[string]string{"gavel": "#!binary"})
		binary, err := obtain(serve(archive, sha(archive)), testTag)
		Expect(err).NotTo(HaveOccurred())
		want := filepath.Join(cacheDir, testTag, "linux_arm64", "gavel")
		Expect(binary.Path).To(Equal(want))
		Expect(binary.Source).To(Equal(SourceRelease))
		Expect(os.ReadFile(want)).To(Equal([]byte("#!binary")))
	})
	It("shows the archive download as bytes against its Content-Length, reaching all of it", func() {
		archive := tarball(map[string]string{"gavel": strings.Repeat("#!binary", 64*1024)})
		_, t, err := obtainInTask(BinaryOptions{LocalVersion: testTag, WorkDir: workDir, CacheDir: cacheDir, BaseURL: serve(archive, sha(archive)).URL, HTTPClient: http.DefaultClient})
		Expect(err).NotTo(HaveOccurred())
		done, total := t.Progress()
		Expect([]int{done, total}).To(Equal([]int{len(archive), len(archive)}))
	})
	It("rejects an archive whose sha256 differs from checksums.txt", func() {
		archive := tarball(map[string]string{"gavel": "#!binary"})
		_, err := obtain(serve(archive, sha([]byte("tampered"))), testTag)
		Expect(err).To(MatchError(ContainSubstring("checksum mismatch")))
	})
	It("fails naming the url when the asset is missing", func() {
		server := releaseServer(map[string][]byte{"/" + testTag + "/checksums.txt": []byte(sha([]byte("x")) + "  " + testAsset + "\n")})
		_, err := obtain(server, testTag)
		Expect(err).To(MatchError(ContainSubstring("/" + testTag + "/" + testAsset + ": 404")))
	})
	It("rejects a path-traversal entry without writing it", func() {
		archive := tarball(map[string]string{"../gavel": "evil"})
		_, err := obtain(serve(archive, sha(archive)), testTag)
		Expect(err).To(MatchError(ContainSubstring(`unexpected entry "../gavel"`)))
		Expect(filepath.Join(cacheDir, testTag, "gavel")).NotTo(BeAnExistingFile())
	})
	It("fails fast for a dev build without --version", func() {
		_, _, err := obtainInTask(BinaryOptions{LocalVersion: "v1.2.3-4-gabc1234", WorkDir: workDir, CacheDir: cacheDir, BaseURL: "http://unused.invalid"})
		Expect(err).To(MatchError(ErrDevBuild))
	})
})

var _ = DescribeTable("IsReleaseVersion treats only an exact vX.Y.Z tag as a release",
	func(version string, release bool) {
		Expect(IsReleaseVersion(version)).To(Equal(release))
	},
	Entry("release tag", "v1.2.3", true),
	Entry("multi-digit release tag", "v0.0.125", true),
	Entry("commits past a tag", "v1.2.3-4-gabc1234", false),
	Entry("commits past a tag, dirty", "v1.2.3-4-gabc1234-dirty", false),
	Entry("dirty tag", "v1.2.3-dirty", false),
	Entry("bare commit hash", "abc1234", false),
	Entry("dirty bare commit hash", "abc1234-dirty", false),
	Entry("another module's tag", "sdk/v0.1.0-36-gabc1234", false),
	Entry("unstamped build", "dev", false),
	Entry("empty", "", false),
)
