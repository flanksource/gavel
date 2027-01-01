// Tests how serve calls an app's MCP server, whose address the app chose: only at public addresses,
// checked when it connects, without redirects, and within bounds on what the server answers.
package ui

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/flanksource/captain/pkg/api"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/dns/dnsmessage"
)

func TestAgentMCPURLIsAPublicHTTPSAddress(t *testing.T) {
	for _, good := range []string{"https://app.example.com/mcp", "https://app.example.com:8443/mcp?tenant=1", "https://93.184.216.34/mcp"} {
		assert.NoError(t, checkAgentMCPURL(good, false), good)
	}
	for _, bad := range []string{
		"", "app.example.com/mcp", "http://app.example.com/mcp", "ftp://app.example.com", "https:///mcp", "https://user:pass@app.example.com/mcp",
		"https://app.example.com/mcp#x", "https://app.example.com/mcp#", "https://app.example.com/\nmcp", "https://аpp.example.com/mcp", "https://app.example.com/" + strings.Repeat("x", 2048),
		"https://localhost/mcp", "http://localhost/mcp", "https://127.0.0.1/mcp", "https://[::1]/mcp", "https://[::ffff:10.0.0.1]/mcp", "https://10.0.0.1/mcp",
		"https://192.168.1.1/mcp", "https://169.254.169.254/latest", "https://[fe80::1]/mcp", "https://[fd00::1]/mcp", "https://0.0.0.0/mcp", "https://100.64.0.1/mcp", "https://[64:ff9b::a9fe:a9fe]/mcp",
	} {
		assert.Error(t, checkAgentMCPURL(bad, false), bad)
	}
	assert.NoError(t, checkAgentMCPURL("http://localhost:8088/mcp", true), "on a development server")
	assert.Error(t, checkAgentMCPURL("http://app.example.com/mcp", true), "http is for this machine only")
	assert.Error(t, checkAgentMCPURL("https://10.0.0.1/mcp", true))

	assert.True(t, loopbackServer("http://localhost:9092"))
	assert.False(t, loopbackServer("https://gavel.example.com"))
}

// resolveTo answers every DNS lookup of the test with addresses.
func resolveTo(t *testing.T, addresses ...string) {
	t.Helper()
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	go func() {
		buffer := make([]byte, 1500)
		for {
			n, from, err := conn.ReadFrom(buffer)
			if err != nil {
				return
			}
			var message dnsmessage.Message
			if message.Unpack(buffer[:n]) != nil || len(message.Questions) == 0 {
				continue
			}
			question := message.Questions[0]
			answer := dnsmessage.Message{Header: dnsmessage.Header{ID: message.ID, Response: true, RecursionAvailable: true}, Questions: message.Questions}
			for _, address := range addresses {
				if ip := netip.MustParseAddr(address); ip.Is4() && question.Type == dnsmessage.TypeA {
					answer.Answers = append(answer.Answers, dnsmessage.Resource{
						Header: dnsmessage.ResourceHeader{Name: question.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}, Body: &dnsmessage.AResource{A: ip.As4()},
					})
				}
			}
			if packed, err := answer.Pack(); err == nil {
				_, _ = conn.WriteTo(packed, from)
			}
		}
	}()
	previous := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp", conn.LocalAddr().String())
	}}
	t.Cleanup(func() { net.DefaultResolver = previous })
}

func TestAgentToolsAreNeverCalledAtPrivateAddresses(t *testing.T) {
	var reached atomic.Int64
	inside := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
	t.Cleanup(inside.Close)
	inside.Config.ErrorLog = nil
	inner, err := url.Parse(inside.URL)
	require.NoError(t, err)
	address := "https://rebind.example.com:" + inner.Port() + "/mcp"
	require.NoError(t, checkAgentMCPURL(address, false), "its text gives nothing away")
	for name, addresses := range map[string][]string{
		"this machine": {"127.0.0.1"}, "a private network": {"10.1.2.3"}, "cloud metadata": {"169.254.169.254"}, "shared address space": {"100.64.0.1"},
		"a public address and a private one": {"93.184.216.34", "127.0.0.1"}, "a reserved block": {"198.18.0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			resolveTo(t, addresses...)
			_, err := connectAgentTools(t.Context(), address, bearerToken(agentMCPToken), false)
			require.Error(t, err)
			assert.Regexp(t, "refuses|not a public address", err.Error())
			assert.NotContains(t, err.Error(), agentMCPToken)
		})
	}
	assert.Zero(t, reached.Load())
	for _, address := range []string{"127.0.0.1:443", "[::1]:443", "10.0.0.1:443", "[::ffff:169.254.169.254]:443", "[64:ff9b::7f00:1]:443"} {
		assert.Error(t, agentDialControl(false)("tcp", address, nil), "%s, had DNS changed after the first check", address)
	}
	assert.NoError(t, agentDialControl(false)("tcp", "93.184.216.34:443", nil))
}

func TestAgentToolsFollowNoRedirect(t *testing.T) {
	var reached atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
	t.Cleanup(target.Close)
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		app := httptest.NewServer(http.RedirectHandler(target.URL+"/mcp", status))
		_, err := connectAgentTools(t.Context(), app.URL+"/mcp", bearerToken(agentMCPToken), true)
		app.Close()
		assert.ErrorContains(t, err, "redirect", "%d", status)
	}
	assert.Zero(t, reached.Load())
}

// toolServer serves tools over MCP on this machine, each answering with answer.
func toolServer(t *testing.T, answer string, tools ...mcp.Tool) string {
	t.Helper()
	s := server.NewMCPServer("app", "1", server.WithToolCapabilities(false))
	for _, tool := range tools {
		s.AddTool(tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(answer), nil
		})
	}
	served := httptest.NewServer(server.NewStreamableHTTPServer(s, server.WithStateLess(true), server.WithDisableLocalhostProtection(true)))
	t.Cleanup(served.Close)
	return served.URL + "/mcp"
}

func TestAgentToolsAreBounded(t *testing.T) {
	expanded, err := connectAgentTools(t.Context(), toolServer(t, strings.Repeat("x", agentToolResultMax/2), mcp.NewTool("read")), bearerToken("x"), true)
	require.NoError(t, err)
	defer expanded.Close()
	_, err = expanded.definitions[0].Handler(t.Context(), nil)
	assert.ErrorContains(t, err, "more than 1048576 bytes")

	toolsWithSecret := agentTools{credential: bearerToken("private")}
	def, _, err := toolsWithSecret.expose(mcp.NewTool("lookup", mcp.WithDescription("use private"), mcp.WithString("query", mcp.Description("private"))))
	require.NoError(t, err)
	assert.Equal(t, "use [redacted]", def.Description)
	assert.NotContains(t, fmt.Sprint(def.InputSchema), "private")
	_, _, err = toolsWithSecret.expose(mcp.NewTool("lookup_private"))
	assert.ErrorIs(t, err, errAgentTools)

	var many []mcp.Tool
	for i := range agentToolsMax + 1 {
		many = append(many, mcp.NewTool(fmt.Sprintf("tool_%d", i)))
	}
	for name, test := range map[string]struct {
		tools []mcp.Tool
		want  string
	}{
		"too many":          {many, "more than 256"},
		"a long text":       {[]mcp.Tool{mcp.NewTool("a", mcp.WithDescription(strings.Repeat("x", agentToolDescriptionMax+1)))}, "a description over"},
		"a large schema":    {[]mcp.Tool{mcp.NewTool("a", mcp.WithString("q", mcp.Description(strings.Repeat("x", agentToolSchemaMax))))}, "a schema over"},
		"an odd name":       {[]mcp.Tool{mcp.NewTool("a b")}, "a tool name must match"},
		"an endless answer": {[]mcp.Tool{mcp.NewTool("a", mcp.WithDescription(strings.Repeat("x", agentMCPResponseMax)))}, "more than 4194304 bytes"},
	} {
		_, err := connectAgentTools(t.Context(), toolServer(t, "", test.tools...), bearerToken(agentMCPToken), true)
		assert.ErrorContains(t, err, test.want, name)
	}

	tools, err := connectAgentTools(t.Context(), toolServer(t, strings.Repeat("x", agentToolResultMax+1), mcp.NewTool("a", mcp.WithString("q", mcp.Required()))), bearerToken(agentMCPToken), true)
	require.NoError(t, err)
	defer tools.Close()
	require.Len(t, tools.definitions, 1)
	assert.Equal(t, api.ToolPolicyAllow, tools.definitions[0].DefaultPermission)
	assert.Equal(t, []any{"q"}, tools.definitions[0].InputSchema["required"])
	_, err = tools.definitions[0].Handler(t.Context(), nil)
	assert.ErrorContains(t, err, "a answered with more than 1048576 bytes")
}
