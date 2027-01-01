package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/flanksource/commons-db/plugin"
	"github.com/flanksource/commons-db/plugin/eventsource"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/examples/event-ticker/ticker"
	"github.com/flanksource/gavel/fixtures"
)

const (
	// serveVariable makes this test binary the ticker plugin.
	serveVariable = "EVENTS_TICKER_SERVES"
	// crashVariable is a file whose absence makes the plugin die at its third event.
	crashVariable = "EVENTS_TICKER_CRASHED"
)

type crashing struct{ ticker.Source }

func (c crashing) Subscribe(ctx context.Context, request eventsource.SubscribeRequest, emit eventsource.Emit) error {
	return c.Source.Subscribe(ctx, request, func(ctx context.Context, event eventsource.Event) error {
		marker := os.Getenv(crashVariable)
		if _, err := os.Stat(marker); event.ID == "3" && errors.Is(err, os.ErrNotExist) {
			_ = os.WriteFile(marker, nil, 0o600)
			os.Exit(2)
		}
		return emit(ctx, event)
	})
}

// servePlugin serves the plugin when this process was started as one.
func servePlugin() {
	if os.Getenv(serveVariable) == "" {
		return
	}
	if err := eventsource.Serve(context.Background(), crashing{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

var _ = Describe("a source that a plugin adds", func() {
	var (
		dir     string
		runs    *recorder
		options Options
	)
	BeforeEach(func() {
		dir, runs = GinkgoT().TempDir(), &recorder{}
		script := fmt.Sprintf("#!/bin/sh\n%s=1 %s='%s' exec '%s' -test.run='^TestEvents$'\n", serveVariable, crashVariable, filepath.Join(dir, "crashed"), os.Args[0])
		Expect(os.WriteFile(filepath.Join(dir, "event-ticker"), []byte(script), 0o700)).To(Succeed())
		registry := eventsource.Open(eventsource.Options{Binaries: eventsource.Family(KindTaken).Discover(plugin.SearchPath{Dirs: dir}), Host: "test"})
		previous := Plugins
		Plugins = func() *eventsource.Registry { return registry }
		DeferCleanup(func() {
			Plugins = previous
			Expect(registry.Close()).To(Succeed())
		})
		options = Options{File: filepath.Join(dir, "e.fixture.yaml"), WorkDir: dir, Run: runs.run, On: fixtures.Triggers{
			Sources: []fixtures.EventSource{{ID: "ticks", Kind: "ticker", Config: json.RawMessage(`{"every":"20ms"}`)}},
			Batch:   fixtures.BatchPolicy{MaxEvents: 1}, MaxPending: 100}}
	})

	It("counts on, without a gap or a repeat, when the plugin dies and when gavel restarts", func() {
		waitFor := func(count int) {
			GinkgoHelper()
			listener, err := Open(context.Background(), options)
			Expect(err).NotTo(HaveOccurred())
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() { done <- listener.Serve(ctx) }()
			Eventually(func() int { return len(runs.contents()) }).WithTimeout(30 * time.Second).Should(BeNumerically(">=", count))
			cancel()
			Eventually(done).WithTimeout(10 * time.Second).Should(Receive(BeNil()))
			Expect(listener.Close()).To(Succeed())
		}
		waitFor(5)
		Expect(filepath.Join(dir, "crashed")).To(BeAnExistingFile())
		waitFor(len(runs.contents()) + 3)
		for i, contents := range runs.contents() {
			Expect(contents).To(Equal([]string{`{"n":` + strconv.Itoa(i+1) + `}`}))
		}
	})

	It("is refused with a config its schema does not allow", func() {
		options.On.Sources[0].Config = json.RawMessage(`{"evry":"20ms"}`)
		_, err := Open(context.Background(), options)
		Expect(err).To(MatchError(ContainSubstring("ticks")))
	})

	It("names the kinds there are when it has none of that name", func() {
		options.On.Sources[0].Kind = "sqs"
		_, err := Open(context.Background(), options)
		Expect(err).To(MatchError(And(ContainSubstring("pgnotify, ticker, webhook"), ContainSubstring("event-sqs"))))
	})
})
