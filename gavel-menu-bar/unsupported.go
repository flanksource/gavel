//go:build !darwin || !cgo

package main

import "errors"

func runMenuBar(dashboard) error {
	return errors.New("gavel-menu-bar requires macOS and CGO_ENABLED=1")
}
