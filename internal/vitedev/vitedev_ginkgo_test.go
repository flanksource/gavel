package vitedev

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const entry = "/src/index.tsx"

// serveOnFreePort starts body on a loopback port and returns an App on it.
func serveOnFreePort(body string) App {
	GinkgoHelper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	server.Listener = listener
	server.Start()
	DeferCleanup(server.Close)
	return App{Name: "example UI", Dir: "example/ui", Port: listener.Addr().(*net.TCPAddr).Port, Entry: entry}
}

func sourceDir(files ...string) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	for _, name := range files {
		Expect(os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600)).To(Succeed())
	}
	return dir
}

var _ = Describe("vite dev server", func() {
	It("reuses a dev server already serving the app's entry, without starting another", func() {
		app := serveOnFreePort(`<script type="module" src="` + entry + `"></script>`)

		Expect(Existing(app)).To(Equal(app.URL()))
	})

	It("refuses a port held by a server that is not the app", func() {
		app := serveOnFreePort("some other service")

		_, err := Existing(app)
		Expect(err).To(MatchError(
			"localhost:" + strconv.Itoa(app.Port) + " is in use but is not the example UI Vite dev server — free the port and retry"))
	})

	It("takes a source dir with package.json and vite.config.ts, and nothing less", func() {
		app := App{Name: "example UI", Dir: "no/such/ui"}
		valid := sourceDir("package.json", "vite.config.ts")

		Expect(ResolveDir(app, valid)).To(Equal(valid))
		_, err := ResolveDir(app, sourceDir("package.json"))
		Expect(err).To(MatchError(ContainSubstring("--dev: example UI source not found")))
	})

	It("finds the app in the checkout gavel was built from when run outside any gavel repo", func() {
		checkout, err := filepath.Abs(filepath.Join("..", "..", "testrunner", "ui"))
		Expect(err).NotTo(HaveOccurred())
		cwd, err := os.Getwd()
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Chdir(GinkgoT().TempDir())).To(Succeed())
		DeferCleanup(os.Chdir, cwd)

		Expect(ResolveDir(App{Name: "test-runner UI", Dir: "testrunner/ui"}, "")).To(Equal(checkout))
	})

	It("requests a new dev server when the configured port is free", func() {
		app := App{Name: "example UI", Dir: "example/ui", Port: closedPort(), Entry: entry}
		Expect(Existing(app)).To(BeEmpty())
	})
})

func closedPort() int {
	GinkgoHelper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	port := listener.Addr().(*net.TCPAddr).Port
	Expect(listener.Close()).To(Succeed())
	return port
}
