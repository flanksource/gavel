package client

import (
	"cmp"
	"crypto/x509"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

// SSHOptions reach a builder's SSH listener. They also say which builder is meant and who asks, over either
// transport.
type SSHOptions struct {
	// URL is ssh://[user@]host[:port].
	URL string
	// KnownHosts are the files with the builder's host key, ~/.ssh/known_hosts by default.
	KnownHosts []string
	// Identity is the file of a private key. If that has a passphrase, the SSH agent must hold the same key. Without an
	// Identity all the agent's keys are tried in turn.
	Identity string
	// AgentSocket is the SSH agent's, $SSH_AUTH_SOCK by default.
	AgentSocket string

	// Silence is how long a connection may be quiet before the builder is asked whether it is still there, and how long it
	// then has to answer, 15 seconds by default. The API's streams are never quiet for longer than that.
	Silence time.Duration
}

const maxSilence = 15 * time.Second

func (o SSHOptions) maxSilence() time.Duration { return cmp.Or(o.Silence, maxSilence) }

// APIOptions reach a builder's HTTPS API. An HTTPS proxy comes from the environment.
type APIOptions struct {
	// URL is https://host[:port].
	URL string
	// SSH is the listener of the same builder. Nothing connects to it, but its host key is the API's too.
	SSH SSHOptions

	// Roots are the certificate authorities to trust instead of the system's, for an API behind an Ingress with a private
	// one.
	Roots *x509.CertPool
}

// listener is where a builder's SSH listener is, and as whom to connect.
type listener struct {
	user, host, port string
}

func (l listener) address() string { return net.JoinHostPort(l.host, l.port) }

func (o SSHOptions) listener() (listener, error) {
	u, err := url.Parse(o.URL)
	if err != nil {
		return listener{}, fmt.Errorf("the builder's SSH URL: %w", err)
	}
	if u.Scheme != "ssh" || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" {
		return listener{}, fmt.Errorf("want the builder's SSH listener as ssh://[user@]host[:port], got %q", u.Redacted())
	}
	l := listener{user: u.User.Username(), host: strings.ToLower(u.Hostname()), port: u.Port()}
	if l.port == "" {
		l.port = "22"
	}
	if l.user == "" {
		current, err := user.Current()
		if err != nil {
			return listener{}, fmt.Errorf("find the SSH user, set one in %s: %w", o.URL, err)
		}
		l.user = current.Username
	}
	return l, nil
}

func (o APIOptions) base() (*url.URL, error) {
	u, err := url.Parse(o.URL)
	if err != nil {
		return nil, fmt.Errorf("the builder's API URL: %w", err)
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("want the builder's API as https://host[:port], got %q", u.Redacted())
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
}

// home expands a leading ~/, which paths in a configuration have.
func home(path string) (string, error) {
	rest, ok := strings.CutPrefix(path, "~/")
	if !ok {
		return path, nil
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", path, err)
	}
	return filepath.Join(dir, rest), nil
}
