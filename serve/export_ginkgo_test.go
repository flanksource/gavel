package serve

// The fixtures the external serve_test package uses: its specs drive clients
// from packages that import serve (remote/runner), so they cannot live in
// package serve.
var (
	HTTPSRunFixture = httpsRunFixture
	CommittedRepo   = committedRepo
	GitIn           = gitIn
)

const HTTPTestToken = httpTestToken
