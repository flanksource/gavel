package runner

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote"
)

func knownHostLine(address string, key gossh.PublicKey) string {
	return knownhosts.Line([]string{knownhosts.Normalize(address)}, key) + "\n"
}

// fakeAPI is gavel-proxy's HTTPS API in front of a fakeBuilder, which it asks
// over ssh. It answers with the client's own wire types.
type fakeAPI struct {
	builder *fakeBuilder
	inner   client.Client
	hangUp  func()
	// refusal is what every job is refused with.
	refusal *client.Failure
	// elsewhere are the jobs that it tells with the builder, nil for a builder that does not.
	elsewhere []client.Job
	// uiRequests counts those for the live UI of a job.
	uiRequests atomic.Int32

	mu sync.Mutex
	// away is whether the network to it is cut, and lost the exchange that is.
	away bool
	lost lostExchange
}

// lostExchange is a request, by its method and the end of its path, that fails so
// many times, before or after it was carried out.
type lostExchange struct {
	method, end string
	times       int
	carriedOut  bool
}

// cut ends or restores the network to it.
func (a *fakeAPI) cut(away bool) {
	a.mu.Lock()
	a.away = away
	a.mu.Unlock()
	if away {
		a.hangUp()
	}
}

func (a *fakeAPI) lose(exchange lostExchange) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lost = exchange
}

// network is whether r gets through, and whether its answer does.
func (a *fakeAPI) network(r *http.Request) (asked, answered bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.away {
		return false, false
	}
	if a.lost.times == 0 || r.Method != a.lost.method || !strings.HasSuffix(r.URL.Path, a.lost.end) {
		return true, true
	}
	a.lost.times--
	return a.lost.carriedOut, false
}

func (a *fakeAPI) unreliable(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked, answered := a.network(r)
		if answered {
			next.ServeHTTP(w, r)
			return
		}
		if asked {
			next.ServeHTTP(httptest.NewRecorder(), r)
		}
		panic(http.ErrAbortHandler)
	})
}

// serveAPI gives the builder an HTTPS API, which its runner then names.
func (f *fakeBuilder) serveAPI() *fakeAPI {
	GinkgoHelper()
	inner, err := client.DialSSH(context.Background(), client.SSHOptions{URL: f.runner.SSH.URL, KnownHosts: []string{f.runner.SSH.KnownHosts}, Identity: f.runner.SSH.Identity})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(inner.Close)
	pem, err := os.ReadFile(f.hostKey)
	Expect(err).NotTo(HaveOccurred())
	key, err := gossh.ParseRawPrivateKey(pem)
	Expect(err).NotTo(HaveOccurred())
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour)}
	signer := key.(ed25519.PrivateKey)
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, signer.Public(), signer)
	Expect(err).NotTo(HaveOccurred())
	api := &fakeAPI{builder: f, inner: inner}
	server := httptest.NewUnstartedServer(api.unreliable(api.routes()))
	api.hangUp = server.CloseClientConnections
	server.Config.ErrorLog = log.New(GinkgoWriter, "", 0)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{certificate}, PrivateKey: signer}}}
	server.StartTLS()
	DeferCleanup(func() { server.CloseClientConnections(); server.Close() })
	f.runner.SSH.API = server.URL
	return api
}

func (a *fakeAPI) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+client.ChallengePath, a.challenge)
	mux.HandleFunc("POST "+client.LoginPath, func(w http.ResponseWriter, _ *http.Request) {
		reply(w, client.Token{Token: "secret", Expires: time.Now().Add(time.Hour)}, nil)
	})
	mux.HandleFunc("GET /api/v1/builder", func(w http.ResponseWriter, r *http.Request) {
		builder, err := a.inner.Builder(r.Context(), r.URL.Query().Get("repo"))
		builder.Jobs = a.elsewhere
		reply(w, []client.Builder{builder}, err)
	})
	mux.HandleFunc("POST /api/v1/workspace", a.createWorkspace)
	mux.HandleFunc("POST /api/v1/workspace/{id}/renew", func(w http.ResponseWriter, r *http.Request) {
		reply(w, struct{}{}, a.inner.RenewWorkspace(r.Context(), "acme/app", r.PathValue("id")))
	})
	mux.HandleFunc("DELETE /api/v1/workspace/{id}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, struct{}{}, a.inner.ReleaseWorkspace(r.Context(), "acme/app", r.PathValue("id")))
	})
	mux.HandleFunc("POST /api/v1/job", func(w http.ResponseWriter, r *http.Request) {
		if a.refusal != nil {
			reply(w, nil, *a.refusal)
			return
		}
		var req client.CreateJob
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			reply(w, nil, err)
			return
		}
		started, err := a.inner.StartJob(context.WithoutCancel(r.Context()), req)
		reply(w, started, err)
	})
	mux.HandleFunc("GET /api/v1/job", func(w http.ResponseWriter, r *http.Request) {
		jobs, err := a.inner.Jobs(r.Context(), r.URL.Query().Get("repo"))
		reply(w, jobs, err)
	})
	mux.HandleFunc("GET /api/v1/job/{id}/events", a.events)
	mux.HandleFunc("POST /api/v1/job/{id}/shutdown", func(w http.ResponseWriter, r *http.Request) {
		last, _ := io.ReadAll(r.Body)
		reply(w, struct{}{}, a.inner.Shutdown(r.Context(), r.PathValue("id"), last))
	})
	mux.HandleFunc("POST /api/v1/job/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		reply(w, struct{}{}, a.inner.Cancel(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("/api/v1/job/{id}/ui/{port}/{rest...}", a.ui)
	mux.HandleFunc("/git/acme/app/", a.git)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, client.LoginPath) && r.Header.Get("Authorization") != "Bearer secret" {
			reply(w, nil, client.Failure{Code: client.CodeUnauthorized, Message: "log in"})
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// reply sends out or err as the API does.
func reply(w http.ResponseWriter, out any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err == nil {
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	failure := client.Failure{Code: client.CodeInternal, Message: err.Error()}
	if !errors.As(err, &failure) {
		for code, is := range map[string]error{builderapi.ReasonBusy: builderapi.ErrBusy, builderapi.ReasonGone: builderapi.ErrGone, builderapi.ReasonInvalid: builderapi.ErrInvalid} {
			if errors.Is(err, is) {
				failure.Code = code
			}
		}
	}
	switch failure.Code {
	case client.CodeUnauthorized:
		w.WriteHeader(http.StatusUnauthorized)
	case client.CodeInternal:
		w.WriteHeader(http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusConflict)
	}
	_ = json.NewEncoder(w).Encode(failure)
}

func (a *fakeAPI) challenge(w http.ResponseWriter, r *http.Request) {
	var req client.ChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		reply(w, nil, err)
		return
	}
	key, _, _, _, err := gossh.ParseAuthorizedKey([]byte(req.PublicKey))
	if err != nil {
		reply(w, nil, err)
		return
	}
	nonce := make([]byte, client.NonceSize)
	_, _ = rand.Read(nonce)
	proof := client.LoginProof{Host: a.builder.host.PublicKey(), Key: key, Nonce: base64.RawURLEncoding.EncodeToString(nonce), Expires: time.Now().Add(time.Minute).UTC().Truncate(time.Second)}
	text, err := proof.HostText()
	if err != nil {
		reply(w, nil, err)
		return
	}
	signature, err := a.builder.host.Sign(rand.Reader, text)
	if err != nil {
		reply(w, nil, err)
		return
	}
	reply(w, client.Challenge{Nonce: proof.Nonce, Expires: proof.Expires, HostKey: string(gossh.MarshalAuthorizedKey(proof.Host)), HostSignature: gossh.Marshal(signature)}, nil)
}

// stream starts an answer of server-sent events.
func stream(w http.ResponseWriter) func(id, name string, data any) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	_ = http.NewResponseController(w).Flush()
	return func(id, name string, data any) error {
		if raw, ok := data.([]byte); ok {
			data = string(raw)
		}
		_, err := fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", id, name, data)
		return errors.Join(err, http.NewResponseController(w).Flush())
	}
}

func (a *fakeAPI) createWorkspace(w http.ResponseWriter, r *http.Request) {
	var req client.CreateWorkspace
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		reply(w, nil, err)
		return
	}
	var send func(id, name string, data any) error
	emit := func(name string, data any) {
		if send == nil {
			send = stream(w)
		}
		_ = send("", name, data)
	}
	req.OnQueue = func(place builderapi.Queue) {
		data, _ := json.Marshal(place)
		emit(client.EventQueue, data)
	}
	progress := &remote.LineWriter{Emit: func(line string) { emit(client.EventProgress, line) }}
	made, err := a.inner.CreateWorkspace(r.Context(), req, progress)
	if err != nil {
		reply(w, nil, err)
		return
	}
	data, _ := json.Marshal(made)
	emit(client.EventWorkspace, data)
}

func (a *fakeAPI) events(w http.ResponseWriter, r *http.Request) {
	after, _ := strconv.ParseInt(r.Header.Get("Last-Event-Id"), 10, 64)
	send := stream(w)
	_, _ = a.inner.Follow(r.Context(), r.PathValue("id"), after, func(event client.Event) error {
		wire := event.Wire()
		return send(wire.ID, wire.Name, wire.Data)
	})
}

func (a *fakeAPI) ui(w http.ResponseWriter, r *http.Request) {
	a.uiRequests.Add(1)
	port, _ := strconv.Atoi(r.PathValue("port"))
	proxy := &httputil.ReverseProxy{Transport: a.inner.UI(r.PathValue("id"), port), FlushInterval: -1, Rewrite: func(p *httputil.ProxyRequest) {
		p.Out.URL.Path, p.Out.URL.RawPath = "/"+r.PathValue("rest"), ""
		p.Out.Header.Del("Authorization")
		for from, to := range map[string]string{client.JobAuthorizationHeader: "Authorization", client.JobCookieHeader: "Cookie"} {
			if value := p.In.Header.Get(from); value != "" {
				p.Out.Header.Set(to, value)
			}
		}
	}}
	proxy.ServeHTTP(w, r)
}

// git is the two requests of a push over git's smart HTTP protocol.
func (a *fakeAPI) git(w http.ResponseWriter, r *http.Request) {
	advertise := strings.HasSuffix(r.URL.Path, "/info/refs")
	if advertise && a.builder.refusesPush() {
		reply(w, nil, builderapi.ErrBusy)
		return
	}
	w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
	args := []string{"receive-pack", "--stateless-rpc", a.builder.git}
	if advertise {
		w.Header().Set("Content-Type", "application/x-git-receive-pack-advertisement")
		_, _ = io.WriteString(w, "001f# service=git-receive-pack\n0000")
		args = []string{"receive-pack", "--stateless-rpc", "--advertise-refs", a.builder.git}
	}
	body := io.Reader(r.Body)
	if r.Header.Get("Content-Encoding") == "gzip" {
		unzipped, err := gzip.NewReader(r.Body)
		if err != nil {
			reply(w, nil, err)
			return
		}
		body = unzipped
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(r.Context(), "git", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = body, w, &stderr
	if err := cmd.Run(); err != nil {
		_, _ = fmt.Fprintf(GinkgoWriter, "git %v: %v: %s\n", args, err, stderr.String())
		return
	}
	if !advertise {
		a.builder.pushed()
	}
}
