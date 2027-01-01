//go:build darwin || linux

// gavel-go-tool is a Go -toolexec wrapper for machine-wide tool admission.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/slots"
	"golang.org/x/sys/unix"
	"sigs.k8s.io/yaml"
)

func main() {
	if served, err := slots.ServeDaemonFromEnv(); served {
		if err != nil {
			fmt.Fprintln(os.Stderr, "gavel-go-tool:", err)
			os.Exit(1)
		}
		return
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gavel-go-tool:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("expected Go -toolexec tool path and arguments")
	}
	tool := filepath.Base(args[0])
	if (tool != "compile" && tool != "link") || (len(args) == 2 && args[1] == "-V=full") {
		return unix.Exec(args[0], args, os.Environ())
	}
	limits, err := loadLimits()
	if err != nil {
		return err
	}
	if limits.Limit(tool) == 0 {
		return unix.Exec(args[0], args, os.Environ())
	}
	cache, err := status.CacheDir()
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	request := slots.ToolRequest{Cache: cache, Tool: tool, ImportPath: os.Getenv("TOOLEXEC_IMPORTPATH"), Directory: dir, Limits: limits}
	file, err := request.Acquire(context.Background())
	if err != nil {
		return err
	}
	if _, err := unix.FcntlInt(file.Fd(), unix.F_SETFD, 0); err != nil {
		return errors.Join(err, file.Close())
	}
	return errors.Join(unix.Exec(args[0], args, os.Environ()), file.Close())
}

func loadLimits() (slots.ToolLimits, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return slots.ToolLimits{}, err
	}
	path := filepath.Join(home, ".gavel.yaml")
	data, err := os.ReadFile(path)
	// GOFLAGS also reaches builds run under another HOME, which has no limits to share.
	if errors.Is(err, os.ErrNotExist) {
		return slots.ToolLimits{}, nil
	}
	if err != nil {
		return slots.ToolLimits{}, err
	}
	var cfg struct {
		Slots slots.Config `json:"slots"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return slots.ToolLimits{}, fmt.Errorf("%s: %w", path, err)
	}
	if cfg.Slots.Go == nil || (cfg.Slots.Go.Compile == nil && cfg.Slots.Go.Link == nil) {
		return slots.ToolLimits{}, fmt.Errorf("%s: configure slots.go.compile or slots.go.link", path)
	}
	cores, err := slots.CPUs(slots.Config{Go: cfg.Slots.Go, Global: cfg.Slots.Global})
	if err != nil {
		return slots.ToolLimits{}, err
	}
	return cfg.Slots.ToolLimits(cores)
}
