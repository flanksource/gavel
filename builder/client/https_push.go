package client

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"time"
)

// relayHeader carries the relay's secret. It is not in the URL, because git repeats that in its helpers' arguments,
// which every user of the machine can list.
const relayHeader = "Gavel-Relay"

// Push runs git through a relay on this machine, which adds the token and checks who the builder is.
func (a *api) Push(ctx context.Context, p Push) error {
	if err := p.validate(); err != nil {
		return err
	}
	r, err := newRelay(ctx)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: a.gitRelay(r, GitPrefix+p.Repo), ReadHeaderTimeout: 10 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	served := make(chan error, 1)
	go func() { served <- server.Serve(r.listener) }()
	local := "http://" + r.listener.Addr().String() + GitPrefix + p.Repo
	err = r.push(ctx, p, destination{url: local, shown: a.base.String() + GitPrefix + p.Repo, settings: [][2]string{
		// Settings for this address win over general ones.
		{"http." + local + ".extraHeader", ""}, {"http." + local + ".extraHeader", relayHeader + ": " + r.secret},
		{"http." + local + ".proxy", ""}, {"http." + local + ".followRedirects", "false"}, {"protocol.http.allow", "always"},
	}})
	closed := server.Close()
	if stopped := <-served; !errors.Is(stopped, http.ErrServerClosed) {
		closed = errors.Join(closed, stopped)
	}
	return errors.Join(err, closed)
}

// pushAnswer tells the relay when the builder is lost in the middle of an answer.
type pushAnswer struct {
	io.ReadCloser
	lost func(error)
}

func (p pushAnswer) Read(b []byte) (int, error) {
	n, err := p.ReadCloser.Read(b)
	if err != nil && !errors.Is(err, io.EOF) {
		p.lost(err)
	}
	return n, err
}

// gitRelay passes the two requests of a push to repository on.
func (a *api) gitRelay(r *relay, repository string) http.Handler {
	proxy := &httputil.ReverseProxy{Transport: a, FlushInterval: -1,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.Out.URL.Scheme, p.Out.URL.Host, p.Out.Host = a.base.Scheme, a.base.Host, ""
			for _, name := range []string{relayHeader, "Cookie", "Origin"} {
				p.Out.Header.Del(name)
			}
		},
		ModifyResponse: func(response *http.Response) error {
			if response.StatusCode != http.StatusOK {
				return refusal(response.Status, response.StatusCode, response.Body)
			}
			response.Body = pushAnswer{response.Body, func(err error) { r.fail(lost(response.Request.Context(), err)) }}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			r.fail(err)
			http.Error(w, "the builder did not take the push", http.StatusBadGateway)
		},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	return http.HandlerFunc(func(w http.ResponseWriter, in *http.Request) {
		if subtle.ConstantTimeCompare([]byte(in.Header.Get(relayHeader)), []byte(r.secret)) != 1 {
			http.Error(w, "this port is for one push of another program", http.StatusForbidden)
			return
		}
		if in.URL.Path != repository+"/info/refs" && in.URL.Path != repository+"/git-receive-pack" {
			r.fail(fmt.Errorf("git asked for %.200q instead of pushing", in.URL.Path))
			http.Error(w, "this port only takes one push", http.StatusForbidden)
			return
		}
		proxy.ServeHTTP(w, in)
	})
}
