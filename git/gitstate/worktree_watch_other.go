//go:build !darwin || !cgo

package gitstate

// worktreeEventsAvailable is false where no recursive file-event source is
// compiled in: worktrees are then scanned by the clock alone.
const worktreeEventsAvailable = false

func startWorktreeStream(_ []string, _ func([]fileEvent)) (func(), error) {
	panic("startWorktreeStream called in a build without worktree file events")
}

// localVolume has no file-event source to answer for.
func localVolume(string) (bool, error) {
	return false, nil
}
