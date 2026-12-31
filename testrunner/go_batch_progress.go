package testrunner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// goBatchProgress shows each package of a running go test batch as running,
// then as how it ended, from the batch's go test -json stream. The tests of all
// of them only come once the batch has ended (collectGoBatch).
type goBatchProgress struct {
	streamer *TestStreamer
	packages map[string]string // by import path
	partial  []byte
}

// newGoBatchProgress returns nil when there is nobody to show it to, or no go.mod
// that tells the packages' import paths.
func (o *TestOrchestrator) newGoBatchProgress(plan goBatchPlan) (*goBatchProgress, error) {
	if o.streamer == nil {
		return nil, nil
	}
	prefix, err := goImportPrefix(o.WorkDir)
	if err != nil {
		logger.V(1).Infof("no live progress of the go test packages: %v", err)
		return nil, nil
	}
	progress := &goBatchProgress{streamer: o.streamer, packages: map[string]string{}}
	for _, pkg := range plan.packages {
		rel, err := filepath.Rel(o.absolute("."), o.absolute(pkg))
		if err != nil {
			return nil, fmt.Errorf("import path of %s: %w", pkg, err)
		}
		importPath := prefix
		if rel != "." {
			importPath += "/" + filepath.ToSlash(rel)
		}
		progress.packages[importPath] = pkg
	}
	return progress, nil
}

func (p *goBatchProgress) Write(data []byte) (int, error) {
	p.partial = append(p.partial, data...)
	for {
		line, rest, ok := bytes.Cut(p.partial, []byte("\n"))
		if !ok {
			return len(data), nil
		}
		p.observe(line)
		p.partial = rest
	}
}

func (p *goBatchProgress) observe(line []byte) {
	var event struct {
		Action, Package, Test string
		Elapsed               float64
	}
	// collectGoBatch reports a line that is no event.
	if json.Unmarshal(line, &event) != nil || event.Test != "" {
		return
	}
	pkg, ok := p.packages[event.Package]
	if !ok {
		return
	}
	now := parsers.Test{Duration: time.Duration(event.Elapsed * float64(time.Second))}
	switch event.Action {
	case "start":
		now.Running = true
	case "pass":
		now.Passed = true
	case "fail":
		now.Failed = true
	case "skip":
		now.Skipped = true
	default:
		return
	}
	for _, framework := range []parsers.Framework{parsers.GoTest, parsers.Ginkgo} {
		p.streamer.UpdatePackageProgress(pkg, framework, now)
	}
}
