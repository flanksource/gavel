package provision

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/remote"
)

// Pretty renders the dry-run steps, or the added runner, its steps and the rule that offloads to it.
func (r AddResult) Pretty() api.Text {
	if r.DryRun {
		return dryRunText("add", r.Name, r.Steps)
	}
	text := clicky.Text("Added runner ").Append(r.Name, "font-bold").Append(": ").Append(r.Runner.URL(), "text-blue-500")
	if r.Info == nil {
		text = text.Add(field("gavel", clicky.Text("the handshake did not complete", "text-yellow-600")))
	} else {
		text = text.Add(field("gavel", buildText(*r.Info))).Add(field("platform", clicky.Text(r.Info.OS+"/"+r.Info.Arch)))
	}
	if r.Builder {
		builder := "gavel-proxy, which installs and updates its gavel"
		if r.Runner.SSH.API != "" {
			builder += ", API " + r.Runner.SSH.API
		}
		text = text.Add(field("builder", clicky.Text(builder)))
	}
	return text.Add(binaryField(r.Binary)).Add(stepsText(r.Steps, false)).
		NewLine().Append("Offload to it from a repository's .gavel.yaml:", "text-muted").
		NewLine().Append("  ").Append(r.ExampleRule, "font-mono")
}

// Pretty renders the dry-run steps, or the runner's build before and after the update and its steps.
func (r UpdateResult) Pretty() api.Text {
	text := r.summary()
	if r.Hint != "" {
		text = text.NewLine().Append(strings.ToUpper(r.Hint[:1])+r.Hint[1:], "text-muted")
	}
	return text
}

func (r UpdateResult) summary() api.Text {
	if r.DryRun {
		return dryRunText("update", r.Name, r.Steps)
	}
	if r.Failed {
		return clicky.Text("Updating runner ").Append(r.Name, "font-bold").Append(" failed: ").Append(r.URL, "text-blue-500").
			Add(binaryField(r.Binary)).Add(stepsText(r.Steps, false))
	}
	if !slices.ContainsFunc(r.Steps, func(s StepResult) bool { return s.State == StateChanged }) {
		return clicky.Text("Runner ").Append(r.Name, "font-bold").Append(" is already up to date: ").Append(r.URL, "text-blue-500").
			Add(field("gavel", buildText(r.After))).
			Add(field("platform", clicky.Text(r.After.OS+"/"+r.After.Arch))).
			Add(binaryField(r.Binary)).Add(stepsText(r.Steps, false))
	}
	before := clicky.Text("unknown: "+r.BeforeError, "text-yellow-600")
	if r.Before != nil {
		before = buildText(*r.Before)
	}
	return clicky.Text("Updated runner ").Append(r.Name, "font-bold").Append(": ").Append(r.URL, "text-blue-500").
		Add(field("before", before)).
		Add(field("after", buildText(r.After))).
		Add(field("platform", clicky.Text(r.After.OS+"/"+r.After.Arch))).
		Add(binaryField(r.Binary)).Add(stepsText(r.Steps, false))
}

// Pretty renders the dry-run steps, or what was removed.
func (r RemoveResult) Pretty() api.Text {
	if r.DryRun {
		return dryRunText("rm", r.Name, r.Steps)
	}
	text := clicky.Text("Removed runner ").Append(r.Name, "font-bold").Append(" from ~/.gavel.yaml")
	if r.Uninstalled {
		text = text.Append(" and uninstalled its service")
	}
	return text
}

// Pretty renders where the runner binary came from: the source, then its path or release URL.
func (b Binary) Pretty() api.Text {
	switch b.Source {
	case SourceRelease:
		return clicky.Text("release "+b.Tag).Space().Append(b.URL, "text-muted")
	case SourceFlag:
		return clicky.Text("--binary").Space().Append(b.Path, "text-muted")
	default:
		return clicky.Text(b.Source).Space().Append(b.Path, "text-muted")
	}
}

// field is one indented "label  value" summary line.
func field(label string, value api.Text) api.Text {
	return api.Text{}.NewLine().Append(fmt.Sprintf("  %-10s", label), "text-muted").Add(value)
}

// buildText is the runner's version, the commit and build date it reports (older runners report neither), and its protocol.
func buildText(info remote.RunnerInfo) api.Text {
	var build []string
	if info.Commit != "" {
		build = append(build, "commit "+info.Commit)
	}
	if info.Built != "" {
		build = append(build, "built "+info.Built)
	}
	text := clicky.Text(info.Version, "font-bold")
	if len(build) > 0 {
		text = text.Append(" (" + strings.Join(build, ", ") + ")")
	}
	return text.Append(fmt.Sprintf(", protocol %d", info.Protocol))
}

// binaryField is the binary summary line, or nothing when the binary step was not selected.
func binaryField(b Binary) api.Text {
	if b == (Binary{}) {
		return api.Text{}
	}
	return field("binary", b.Pretty())
}

func dryRunText(operation, name string, steps []StepResult) api.Text {
	return clicky.Text("Dry run of gavel remote " + operation + " " + name + ": nothing was changed.").Add(stepsText(steps, true))
}

// stepMarkers are each state's marker and colour.
var stepMarkers = map[StepState][2]string{
	StateChanged:   {"↻", "text-blue-600"},
	StateUnchanged: {"✓", "text-green-600"},
	StateSkipped:   {"–", "text-muted"},
}

// stepsText is one line per step: its marker, name, state and reason, with
// the commands of the steps that changed (in a dry run: would change), then the counts.
func stepsText(steps []StepResult, dryRun bool) api.Text {
	changed := "changed"
	if dryRun {
		changed = "would change"
	}
	counts := map[StepState]int{}
	text := api.Text{}
	for _, step := range steps {
		marker, ok := stepMarkers[step.State]
		if !ok {
			panic(fmt.Sprintf("provision: step %s has unknown state %q", step.Step, step.State))
		}
		counts[step.State]++
		label := string(step.State)
		if step.State == StateChanged {
			label = changed
		}
		text = text.NewLine().Append("  ").Append(marker[0], marker[1]).Append(fmt.Sprintf(" %-10s %s: %s", step.Step, label, step.Reason))
		if step.State != StateChanged {
			continue
		}
		for _, line := range slices.Concat(step.Commands, step.Output) {
			text = text.NewLine().Append("      "+line, "text-muted")
		}
	}
	return text.NewLine().Append(fmt.Sprintf("%d %s, %d unchanged, %d skipped", counts[StateChanged], changed, counts[StateUnchanged], counts[StateSkipped]))
}
