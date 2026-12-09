// Telltale, the egress credential proxy in substrate's cluster: a run reaches the services
// telltale fronts through it, presenting a JWT gavel signs for the run's repository and a
// placeholder telltale swaps for the real credential, so no credential enters the environment.
// telltale checks each request against the EgressPolicies for the token's subject and records it. Everything else the run
// reaches goes around telltale: a request through it leaves from telltale's pod, missing the
// model keys substrate's egress gateway injects into the environment's own connections.
package sandbox

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/golang-jwt/jwt/v5"
)

// TelltaleCAEnv carries telltale's MITM CA, PEM, into the environment, where TrustTelltale adds
// it to the CAs the run's processes trust.
const TelltaleCAEnv = "GAVEL_TELLTALE_CA"

// Telltale is how runs reach the services telltale fronts.
type Telltale struct {
	// Proxy is telltale's proxy as scheme://host:port. Its scheme is the one telltale serves:
	// substrate's egress gateway passes https through, but refuses a cleartext CONNECT.
	Proxy *url.URL
	// CA is telltale's MITM CA, PEM, which the environment trusts beside its own CAs.
	CA string
	// Key signs each run's JWT, which telltale verifies against the JWKS it has for Issuer.
	Key                     *ecdsa.PrivateKey
	KeyID, Issuer, Audience string
	// Placeholder is the credential the run's processes hold, which telltale swaps for the real
	// one. telltale refuses a request carrying it anywhere but the endpoint's credential header.
	Placeholder string
	// Direct are the hosts a run reaches without telltale: its egress hosts telltale doesn't front.
	Direct []string
}

// LoadTelltale reads telltale's CA from caFile and gavel's signing key from keyDir, a mounted
// Secret with key.pem (PKCS#8 ECDSA P-256), kid, issuer and audience. Runs reach the egress
// hosts directly, except the ones telltale fronts, which they reach through proxy.
func LoadTelltale(proxy, caFile, keyDir, placeholder string, egress []string) (*Telltale, error) {
	proxyURL, err := ParseTelltaleProxy(proxy)
	if err != nil {
		return nil, err
	}
	if placeholder == "" || strings.ContainsFunc(placeholder, unicode.IsSpace) {
		return nil, errors.New("telltale needs the placeholder runs send as their credential, without whitespace, as telltale requires")
	}
	ca, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read telltale's CA: %w", err)
	}
	if block, _ := pem.Decode(ca); block == nil || block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("telltale's CA %s is not a PEM certificate", caFile)
	}
	read := func(name string) (string, error) {
		data, err := os.ReadFile(filepath.Join(keyDir, name))
		if err != nil {
			return "", fmt.Errorf("read telltale's signing key: %w", err)
		}
		if value := strings.TrimSpace(string(data)); value != "" {
			return value, nil
		}
		return "", fmt.Errorf("telltale's signing key %s is empty", filepath.Join(keyDir, name))
	}
	t := &Telltale{Proxy: proxyURL, CA: string(ca), Placeholder: placeholder}
	for name, value := range map[string]*string{"kid": &t.KeyID, "issuer": &t.Issuer, "audience": &t.Audience} {
		if *value, err = read(name); err != nil {
			return nil, err
		}
	}
	keyPEM, err := read("key.pem")
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		return nil, fmt.Errorf("telltale's signing key %s is not PEM", filepath.Join(keyDir, "key.pem"))
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("telltale's signing key: %w", err)
	}
	if t.Key, _ = key.(*ecdsa.PrivateKey); t.Key == nil || t.Key.Curve.Params().Name != "P-256" {
		return nil, errors.New("telltale's signing key must be an ECDSA P-256 key, which signs ES256")
	}
	for _, entry := range EgressHosts(egress) {
		if host := egressHost(entry); !gitHubHost(host) && !slices.Contains(t.Direct, host) {
			t.Direct = append(t.Direct, host)
		}
	}
	return t, nil
}

// ParseTelltaleProxy is telltale's proxy as http:// or https://host:port, and nothing else.
func ParseTelltaleProxy(proxy string) (*url.URL, error) {
	u, err := url.Parse(proxy)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.Port() == "" ||
		u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" {
		return nil, fmt.Errorf("telltale's proxy must be http:// or https://host:port, got %q", proxy)
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
}

// Egress is the entry that lets a run reach telltale: its host and port over TLS, passed
// through, for an https proxy; in cleartext for an http one.
func (t *Telltale) Egress() string {
	if t.Proxy.Scheme == "http" {
		return "http://" + t.Proxy.Host
	}
	return t.Proxy.Host
}

// Token is the JWT a run of repo, owner/name, presents to telltale, whose policies match it by
// sub. telltale verifies it once per CONNECT, so it must last as long as the run may open one.
func (t *Telltale) Token(repo string, now, exp time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.RegisteredClaims{
		Issuer: t.Issuer, Audience: jwt.ClaimStrings{t.Audience}, Subject: repo,
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp),
	})
	token.Header["kid"] = t.KeyID
	return token.SignedString(t.Key)
}

// Env has a run of repo reach the hosts telltale fronts through it with a token good until exp,
// its clients holding the placeholder as their credential, and reach its other hosts and its model
// APIs, the hosts of credentials, directly.
func (t *Telltale) Env(repo string, credentials []substrate.Credential, now, exp time.Time) (map[string]string, error) {
	token, err := t.Token(repo, now, exp)
	if err != nil {
		return nil, fmt.Errorf("sign the run's telltale token: %w", err)
	}
	proxy := *t.Proxy
	proxy.User = url.UserPassword("sandbox", token)
	direct := append([]string{"localhost", "127.0.0.1", "::1"}, t.Direct...)
	for _, credential := range credentials {
		if !slices.Contains(direct, credential.Host) && !gitHubHost(credential.Host) {
			direct = append(direct, credential.Host)
		}
	}
	noProxy := strings.Join(direct, ",")
	return map[string]string{
		"HTTPS_PROXY": proxy.String(), "https_proxy": proxy.String(),
		"NO_PROXY": noProxy, "no_proxy": noProxy,
		"GH_TOKEN": t.Placeholder, "GITHUB_TOKEN": t.Placeholder,
		// git asks for credentials only when GitHub asks for them, and then gets the placeholder.
		"GIT_CONFIG_COUNT":   "1",
		"GIT_CONFIG_KEY_0":   "credential.https://github.com.helper",
		"GIT_CONFIG_VALUE_0": `!f() { test "$1" = get && echo username=x-access-token && echo ` + shellCommand([]string{"password=" + t.Placeholder}) + `; }; f`,
		TelltaleCAEnv:        t.CA,
	}, nil
}

// egressHost is the host an egress entry names, host, host:port or http://host[:port], as
// NO_PROXY matches it.
func egressHost(entry string) string {
	entry = strings.TrimPrefix(entry, "http://")
	if host, _, err := net.SplitHostPort(entry); err == nil {
		return host
	}
	return entry
}

// gitHubHost is whether host is GitHub's, which telltale fronts.
func gitHubHost(host string) bool {
	return host == "github.com" || strings.HasSuffix(host, ".github.com") || strings.HasSuffix(host, ".githubusercontent.com")
}

// telltaleBundles are where TrustTelltale writes the CAs the run's processes trust: the whole set,
// for the variables that replace the system's, and the extra ones Node adds to its own.
const (
	telltaleBundle     = "/tmp/gavel-telltale-ca-bundle.pem"
	telltaleNodeBundle = "/tmp/gavel-telltale-node-extra-ca.pem"
	// telltaleCurlHome is the CURL_HOME whose .curlrc has curl trust telltale as its proxy.
	telltaleCurlHome = "/tmp/gavel-telltale-curl"
)

// systemCABundles are where images keep their CAs, in the order Go looks for them on Linux.
var systemCABundles = []string{
	"/etc/ssl/certs/ca-certificates.crt", "/etc/pki/tls/certs/ca-bundle.crt", "/etc/ssl/ca-bundle.pem",
	"/etc/pki/tls/cacert.pem", "/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", "/etc/ssl/cert.pem",
}

// TrustTelltale, in a run's environment, has this process and what it starts trust telltale's CA,
// from TelltaleCAEnv, besides the CAs they trust already: the bundle SSL_CERT_FILE names, which
// captain points at the image's CAs and the egress gateway's, or the image's own. It does nothing
// for a run that doesn't use telltale, or once it has run. It must run before
// the run starts anything, since captain sets the same variables on this process.
func TrustTelltale() error {
	ca := os.Getenv(TelltaleCAEnv)
	if ca == "" {
		return nil
	}
	roots := os.Getenv("SSL_CERT_FILE")
	if roots == "" {
		for _, path := range systemCABundles {
			if _, err := os.Stat(path); err == nil {
				roots = path
				break
			}
		}
	}
	// write writes path as base's content, when base is set, followed by added.
	write := func(path, base, added string) error {
		var bundle []byte
		if base != "" {
			existing, err := os.ReadFile(base)
			if err != nil {
				return fmt.Errorf("trust telltale's CA: read %s: %w", base, err)
			}
			bundle = append(existing, '\n')
		}
		if err := os.WriteFile(path, append(bundle, added+"\n"...), 0o644); err != nil { //nolint:gosec // CAs and curl settings are public
			return fmt.Errorf("trust telltale's CA: %w", err)
		}
		return nil
	}
	if err := write(telltaleBundle, roots, ca); err != nil {
		return err
	}
	if err := write(telltaleNodeBundle, os.Getenv("NODE_EXTRA_CA_CERTS"), ca); err != nil {
		return err
	}
	// curl trusts an https proxy only by its proxy-cacert setting, never CURL_CA_BUNDLE or
	// SSL_CERT_FILE, so it reads one from a .curlrc that keeps the image's own settings.
	curlrc := filepath.Join(os.Getenv("HOME"), ".curlrc")
	if home := os.Getenv("CURL_HOME"); home != "" {
		curlrc = filepath.Join(home, ".curlrc")
	}
	if _, err := os.Stat(curlrc); err != nil {
		curlrc = ""
	}
	if err := os.MkdirAll(telltaleCurlHome, 0o755); err != nil {
		return fmt.Errorf("trust telltale's CA: %w", err)
	}
	if err := write(filepath.Join(telltaleCurlHome, ".curlrc"), curlrc, fmt.Sprintf("proxy-cacert = %q", telltaleBundle)); err != nil {
		return err
	}
	env := map[string]string{"NODE_EXTRA_CA_CERTS": telltaleNodeBundle, "CURL_HOME": telltaleCurlHome}
	// GIT_PROXY_SSL_CAINFO verifies an https proxy, which git checks apart from its hosts.
	for _, name := range []string{"SSL_CERT_FILE", "CURL_CA_BUNDLE", "REQUESTS_CA_BUNDLE", "GIT_SSL_CAINFO", "GIT_PROXY_SSL_CAINFO"} {
		env[name] = telltaleBundle
	}
	for name, value := range env {
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("trust telltale's CA: %w", err)
		}
	}
	// What this process starts inherits the bundles; were the CA left set, a gavel runner run-task
	// among them would build its bundles on top of these, the CA in them twice.
	if err := os.Unsetenv(TelltaleCAEnv); err != nil {
		return fmt.Errorf("trust telltale's CA: %w", err)
	}
	return nil
}
