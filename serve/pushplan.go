package serve

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

// pushStep is one command a push runs on its checkout.
type pushStep struct {
	// Kind is the job the step runs, or "cmd" for ssh.cmd.
	Kind   string
	Label  string
	Args   []string
	Native bool
}

// pushPlan is what a push's commands are built from.
type pushPlan struct {
	Push remote.PushRequest
	// Server is the push server's own commands; with it, SSH is never read.
	Server *PushConfig
	// SSH is the pushed repository's .gavel.yaml ssh section.
	SSH         verify.SSHConfig
	GavelPath   string
	Dir         string
	Environment string
}

// planPush turns a push's jobs into commands: the server's push config when it
// has one; else ssh.cmd alone when the pushed repository sets it, else each
// job's ssh.test or ssh.lint template, else `gavel test` or `gavel lint` with
// the job's selectors.
func planPush(plan pushPlan) ([]pushStep, error) {
	ssh := plan.SSH
	if plan.Server == nil && ssh.Cmd != "" {
		switch {
		case ssh.Test != "" || ssh.Lint != "":
			return nil, fmt.Errorf("%s sets ssh.cmd with ssh.test or ssh.lint: keep ssh.cmd, or move it into ssh.test and ssh.lint", verify.GavelConfigFileName)
		case plan.Push.Steered:
			return nil, fmt.Errorf("%s sets ssh.cmd, which takes no gavel.* push options: use ssh.test and ssh.lint templates to steer a push", verify.GavelConfigFileName)
		}
		return []pushStep{{Kind: "cmd", Label: "ssh.cmd: " + ssh.Cmd, Args: []string{"bash", "-c", ssh.Cmd}}}, nil
	}
	steps := make([]pushStep, 0, len(plan.Push.Kinds))
	for _, j := range plan.Push.Jobs() {
		label, source, tmpl := "ssh."+j.Kind, verify.GavelConfigFileName+" ssh."+j.Kind, map[string]string{job.KindTest: ssh.Test, job.KindLint: ssh.Lint}[j.Kind]
		if plan.Server != nil {
			label, source, tmpl = j.Kind, "push config kind "+j.Kind, plan.Server.Kinds[j.Kind]
		}
		if tmpl == "" {
			args := append([]string{plan.GavelPath, j.Kind, "--work-dir", plan.Dir, "--no-progress"}, job.SelectorArgs(j)...)
			steps = append(steps, pushStep{Kind: j.Kind, Label: "gavel " + j.Kind, Args: append(args, j.Paths...), Native: true})
			continue
		}
		command, err := renderPushCommand(source, tmpl, pushTemplateData(j, plan.Dir, plan.Environment))
		if err != nil {
			return nil, err
		}
		steps = append(steps, pushStep{Kind: j.Kind, Label: label + ": " + command, Args: []string{"bash", "-c", command}})
	}
	return steps, nil
}

// PushTemplateData is what an ssh.test, ssh.lint or push config template sees:
// the checkout, the environment the push was authorized for, and the job's
// push-option selectors. Every value is already shell-quoted, so a template
// interpolates it bare, and is empty when unset, so
// {{with .Tags}}--labels {{.}}{{end}} drops the flag.
type PushTemplateData struct {
	Dir  string
	Kind string
	// Environment is the X-Gavel-Environment an HTTP push carried (GAVEL_PUSH_ENVIRONMENT).
	Environment string
	// Frameworks, Linters, Tags and ChangedFiles are comma-joined.
	Frameworks, Linters, Tags, ChangedFiles string
	// Paths is one quoted word per path, space-separated.
	Paths   string
	Focus   string
	Timeout string
}

func pushTemplateData(j job.Job, dir, environment string) PushTemplateData {
	paths := make([]string, len(j.Paths))
	for i, path := range j.Paths {
		paths[i] = shellQuote(path)
	}
	list := func(values []string) string { return shellQuote(strings.Join(values, ",")) }
	return PushTemplateData{
		Dir: shellQuote(dir), Kind: shellQuote(j.Kind), Environment: shellQuote(environment),
		Frameworks: list(j.Frameworks), Linters: list(j.Linters), Tags: list(j.Tags), ChangedFiles: list(j.ChangedFiles),
		Paths: strings.Join(paths, " "), Focus: shellQuote(j.Focus), Timeout: shellQuote(j.Timeout),
	}
}

// renderPushCommand renders a template from source (its config file and key).
func renderPushCommand(source, text string, data PushTemplateData) (string, error) {
	tmpl, err := template.New(source).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("%s: %w", source, err)
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, data); err != nil {
		return "", fmt.Errorf("%s: %w", source, err)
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
