package serve

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

// pushStep is one command a push runs on its checkout.
type pushStep struct {
	Label string
	Args  []string
}

// planPush turns a push's jobs into commands: ssh.cmd alone when the pushed
// repository sets it, else each job's ssh.test or ssh.lint template, else
// `gavel test` or `gavel lint` with the job's selectors.
func planPush(push remote.PushRequest, ssh verify.SSHConfig, gavelPath, dir string) ([]pushStep, error) {
	if ssh.Cmd != "" {
		switch {
		case ssh.Test != "" || ssh.Lint != "":
			return nil, fmt.Errorf("%s sets ssh.cmd with ssh.test or ssh.lint: keep ssh.cmd, or move it into ssh.test and ssh.lint", verify.GavelConfigFileName)
		case push.Steered:
			return nil, fmt.Errorf("%s sets ssh.cmd, which takes no gavel.* push options: use ssh.test and ssh.lint templates to steer a push", verify.GavelConfigFileName)
		}
		return []pushStep{{Label: "ssh.cmd: " + ssh.Cmd, Args: []string{"bash", "-c", ssh.Cmd}}}, nil
	}
	steps := make([]pushStep, 0, len(push.Kinds))
	for _, job := range push.Jobs() {
		tmpl := map[string]string{remote.KindTest: ssh.Test, remote.KindLint: ssh.Lint}[job.Kind]
		if tmpl == "" {
			args := append([]string{gavelPath, job.Kind, "--work-dir", dir, "--no-progress"}, selectorArgs(job)...)
			steps = append(steps, pushStep{Label: "gavel " + job.Kind, Args: append(args, job.Paths...)})
			continue
		}
		command, err := renderPushCommand("ssh."+job.Kind, tmpl, pushTemplateData(job, dir))
		if err != nil {
			return nil, err
		}
		steps = append(steps, pushStep{Label: "ssh." + job.Kind + ": " + command, Args: []string{"bash", "-c", command}})
	}
	return steps, nil
}

// PushTemplateData is what an ssh.test or ssh.lint template sees: the
// checkout and the job's push-option selectors. Every value is already
// shell-quoted, so a template interpolates it bare, and is empty when the
// push did not set it, so {{with .Tags}}--labels {{.}}{{end}} drops the flag.
type PushTemplateData struct {
	Dir  string
	Kind string
	// Frameworks, Linters, Tags and ChangedFiles are comma-joined.
	Frameworks, Linters, Tags, ChangedFiles string
	// Paths is one quoted word per path, space-separated.
	Paths   string
	Focus   string
	Timeout string
}

func pushTemplateData(job remote.Job, dir string) PushTemplateData {
	paths := make([]string, len(job.Paths))
	for i, path := range job.Paths {
		paths[i] = shellQuote(path)
	}
	list := func(values []string) string { return shellQuote(strings.Join(values, ",")) }
	return PushTemplateData{
		Dir: shellQuote(dir), Kind: shellQuote(job.Kind),
		Frameworks: list(job.Frameworks), Linters: list(job.Linters), Tags: list(job.Tags), ChangedFiles: list(job.ChangedFiles),
		Paths: strings.Join(paths, " "), Focus: shellQuote(job.Focus), Timeout: shellQuote(job.Timeout),
	}
}

func renderPushCommand(name, text string, data PushTemplateData) (string, error) {
	tmpl, err := template.New(name).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", verify.GavelConfigFileName, name, err)
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, data); err != nil {
		return "", fmt.Errorf("%s %s: %w", verify.GavelConfigFileName, name, err)
	}
	return out.String(), nil
}

// shellQuote single-quotes s for bash; the empty string stays empty.
func shellQuote(s string) string {
	if s == "" {
		return ""
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
