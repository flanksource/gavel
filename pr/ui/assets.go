package ui

import _ "embed"

//go:embed brand/gavel-icon.svg
var faviconSVG string

//go:embed brand/gavel-logo.svg
var logoSVG string

//go:embed brand/menubar.png
var menubarPNG []byte

//go:embed brand/menubar-unread.png
var menubarUnreadPNG []byte

//go:embed brand/manifest.webmanifest
var webManifest string

//go:embed brand/apple-touch-icon.png
var appleTouchIconPNG []byte

//go:embed brand/icon-192.png
var icon192PNG []byte

//go:embed brand/icon-512.png
var icon512PNG []byte

// MenubarIconPNG returns the embedded macOS menubar icon bytes.
func MenubarIconPNG() []byte {
	return menubarPNG
}
