package fixtures

import (
	"context"
	"fmt"
	"time"
)

func (t *executionTracker) addIterations(ctx context.Context, fixture *FixtureNode, items []foreachItem) error {
	return t.mutateAndPublish(ctx, func(time.Time) error {
		parent := t.fixture[fixture]
		if parent == nil || parent.State != ExecutionRunning || parent.Foreach != nil {
			return fmt.Errorf("cannot add iterations to fixture %q outside its execution", fixture.Name)
		}
		parent.Foreach = &ForeachProgress{Count: len(items)}
		for i, item := range items {
			node := &ExecutionNode{
				Key: fmt.Sprintf("%s/iteration:%d", parent.Key, i), Name: item.node.Name, Kind: parent.Kind,
				State: ExecutionQueued, Origin: parent.Origin, Source: parent.Source, Step: parent.Step, Iteration: &i,
				IterationInput: item.input,
			}
			t.byKey[node.Key] = node
			t.fixture[item.node] = node
			parent.Children = append(parent.Children, node)
		}
		return nil
	})
}
