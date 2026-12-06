// Exposes the package's queries to its external tests, which read their plans.
// Compiled only into tests.
package platform

// OrgRunsQuery is the query OrgUsage reads an organization's sized runs with.
const OrgRunsQuery = orgRunsQuery

// OrgRunsArgs are OrgRunsQuery's arguments.
var OrgRunsArgs = orgRunsArgs

// OrgSpansSeriesQuery is the query OrgUsageSeries reads an organization's runs and sticky sandboxes with.
const OrgSpansSeriesQuery = orgSpansSeriesQuery

// EdgesArray is how OrgUsageSeries passes its bucket edges.
var EdgesArray = edgesArray

// ChangedCallsBatch is how many changed calls RecountChangedCalls reads at a time, which tests shrink.
var ChangedCallsBatch = &changedCallsBatch

// RollHoursQuery is the query RollClosedHours rolls every organization's hours with.
const RollHoursQuery = rollHoursQuery

// OrgRangeQuery and UnrolledRunsQuery are the raw reads RolledUpOrgUsage adds to the rollups.
const (
	OrgRangeQuery     = orgRangeQuery
	UnrolledRunsQuery = unrolledRunsQuery
)

// ChangedCallsQuery is the change feed RecountChangedCalls reads Captain's model calls with.
const ChangedCallsQuery = changedCallsQuery
