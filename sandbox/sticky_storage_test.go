// Tests how much disk each sticky sandbox holds: what df reports used on its environment's root
// filesystem, measured on Maintain's idle turn at most every StorageInterval, kept as its
// organization's largest per hour and day, and forgotten when the environment is rebuilt.
package sandbox

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubDF puts a df first on PATH, which captain's in-process Substrate runs a sandbox's processes
// with, and returns how to set the bytes it reports used; it fails while that is negative.
func stubDF(t *testing.T) func(used int64) {
	t.Helper()
	dir := t.TempDir()
	usedFile := filepath.Join(dir, "used")
	script := `#!/bin/sh
used=$(cat ` + usedFile + `)
if [ "$used" -lt 0 ]; then echo "df: /: No such file or directory" >&2; exit 1; fi
echo "Filesystem 1-blocks Used Available Capacity Mounted on"
echo "none 9223372036854771712 $used 9223372036854000000 1% /"
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "df"), []byte(script), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	set := func(used int64) {
		require.NoError(t, os.WriteFile(usedFile, []byte(strconv.FormatInt(used, 10)), 0o644))
	}
	set(0)
	return set
}

func TestMaintainMeasuresTheDiskAStickySandboxHolds(t *testing.T) {
	setUsed := stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	assert.Nil(t, sandbox.StorageBytes, "not measured until Maintain finds it idle")

	setUsed(5 << 30)
	sticky.Maintain(t.Context())

	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	require.NotNil(t, got.StorageBytes)
	assert.Equal(t, int64(5<<30), *got.StorageBytes)
	require.NotNil(t, got.StorageMeasuredAt)
}

func TestAFailedMeasurementKeepsTheLastOneAndIsLogged(t *testing.T) {
	setUsed := stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	logged := logtest.Capture(t)
	setUsed(-1)
	sticky.Maintain(t.Context())
	assert.Contains(t, logged.String(), "measure the disk sticky sandbox cache ("+sandbox.ID.String()+") of organization "+sandbox.OrgID.String()+
		" holds: df -B1 -P / exited 1: df: /: No such file or directory")
	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	assert.Nil(t, got.StorageBytes)

	setUsed(2 << 30)
	sticky.Maintain(t.Context())
	setUsed(-1)
	logged.Reset()
	sticky.Maintain(t.Context())
	assert.Contains(t, logged.String(), "measure the disk sticky sandbox cache", "the failed measurement is logged")
	got, err = sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	require.NotNil(t, got.StorageBytes, "a failed measurement keeps the last one")
	assert.Equal(t, int64(2<<30), *got.StorageBytes)
}

func TestARebuiltStickySandboxIsUnmeasuredUntilItsNextIdleTurn(t *testing.T) {
	setUsed := stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	setUsed(4 << 30)
	sticky.Maintain(t.Context())

	require.NoError(t, SetOrgSize(t.Context(), sticky.DB, sandbox.OrgID, &substrate.Size{CPUMillicores: 4000, MemoryBytes: 8 << 30}))
	acquireReports(t, sticky, sandbox)

	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	require.NotEqual(t, sandbox.Template, got.Template, "rebuilt from the organization's template at its new size")
	assert.Nil(t, got.StorageBytes, "the rebuilt environment's caches start empty, and it hasn't been measured since")
	assert.Nil(t, got.StorageMeasuredAt)
}

func TestMaintainMeasuresAStickySandboxAtMostEveryStorageInterval(t *testing.T) {
	setUsed := stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	sticky.StorageInterval = 15 * time.Minute
	setUsed(3 << 30)
	sticky.Maintain(t.Context())

	setUsed(4 << 30)
	sticky.Maintain(t.Context())
	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	require.NotNil(t, got.StorageBytes)
	assert.Equal(t, int64(3<<30), *got.StorageBytes, "measured less than the interval ago, so not again: an exec in every sandbox every minute doesn't scale")

	require.NoError(t, sticky.DB.Exec(`UPDATE sticky_sandboxes SET storage_measured_at = now() - interval '16 minutes' WHERE id = ?`, sandbox.ID).Error)
	sticky.Maintain(t.Context())
	got, err = sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(4<<30), *got.StorageBytes, "measured again once the interval has passed")
}

func TestEachMeasurementKeepsItsOrganizationsLargestStorageOfTheHourAndDay(t *testing.T) {
	setUsed := stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	other := uuid.New()
	require.NoError(t, sticky.DB.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status)
		VALUES (?, ?, 'builds', ?, 'ready')`, other, sandbox.OrgID, "gavel-sandbox-"+other.String()).Error)
	peak := func(table, unit string) int64 {
		t.Helper()
		var bytes int64
		require.NoError(t, sticky.DB.Raw(`SELECT max_bytes FROM `+table+` WHERE org_id = ? AND start = date_trunc('`+unit+`', now(), 'UTC')`,
			sandbox.OrgID).Scan(&bytes).Error)
		return bytes
	}

	// Maintain measures both sandboxes, each reporting what the stubbed df says.
	setUsed(5 << 30)
	sticky.Maintain(t.Context())
	assert.Equal(t, int64(10<<30), peak("org_storage_hours", "hour"), "the organization's sandboxes together, as last measured")
	assert.Equal(t, int64(10<<30), peak("org_storage_days", "day"))

	setUsed(2 << 30)
	sticky.Maintain(t.Context())
	assert.Equal(t, int64(10<<30), peak("org_storage_hours", "hour"), "the hour's largest, which an at-once budget compares with")
	assert.Equal(t, int64(10<<30), peak("org_storage_days", "day"))
}
