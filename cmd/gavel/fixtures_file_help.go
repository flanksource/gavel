package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// fixtureFiles are the fixture files named on a `gavel fixtures` command line,
// loaded before cobra parses it so their params become flags and --help
// describes them instead of the fixture format.
var fixtureFiles []fixtureFileInfo

// fixtureParam is one top-level property of a fixture's `params:` schema.
type fixtureParam struct {
	Name            string   `json:"-"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Type            any      `json:"type"`
	Format          string   `json:"format"`
	Enum            []any    `json:"enum"`
	Default         any      `json:"default"`
	Minimum         *float64 `json:"minimum"`
	Maximum         *float64 `json:"maximum"`
	ConnectionTypes []string `json:"x-connection-types"`
	Required        bool     `json:"-"`
	// Flag is true when the param is also registered as --<name>; a name a
	// gavel flag already owns stays reachable through --param only.
	Flag bool `json:"-"`
}

type fixtureStepInfo struct{ ID, Kind string }

type fixtureFileInfo struct {
	Path    string
	Title   string
	Comment []string
	Params  []fixtureParam
	Steps   []fixtureStepInfo
}

// registerFixtureParamFlags loads the fixture files a `gavel fixtures` command
// line names and registers each param as a --<name> flag on fixturesCmd.
func registerFixtureParamFlags(args []string) error {
	cmd, rest, err := rootCmd.Find(args)
	if err != nil || cmd != fixturesCmd {
		return nil
	}
	paths, err := fixtureFileCandidates(rest)
	if err != nil {
		return err
	}
	for _, path := range paths {
		info, err := loadFixtureFileInfo(path)
		if err != nil {
			return err
		}
		fixtureFiles = append(fixtureFiles, info)
	}
	reserved := func(name string) bool {
		return fixturesCmd.Flags().Lookup(name) != nil || fixturesCmd.InheritedFlags().Lookup(name) != nil
	}
	addFixtureParamFlags(fixturesCmd.Flags(), reserved, fixtureFiles)
	return nil
}

// fixtureFileCandidates are the arguments that name existing fixture files
// (directly or as a doublestar glob); flag values never match one.
func fixtureFileCandidates(args []string) ([]string, error) {
	var paths []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if name, ok := strings.CutPrefix(arg, "--"); ok && !strings.Contains(name, "=") {
			if flag := fixturesCmd.Flag(name); flag != nil && flag.NoOptDefVal == "" {
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		matches, err := doublestar.FilepathGlob(arg)
		if err != nil {
			return nil, fmt.Errorf("fixture path %q: %w", arg, err)
		}
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && !info.IsDir() && isFixtureFilePath(match) && !slices.Contains(paths, match) {
				paths = append(paths, match)
			}
		}
	}
	return paths, nil
}

func isFixtureFilePath(path string) bool {
	return fixtures.IsStructuredFixtureFile(path) || strings.EqualFold(filepath.Ext(path), ".md")
}

func loadFixtureFileInfo(path string) (fixtureFileInfo, error) {
	tree, err := fixtures.ParseFixtureFile(path)
	if err != nil {
		return fixtureFileInfo{}, err
	}
	info := fixtureFileInfo{Path: path, Title: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))}
	if fixtures.IsStructuredFixtureFile(path) {
		data, err := os.ReadFile(path)
		if err != nil {
			return fixtureFileInfo{}, fmt.Errorf("read fixture file: %w", err)
		}
		info.Comment = leadingCommentBlock(string(data))
	}
	var walkErr error
	walkFixtureTests(tree, func(step *fixtures.StepSpec, name string) {
		if step == nil {
			info.Steps = append(info.Steps, fixtureStepInfo{ID: name})
			return
		}
		if step.ID != fixtures.ParamsStepID {
			info.Steps = append(info.Steps, fixtureStepInfo{ID: name, Kind: step.Kind})
			return
		}
		title, params, err := fixtureParamsFromStep(step.Config)
		if err != nil {
			walkErr = errors.Join(walkErr, fmt.Errorf("%s: params: %w", path, err))
			return
		}
		info.Title, info.Params = title, append(info.Params, params...)
	})
	return info, walkErr
}

func walkFixtureTests(node *fixtures.FixtureNode, visit func(step *fixtures.StepSpec, name string)) {
	if node.Type == fixtures.TestNode && node.Test != nil {
		visit(node.Test.Step, node.Name)
	}
	for _, child := range node.Children {
		walkFixtureTests(child, visit)
	}
}

// fixtureParamsFromStep reads the params form's title and its schema's
// top-level properties, in authored order.
func fixtureParamsFromStep(config json.RawMessage) (string, []fixtureParam, error) {
	var schemaConfig struct {
		Title  string          `json:"title"`
		Schema json.RawMessage `json:"schema"`
	}
	if err := json.Unmarshal(config, &schemaConfig); err != nil {
		return "", nil, err
	}
	var schema struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(schemaConfig.Schema, &schema); err != nil {
		return "", nil, err
	}
	order, err := form.PropertyOrder(schemaConfig.Schema)
	if err != nil {
		return "", nil, err
	}
	params := make([]fixtureParam, 0, len(order))
	for _, name := range order {
		param := fixtureParam{Name: name, Required: slices.Contains(schema.Required, name)}
		if err := json.Unmarshal(schema.Properties[name], &param); err != nil {
			return "", nil, fmt.Errorf("property %s: %w", name, err)
		}
		params = append(params, param)
	}
	return schemaConfig.Title, params, nil
}

// leadingCommentBlock is the first run of top-level `#` comment lines before
// the document's steps: the fixture author's description of the file.
func leadingCommentBlock(data string) []string {
	var block []string
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "steps:") || strings.HasPrefix(line, "---") && len(block) > 0 {
			break
		}
		if strings.HasPrefix(line, "#") {
			block = append(block, strings.TrimPrefix(strings.TrimPrefix(line, "#"), " "))
			continue
		}
		if len(block) > 0 {
			break
		}
	}
	return block
}

// addFixtureParamFlags registers every param a name no gavel flag owns as a
// hidden --<name> flag (the fixture help lists it under PARAMS).
func addFixtureParamFlags(flags *pflag.FlagSet, reserved func(string) bool, files []fixtureFileInfo) {
	registered := map[string]bool{}
	for i := range files {
		for j := range files[i].Params {
			param := &files[i].Params[j]
			if registered[param.Name] {
				param.Flag = true
				continue
			}
			if reserved(param.Name) {
				continue
			}
			registered[param.Name] = true
			if param.isBool() {
				flags.Bool(param.Name, false, param.Title)
			} else {
				flags.String(param.Name, "", param.Title)
			}
			_ = flags.MarkHidden(param.Name)
			param.Flag = true
		}
	}
}

func fixtureParamFlagNames(files []fixtureFileInfo) []string {
	var names []string
	for _, file := range files {
		for _, param := range file.Params {
			if param.Flag {
				names = append(names, param.Name)
			}
		}
	}
	return names
}

// fixtureParamFlagValues are the --<param> flags the command line set, as the
// strings --param would carry; the params form types them by its schema.
func fixtureParamFlagValues(cmd *cobra.Command) []string {
	var pairs []string
	for _, name := range fixtureParamFlagNames(fixtureFiles) {
		pair := name + "=" + cmd.Flags().Lookup(name).Value.String()
		if cmd.Flags().Changed(name) && !slices.Contains(pairs, pair) {
			pairs = append(pairs, pair)
		}
	}
	return pairs
}

func (p fixtureParam) isBool() bool { return p.Type == "boolean" }

func (p fixtureParam) placeholder() string {
	typ, _ := p.Type.(string)
	switch {
	case len(p.Enum) > 0:
		values := make([]string, len(p.Enum))
		for i, v := range p.Enum {
			values[i] = fmt.Sprint(v)
		}
		return "<" + strings.Join(values, "|") + ">"
	case p.Format == "connection":
		return "<connection>"
	case p.isBool():
		return "true|false"
	case typ == "":
		return "<value>"
	}
	switch {
	case p.Minimum != nil && p.Maximum != nil:
		return fmt.Sprintf("<%s %v..%v>", typ, *p.Minimum, *p.Maximum)
	case p.Minimum != nil:
		return fmt.Sprintf("<%s >=%v>", typ, *p.Minimum)
	case p.Maximum != nil:
		return fmt.Sprintf("<%s <=%v>", typ, *p.Maximum)
	}
	return "<" + typ + ">"
}

// usage is how the param is passed: --name value, or --param name=value when a
// gavel flag owns the name.
func (p fixtureParam) usage() string {
	switch {
	case !p.Flag:
		return "--param " + p.Name + "=" + p.placeholder()
	case p.isBool():
		return "--" + p.Name + "[=true|false]"
	}
	return "--" + p.Name + " " + p.placeholder()
}

// example is the param on an example command line: its default, first enum
// value or placeholder.
func (p fixtureParam) example() string {
	value := p.placeholder()
	if p.Default != nil {
		value = fmt.Sprint(p.Default)
	} else if len(p.Enum) > 0 {
		value = fmt.Sprint(p.Enum[0])
	}
	if !p.Flag {
		return "--param " + p.Name + "=" + value
	}
	if p.isBool() {
		return "--" + p.Name + "=" + value
	}
	return "--" + p.Name + " " + value
}

func fixtureFilesHelp(cmd *cobra.Command, files []fixtureFileInfo) api.Text {
	t := clicky.Text("")
	for _, file := range files {
		t = t.Add(fixtureFileHelp(file))
	}
	return t.NewLine().Add(renderHelpFlagGroups(cmd)).NewLine().
		Append("Fixture format reference: ", "text-muted").Append("gavel fixtures --help", "text-green-400").NewLine()
}

func fixtureFileHelp(file fixtureFileInfo) api.Text {
	h := func(title string) api.Text { return clicky.Text("\n"+title, "font-bold text-cyan-400").NewLine() }
	code := func(s string) api.Text { return clicky.Text(s, "text-green-400") }
	dim := func(s string) api.Text { return clicky.Text(s, "text-muted") }

	t := clicky.Text(file.Title, "font-bold").NewLine().Add(dim(file.Path)).NewLine()
	if len(file.Comment) > 0 {
		t = t.NewLine().Append("  " + strings.Join(file.Comment, "\n  ")).NewLine()
	}
	t = t.Add(h("USAGE")).Add(code("  " + fixtureUsageLine(file))).NewLine().
		Add(code("  gavel fixtures " + file.Path + " --ui")).Add(dim("  # fill the params form and stream the run in the test UI")).NewLine().
		Add(code("  gavel fixtures outline " + file.Path)).Add(dim("  # parse and outline the steps without running them")).NewLine()
	if len(file.Params) > 0 {
		t = t.Add(h("PARAMS")).
			Add(dim("  Each is also --param <name>=<value>; --params <file> supplies them from YAML or JSON.")).NewLine().
			Add(dim("  A required param left unset is asked for on a terminal or in --ui.")).NewLine()
		for _, param := range file.Params {
			t = t.Add(fixtureParamHelp(param))
		}
	}
	if len(file.Steps) > 0 {
		t = t.Add(h("STEPS"))
		for i, step := range file.Steps {
			t = t.Append(fmt.Sprintf("  %2d. ", i+1), "text-muted").Append(step.ID, "text-yellow-400")
			if step.Kind != "" {
				t = t.Append("  "+step.Kind, "text-muted")
			}
			t = t.NewLine()
		}
	}
	return t
}

func fixtureUsageLine(file fixtureFileInfo) string {
	parts := []string{"gavel fixtures", file.Path}
	for _, param := range file.Params {
		if param.Required {
			parts = append(parts, param.example())
		}
	}
	return strings.Join(parts, " ")
}

func fixtureParamHelp(param fixtureParam) api.Text {
	t := clicky.Text("  ").Append(param.usage(), "text-cyan-600 font-bold")
	if param.Title != "" {
		t = t.Append("  " + param.Title)
	}
	t = t.NewLine()
	var notes []string
	if param.Required {
		notes = append(notes, "required")
	}
	if param.Default != nil {
		notes = append(notes, fmt.Sprintf("default %v", param.Default))
	}
	if len(param.ConnectionTypes) > 0 {
		notes = append(notes, strings.Join(param.ConnectionTypes, ", ")+" connection")
	}
	if param.Description != "" {
		t = t.Append("      "+param.Description, "text-muted").NewLine()
	}
	if len(notes) > 0 {
		t = t.Append("      ("+strings.Join(notes, "; ")+")", "text-muted").NewLine()
	}
	return t
}
