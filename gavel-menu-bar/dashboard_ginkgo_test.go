package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMenuBar(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel menu bar")
}

var _ = Describe("dashboard connection", func() {
	DescribeTable("times out stalled streams", func(ctx SpecContext, headers bool) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if headers {
				w.Header().Set("Content-Type", "text/event-stream")
				w.(http.Flusher).Flush()
			}
			<-r.Context().Done()
		}))
		defer server.Close()
		parent, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		err := (dashboard{url: server.URL}).stream(parent, 100*time.Millisecond, func(trayStatus) { Fail("unexpected update") })
		Expect(err).To(HaveOccurred())
		Expect(parent.Err()).NotTo(HaveOccurred())
	}, Entry("before headers", false), Entry("after headers", true))

	DescribeTable("rejects an invalid dashboard origin", func(raw string) {
		_, err := dashboardOrigin(raw)
		Expect(err).To(HaveOccurred())
	},
		Entry("empty", ""),
		Entry("non-web scheme", "file:///dir"),
		Entry("no host", "http://:1234"),
		Entry("credentials", "https://user:secret@localhost"),
		Entry("path", "http://localhost:9092/menubar"),
		Entry("query", "http://localhost:9092/?q=t"),
		Entry("fragment", "http://localhost:9092/#t"),
	)

	It("uses the selected dashboard for the icon and manual refresh", func(ctx SpecContext) {
		requests := make(chan string, 2)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			requests <- r.Method + " " + r.URL.Path
			if r.Method == http.MethodGet {
				Expect(png.Encode(w, image.NewRGBA(image.Rect(0, 0, 1, 1)))).To(Succeed())
				return
			}
			w.WriteHeader(http.StatusAccepted)
		}))
		defer server.Close()
		origin, err := dashboardOrigin(server.URL + "/")
		Expect(err).NotTo(HaveOccurred())
		Expect(origin).To(Equal(server.URL))
		client := dashboard{url: origin}
		icon, err := client.icon(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(icon).NotTo(BeEmpty())
		Expect(client.refresh(ctx)).To(Succeed())
		Expect(requests).To(Receive(Equal("GET /brand/menubar.png")))
		Expect(requests).To(Receive(Equal("POST /api/prs/refresh")))
	})

	It("rejects bad icon content and surfaces refresh errors", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			fmt.Fprint(w, "not a png")
		}))
		defer server.Close()
		client := dashboard{url: server.URL}
		_, err := client.icon(ctx)
		Expect(err).To(HaveOccurred())
		Expect(client.refresh(ctx)).To(MatchError(ContainSubstring("403")))
	})

	It("reads large PR events, ignores pings, and gives pause then failures then unread precedence", func() {
		var statuses []trayStatus
		stream := strings.NewReader(": ping\n\n" +
			"data: {\"prs\":[{\"checkStatus\":{\"failed\":1}}],\"paused\":true}\n\n" +
			"data: {\"prs\":[{\"title\":\"" + strings.Repeat("x", 70000) + "\",\"checkStatus\":{\"failed\":3}},{}],\"unread\":{\"acme#2\":true}}\n\n" +
			"data: {\"prs\":[{}],\"unread\":{\"acme#1\":true}}\n\n" +
			"data: {\"prs\":[]}\n\n")
		var heartbeats int
		err := readSnapshots(stream, func(status trayStatus) { statuses = append(statuses, status) }, func() { heartbeats++ })
		Expect(heartbeats).To(Equal(5))
		Expect(err).To(MatchError("EOF"))
		Expect(statuses).To(Equal([]trayStatus{
			{"paused", "Gavel paused"},
			{"1/2", "Gavel: 1 of 2 pull requests failing"},
			{"1", "Gavel: 1 unread pull requests"},
			{"", "Gavel: 0 pull requests"},
		}))
	})

	It("rejects a missing PR list rather than reporting zero", func() {
		err := readSnapshots(strings.NewReader("data: {\"error\":\"offline\"}\n\n"), func(trayStatus) { Fail("unexpected tray update") }, func() {})
		Expect(err).To(MatchError(ContainSubstring("prs")))
	})

	It("reconnects after a stream disconnect and exits on cancellation", func(ctx SpecContext) {
		var attempts atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			Expect(r.Method + " " + r.URL.Path).To(Equal("GET /api/prs/stream"))
			if attempts.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"prs\":[]}\n\n")
		}))
		defer server.Close()
		ctxWatch, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		var statuses []trayStatus
		client := dashboard{url: server.URL}
		client.watch(ctxWatch, time.Millisecond, func(status trayStatus) {
			statuses = append(statuses, status)
			if status.label == "" {
				cancel()
			}
		})
		Expect(attempts.Load()).To(Equal(int32(2)))
		Expect(statuses).To(Equal([]trayStatus{{"offline", "Gavel disconnected"}, {"", "Gavel: 0 pull requests"}}))
	})
})
