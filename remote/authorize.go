package remote

// AuthorizeResult is what `gavel ssh authorize --format json` prints: the
// runner's authorized keys file, the key's fingerprint, whether the file
// lists it, and whether this call appended it (never with --check).
type AuthorizeResult struct {
	Path        string `json:"path"`
	Fingerprint string `json:"fingerprint"`
	Authorized  bool   `json:"authorized"`
	Added       bool   `json:"added"`
}
