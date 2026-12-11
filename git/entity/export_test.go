package entity

// UseGavelExecutableForTest makes test and lint run path instead of the test
// binary, and returns the restore.
func UseGavelExecutableForTest(path string) (restore func()) {
	previous := gavelExecutable
	gavelExecutable = func() (string, error) { return path, nil }
	return func() { gavelExecutable = previous }
}
