package verify

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/flanksource/gavel/slots"
)

type SlotEdit struct {
	path     string
	project  bool
	original []byte
	current  slots.Config
	next     *slots.Config
}

func OpenSlotEdit(path string, project bool) (*SlotEdit, error) {
	data, _, err := readForEdit(path)
	if err != nil {
		return nil, err
	}
	doc, err := parseYAMLDoc(data)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if entry, ok := findYAMLEntry(doc.root, "slots"); ok {
		options := DecodeOptions{Source: path + " slots", Policy: UnknownFieldsError}
		if err := options.check(entry.value, reflect.TypeFor[slots.Config](), "yaml"); err != nil {
			return nil, err
		}
	}
	cfg, err := ParseGavelConfig(path, data)
	if err != nil {
		return nil, err
	}
	return &SlotEdit{path: path, project: project, original: data, current: cfg.Slots}, nil
}

func (e *SlotEdit) Values() map[string]any {
	values := map[string]any{}
	set := func(key string, v *slots.Value) {
		if v != nil {
			values[key] = string(*v)
		}
	}
	if e.project {
		set("project", e.current.Project)
		return values
	}
	set("global", e.current.Global)
	set("projectDefault", e.current.ProjectDefault)
	values["adaptive"] = e.current.Adaptive
	set("cpuTarget", e.current.CPUTarget)
	for name, limit := range e.current.Tools {
		set("tools."+name, &limit)
	}
	for name, limit := range e.current.Linters {
		set("linters."+name, &limit)
	}
	if g := e.current.Go; g != nil {
		set("compile", g.Compile)
		set("link", g.Link)
		values["goAdaptive"] = g.Adaptive
	}
	return values
}

func (e *SlotEdit) parse(values map[string]any) (slots.Config, error) {
	next := e.current
	if e.project {
		next.Project = nil
	} else {
		next = slots.Config{Project: e.current.Project, Go: &slots.ToolConfig{}}
	}
	for key, v := range values {
		if (key == "project") != e.project {
			return slots.Config{}, fmt.Errorf("unexpected slot field %q", key)
		}
		if v == nil {
			continue
		}
		s, isText := v.(string)
		b, isBool := v.(bool)
		limit := slots.Value(strings.TrimSpace(s))
		if isText && limit == "" {
			continue
		}
		kind, name, named := strings.Cut(key, ".")
		switch {
		case named && isText && (kind == "tools" || kind == "linters"):
			group := &next.Tools
			if kind == "linters" {
				group = &next.Linters
			}
			if *group == nil {
				*group = make(map[string]slots.Value)
			}
			(*group)[name] = limit
		case key == "global" && isText:
			next.Global = &limit
		case key == "projectDefault" && isText:
			next.ProjectDefault = &limit
		case key == "cpuTarget" && isText:
			next.CPUTarget = &limit
		case key == "project" && isText:
			next.Project = &limit
		case key == "compile" && isText:
			next.Go.Compile = &limit
		case key == "link" && isText:
			next.Go.Link = &limit
		case key == "adaptive" && isBool:
			next.Adaptive = b
		case key == "goAdaptive" && isBool:
			next.Go.Adaptive = b
		default:
			return slots.Config{}, fmt.Errorf("invalid slot field %s: %v", key, v)
		}
	}
	if !e.project && *next.Go == (slots.ToolConfig{}) {
		next.Go = nil
	}
	return next, next.Validate(runtime.NumCPU())
}

func (e *SlotEdit) Preview(values map[string]any) (string, error) {
	e.next = nil
	next, err := e.parse(values)
	if err != nil {
		return "", err
	}
	if sameYAML(next, e.current) {
		return "", nil
	}
	if reflect.ValueOf(next).IsZero() {
		e.next = &next
		return "Remove the slots section", nil
	}
	data, err := upsertYAMLEntry(nil, []string{"slots"}, next)
	if err != nil {
		return "", err
	}
	e.next = &next
	return string(data), nil
}

func (e *SlotEdit) Save() error {
	if e.next == nil {
		return errors.New("no slot changes to save")
	}
	return editConfig(e.path, func(data []byte) ([]byte, error) {
		if !bytes.Equal(data, e.original) {
			return nil, errors.New("configuration changed during editing, reopen the form")
		}
		if reflect.ValueOf(*e.next).IsZero() {
			return removeYAMLEntry(data, []string{"slots"})
		}
		return upsertYAMLEntry(data, []string{"slots"}, *e.next)
	}, func(cfg GavelConfig) error {
		if !sameYAML(cfg.Slots, *e.next) {
			return errors.New("saved slots differ from preview")
		}
		return nil
	})
}
