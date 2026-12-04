// Tests that a Chrome which never comes up fails the export with what it printed and how long it
// was given, so a launch that times out on a loaded machine says why.
package pageexport

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartBrowserSaysWhatAChromeThatNeverCameUpPrinted(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the fake Chrome is found through chromedp's Linux PATH lookup")
	}
	dir := t.TempDir()
	// chromedp tries headless_shell first on Linux, so this fake wins over any installed Chrome.
	fake := "#!/bin/sh\necho 'Failed to connect to the bus: no such file' >&2\nexec sleep 30\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "headless_shell"), []byte(fake), 0o700))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	defer func(timeout time.Duration) { launchTimeout = timeout }(launchTimeout)
	launchTimeout = 500 * time.Millisecond

	exporter := &Exporter{}
	_, err := exporter.startBrowser()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "page export: start Chrome: websocket url timeout reached after 500ms")
	assert.Contains(t, err.Error(), "Failed to connect to the bus: no such file", "the error carries what Chrome printed")
	assert.False(t, strings.Contains(err.Error(), "printed nothing"))
}

func TestOutputTailKeepsOnlyTheLatestOutput(t *testing.T) {
	tail := &outputTail{limit: 8}
	_, err := tail.Write([]byte("0123456789"))
	require.NoError(t, err)
	_, err = tail.Write([]byte("ab"))
	require.NoError(t, err)
	assert.Equal(t, "456789ab", tail.String())
}
