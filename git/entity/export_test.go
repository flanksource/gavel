package entity

import "github.com/flanksource/gavel/pr/provider"

// UseGavelExecutableForTest makes test and lint run path instead of the test
// binary, and returns the restore.
func UseGavelExecutableForTest(path string) (restore func()) {
	previous := gavelExecutable
	gavelExecutable = func() (string, error) { return path, nil }
	return func() { gavelExecutable = previous }
}

// UseProviderForTest makes branch rebase reach client instead of the branch's
// host, and returns the restore.
func UseProviderForTest(client provider.Client) (restore func()) {
	previous := resolveProvider
	resolveProvider = func(provider.Options) (provider.Client, error) { return client, nil }
	return func() { resolveProvider = previous }
}
