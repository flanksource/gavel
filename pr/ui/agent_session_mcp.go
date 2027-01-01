package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	commonshttp "github.com/flanksource/commons/http"
	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	// agentToolsTimeout bounds signing in to an app's MCP server and listing its tools.
	agentToolsTimeout = 30 * time.Second
	// agentToolCallTimeout bounds one call of a tool.
	agentToolCallTimeout = 5 * time.Minute
	// agentMCPResponseMax bounds what one request to an app's MCP server may answer.
	agentMCPResponseMax = 4 << 20
)

// nonPublicPrefixes are the special-purpose blocks that commons' Defensive, which refuses private,
// loopback, link-local and metadata addresses, takes for public: reserved and documentation ranges,
// and IPv6 forms that carry an IPv4 address, which a NAT64 or 6to4 gateway would forward to.
var nonPublicPrefixes = func() []netip.Prefix {
	var out []netip.Prefix
	for _, block := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"::/96", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "fec0::/10",
	} {
		out = append(out, netip.MustParsePrefix(block))
	}
	return out
}()

func loopbackHost(host string) bool {
	if strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Unmap().IsLoopback()
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(ip.WithZone("")) {
			return false
		}
	}
	return ip.IsGlobalUnicast() && !ip.IsPrivate()
}

// checkPublicHost refuses what is plainly not a public host, so an app hears of it when it asks for
// its link. The guard that counts is on the connection, see agentGuardedClient.
func checkPublicHost(host string) error {
	if ip, err := netip.ParseAddr(host); err == nil && !publicAddress(ip) || loopbackHost(host) {
		return errors.New("mcpUrl must be at a public address")
	}
	return nil
}

// agentDialControl checks the address a connection is about to be made to, after DNS.
func agentDialControl(allowLoopback bool) func(network, address string, _ syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		to, err := netip.ParseAddrPort(address)
		if err != nil {
			return fmt.Errorf("read the address being dialled: %w", err)
		}
		if publicAddress(to.Addr()) || allowLoopback && to.Addr().Unmap().IsLoopback() {
			return nil
		}
		return fmt.Errorf("the MCP server is at %s, which is not a public address", to.Addr())
	}
}

// agentMCPHTTPClient calls an app's MCP server, whose address the app chose. commons' Defensive, the
// guard serve also reads GitLab's keys through, resolves the host itself, checks every address it has
// and connects to a checked one, without proxies; the dialer checks the address again. It follows no
// redirect and reads at most agentMCPResponseMax of an answer. The sign-in service of such a server
// is reached through it too.
func agentGuardedClient(allowLoopback bool, timeout time.Duration) *http.Client {
	base := &http.Transport{
		DialContext:            (&net.Dialer{Timeout: 10 * time.Second, Control: agentDialControl(allowLoopback)}).DialContext,
		IdleConnTimeout:        time.Minute,
		MaxResponseHeaderBytes: 64 << 10,
	}
	guarded := commonshttp.Defensive(commonshttp.DefensiveOptions{Public: true, Localhost: allowLoopback})(base)
	return &http.Client{
		Timeout: timeout,
		Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			resp, err := guarded.RoundTrip(r)
			if err != nil {
				return nil, err
			}
			resp.Body = &boundedBody{ReadCloser: resp.Body, left: agentMCPResponseMax}
			return resp, nil
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("the MCP server answered with a redirect, which is not followed")
		},
	}
}

// boundedBody fails a read past its bound, rather than end early as if the answer were whole.
type boundedBody struct {
	io.ReadCloser
	left int64
}

func (b *boundedBody) Read(p []byte) (int, error) {
	if b.left < 0 {
		return 0, fmt.Errorf("the MCP server answered with more than %d bytes", int64(agentMCPResponseMax))
	}
	// One byte more than is left tells an answer of just that size from a longer one.
	if int64(len(p)) > b.left+1 {
		p = p[:b.left+1]
	}
	n, err := b.ReadCloser.Read(p)
	if b.left -= int64(n); b.left < 0 {
		return max(n-1, 0), fmt.Errorf("the MCP server answered with more than %d bytes", int64(agentMCPResponseMax))
	}
	return n, err
}

// dialAgentMCP opens a session with the MCP server at address with credential, which signs every
// request, the one that ends the session included. It doesn't use captain's own MCP provider, which
// lists tools without a bound.
func dialAgentMCP(ctx context.Context, address string, credential agentCredential, allowLoopback bool) (*mcpclient.Client, error) {
	if err := checkAgentMCPURL(address, allowLoopback); err != nil {
		return nil, err
	}
	// Tool calls may take long, so their context bounds them, not the client.
	client := agentGuardedClient(allowLoopback, 0)
	client.Transport = credential.authorize(client.Transport)
	// mcp-go's log lines name the server's address; what matters of them is in the errors returned.
	channel, err := transport.NewStreamableHTTP(address, transport.WithHTTPBasicClient(client),
		transport.WithHTTPLogger(slog.New(slog.DiscardHandler)))
	if err != nil {
		return nil, err
	}
	session := mcpclient.NewClient(channel)
	if err := session.Start(ctx); err != nil {
		return nil, fmt.Errorf("start transport: %w", err)
	}
	request := mcp.InitializeRequest{}
	request.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	request.Params.ClientInfo = mcp.Implementation{Name: "gavel", Version: "1.0.0"}
	if _, err := session.Initialize(ctx, request); err != nil {
		return nil, errors.Join(fmt.Errorf("initialize session: %w", err), session.Close())
	}
	return session, nil
}

// loopbackServer reports whether publicURL, serve's own address, is this machine: a development
// server, whose apps are on it too.
func loopbackServer(publicURL string) bool {
	u, err := url.Parse(publicURL)
	return err == nil && loopbackHost(u.Hostname())
}
