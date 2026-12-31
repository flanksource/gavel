package prepare

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/commons-db/connection/plugin"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/connectionuse"
)

func TestPrepare(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Prepare connections")
}

const stored = "stored-sentinel"

// acmePlugin makes a new token each time it is asked for one, and notes in
// journal what it made and took back.
const acmePlugin = `#!/bin/sh
here=$(dirname "$0")
made=0
while read -r line; do
  id=$(printf '%s' "$line" | sed 's/.*"id":\([0-9][0-9]*\).*/\1/')
  case "$line" in
    *'"initialize"'*) result='{"protocol":"flanksource.connections/v1","type":"acme","capabilities":["temporary","lease"]}' ;;
    *'"credentials/request"'*) made=$((made+1)); echo "made $made" >> "$here/journal"
      result='{"connection":{"type":"github","password":{"value":"minted-sentinel-'$made'"}},"lease":{"id":"'$made'","expiresAt":"2999-01-01T00:00:00Z"}}' ;;
    *'"lease/release"'*) echo "released $(printf '%s' "$line" | sed 's/.*"params":{[^}]*"id":"\([0-9]*\)".*/\1/')" >> "$here/journal"; result='{}' ;;
  esac
  printf '{"jsonrpc":"2.0","id":%s,"result":%s}\n' "$id" "$result"
done
`

var _ = Describe("the connections a command is given", func() {
	var ctx dbcontext.Context
	var plugins *plugin.Registry
	var journal string

	BeforeEach(func() {
		dir := GinkgoT().TempDir()
		GinkgoT().Setenv("TMPDIR", GinkgoT().TempDir())
		journal = filepath.Join(dir, "journal")
		Expect(os.WriteFile(filepath.Join(dir, "connection-acme"), []byte(acmePlugin), 0o700)).To(Succeed())
		plugins = plugin.Open(plugin.Options{Binaries: plugin.Discover(plugin.SearchPath{Dirs: dir})})
		DeferCleanup(func(ctx SpecContext) { Expect(plugins.Close(ctx)).To(Succeed()) })
		ctx = dbcontext.NewContext(context.Background()).WithConnectionResolver(func(_ dbcontext.Context, reference string) (*models.Connection, error) {
			switch reference {
			case "code":
				return &models.Connection{Name: "code", Type: models.ConnectionTypeGithub, Password: stored}, nil
			case "db":
				return &models.Connection{Name: "db", Type: models.ConnectionTypePostgres, URL: "postgres://db.example/app", Username: "ada", Password: stored}, nil
			}
			return nil, nil
		})
	})
	temporary := connectionuse.Use{Connection: "connection://acme/bot", Mode: plugin.ModeProxied, Access: connectionuse.Access{Access: connectionuse.AccessTemporary}}
	noted := func() string {
		content, _ := os.ReadFile(journal)
		return string(content)
	}
	left := func() []os.DirEntry {
		GinkgoHelper()
		entries, err := os.ReadDir(os.TempDir())
		Expect(err).NotTo(HaveOccurred())
		return entries
	}

	It("hold no credential when a proxy holds it", func() {
		prepared, err := Prepare(ctx, Options{Plugins: plugins}, []connectionuse.Use{{Connection: "code", Mode: plugin.ModeProxied}, temporary})
		Expect(err).NotTo(HaveOccurred())
		Expect(prepared.Env).To(And(HaveKey("HTTPS_PROXY"), HaveKey("SSL_CERT_FILE")))
		Expect(fmt.Sprint(prepared.Env, prepared.Granted)).NotTo(ContainSubstring("sentinel"))
		Expect(filepath.WalkDir(os.TempDir(), func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			content, err := os.ReadFile(path)
			Expect(string(content)).NotTo(ContainSubstring("sentinel"), path)
			return err
		})).To(Succeed())
		Expect(prepared.Release(ctx)).To(Succeed())
		Expect(left()).To(BeEmpty())
		Expect(noted()).To(Equal("made 1\nreleased 1\n"))
	})

	It("have a temporary credential renewed by the proxy, and each given back once", func() {
		held := proxied{options: Options{Plugins: plugins}}
		prepared := &Prepared{Env: map[string]string{}}
		injected, err := prepared.credential(ctx, held.options, temporary)
		Expect(err).NotTo(HaveOccurred())
		Expect(held.add(ctx, GinkgoT().TempDir(), temporary, injected)).To(Succeed())
		sent := func() string {
			GinkgoHelper()
			value, err := held.resolve(types.EnvVar{Name: "bot"})
			Expect(err).NotTo(HaveOccurred())
			return value
		}
		Expect(sent()).To(Equal("Bearer minted-sentinel-1"))
		held.held["bot"].header.ExpiresAt = time.Now().Add(renewBefore / 2)
		Expect(sent()).To(Equal("Bearer minted-sentinel-2"))
		Expect(sent()).To(Equal("Bearer minted-sentinel-2"))
		Expect(held.release(ctx)).To(Succeed())
		Expect(prepared.Release(ctx)).To(Succeed())
		Expect(strings.Fields(noted())).To(ConsistOf("made", "1", "made", "2", "released", "1", "released", "2"))
	})

	It("give everything back when a later one cannot be prepared", func() {
		_, err := Prepare(ctx, Options{Plugins: plugins}, []connectionuse.Use{temporary, {Connection: "db", Mode: plugin.ModeProxied}})
		Expect(err).To(MatchError(ContainSubstring("proxied")))
		Expect(err).NotTo(MatchError(ContainSubstring("sentinel")))
		Expect(left()).To(BeEmpty())
		Expect(noted()).To(Equal("made 1\nreleased 1\n"))
	})

	It("are given back even once the command was cancelled", func() {
		cancelled, cancel := context.WithCancel(context.Background())
		prepared, err := Prepare(ctx, Options{Plugins: plugins}, []connectionuse.Use{temporary})
		Expect(err).NotTo(HaveOccurred())
		cancel()
		Expect(prepared.Release(cancelled)).To(Succeed())
		Expect(prepared.Release(cancelled)).To(Succeed())
		Expect(noted()).To(Equal("made 1\nreleased 1\n"))
	})
})
