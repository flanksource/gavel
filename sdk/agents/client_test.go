package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGavelAgent(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel agent")
}

var _ = Describe("a turn", func() {
	var respond http.HandlerFunc
	var client Client

	BeforeEach(func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { respond(w, r) }))
		DeferCleanup(server.Close)
		client = Client{URL: server.URL, Name: "Example", HTTP: server.Client(), Token: "gavel-token"}
	})
	collect := func(events <-chan Event) (all []Event) {
		for event := range events {
			all = append(all, event)
		}
		return all
	}

	It("rejects cleartext remote origins before sending a request", func() {
		client.URL = "http://example.invalid"
		_, err := client.Link(context.Background())
		Expect(err).To(MatchError(ContainSubstring("must use https")))
	})
	It("is sent as the person and streams the agent's events up to the last", func() {
		var got Turn
		respond = func(w http.ResponseWriter, r *http.Request) {
			Expect(r.URL.Path).To(Equal(turnsPath))
			Expect(r.Header.Get("Authorization")).To(Equal("Bearer gavel-token"))
			Expect(json.NewDecoder(r.Body).Decode(&got)).To(Succeed())
			_, _ = fmt.Fprint(w, ": keep-alive\n\n",
				`data: {"kind":"system","sessionId":"s-1"}`, "\n\n",
				`data: {"kind":"tool_use","tool":"accounts","input":{"limit":1},"toolCallId":"t-1"}`, "\n\n",
				`data: {"kind":"result","success":true,"sessionId":"s-1","usage":{"inputTokens":3},"costUsd":0.5}`, "\n\n",
				`data: {"kind":"text","text":"after the end"}`, "\n\n")
		}
		turn := Turn{Prompt: "hi", MCPToken: "merivo-token"}
		events, err := client.Stream(context.Background(), turn)
		Expect(err).NotTo(HaveOccurred())
		all := collect(events)
		Expect(got).To(Equal(turn))
		Expect(all).To(HaveLen(3))
		Expect(all[0]).To(Equal(Event{Kind: EventSystem, SessionID: "s-1"}))
		Expect(all[1]).To(Equal(Event{Kind: EventToolUse, Tool: "accounts", Input: map[string]any{"limit": 1.0}, ToolCallID: "t-1"}))
		Expect(all[2].Usage).To(MatchJSON(`{"inputTokens":3}`))
		Expect(all[2].Success).To(BeTrue())
		Expect(all[2].CostUSD).To(Equal(0.5))
	})

	It("only sends the person to approve a link at gavel", func() {
		page := client.URL + "/link/1"
		respond = func(w http.ResponseWriter, r *http.Request) {
			Expect(r.URL.Path).To(Equal(linkPath))
			_ = json.NewEncoder(w).Encode(Link{Status: "pending", ApprovalURL: page})
		}
		link, err := client.RequestLink(context.Background(), "https://merivo.example.com/mcp")
		Expect(err).NotTo(HaveOccurred())
		Expect(link.Approved()).To(BeFalse())
		page = "https://elsewhere.example.com/"
		_, err = client.Link(context.Background())
		Expect(err).To(MatchError(ContainSubstring("elsewhere")))
	})

	It("cut off before it finished is an error, not a short answer", func() {
		respond = func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `data: {"kind":"text","text":"half"}`, "\n\n")
		}
		events, err := client.Stream(context.Background(), Turn{})
		Expect(err).NotTo(HaveOccurred())
		all := collect(events)
		Expect(all).To(HaveLen(2))
		Expect(all[1].Kind).To(Equal(EventError))
		Expect(all[1].Error).To(ContainSubstring("ended before the agent finished"))
	})

	It("refused by gavel says why", func() {
		respond = func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = fmt.Fprint(w, `{"error":"no_personal_key","message":"add your Claude token first"}`)
		}
		_, err := client.Stream(context.Background(), Turn{})
		Expect(err).To(Equal(&Error{Status: http.StatusConflict, Code: "no_personal_key", Message: "add your Claude token first"}))
	})

	It("does not follow a redirect with its tokens", func() {
		var followed bool
		elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed = true }))
		DeferCleanup(elsewhere.Close)
		respond = func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, elsewhere.URL, http.StatusTemporaryRedirect)
		}
		_, err := client.Stream(context.Background(), Turn{})
		Expect(err).To(HaveOccurred())
		Expect(followed).To(BeFalse())
	})

	It("ends the request when nobody wants the answer", func() {
		gone := make(chan struct{})
		respond = func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			close(gone)
		}
		ctx, cancel := context.WithCancel(context.Background())
		events, err := client.Stream(ctx, Turn{})
		Expect(err).NotTo(HaveOccurred())
		cancel()
		Eventually(gone).WithTimeout(5 * time.Second).Should(BeClosed())
		Expect(collect(events)).To(BeEmpty())
	})
})
