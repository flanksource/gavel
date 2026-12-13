package cache

import (
	"net/http"
	"net/http/httptest"
	"strings"

	telltale "github.com/flanksource/telltale/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Favicon discovery with Telltale instrumentation", func() {
	BeforeEach(func() {
		original := http.DefaultTransport
		DeferCleanup(func() { http.DefaultTransport = original })
		telltale.InstrumentDefaultTransport()
	})

	It("keeps the Telltale wrapper around the favicon transport", func() {
		client := newFaviconHTTPClient(FaviconOptions{})
		Expect(client.Transport).To(BeAssignableToTypeOf(http.DefaultTransport))
	})

	It("blocks loopback for repo homepages and fetches icons for local processes", func(ctx SpecContext) {
		mux := http.NewServeMux()
		mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/x-icon")
			_, _ = w.Write([]byte{0, 0, 1, 0})
		})
		server := httptest.NewServer(mux)
		DeferCleanup(server.Close)
		homepage := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

		store := &Store{}
		_, _, err := store.FetchFavicon(ctx, homepage, FaviconOptions{})
		Expect(err).To(MatchError(ContainSubstring("restricted address")))

		data, mime, err := store.FetchFavicon(ctx, server.URL, FaviconOptions{AllowLocal: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(mime).To(Equal("image/x-icon"))
		Expect(data).To(Equal([]byte{0, 0, 1, 0}))
	})
})
