package runner

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"

	"github.com/flanksource/commons/logger"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

// uiProxy serves a builder job's live UI on a local loopback port, for a
// browser. The requests go through the builder's client, which keeps what the
// UI is sent to authorize them, its token or cookie, apart from the builder's
// own login.
type uiProxy struct {
	listener  net.Listener
	server    *http.Server
	transport http.RoundTripper
}

func startUIProxy(ctx context.Context, runner, token string, transport http.RoundTripper) (*uiProxy, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	proxy := &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: -1,
		Rewrite: func(r *httputil.ProxyRequest) {
			// The client only takes the path and query.
			r.Out.URL.Scheme, r.Out.URL.Host = "http", r.In.Host
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() == nil {
				logger.Warnf("remote runner %s: relay a UI request: %v", runner, err)
			}
			http.Error(w, "the job's UI cannot be reached: "+err.Error(), http.StatusBadGateway)
		},
	}
	u := &uiProxy{listener: listener, transport: transport, server: &http.Server{Handler: onlyWithToken(token, proxy), BaseContext: func(net.Listener) context.Context { return ctx }}}
	go func() {
		if err := u.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			logger.Warnf("remote runner %s: UI relay stopped accepting: %v", runner, err)
		}
	}()
	return u, nil
}

// onlyWithToken refuses other users of this machine itself: the builder limits how
// many streams the user's key may have.
func onlyWithToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !testui.Authorized(r, token) {
			testui.Unauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// URL is the proxy's local base URL.
func (u *uiProxy) URL() string { return "http://" + u.listener.Addr().String() }

// Client reaches the UI without the local port.
func (u *uiProxy) Client() *http.Client { return &http.Client{Transport: u.transport} }

// Close ends every request.
func (u *uiProxy) Close() error { return u.server.Close() }
