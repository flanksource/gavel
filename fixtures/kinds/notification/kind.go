// Package notification implements the `kind: notification` fixture step: a
// message sent through commons-db's notification sender to the channel a
// connection names, such as Slack, Teams, email or a webhook.
package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/mail"
	"github.com/flanksource/commons-db/notification"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
)

func init() { fixtures.RegisterKind(Kind{}) }

// Kind is the `notification` fixture step kind.
type Kind struct{}

var _ fixtures.HostKind = Kind{}

func (Kind) Name() string { return "notification" }
func (Kind) Icon() string { return "bell" }

// RunsOnHost keeps the channel's credential here, whatever runsOn says.
func (Kind) RunsOnHost() {}

func (Kind) Schema() json.RawMessage {
	return json.RawMessage(`{
  "type": "object", "additionalProperties": false, "required": ["connection", "message"],
  "description": "Send a message to the channel a connection names. Credentials the fixture was given are redacted from it.",
  "properties": {
    "connection": {
      "description": "The channel: a Slack, Teams, Discord, Mattermost, Telegram, ntfy, Pushbullet, Pushover, email or webhook connection.",
      "oneOf": [
        {"type": "string", "minLength": 1, "format": "connection", "title": "Connection"},
        {"type": "object", "title": "Inline spec"}
      ]
    },
    "title": {"type": "string", "description": "Title, or an email's subject."},
    "message": {"type": "string", "minLength": 1, "description": "The message, as the channel formats it: an email's is HTML."},
    "properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Options of the channel, such as channel for Slack or to for email. A key may name its channel (slack.channel), and is left out for the others."},
    "attachments": {"type": "array", "items": {"type": "string", "minLength": 1}, "description": "Files to attach, relative to the step's directory. Email only: any other channel refuses them."}
  }
}`)
}

type config struct {
	Connection  any               `json:"connection"`
	Title       string            `json:"title"`
	Message     string            `json:"message"`
	Properties  map[string]string `json:"properties"`
	Attachments []string          `json:"attachments"`
}

func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	cfg, err := fixtures.KindConfig[config](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if strings.TrimSpace(cfg.Message) == "" {
		return fixtures.StepOutcome{}, fmt.Errorf("notification step %s: message is empty", step.Spec.ID)
	}
	connections, err := dbconn.StepConnections(ctx, step, dbconn.Options{})
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	resolved, err := connections.Resolve(cfg.Connection)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	attachments, err := attach(step.WorkDir, cfg.Attachments)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	// The sender takes a connection's name, not a reference to it.
	name := strings.TrimPrefix(resolved.Ref, "connection://")
	sent, err := notification.NewSender().Send(resolved.Context, name, notification.Message{
		Title: step.Scrub(cfg.Title), Body: step.Scrub(cfg.Message), Properties: cfg.Properties, Attachments: attachments,
	})
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("notify %s: %w", resolved.Connection.Name, err)
	}
	return fixtures.StepOutcome{
		Result:  fixtures.FixtureResult{Status: task.StatusPASS, Stdout: strings.TrimSpace(cfg.Title + "\n" + cfg.Message)},
		Outputs: map[string]any{"connection": resolved.Connection.Name, "channel": sent.Channel, "attached": sent.Attached},
	}, nil
}

func attach(dir string, paths []string) ([]mail.Attachment, error) {
	attachments := make([]mail.Attachment, 0, len(paths))
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("attachment: %w", err)
		}
		contentType := mime.TypeByExtension(filepath.Ext(path))
		if contentType == "" {
			contentType = http.DetectContentType(content)
		}
		attachments = append(attachments, mail.Attachment{Filename: filepath.Base(path), ContentType: contentType, Content: content})
	}
	return attachments, nil
}
