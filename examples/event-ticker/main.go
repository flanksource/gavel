// event-ticker adds the event source kind "ticker" to gavel fixtures. Install
// it in EVENT_PLUGINS_DIR or on $PATH, under this name.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/flanksource/commons-db/plugin/eventsource"

	"github.com/flanksource/gavel/examples/event-ticker/ticker"
)

func main() {
	if err := eventsource.Serve(context.Background(), ticker.Source{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
