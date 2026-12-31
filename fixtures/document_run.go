package fixtures

import (
	"fmt"
	"strings"
	"sync"

	"github.com/flanksource/clicky/task"
)

// documentRun is one document of a DAG file while Runner runs it: its own
// scope, the documents it waits for, and — once it ends — its result and
// outputs as needs.<id> reads them.
type documentRun struct {
	spec  DocumentSpec
	name  string
	node  *FixtureNode
	scope *StepScope
	needs []*documentRun
	group *documentGroupRun
	tasks []*task.Task

	started  sync.Once
	ended    sync.Once
	mu       sync.Mutex
	finished bool
	errs     []error
	result   string
	outputs  map[string]any
	// reused is set when a resumed run takes every step from the earlier run.
	reused bool
}

// documentGroupRun is the documents of one DocumentGroup.
type documentGroupRun struct {
	spec    DocumentGroup
	members []*documentRun
}

// documentRuns is the file's documents in the order they are queued (every
// document after those it waits for), when the file is a DAG; nil otherwise.
func documentRuns(file *FixtureNode) ([]*documentRun, error) {
	if !hasDocumentDAG([]*FixtureNode{file}) {
		return nil, nil
	}
	nodes := documentNodes(file)
	docs := make([]*documentRun, len(nodes))
	specs := make([]DocumentSpec, len(nodes))
	ids := map[string]*documentRun{}
	groups := map[string]*documentGroupRun{}
	for i, node := range nodes {
		docs[i] = &documentRun{node: node, name: node.Name}
		if spec := documentSpecOf(node); spec != nil {
			docs[i].spec, specs[i] = *spec, *spec
		}
		if docs[i].spec.ID != "" {
			docs[i].name = docs[i].spec.ID
			ids[docs[i].spec.ID] = docs[i]
		}
		if g := docs[i].spec.Group; g != nil {
			if groups[g.Name] == nil {
				groups[g.Name] = &documentGroupRun{spec: *g}
			}
			docs[i].group = groups[g.Name]
			docs[i].group.members = append(docs[i].group.members, docs[i])
		}
	}
	for _, doc := range docs {
		for _, need := range doc.spec.Needs {
			doc.needs = append(doc.needs, ids[need])
		}
	}
	order, err := documentOrder(specs)
	if err != nil {
		return nil, err
	}
	queued := make([]*documentRun, len(order))
	for i, index := range order {
		queued[i] = docs[index]
	}
	return queued, nil
}

// documentNodes are a file's documents: its sections, or the file itself when
// it holds one document.
func documentNodes(file *FixtureNode) []*FixtureNode {
	var sections []*FixtureNode
	for _, child := range file.Children {
		if child.Type == SectionNode {
			sections = append(sections, child)
		}
	}
	if len(sections) == 0 {
		return []*FixtureNode{file}
	}
	return sections
}

func documentSpecOf(node *FixtureNode) *DocumentSpec {
	var spec *DocumentSpec
	node.Walk(func(n *FixtureNode) {
		if spec == nil && n.Test != nil {
			spec = n.Test.Document
		}
	})
	return spec
}

// waitsFor are the tasks the document's first step waits for: the last step
// of every needed document, and of the group member maxParallel starts it after.
func (d *documentRun) waitsFor() []*task.Task {
	var deps []*task.Task
	for _, need := range d.needs {
		deps = append(deps, need.last())
	}
	if d.group != nil && d.group.spec.MaxParallel > 0 {
		at := 0
		for i, member := range d.group.members {
			if member == d {
				at = i
			}
		}
		if at >= d.group.spec.MaxParallel {
			deps = append(deps, d.group.members[at-d.group.spec.MaxParallel].last())
		}
	}
	return deps
}

func (d *documentRun) last() *task.Task {
	if len(d.tasks) == 0 {
		return nil
	}
	return d.tasks[len(d.tasks)-1]
}

// start binds the needs root and evaluates the document's gate, once, before
// its first step to run: a skipped document skips every step.
func (d *documentRun) start() {
	d.started.Do(func() {
		needs := map[string]any{}
		var blocked []string
		var status RunStatus
		for _, need := range d.needs {
			need.end()
			status.Skipped = status.Skipped || need.result == "skipped"
			status.Failed = status.Failed || need.result == "failure"
			status.Cancelled = status.Cancelled || need.result == "cancelled"
			needs[need.spec.ID] = map[string]any{"result": need.result, "outputs": need.outputs}
			if need.result != "success" {
				blocked = append(blocked, need.spec.ID+": "+need.result)
			}
		}
		if len(d.needs) > 0 {
			d.scope.SetNeeds(needs)
		}
		if reason := d.gate(blocked, status); reason != "" {
			d.scope.skipDocument(reason)
		}
	})
}

// gate is why the document is skipped, empty when it runs. A failed need
// skips it unless its if: is status-aware; its if: then decides.
func (d *documentRun) gate(blocked []string, status RunStatus) string {
	needsFailed := "needs " + strings.Join(blocked, ", ")
	if d.spec.If == "" {
		if len(blocked) > 0 {
			return needsFailed
		}
		return ""
	}
	if len(blocked) > 0 && !statusAwareIf(d.spec.If) {
		return needsFailed
	}
	run, _, err := evalGate(d.spec.If, stepCELVars(nil, d.scope), status)
	if err != nil {
		d.fail(fmt.Errorf("document if: %s: %w", d.spec.If, err))
		return "document if: " + d.spec.If + " did not evaluate"
	}
	if !run {
		return "document if: " + d.spec.If + " = false"
	}
	return ""
}

func (d *documentRun) fail(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.errs = append(d.errs, err)
}

func (d *documentRun) errors() []error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]error(nil), d.errs...)
}

// end settles the document's result and renders its outputs, once, after its
// last step: read by every document needing it and by the report.
func (d *documentRun) end() {
	d.ended.Do(func() {
		d.outputs = map[string]any{}
		d.result = d.settle()
		if d.scope.documentSkipped() {
			return
		}
		unrun := d.reused || d.result == "cancelled"
		for name, text := range d.spec.Outputs {
			value, err := d.renderOutput(text)
			if err != nil && unrun {
				continue
			}
			if err != nil {
				d.fail(fmt.Errorf("outputs.%s: %w", name, err))
				d.result = "failure"
				continue
			}
			d.outputs[name] = value
		}
	})
}

// settle is the document's result as GitHub names a job's: skipped, cancelled,
// failure or success.
func (d *documentRun) settle() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.finished = true
	switch {
	case len(d.errs) > 0:
		return "failure"
	case d.scope.documentSkipped():
		return "skipped"
	case d.scope.RunStatus().Cancelled:
		return "cancelled"
	case d.scope.FailedStep() != "":
		return "failure"
	}
	for _, t := range d.tasks {
		if t.Status() == task.StatusFailed {
			return "failure"
		}
	}
	return "success"
}

// renderOutput renders one outputs: value: its `${{ }}` through the
// registered expression language, then its Go template over the document's
// steps, env and needs.
func (d *documentRun) renderOutput(text string) (string, error) {
	vars := stepCELVars(nil, d.scope)
	interpolated, err := interpolate(text, ExpressionContext{Vars: vars, Status: d.scope.RunStatus()})
	if err != nil {
		return "", err
	}
	return d.scope.Render(interpolated, vars)
}

// cancelOthers cancels every other document of a failFast group once d failed.
func (g *documentGroupRun) cancelOthers(d *documentRun) {
	for _, member := range g.members {
		if member != d {
			member.mu.Lock()
			if !member.finished {
				member.scope.MarkCancelled(d.name + " failed")
			}
			member.mu.Unlock()
		}
	}
}

// errorResults are the document's own failures, reported as one errored
// result on its node: a gate that did not evaluate, an output that did not
// render.
func (d *documentRun) errorResults() []FixtureResult {
	errs := d.errors()
	if len(errs) == 0 {
		return nil
	}
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}
	return []FixtureResult{{Name: d.name + " (document)", Type: "document", Status: task.StatusERR, Error: strings.Join(messages, "; "),
		Metadata: map[string]interface{}{"document": d.spec.ID}}}
}
