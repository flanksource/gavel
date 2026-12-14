package provision

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	systemUnit = "gavel-ssh.service"
	// defaultServePort is gavel ssh serve's --port default.
	defaultServePort = 2222
)

// SystemServicePort parses the systemctl show lines of preflightScript's
// output: the port an active root gavel-ssh.service serves, or 0 when it is not active.
func SystemServicePort(out string) (int, error) {
	active, execStart := false, ""
	for line := range strings.SplitSeq(out, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "ActiveState":
			active = value == "active"
		case "ExecStart":
			execStart = value
		}
	}
	if !active {
		return 0, nil
	}
	return servicePort(systemUnit, execStart)
}

func servicePort(unit, execStart string) (int, error) {
	fields := strings.Fields(execStart)
	for i, field := range fields {
		raw, ok := strings.CutPrefix(field, "--port=")
		if !ok && field == "--port" && i+1 < len(fields) {
			raw, ok = fields[i+1], true
		}
		if ok {
			port, err := strconv.Atoi(raw)
			if err != nil {
				return 0, fmt.Errorf("%s ExecStart --port %q: %w", unit, raw, err)
			}
			return port, nil
		}
	}
	return defaultServePort, nil
}

func (pre Preflight) checkProxy(port int, system bool) error {
	if pre.ProxyPort != 0 && pre.ProxyPort == port {
		return fmt.Errorf("gavel-proxy-ssh.service manages port %d: use gavel-proxy install", port)
	}
	if system && pre.ProxyUsesSystemBinary {
		return fmt.Errorf("gavel-proxy-ssh.service uses %s: use gavel-proxy install", systemBinary)
	}
	return nil
}

const portConflictQuestion = "Use the system service [s], install a user-level service on another port [enter the port], or abort [a]? [s]"

// resolvePortConflict is add's preflight question for a user-level runner: when the root
// gavel-ssh.service already serves opts.Port, a user service could never bind
// it and the handshake would reach the system service's host key. On a
// terminal it offers switching opts to --system or to another port; otherwise
// it fails naming both.
func (p *Provisioner) resolvePortConflict(pre Preflight, opts *AddOptions, selected map[string]bool) error {
	if opts.System || !selected[StepInstall] && !selected[StepHostKey] || pre.SystemServicePort != opts.Port {
		return nil
	}
	conflict := fmt.Errorf("port %d on %s is served by the system %s, so a user-level service cannot listen on it: rerun with --system to use the system service, or with --port <free port> to install a user-level service beside it",
		opts.Port, opts.Target, systemUnit)
	if p.Prompter == nil || opts.DryRun {
		return conflict
	}
	if _, err := fmt.Fprintf(p.Stderr, "Port %d on %s is already served by the system %s.\n", opts.Port, opts.Target, systemUnit); err != nil {
		return err
	}
	answer, err := p.Prompter.Ask(portConflictQuestion)
	if err != nil {
		return fmt.Errorf("ask how to resolve the port conflict: %w", err)
	}
	switch strings.ToLower(answer) {
	case "", "s":
		opts.System = true
		return nil
	case "a":
		return conflict
	}
	other, err := strconv.Atoi(answer)
	if err != nil || other < 1 || other > 65535 || other == opts.Port {
		return fmt.Errorf("answer %q: want s, a, or a port other than %d (1-65535)", answer, opts.Port)
	}
	opts.Port = other
	return nil
}
