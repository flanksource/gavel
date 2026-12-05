// Exposes the package's queries to its external tests, which read their plans.
// Compiled only into tests.
package platform

// OrgRunsQuery is the query OrgUsage reads an organization's sized runs with.
const OrgRunsQuery = orgRunsQuery

// OrgRunsArgs are OrgRunsQuery's arguments.
var OrgRunsArgs = orgRunsArgs
