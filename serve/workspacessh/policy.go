// Package workspacessh serves private Substrate workspaces on the hosted SSH listener.
package workspacessh

import (
	"errors"
	"regexp"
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
	"pwd":      {"/bin/pwd"},
	"id":       {"/usr/bin/id"},
	"uname -m": {"/usr/bin/uname", "-m"},
}
