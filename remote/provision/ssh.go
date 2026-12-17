// Package provision installs, updates and removes `gavel ssh serve` runners
// over the user's own OpenSSH, so ~/.ssh/config, the agent and jump hosts are
// honoured while the runner's gavel port is not up yet.
package provision

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/sshkeys"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Command is one local command: its argv, its stdin, and, for a long-running
// one, OnLine, which receives each stdout and stderr line as it is written.
// An Interactive command, such as ssh-keygen asking for a passphrase, runs
// attached to the terminal instead, so it takes no Stdin, OnLine or Output.
type Command struct {
	Name        string
	Args        []string
	Stdin       io.Reader
	OnLine      func(line string)
	Output      runnerapi.ToolOutput
	Interactive bool
}

// Runner runs one local command. Every ssh, scp, make and ssh-add call goes
// through it, so tests assert the exact argv without a network.
type Runner interface {
	Run(ctx context.Context, cmd Command) ([]byte, error)
}

// ExecRunner runs commands with os/exec and returns their whole stdout,
// streaming the output lines to Command.OnLine when it is set.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, command Command) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command.Name, command.Args...)
	if command.Interactive {
		return nil, runInteractive(cmd, command)
	}
	cmd.Stdin = command.Stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if command.OnLine != nil {
		// One writer per stream, so a partial line on one is never joined to the other's.
		outLines, errLines := &remote.LineWriter{Emit: command.OnLine}, &remote.LineWriter{Emit: command.OnLine}
		defer outLines.Flush()
		defer errLines.Flush()
		cmd.Stdout, cmd.Stderr = io.MultiWriter(&stdout, outLines), io.MultiWriter(&stderr, errLines)
	}
	command.Output.Tee(cmd)
	if err := cmd.Run(); err != nil {
		return stdout.Bytes(), fmt.Errorf("%s: %w: %s", shellJoin(append([]string{command.Name}, command.Args...)), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// runInteractive runs cmd on this process's terminal.
func runInteractive(cmd *exec.Cmd, command Command) error {
	line := shellJoin(append([]string{command.Name}, command.Args...))
	if command.Stdin != nil || command.OnLine != nil || command.Output != nil {
		return fmt.Errorf("%s: an interactive command runs on the terminal and takes no Stdin, OnLine or Output", line)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", line, err)
	}
	return nil
}

// Target is the bootstrap ssh destination. A zero Port leaves the port to ~/.ssh/config.
type Target struct {
	User string
	Host string
	Port int
}

// ParseTarget parses [user@]host[:port]; an IPv6 host with a port is bracketed.
func ParseTarget(raw string) (Target, error) {
	var t Target
	rest := raw
	if at := strings.LastIndex(rest, "@"); at >= 0 {
		t.User, rest = rest[:at], rest[at+1:]
		if t.User == "" {
			return Target{}, fmt.Errorf("ssh target %q: empty user before '@'", raw)
		}
	}
	t.Host = rest
	if strings.Contains(rest, ":") {
		host, port, err := net.SplitHostPort(rest)
		if err != nil {
			return Target{}, fmt.Errorf("ssh target %q: want [user@]host[:port]: %w", raw, err)
		}
		if t.Port, err = strconv.Atoi(port); err != nil || t.Port < 1 || t.Port > 65535 {
			return Target{}, fmt.Errorf("ssh target %q: invalid port %q", raw, port)
		}
		t.Host = host
	}
	if t.Host == "" || strings.HasPrefix(t.Host, "-") || strings.ContainsAny(t.Host, " /@") {
		return Target{}, fmt.Errorf("ssh target %q: invalid host %q", raw, t.Host)
	}
	if strings.HasPrefix(t.User, "-") || strings.ContainsAny(t.User, " :/") {
		return Target{}, fmt.Errorf("ssh target %q: invalid user %q", raw, t.User)
	}
	return t, nil
}

func (t Target) String() string {
	dest := t.destination()
	if t.Port != 0 {
		return dest + ":" + strconv.Itoa(t.Port)
	}
	return dest
}

func (t Target) destination() string {
	if t.User == "" {
		return t.Host
	}
	return t.User + "@" + t.Host
}

// SSH runs commands on and uploads files to a Target with the system ssh/scp.
type SSH struct {
	Runner Runner
	Target Target
	// ConfigFile is passed as `-F`, replacing ~/.ssh/config; "" keeps the default.
	ConfigFile string
}

// args is the ssh/scp option prefix; portFlag is -p for ssh and -P for scp.
func (s SSH) args(portFlag string, batch bool) []string {
	var args []string
	if s.ConfigFile != "" {
		args = append(args, "-F", s.ConfigFile)
	}
	if batch {
		args = append(args, "-o", "BatchMode=yes")
	}
	if s.Target.Port != 0 {
		args = append(args, portFlag, strconv.Itoa(s.Target.Port))
	}
	return args
}

// Exec runs argv on the target; each argument is shell-quoted for the remote login shell.
func (s SSH) Exec(ctx context.Context, argv []string, stdin io.Reader) ([]byte, error) {
	return s.Runner.Run(ctx, Command{Name: "ssh", Args: append(s.args("-p", true), s.Target.destination(), shellJoin(argv)), Stdin: stdin})
}

// Resolve asks `ssh -G` which hostname, user and port the target stands for
// through the ssh config, so an alias becomes an address gavel's own ssh
// client can dial.
func (s SSH) Resolve(ctx context.Context) (Target, error) {
	out, err := s.Runner.Run(ctx, Command{Name: "ssh", Args: append(s.args("-p", false), "-G", s.Target.destination())})
	if err != nil {
		return Target{}, fmt.Errorf("resolve %s with ssh -G: %w", s.Target, err)
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), " "); ok && values[key] == "" {
			values[key] = value
		}
	}
	resolved := Target{User: values["user"], Host: values["hostname"]}
	resolved.Port, err = strconv.Atoi(values["port"])
	if err != nil || resolved.User == "" || resolved.Host == "" {
		return Target{}, fmt.Errorf("resolve %s: ssh -G printed no hostname, user and port: %q", s.Target, out)
	}
	return resolved, nil
}

// Upload copies local to remotePath on the target.
func (s SSH) Upload(ctx context.Context, local, remotePath string) error {
	args := s.args("-P", true)
	host := s.Target.Host
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if s.Target.User != "" {
		host = s.Target.User + "@" + host
	}
	_, err := s.Runner.Run(ctx, Command{Name: "scp", Args: append(args, local, host+":"+remotePath)})
	return err
}

// ReplaceKnownHost writes `<host> <key>` for host:port to the known_hosts file
// at path, dropping any earlier line for that host:port. The file is created 0600.
func ReplaceKnownHost(path, host string, port int, keyLine string) error {
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(keyLine))
	if err != nil {
		return fmt.Errorf("runner host key %q: %w", strings.TrimSpace(keyLine), err)
	}
	address := knownhosts.Normalize(net.JoinHostPort(host, strconv.Itoa(port)))
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var kept []string
	for _, line := range strings.Split(strings.TrimRight(string(existing), "\n"), "\n") {
		if line != "" && !namesAddress(line, address) {
			kept = append(kept, line)
		}
	}
	kept = append(kept, knownhosts.Line([]string{address}, key))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(kept, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// namesAddress reports whether a known_hosts line's host list names address.
func namesAddress(line, address string) bool {
	return slices.Contains(strings.Split(strings.Fields(line + " ")[0], ","), address)
}

// KnownHostCurrent reports whether the known_hosts file at path already holds
// exactly ReplaceKnownHost's line for host:port and keyLine, and no other
// line for that host:port; a missing file holds none.
func KnownHostCurrent(path, host string, port int, keyLine string) (bool, error) {
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(keyLine))
	if err != nil {
		return false, fmt.Errorf("runner host key %q: %w", strings.TrimSpace(keyLine), err)
	}
	address := knownhosts.Normalize(net.JoinHostPort(host, strconv.Itoa(port)))
	existing, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var matching []string
	for _, line := range strings.Split(string(existing), "\n") {
		if line != "" && namesAddress(line, address) {
			matching = append(matching, line)
		}
	}
	return len(matching) == 1 && matching[0] == knownhosts.Line([]string{address}, key), nil
}

// ClientKey is the public key authorized on a runner and the identity the
// runner config names for it ("" when the key lives in ssh-agent). A Planned
// key is one a dry run would create at Identity; it has no PublicKey yet.
type ClientKey struct {
	PublicKey string
	Identity  string
	Planned   bool
}

// Describe names the key by fingerprint and comment, and where it was found.
func (k ClientKey) Describe() (string, error) {
	key, comment, _, _, err := ssh.ParseAuthorizedKey([]byte(k.PublicKey))
	if err != nil {
		return "", fmt.Errorf("client public key %q: %w", k.PublicKey, err)
	}
	source := "the first ssh-agent key"
	if k.Identity != "" {
		source = k.Identity + ".pub"
	}
	return strings.TrimSpace(ssh.FingerprintSHA256(key)+" "+comment) + " from " + source, nil
}

// ErrNoClientKey is returned when no public key can be found to authorize.
var ErrNoClientKey = errors.New("no client public key")

// FindClientKey reads <identity>.pub, else ~/.ssh/id_ed25519.pub, else the
// first ssh-agent key; it fails when there is none.
func FindClientKey(ctx context.Context, runner Runner, home, identity string) (ClientKey, error) {
	if identity != "" {
		// The identity is saved in ~/.gavel.yaml, read later from any directory.
		path, err := filepath.Abs(expandHome(home, identity))
		if err != nil {
			return ClientKey{}, fmt.Errorf("--identity %s: %w", identity, err)
		}
		data, err := os.ReadFile(path + ".pub")
		if err != nil {
			return ClientKey{}, fmt.Errorf("public key for --identity: %w", err)
		}
		line := strings.TrimSpace(string(data))
		if _, err := sshkeys.Parse(line); err != nil {
			return ClientKey{}, fmt.Errorf("--identity %s.pub: %w; %s", path, err, newKeyHint)
		}
		return ClientKey{PublicKey: line, Identity: path}, nil
	}
	defaultKey := filepath.Join(home, ".ssh", "id_ed25519")
	if data, err := os.ReadFile(defaultKey + ".pub"); err == nil {
		return ClientKey{PublicKey: strings.TrimSpace(string(data)), Identity: defaultKey}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return ClientKey{}, err
	}
	out, err := runner.Run(ctx, Command{Name: "ssh-add", Args: []string{"-L"}})
	if err != nil {
		return ClientKey{}, fmt.Errorf("%w: no --identity, no %s.pub, and ssh-add -L failed: %w; %s", ErrNoClientKey, defaultKey, err, newKeyHint)
	}
	return firstAcceptedAgentKey(string(out), defaultKey)
}

const newKeyHint = "create an accepted key with ssh-keygen -t ed25519 (or pass --identity <key> for an ed25519, ecdsa or ssh-rsa >= 3072-bit key)"

// firstAcceptedAgentKey picks the first ssh-add -L key the runner accepts (sshkeys.Parse),
// naming every refused key when none is accepted.
func firstAcceptedAgentKey(out, defaultKey string) (ClientKey, error) {
	var refused []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		if _, err := sshkeys.Parse(line); err != nil {
			refused = append(refused, agentKeyName(line)+": "+err.Error())
			continue
		}
		return ClientKey{PublicKey: line}, nil
	}
	if len(refused) == 0 {
		return ClientKey{}, fmt.Errorf("%w: no --identity, no %s.pub, and ssh-agent has no keys; %s", ErrNoClientKey, defaultKey, newKeyHint)
	}
	return ClientKey{}, fmt.Errorf("%w: no --identity, no %s.pub, and the runner refuses every ssh-agent key (%s); %s",
		ErrNoClientKey, defaultKey, strings.Join(refused, "; "), newKeyHint)
}

// agentKeyName is an ssh-add -L line's comment, else its key type.
func agentKeyName(line string) string {
	fields := strings.Fields(line)
	if len(fields) > 2 {
		return strings.Join(fields[2:], " ")
	}
	return fields[0]
}

func expandHome(home, path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return path
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

func shellQuote(value string) string {
	if shellSafe.MatchString(value) {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func shellJoin(argv []string) string {
	quoted := make([]string, len(argv))
	for i, arg := range argv {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}
