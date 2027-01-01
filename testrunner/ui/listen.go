package testui

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
)

// ListenOptions is where Listen serves a new Server and how it announces it:
// Addr names an interface only (default 0.0.0.0) and Port its port, picked when
// 0; Wrap, when set, makes the handler served in place of the Server's own;
// Title starts the banner line Writer gets (default os.Stdout); Open opens the
// page in a browser; DevProxy serves the page from a Vite dev server.
// Listener, when set, is served instead of binding Addr (an inherited socket,
// see InheritListener); Token, when set, is required on every request and
// appended to the announced URLs as ?token=.
type ListenOptions struct {
	Addr     string
	Port     int
	Wrap     func(*Server) http.Handler
	Title    string
	Writer   io.Writer
	Open     bool
	DevProxy http.Handler
	Listener net.Listener
	Token    string
	BasePath string
	ReadOnly bool
	Runner   string
}

// Listen binds a TCP listener (or adopts opts.Listener) and serves
// a new Server on it. It returns the listener so a caller can hand it off to
// a detached child process instead of tearing the connection down and
// rebinding, and the local URL it announced.
func Listen(opts ListenOptions) (*Server, net.Listener, string, error) {
	srv := NewServer()
	if opts.DevProxy != nil {
		srv.SetDevProxy(opts.DevProxy)
	}
	srv.SetToken(opts.Token)
	if opts.BasePath != "" {
		srv.SetBasePath(opts.BasePath)
	}
	if opts.ReadOnly {
		srv.SetReadOnly()
		srv.SetTaskSource(func() []task.TaskSnapshot { return task.SnapshotAll() })
	}
	if opts.Runner != "" {
		srv.ensureMetadataLocked().Runner = opts.Runner
	}
	listener, addr, err := listenerFor(opts)
	if err != nil {
		return nil, nil, "", err
	}
	url, networkURL := URLs(addr, listener.Addr().(*net.TCPAddr).Port)
	url, networkURL = WithToken(url, opts.Token), WithToken(networkURL, opts.Token)

	handler := srv.Handler()
	if opts.Wrap != nil {
		handler = opts.Wrap(srv)
	}
	go http.Serve(listener, handler) //nolint:errcheck

	time.Sleep(100 * time.Millisecond)
	writer := opts.Writer
	if writer == nil {
		writer = os.Stdout
	}
	if _, err := fmt.Fprintln(writer, Banner(opts.Title, url, networkURL)); err != nil {
		listener.Close() //nolint:errcheck
		return nil, nil, "", fmt.Errorf("announce %s: %w", opts.Title, err)
	}
	if opts.Open {
		if err := OpenBrowser(url); err != nil {
			logger.Warnf("open %s in a browser: %v", opts.Title, err)
		}
	}
	return srv, listener, url, nil
}

// listenerFor is the listener Listen serves and the interface its URLs name:
// opts.Listener as bound, else a new one on opts.Addr and opts.Port.
func listenerFor(opts ListenOptions) (net.Listener, string, error) {
	if opts.Listener != nil {
		tcp, ok := opts.Listener.Addr().(*net.TCPAddr)
		if !ok {
			return nil, "", errors.Join(fmt.Errorf("start %s: inherited listener %s is not TCP", opts.Title, opts.Listener.Addr()), opts.Listener.Close())
		}
		if tcp.IP.IsUnspecified() {
			return opts.Listener, "0.0.0.0", nil
		}
		return opts.Listener, tcp.IP.String(), nil
	}
	addr := opts.Addr
	if addr == "" {
		addr = "0.0.0.0"
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(addr, strconv.Itoa(opts.Port)))
	if err != nil {
		return nil, "", fmt.Errorf("start %s on --addr %q (an interface, without a port), port %d: %w", opts.Title, addr, opts.Port, err)
	}
	return listener, addr, nil
}

// InheritListener adopts the listening socket a parent process passed as fd
// (e.g. fd 3 via exec.Cmd.ExtraFiles). It fails loud: the parent has already
// announced this socket's URL, so binding another would leave it dead.
func InheritListener(fd int) (net.Listener, error) {
	if fd <= 0 {
		return nil, fmt.Errorf("adopt inherited listener: invalid fd %d", fd)
	}
	f := os.NewFile(uintptr(fd), fmt.Sprintf("gavel-ui-listener-fd-%d", fd))
	if f == nil {
		return nil, fmt.Errorf("adopt inherited listener fd=%d: not an open file", fd)
	}
	l, err := net.FileListener(f)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("adopt inherited listener fd=%d: %w", fd, err), f.Close())
	}
	// net.FileListener dup's the fd; our copy is no longer needed.
	if err := f.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("close inherited fd=%d after adopting it: %w", fd, err), l.Close())
	}
	return l, nil
}

// NoBrowserEnv, when true, stops OpenBrowser launching a browser. Unset, a
// test binary never launches one; "0" re-enables it there. gavel test sets it
// on every test process it starts so a gavel those tests run inherits it.
const NoBrowserEnv = "GAVEL_NO_BROWSER"

// OpenBrowser opens url in the desktop's browser, unless NoBrowserEnv or a
// test run suppresses it.
func OpenBrowser(url string) error {
	suppressed, err := browserSuppressed()
	if err != nil {
		return err
	}
	if suppressed {
		logger.Infof("not opening browser for %s (%s or test run)", url, NoBrowserEnv)
		return nil
	}
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start"}
	case "darwin":
		cmd = "open"
	default:
		cmd = "xdg-open"
	}
	args = append(args, url)
	if err := exec.Command(cmd, args...).Start(); err != nil {
		return fmt.Errorf("open %s with %s: %w", url, cmd, err)
	}
	return nil
}

func browserSuppressed() (bool, error) {
	value := os.Getenv(NoBrowserEnv)
	if value == "" {
		return testing.Testing(), nil
	}
	suppressed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s=%q: want true or false: %w", NoBrowserEnv, value, err)
	}
	return suppressed, nil
}

// URLs are the URLs a server bound to host:port answers on: local, for a
// browser on this machine, and network, the private IP a wildcard bind also
// answers on ("" for any other bind).
func URLs(host string, port int) (local, network string) {
	p := strconv.Itoa(port)
	local = "http://" + net.JoinHostPort(LocalHost(host), p)
	if host != "0.0.0.0" && host != "::" {
		return local, ""
	}
	ip := firstNonLoopbackIPv4()
	if ip == "" {
		logger.Warnf("--addr=%s but no non-loopback IPv4 interface found; announcing localhost only", host)
		return local, ""
	}
	return local, "http://" + net.JoinHostPort(ip, p)
}

// Banner formats the "<label> at <url>" line, appending the network URL when
// the server is reachable from other hosts.
func Banner(label, local, network string) string {
	if network == "" {
		return label + " at " + local
	}
	return fmt.Sprintf("%s at %s (network: %s)", label, local, network)
}

// LocalHost picks the hostname a browser or the native macOS menu-bar webview
// on this machine should load from. It must reach gavel over loopback:
// WKWebView blocks cleartext HTTP to non-loopback hosts under App Transport
// Security (which would render a blank popover), and a private IP is fragile
// across VPN/offline state. So every loopback/wildcard bind resolves to
// "localhost". An explicit interface (the user pinned --addr to one NIC) is
// kept as-is since that is the only address the server listens on.
func LocalHost(requested string) string {
	switch requested {
	case "", "0.0.0.0", "::", "localhost", "127.0.0.1", "::1":
		return "localhost"
	default:
		return requested
	}
}

func firstNonLoopbackIPv4() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		logger.Warnf("net.InterfaceAddrs failed: %v", err)
		return ""
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() || ipnet.IP.IsLinkLocalUnicast() {
			continue
		}
		v4 := ipnet.IP.To4()
		if v4 == nil {
			continue
		}
		return v4.String()
	}
	return ""
}
