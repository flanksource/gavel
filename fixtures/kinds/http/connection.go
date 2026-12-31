package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/flanksource/commons-db/connection"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
)

// connect gives the request its connection's address and credentials, and
// reports whether the connection sends headers of its own.
func (r *request) connect(ctx context.Context, ref any) (sendsHeaders bool, err error) {
	connections, err := dbconn.StepConnections(ctx, r.step, dbconn.Options{})
	if err != nil {
		return false, err
	}
	resolved, err := connections.Resolve(ref)
	if err != nil {
		return false, err
	}
	name := resolved.Connection.Name
	conn, err := connection.NewHTTPConnection(resolved.Context, *resolved.Connection)
	if err != nil {
		return false, fmt.Errorf("connection %q: %w", name, err)
	}
	if err := r.address(&conn); err != nil {
		return false, fmt.Errorf("connection %q: %w", name, err)
	}
	if err := r.login(ctx, conn); err != nil {
		return false, fmt.Errorf("connection %q: %w", name, err)
	}
	if err := r.certificates(conn.TLS); err != nil {
		return false, fmt.Errorf("connection %q: %w", name, err)
	}
	return len(conn.Headers) > 0, nil
}

// address points the request at the connection, taking a login out of its URL.
func (r *request) address(conn *connection.HTTPConnection) error {
	base, err := url.Parse(conn.URL)
	if err != nil || base.Host == "" {
		return errors.New("its url is not an absolute URL")
	}
	if base.User != nil {
		if conn.Username.IsEmpty() && conn.Password.IsEmpty() {
			password, _ := base.User.Password()
			conn.Username.ValueStatic, conn.Password.ValueStatic = base.User.Username(), password
		}
		base.User = nil
	}
	r.request.URL, err = beneath(base, r.request.URL)
	return err
}

func (r *request) login(ctx context.Context, conn connection.HTTPConnection) error {
	own := r.request.Username != "" || r.request.Headers["Authorization"] != ""
	auth := *valueOr(r.request.Auth)
	switch {
	case !conn.Username.IsEmpty() || !conn.Password.IsEmpty():
		r.request.Username, r.request.Password = conn.GetUsername(), conn.GetPassword()
		if conn.Digest {
			auth.Digest = new(true)
		}
	case !conn.Bearer.IsEmpty():
		auth.OAUTH2Bearer = conn.Bearer.ValueStatic
	case !conn.OAuth.IsEmpty():
		client := clientcredentials.Config{ClientID: conn.OAuth.ClientID.ValueStatic, ClientSecret: conn.OAuth.ClientSecret.ValueStatic,
			TokenURL: conn.OAuth.TokenURL, Scopes: conn.OAuth.Scopes, EndpointParams: url.Values{}}
		for name, value := range conn.OAuth.Params {
			client.EndpointParams.Set(name, value)
		}
		// A wait sends the request for as long as the step runs.
		r.tokens = client.TokenSource(ctx)
	default:
		own = false
	}
	if own {
		return errors.New("it has a login, and the step sets another: keep one of them")
	}
	r.request.Auth = &auth
	headers, err := conn.HeaderValues()
	if err != nil {
		return err
	}
	for name, values := range headers {
		if r.request.Headers[http.CanonicalHeaderKey(name)] != "" {
			return fmt.Errorf("it sends the header %s, and so does the step: keep one of them", name)
		}
		for _, value := range values {
			r.request.Transfer.Header = append(r.request.Transfer.Header, name+": "+value)
		}
	}
	return nil
}

// certificates writes the connection's to files, which is how curl reads them,
// in the fixture's own temporary directory.
func (r *request) certificates(tls connection.TLSConfig) error {
	if tls.InsecureSkipVerify {
		r.request.TLS.InsecureSkipVerify = new(true)
	}
	var dir string
	for _, file := range []struct {
		name, content string
		option        *string
	}{{"ca.pem", tls.CA.ValueStatic, &r.request.TLS.Cacert}, {"cert.pem", tls.Cert.ValueStatic, &r.request.TLS.Cert}, {"key.pem", tls.Key.ValueStatic, &r.request.PrivateKey}} {
		if file.content == "" {
			continue
		}
		if *file.option != "" {
			return fmt.Errorf("it has a certificate that the step's curl.tls sets too (%s): keep one of them", file.name)
		}
		if dir == "" {
			var err error
			if dir, err = os.MkdirTemp(r.step.TmpDir, "http-"); err != nil {
				return err
			}
		}
		*file.option = filepath.Join(dir, file.name)
		if err := os.WriteFile(*file.option, []byte(file.content), 0o600); err != nil {
			return err
		}
	}
	return nil
}
