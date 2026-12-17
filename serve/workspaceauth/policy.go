// Package workspaceauth authorizes access to hosted workspaces.
package workspaceauth

import (
	"errors"
	"regexp"
)

var errDenied = errors.New("workspace not found or access denied")
var refPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_./-]{0,254}$`)

type Request struct {
	Op              string
	Repo, Name, Ref string
	Argv            []string
	Raw             string `json:"-"`
	Login           string `json:"-"`
}

type Policy struct {
	Worker   bool     `json:"worker,omitempty"`
	Sticky   bool     `json:"sticky,omitempty"`
	Ports    []int    `json:"ports,omitempty"`
	Create   bool     `json:"create"`
	Remove   bool     `json:"remove"`
	Exec     bool     `json:"exec"`
	Shell    bool     `json:"shell"`
	Commands []string `json:"commands"`
}

var commands = map[string][]string{
	"pwd":      {"/bin/pwd"},
	"id":       {"/usr/bin/id"},
	"uname -m": {"/usr/bin/uname", "-m"},
}
