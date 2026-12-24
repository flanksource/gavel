package queryapp

import (
	"net/http"
	"sync"
)

// SetResolver stands in for the query app's asset resolution, which reaches
// npm, and returns the function that restores it.
func SetResolver(resolve func() (http.Handler, error)) (restore func()) {
	previous := app
	app = sync.OnceValues(resolve)
	return func() { app = previous }
}
