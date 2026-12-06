// Tests the embedded UI's assets are served where the page and bundle load them: the home-screen
// icons and manifest, and the Monaco workers the bundle starts under /_assets/.
package ui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
)

// The PWA home-screen assets (manifest + icons) must be served by the Go mux as
// concrete routes so they resolve in both prod and `--dev` mode (where only "/"
// is proxied to Vite).
func TestHandleHomeScreenAssets(t *testing.T) {
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	cases := []struct {
		path     string
		wantType string
		contains string
	}{
		{"/manifest.webmanifest", "application/manifest+json", "/brand/icon-512.png"},
		{"/brand/apple-touch-icon.png", "image/png", ""},
		{"/brand/icon-192.png", "image/png", ""},
		{"/brand/icon-512.png", "image/png", ""},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status: got %d want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.wantType) {
				t.Fatalf("content-type: got %q want %q", ct, tc.wantType)
			}
			if rec.Body.Len() == 0 {
				t.Fatal("body is empty")
			}
			if tc.contains != "" && !strings.Contains(rec.Body.String(), tc.contains) {
				t.Fatalf("body missing %q", tc.contains)
			}
		})
	}
}

// The served SPA shell must advertise the home-screen metadata so iOS/Android
// offer "Add to Home Screen" with the gavel icon and standalone chrome.
func TestPageHTMLHomeScreenTags(t *testing.T) {
	html := pageHTML()
	for _, want := range []string{
		`rel="apple-touch-icon" href="/brand/apple-touch-icon.png"`,
		`rel="manifest" href="/manifest.webmanifest"`,
		`name="apple-mobile-web-app-title" content="gavel"`,
		`name="apple-mobile-web-app-capable" content="yes"`,
		`name="theme-color" content="#3578e5"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("pageHTML missing %q", want)
		}
	}
}

// The bundle starts its Monaco workers (the editor's, JSON's and YAML's) from URLs Vite builds
// from its base; each must be served there, as JavaScript, or the YAML tab has no editor.
func TestTheBundlesMonacoWorkersAreServedWhereItLoadsThem(t *testing.T) {
	chunks, err := fs.Glob(distFS, "dist/chunks/*.js")
	if err != nil {
		t.Fatal(err)
	}
	workerCall := regexp.MustCompile(`new\s+Worker\(\s*["']([^"']*/(editor|json|yaml)\.worker-[^"'/]+\.js)["']`)
	workers := map[string]bool{}
	languages := map[string]bool{}
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	for _, name := range append([]string{"dist/prui.js"}, chunks...) {
		chunk, err := fs.ReadFile(distFS, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range workerCall.FindAllStringSubmatch(string(chunk), -1) {
			workers[match[1]] = true
			languages[match[2]] = true
		}
	}
	for _, language := range []string{"editor", "json", "yaml"} {
		if !languages[language] {
			t.Errorf("no %s worker URL found in the PR UI bundle", language)
		}
	}
	for url := range workers {
		t.Run(url, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: status %d, want 200", url, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") || rec.Body.Len() == 0 {
				t.Fatalf("%s: got content-type %q and %d bytes, want nonempty JavaScript", url, ct, rec.Body.Len())
			}
		})
	}
}
