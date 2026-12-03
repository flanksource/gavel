package service

import (
	"bytes"
	"fmt"
	"text/template"
)

type plistData struct {
	Label            string
	ProgramArguments []string
	WorkingDirectory string
	LogFile          string
	Env              map[string]string
}

// launchdTemplate is kept minimal on purpose. KeepAlive w/ SuccessfulExit=false
// restarts the service only when it crashes, not when it exits cleanly from a
// subsequent stop. RunAtLoad makes it start on launchctl load and at login.
const launchdTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>{{.Label}}</string>
  <key>ProgramArguments</key>
  <array>
  {{- range .ProgramArguments}}
    <string>{{.}}</string>
  {{- end}}
  </array>
  <key>WorkingDirectory</key><string>{{.WorkingDirectory}}</string>
  {{- if .Env}}
  <key>EnvironmentVariables</key>
  <dict>
  {{- range $name, $value := .Env}}
    <key>{{html $name}}</key><string>{{html $value}}</string>
  {{- end}}
  </dict>
  {{- end}}
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key>
  <dict>
    <key>SuccessfulExit</key><false/>
  </dict>
  <key>StandardOutPath</key><string>{{.LogFile}}</string>
  <key>StandardErrorPath</key><string>{{.LogFile}}</string>
  <key>ProcessType</key><string>Background</string>
</dict>
</plist>
`

func renderPlist(spec Spec, inv invocation) (string, error) {
	t, err := template.New("plist").Parse(launchdTemplate)
	if err != nil {
		return "", fmt.Errorf("parse plist template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, plistData{
		Label:            spec.Label,
		ProgramArguments: userShellInvocation(spec, inv),
		WorkingDirectory: inv.Home,
		LogFile:          spec.LogPath,
		Env:              spec.Env,
	}); err != nil {
		return "", fmt.Errorf("render plist template: %w", err)
	}
	return buf.String(), nil
}
