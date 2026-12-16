// Package workspacessh serves private Substrate workspaces on the hosted SSH listener.
package workspacessh

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

var errDenied = errors.New("workspace not found or access denied")
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
var refPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_./-]{0,254}$`)

type Request struct {
	Op              string
	Repo, Name, Ref string
	Argv            []string
	Raw             string `json:"-"`
	Login           string `json:"-"`
}

type Policy struct {
	Create   bool     `json:"create"`
	Remove   bool     `json:"remove"`
	Exec     bool     `json:"exec"`
	Shell    bool     `json:"shell"`
	Commands []string `json:"commands"`
}

var commands = map[string][]string{
	"pwd":      {"/usr/bin/pwd"},
	"id":       {"/usr/bin/id"},
	"uname -m": {"/usr/bin/uname", "-m"},
}

func (p Policy) command(r Request, shell string) ([]string, error) {
	if shell != "bash" && shell != "zsh" {
		return nil, errors.New("invalid workspace shell from CSI node")
	}
	argv, err := p.authorize(r)
	if err != nil || argv != nil {
		return argv, err
	}
	if r.Op == "shell" {
		return []string{"/bin/" + shell, "-i"}, nil
	}
	return []string{"/bin/" + shell, "-c", r.Raw}, nil
}

// A nil argv on success means the command needs the shell selected by the CSI node.
func (p Policy) authorize(r Request) ([]string, error) {
	switch r.Op {
	case "shell":
		if p.Shell && len(r.Argv) == 0 && r.Raw == "" {
			return nil, nil
		}
	case "exec":
		if p.Exec {
			if len(r.Argv) > 0 {
				return r.Argv, nil
			}
			if r.Raw != "" {
				return nil, nil
			}
		}
		for _, name := range p.Commands {
			argv, ok := commands[name]
			if ok && (r.Raw == name || slices.Equal(r.Argv, strings.Split(name, " "))) {
				return slices.Clone(argv), nil
			}
		}
	}
	return nil, errDenied
}
