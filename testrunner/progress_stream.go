package testrunner

import (
	"io"

	"github.com/flanksource/gavel/testrunner/parsers"
)

type progressStream interface {
	io.Writer
	Flush()
}

type packageProgress struct {
	streamer *TestStreamer
	tests    parsers.Tests
}

func (p *packageProgress) UpdatePackageProgress(pkg string, framework parsers.Framework, progress parsers.Test) {
	p.tests = progress.Children
	if p.streamer != nil {
		p.streamer.UpdatePackageProgress(pkg, framework, progress)
	}
}

func cloneProgress(tests parsers.Tests) parsers.Tests {
	if len(tests) == 0 {
		return nil
	}
	copy := append(parsers.Tests(nil), tests...)
	for i := range copy {
		copy[i].Children = cloneProgress(copy[i].Children)
	}
	return copy
}

// newProgressStream returns a stdout tap that turns a running package's output
// into live progress for the streamer, or nil when the framework has none.
func (o *TestOrchestrator) newProgressStream(framework Framework, pkgPath string, progress *packageProgress) progressStream {
	var sink parsers.ProgressSink
	switch {
	case progress != nil:
		sink = progress
	case o.streamer != nil:
		sink = o.streamer
	default:
		return nil
	}
	switch framework {
	case parsers.Ginkgo:
		return parsers.NewGinkgoStreamWriter(pkgPath, sink)
	case parsers.Vitest:
		return parsers.NewVitestStreamWriter(o.WorkDir, pkgPath, sink)
	}
	return nil
}
