package workspacefiles

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Watched repository listing", func() {
	const soon = 20 * time.Second
	var service *Service
	var directory string
	write := func(name, content string) {
		GinkgoHelper()
		path := filepath.Join(directory, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	request := func(path string) FileRequest { return FileRequest{Root: directory, Path: path} }
	BeforeEach(func() {
		directory = GinkgoT().TempDir()
		Expect(exec.Command("git", "init", "-q", directory).Run()).To(Succeed())
		write(".gitignore", "private/\n*.draft.md\n")
		for _, name := range []string{"guide.md", "main.go", "docs/b.mdx", "docs/a.md", "docs/a.draft.md", "docs/deep/c.markdown", "private/secret.md", "private/sub/more.md"} {
			write(name, name)
		}
		Expect(os.Mkdir(filepath.Join(directory, "empty"), 0o755)).To(Succeed())
		var err error
		service, err = New(Options{Authorize: filepath.EvalSymlinks})
		Expect(err).NotTo(HaveOccurred())
	})
	AfterEach(func() { Expect(service.Close()).To(Succeed()) })

	// walk lists folder by folder, as a sidebar opened everywhere would. The
	// listing Git is asked about child by child is the one that includes
	// ignored files, whose hidden ones it then leaves out.
	var walk func(ctx SpecContext, input EntriesRequest) []DirectoryEntry
	walk = func(ctx SpecContext, input EntriesRequest) []DirectoryEntry {
		GinkgoHelper()
		entries, err := service.Entries(ctx, input)
		Expect(err).NotTo(HaveOccurred())
		visible := []DirectoryEntry{}
		for _, entry := range entries {
			if !entry.Visible || entry.Name == "empty" {
				continue
			}
			entry.Rule = ""
			visible = append(visible, entry)
			if entry.Directory {
				input.Path = entry.Path
				visible = append(visible, walk(ctx, input)...)
			}
		}
		return visible
	}
	DescribeTable("lists the same entries as asking Git folder by folder", func(ctx SpecContext, input EntriesRequest) {
		input.Root = directory
		listed := walk(ctx, input)
		input.IncludeIgnored = true
		Expect(listed).To(Equal(walk(ctx, input)))

		markdownFiles := []DirectoryEntry{}
		for _, entry := range listed {
			if !entry.Directory {
				markdownFiles = append(markdownFiles, entry)
			}
		}
		sortByPath(markdownFiles)
		Expect(service.Files(ctx, FilesRequest{FileRequest: input.FileRequest, Overrides: input.Overrides, OverrideDirectory: input.OverrideDirectory})).To(Equal(markdownFiles))
		Expect(service.filesystems.count()).To(Equal(1))
	},
		Entry("without overrides", EntriesRequest{}),
		Entry("in a folder", EntriesRequest{FileRequest: FileRequest{Path: "docs"}}),
		Entry("hiding", EntriesRequest{Overrides: []string{"docs/deep", "guide.md"}}),
		Entry("revealing", EntriesRequest{Overrides: []string{"!private", "!*.draft.md", "sub"}}),
		Entry("with a folder's own overrides", EntriesRequest{FileRequest: FileRequest{Path: "docs/deep"}, Overrides: []string{"!*.draft.md", "deep"}, OverrideDirectory: "docs"}),
	)

	It("answers /files with repository-relative paths and rejects paths it cannot list", func() {
		post := func(body string) *httptest.ResponseRecorder {
			recorder := httptest.NewRecorder()
			service.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/workspace/files", strings.NewReader(body)))
			return recorder
		}
		root := `{"root":"` + directory + `","path":"`
		Expect(post(root + `docs","overrides":["deep"],"overrideDirectory":"docs"}`).Body.String()).To(MatchJSON(`[
			{"path":"docs/a.md","name":"a.md","directory":false,"visible":true},
			{"path":"docs/b.mdx","name":"b.mdx","directory":false,"visible":true}]`))
		Expect(post(root + `empty"}`).Body.String()).To(MatchJSON(`[]`))
		Expect(post(root + `missing"}`).Code).To(Equal(http.StatusNotFound))
		Expect(post(root + `../outside"}`).Code).To(Equal(http.StatusUnprocessableEntity))
	})

	stream := func(ctx SpecContext) <-chan string {
		GinkgoHelper()
		server := httptest.NewServer(service.Handler())
		DeferCleanup(server.Close)
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/workspace/events?"+url.Values{"root": {directory}}.Encode(), nil)
		Expect(err).NotTo(HaveOccurred())
		response, err := http.DefaultClient.Do(request)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		Expect(response.Header.Get("Content-Type")).To(Equal("text/event-stream"))
		lines := make(chan string, 100)
		go func() {
			defer close(lines)
			for scanner := bufio.NewScanner(response.Body); scanner.Scan(); {
				if scanner.Text() != "" {
					lines <- scanner.Text()
				}
			}
		}()
		return lines
	}

	It("streams changes to visible files and lists them", func(ctx SpecContext) {
		lines := stream(ctx)
		Eventually(lines).WithTimeout(soon).Should(Receive(HavePrefix(":")))
		write("private/secret.md", "a longer secret")
		Consistently(lines).WithTimeout(time.Second).ShouldNot(Receive())

		write("docs/new.md", "new")

		Eventually(lines).WithTimeout(soon).Should(Receive(Equal("event: workspace-files")))
		Eventually(lines).Should(Receive(Equal(`data: {"events":[{"path":"docs/new.md","op":"created"}]}`)))
		Expect(service.Entries(ctx, EntriesRequest{FileRequest: request("docs")})).To(ContainElement(HaveField("Path", "docs/new.md")))
	})

	It("ends the stream and closes the filesystem when access is revoked", func(ctx SpecContext) {
		revoked := make(chan struct{})
		service.options.WatchAccess = func(ctx context.Context, _ string) error {
			select {
			case <-revoked:
				return errors.New("workspace access revoked")
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		lines := stream(ctx)
		Eventually(lines).WithTimeout(soon).Should(Receive(HavePrefix(":")))

		close(revoked)

		Eventually(lines).WithTimeout(soon).Should(Receive(Equal("event: workspace-files-error")))
		Eventually(lines).Should(Receive(Equal(`data: {"error":"workspace access revoked"}`)))
		Eventually(lines).WithTimeout(soon).Should(BeClosed())
		Eventually(service.filesystems.count).WithTimeout(soon).Should(BeZero())
	})

	It("closes an idle filesystem, not one in use, and opens it again on the next request", func(ctx SpecContext) {
		_, release, err := service.view(ctx, FilesRequest{FileRequest: request(".")})
		Expect(err).NotTo(HaveOccurred())
		later := time.Now().Add(DefaultFilesystemIdle + time.Second)
		service.filesystems.expire(later)
		Expect(service.filesystems.count()).To(Equal(1))
		release()
		service.filesystems.expire(later)
		Expect(service.filesystems.count()).To(BeZero())
		Expect(service.Entries(ctx, EntriesRequest{FileRequest: request("docs")})).To(HaveLen(3))
	})
})
