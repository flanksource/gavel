package runnerapi

import (
	"context"
	"io"
	"os/exec"
	"sync"
)

type ToolOutput func(stderr bool, p []byte)

type toolOutputKey struct{}

func WithToolOutput(ctx context.Context, output ToolOutput) context.Context {
	return context.WithValue(ctx, toolOutputKey{}, output)
}

func ToolOutputFrom(ctx context.Context) ToolOutput {
	output, _ := ctx.Value(toolOutputKey{}).(ToolOutput)
	return output
}

// Tee preserves the command's capture writers. Git commonly sends both
// channels to one buffer, which os/exec no longer serializes after wrapping.
func (output ToolOutput) Tee(cmd *exec.Cmd) {
	if output == nil {
		return
	}
	var mu sync.Mutex
	cmd.Stdout = &toolWriter{mu: &mu, capture: cmd.Stdout, output: output}
	cmd.Stderr = &toolWriter{mu: &mu, capture: cmd.Stderr, output: output, stderr: true}
}

type toolWriter struct {
	mu      *sync.Mutex
	capture io.Writer
	output  ToolOutput
	stderr  bool
}

func (w toolWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.output(w.stderr, p)
	if w.capture == nil {
		return len(p), nil
	}
	return w.capture.Write(p)
}
