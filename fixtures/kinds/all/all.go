// Package all registers every fixture step kind gavel ships. Import it for its
// side effect wherever fixtures run — the gavel binary, the definition-of-done
// verifier, a TODO's checks — so a fixture document resolves the same kinds
// from every entry point:
//
//	import _ "github.com/flanksource/gavel/fixtures/kinds/all"
package all

import (
	// github-file-commands hook and the gavel:github-actions partial
	_ "github.com/flanksource/gavel/fixtures/hooks/github"
	// browser, playwright, agent-browser
	_ "github.com/flanksource/gavel/fixtures/kinds/browser"
	// facet (html/pdf/png reports)
	_ "github.com/flanksource/gavel/fixtures/kinds/facet"
	// go (a host build, cross-compiled for a remote runsOn)
	_ "github.com/flanksource/gavel/fixtures/kinds/gobuild"
	// form (and the fixture-level params: form)
	_ "github.com/flanksource/gavel/fixtures/kinds/form"
	_ "github.com/flanksource/gavel/fixtures/kinds/http"
	_ "github.com/flanksource/gavel/fixtures/kinds/notification"
	_ "github.com/flanksource/gavel/fixtures/kinds/pullrequest"
	// query
	_ "github.com/flanksource/gavel/fixtures/kinds/query"
	// services
	_ "github.com/flanksource/gavel/fixtures/kinds/services"
	_ "github.com/flanksource/gavel/fixtures/kinds/telltale"
	// todo, todo_prompt
	_ "github.com/flanksource/gavel/fixtures/kinds/todo"
	// exec, test, lint, ai
	_ "github.com/flanksource/gavel/fixtures/types"
)
