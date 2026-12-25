// Tests the Duo client and approver against a stand-in for Duo's Auth API that checks each
// request's signature and plays back the statuses Duo documents.
package duo

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	testHost = "api-1234abcd.duosecurity.com"
	testKey  = "DIEXAMPLEINTEGRATION"
	testSkey = "example-secret-key"
)

// The signatures were computed outside Go from the canonical form Duo documents, over the request
// in its example.
func TestAuthorization(t *testing.T) {
	client := Client{Host: "api-XXXXXXXX.duosecurity.com", IntegrationKey: testKey, SecretKey: testSkey}
	const date = "Tue, 21 Aug 2012 17:29:18 -0000"
	body := []byte(`{"device":"auto","factor":"push","hostname":"wks01","ipaddr":"10.2.3.4","username":"narroway"}`)

	for name, tc := range map[string]struct{ got, signature string }{
		"post with a body": {
			client.authorization(date, "POST", "/auth/v2/auth", "", body),
			"a7627b31e6b1344608b22255e6b48da75ebdce53c3b5e215d0e615a72094b10fbe6702a4e478b98d6c4923f9db1c81f119c405c4686b40a5d109a01853de767c",
		},
		"get with a query": {
			client.authorization(date, "GET", "/auth/v2/auth_status", canonicalQuery(url.Values{"txid": {"a b/c~d"}}), nil),
			"7f4aa581b6226fa3c46b1eccd68a31e1224f40f269dd93f06352f5c5f78fed9592301f3a3e1f27b140b599dd8baf0cc1f3c5530ca40e02beebf772b6d949393b",
		},
	} {
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte(testKey+":"+tc.signature))
		if tc.got != want {
			t.Errorf("%s: signed %s, want %s", name, tc.got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	for host, valid := range map[string]bool{
		testHost: true, "API-1234abcd.duosecurity.com": true,
		"": false, "localhost": false, "https://" + testHost: false, testHost + "/admin": false,
		testHost + ":8443": false, "user@" + testHost: false,
	} {
		err := Client{Host: host, IntegrationKey: testKey, SecretKey: testSkey}.Validate()
		if (err == nil) != valid {
			t.Errorf("host %q: %v", host, err)
		}
	}
	if err := (Client{Host: testHost, SecretKey: testSkey}).Validate(); err == nil {
		t.Error("accepted an empty integration key")
	}
	if err := (Client{Host: testHost, IntegrationKey: testKey}).Validate(); err == nil {
		t.Error("accepted an empty secret key")
	}
}

// standIn is Duo. Each push it starts plays the next entry of pushes.
type standIn struct {
	t       *testing.T
	preauth string
	pushes  [][]status

	mu     sync.Mutex
	sent   []map[string]string
	active int
	peak   int
	step   map[string]int
}

func (s *standIn) client() Client {
	s.step = map[string]int{}
	server := httptest.NewTLSServer(s)
	s.t.Cleanup(server.Close)
	httpClient := server.Client()
	transport := httpClient.Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = "example.com" // the certificate httptest serves
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	return Client{Host: testHost, IntegrationKey: testKey, SecretKey: testSkey, HTTP: &http.Client{Transport: transport}}
}

func (s *standIn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	hash := func(data []byte) string { return fmt.Sprintf("%x", sha512.Sum512(data)) }
	mac := hmac.New(sha512.New, []byte(testSkey))
	fmt.Fprintf(mac, "%s\n%s\n%s\n%s\n%s\n%s\n%s", r.Header.Get("Date"), r.Method, r.Host, r.URL.Path, r.URL.RawQuery, hash(body), hash(nil))
	if user, signature, _ := r.BasicAuth(); user != testKey || signature != fmt.Sprintf("%x", mac.Sum(nil)) {
		s.refuse(w, http.StatusUnauthorized, 40103, "Invalid signature in request credentials")
		return
	}
	params := map[string]string{}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &params); err != nil || r.Header.Get("Content-Type") != "application/json" {
			s.refuse(w, http.StatusBadRequest, 40002, "Invalid request parameters")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method + " " + r.URL.Path {
	case "POST /auth/v2/preauth":
		result := s.preauth
		if result == "" {
			result = "auth"
		}
		s.answer(w, status{Result: result, Message: "preauth " + result})
	case "POST /auth/v2/auth":
		transaction := fmt.Sprintf("tx/%d", len(s.sent))
		s.sent = append(s.sent, params)
		s.active++
		s.peak = max(s.peak, s.active)
		s.answer(w, map[string]string{"txid": transaction})
	case "GET /auth/v2/auth_status":
		transaction := r.URL.Query().Get("txid")
		var index int
		if _, err := fmt.Sscanf(transaction, "tx/%d", &index); err != nil || index >= len(s.pushes) {
			s.refuse(w, http.StatusBadRequest, 40002, "Invalid request parameters")
			return
		}
		next := s.pushes[index][s.step[transaction]]
		s.step[transaction]++
		if next.Result == "long poll timeout" {
			s.refuse(w, http.StatusBadRequest, 40002, "Invalid request parameters")
			return
		}
		if next.Result != "waiting" {
			s.active--
		}
		s.answer(w, next)
	default:
		s.refuse(w, http.StatusNotFound, 40401, "Resource not found")
	}
}

func (s *standIn) answer(w http.ResponseWriter, response any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"stat": "OK", "response": response})
}

func (s *standIn) refuse(w http.ResponseWriter, code, duoCode int, message string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"stat": "FAIL", "code": duoCode, "message": message})
}

var (
	pushed  = status{"waiting", "pushed", "Pushed a login request to your phone..."}
	allowed = status{"allow", "allow", "Success. Logging you in..."}
	denied  = status{"deny", "deny", "Login request denied."}
	timeout = status{"deny", "timeout", "Login timed out."}
)

func TestSendReadsOnlyAPressAsADecision(t *testing.T) {
	for name, tc := range map[string]struct {
		statuses []status
		want     Answer
	}{
		"approve":                     {[]status{pushed, allowed}, Approved},
		"approve after a quiet poll":  {[]status{pushed, {Result: "long poll timeout"}, allowed}, Approved},
		"deny":                        {[]status{pushed, denied}, Denied},
		"report as fraud":             {[]status{pushed, {"deny", "fraud", "Fraud reported"}}, Denied},
		"timeout":                     {[]status{pushed, timeout}, Unanswered},
		"push did not arrive":         {[]status{{"waiting", "push_failed", ""}, timeout}, Unanswered},
		"locked out":                  {[]status{{"deny", "locked_out", ""}}, Unanswered},
		"allowed by a bypass":         {[]status{{"allow", "bypass", ""}}, Unanswered},
		"allowed without a reason":    {[]status{{"allow", "", ""}}, Unanswered},
		"denied, though marked allow": {[]status{{"deny", "allow", ""}}, Unanswered},
	} {
		t.Run(name, func(t *testing.T) {
			duo := &standIn{t: t, pushes: [][]status{tc.statuses}}
			got, reason, err := duo.client().Send(t.Context(), "ada", Push{Title: "Gavel"})
			if err != nil || got != tc.want {
				t.Fatalf("answered %q, %v; want %q", got, err, tc.want)
			}
			if last := tc.statuses[len(tc.statuses)-1]; reason != last.Message {
				t.Errorf("reason %q, want %q", reason, last.Message)
			}
		})
	}
}

func TestSendShowsTheRequest(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{allowed}}}
	if _, _, err := duo.client().Send(t.Context(), "ada", Push{
		Title:   "Gavel Bash: make deploy",
		Details: []Field{{"Tool", "Bash"}, {"command", "echo a&b=c\nmake deploy"}, {"path", "a\u202egnp.é\x1b"}},
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"username": "ada", "factor": "push", "device": "auto", "async": "1", "type": "Gavel Bash: make deploy",
		"pushinfo": "Tool=Bash&command=echo+a%26b%3Dc%0Amake+deploy&path=a%5Cu202egnp.%C3%A9%5Cx1b",
	}
	if len(duo.sent) != 1 || !reflect.DeepEqual(duo.sent[0], want) {
		t.Fatalf("sent %v, want %v", duo.sent, want)
	}
}

func TestSendRefuses(t *testing.T) {
	t.Run("details too long to show whole", func(t *testing.T) {
		duo := &standIn{t: t}
		_, _, err := duo.client().Send(t.Context(), "ada", Push{Details: []Field{{"command", strings.Repeat("x", maxInfo)}}})
		if !errors.Is(err, ErrTooLong) || len(duo.sent) != 0 {
			t.Fatalf("got %v after %d pushes, want ErrTooLong and none", err, len(duo.sent))
		}
	})
	for _, result := range []string{"allow", "deny", "enroll"} {
		t.Run("a user Duo answers for itself: "+result, func(t *testing.T) {
			duo := &standIn{t: t, preauth: result}
			got, _, err := duo.client().Send(t.Context(), "ada", Push{})
			if err == nil || got != Unanswered || len(duo.sent) != 0 {
				t.Fatalf("got %q, %v after %d pushes; want an error and none", got, err, len(duo.sent))
			}
		})
	}
	t.Run("a wrong secret key", func(t *testing.T) {
		client := (&standIn{t: t}).client()
		client.SecretKey = "wrong-secret-key"
		_, _, err := client.Send(t.Context(), "ada", Push{})
		var refused *Error
		if !errors.As(err, &refused) || refused.Code != 40103 {
			t.Fatalf("got %v, want Duo's refusal", err)
		}
		if strings.Contains(err.Error(), "wrong-secret-key") {
			t.Fatalf("the error shows the secret key: %v", err)
		}
	})
}

func always(context.Context) (bool, error) { return true, nil }

func TestAskPushesAgainUntilAnswered(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{pushed, timeout}, {pushed, allowed}, {allowed}}}
	got, _, err := Approver{Client: duo.client(), User: "ada", Interval: time.Millisecond}.Ask(t.Context(), Push{}, always)
	if err != nil || got != Approved || len(duo.sent) != 2 {
		t.Fatalf("got %q, %v after %d pushes; want an approval after 2", got, err, len(duo.sent))
	}
}

func TestAskGivesUp(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{timeout}, {timeout}, {timeout}, {allowed}}}
	got, reason, err := Approver{Client: duo.client(), User: "ada", Interval: time.Millisecond}.Ask(t.Context(), Push{}, always)
	if err != nil || got != Unanswered || len(duo.sent) != Attempts || reason != timeout.Message {
		t.Fatalf("got %q (%s), %v after %d pushes; want none after %d", got, reason, err, len(duo.sent), Attempts)
	}
}

func TestAskStopsWhenTheRequestIsAnsweredElsewhere(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{timeout}, {allowed}}}
	checks := 0
	got, _, err := Approver{Client: duo.client(), User: "ada", Interval: time.Millisecond}.Ask(t.Context(), Push{},
		func(context.Context) (bool, error) { checks++; return checks == 1, nil })
	if !errors.Is(err, ErrAnswered) || got != Unanswered || len(duo.sent) != 1 {
		t.Fatalf("got %q, %v after %d pushes; want ErrAnswered after 1", got, err, len(duo.sent))
	}
}

func TestAskStopsWithTheRun(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{timeout}}}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	_, _, err := Approver{Client: duo.client(), User: "ada", Interval: time.Hour}.Ask(ctx, Push{}, always)
	if !errors.Is(err, context.DeadlineExceeded) || len(duo.sent) != 1 {
		t.Fatalf("got %v after %d pushes; want the deadline after 1", err, len(duo.sent))
	}
}

func TestAskSendsAPersonOnePushAtATime(t *testing.T) {
	duo := &standIn{t: t, pushes: [][]status{{pushed, pushed, allowed}, {pushed, pushed, allowed}, {pushed, pushed, allowed}}}
	client := duo.client()
	var group sync.WaitGroup
	for range 3 {
		group.Go(func() {
			if got, _, err := (Approver{Client: client, User: "ada"}).Ask(t.Context(), Push{}, always); err != nil || got != Approved {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
	group.Wait()
	if duo.peak != 1 {
		t.Fatalf("%d pushes waited on the phone together, want 1", duo.peak)
	}
}
