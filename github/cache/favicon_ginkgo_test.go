package cache

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	telltale "github.com/flanksource/telltale/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Favicon discovery with Telltale instrumentation", func() {
	BeforeEach(func() {
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		original := http.DefaultTransport
		DeferCleanup(func() { http.DefaultTransport = original })
		telltale.InstrumentDefaultTransport()
	})

	It("shares positive and negative lookups per origin without sharing local permissions", func(ctx SpecContext) {
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.URL.Path == "/favicon.ico" && !strings.HasPrefix(r.Host, "127.") {
				w.Header().Set("Content-Type", "image/x-icon")
				_, _ = w.Write([]byte("icon"))
				return
			}
			http.NotFound(w, r)
		}))
		DeferCleanup(api.Close)
		home := strings.Replace(api.URL, "127.0.0.1", "localhost", 1)
		local := FaviconOptions{AllowLocal: true}
		store := &Store{}
		for _, path := range []string{"/one", "/two"} {
			data, mime, err := store.FetchFavicon(ctx, home+path, local)
			Expect(err).NotTo(HaveOccurred())
			Expect(mime).To(Equal("image/x-icon"))
			Expect(data).To(Equal([]byte("icon")))
			missing, _, err := store.FetchFavicon(ctx, api.URL+path, local)
			Expect(err).NotTo(HaveOccurred())
			Expect(missing).To(BeEmpty())
		}
		_, _, err := store.FetchFavicon(ctx, home, FaviconOptions{})
		Expect(err).To(MatchError(ContainSubstring("restricted address")))
		Expect(calls.Load()).To(Equal(int32(4)))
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
