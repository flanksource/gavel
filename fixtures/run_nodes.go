package fixtures

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/flanksource/clicky/task"
	dbcontext "github.com/flanksource/commons-db/context"
	flanksourceContext "github.com/flanksource/commons/context"
)

// withRunSecrets is ctx keeping every secret resolved under it until the run
// ends, so a connection its setups and steps share is authorized once. ctx's
// own logger is kept: NewContext would set the standard one over it.
func withRunSecrets(ctx context.Context) context.Context {
	return dbcontext.NewContext(ctx, flanksourceContext.WithLogger(flanksourceContext.LoggerFromContext(ctx))).WithSecretTTL(0)
}

// RunNodes executes every test node in a fixture tree and returns one result per
// test, in tree order, plus the execution snapshot the run ended on.
//
// It is the one node runner: `gavel fixtures run` drives whole files through
// Runner, and every caller that already holds a parsed tree — a TODO's
// `## Verification` section, the definition-of-done verifier, the reproduction
// steps — goes through here instead of re-implementing the walk and the
// node-type dispatch. Two dispatchers meant a fixture kind added to one of them
// silently never ran in the other.
//
// Progress is reported to the ProgressSink on ctx (see WithProgressSink); the
// returned snapshot is the same tree the sink last saw, so a caller that wants
// only the final state need not register one.
//
// A node that could not be dispatched is a result with an error status, not a
// dropped node: the caller's verdict has to see it. An error return means the
// walk itself could not continue (a progress sink that failed), and the results
// collected so far are returned with it.
func RunNodes(ctx context.Context, nodes []*FixtureNode, opts RunOptions) (_ []FixtureResult, _ *ExecutionSnapshot, runErr error) {
	var release func() error
	opts.Runners, release = executionRunners(opts.Runners)
	defer func() { runErr = errors.Join(runErr, release()) }()
	if ctx == nil {
		return nil, nil, fmt.Errorf("fixtures: RunNodes requires a context")
	}
	if hasDocumentDAG(nodes) {
		return nil, nil, fmt.Errorf("fixtures: %s %w", firstOriginFile(nodes), errDocumentDAG)
	}
	if err := opts.ProcessRuntime.Validate(); err != nil {
		return nil, nil, err
	}
	if opts.ProcessRuntime.Isolated() {
		return runNodesIsolated(ctx, nodes, opts)
	}
	ctx = withRunSecrets(ctx)
	if opts.Context == nil {
		opts.Context = ctx
	}
	if opts.Evaluator == nil {
		evaluator, err := NewCELEvaluator()
		if err != nil {
			return nil, nil, fmt.Errorf("fixtures: create CEL evaluator: %w", err)
		}
		opts.Evaluator = evaluator
	}

	reporter := NewExecutionReporter(nodes, opts.WorkDir, nil, ProgressSinkFromContext(ctx))
	defer func() { runErr = errors.Join(runErr, reporter.Close(ctx)) }()
	if err := reporter.Publish(ctx); err != nil {
		return nil, nil, fmt.Errorf("fixtures: publish queued fixture progress: %w", err)
	}
	setup, err := prepareNodeSetup(ctx, nodes, opts)
	if err != nil {
		return nil, nil, err
	}
	ownScope := opts.Scope == nil
	if ownScope {
		seed := opts.Setup
		if setup != nil {
			seed = setup.prepared()
		}
		opts.Scope = NewStepScope(scopeSeed(seed, firstFrontMatter(nodes), opts.ProcessRuntime.Env, nil))
		opts.Scope.recordsFile = firstOriginFile(nodes)
		seed.addSecrets(opts.Scope)
	}
	if err := setup.attach(opts.Scope, ownScope); err != nil {
		return nil, nil, errors.Join(err, setup.setups.cleanup())
	}
	previous := append([]FixtureResult(nil), opts.PreviousResults...)
	results, err := runNodeTree(ctx, nodes, opts, reporter, &previous, setup)
	if ownScope {
		results = append(results, teardownResults(ctx, opts.Scope)...)
	}
	snapshot := reporter.Snapshot()
	return results, &snapshot, err
}

// firstOriginFile is the file the first node that names one came from: the
// fixture file a RunNodes scope runs, which names its record store's run.
func firstOriginFile(nodes []*FixtureNode) string {
	file := ""
	for _, node := range nodes {
		if node == nil {
			continue
		}
		node.Walk(func(n *FixtureNode) {
			if file == "" && n.Origin != nil {
				file = n.Origin.File
			}
		})
	}
	return file
}

func runNodeTree(ctx context.Context, nodes []*FixtureNode, opts RunOptions, reporter *ExecutionReporter, previous *[]FixtureResult, setup *nodeSetup) ([]FixtureResult, error) {
	var results []FixtureResult
	for _, node := range nodes {
		if node == nil {
			continue
		}
		if node.Test != nil {
			if err := reporter.StartFixture(ctx, node); err != nil {
				return results, err
			}
			nodeOpts := opts
			nodeOpts.PreviousResults = *previous
			nodeCtx := reporter.tracker.bindFixture(ctx, node)
			nodeOpts.Progress = fixtureProgressFromContext(nodeCtx)
			result := setup.run(nodeCtx, *node.Test, nodeOpts)
			results = append(results, result)
			*previous = append(*previous, result)
			if err := reporter.CompleteFixture(ctx, node, result); err != nil {
				return results, err
			}
		}
		childResults, err := runNodeTree(ctx, node.Children, opts, reporter, previous, setup)
		results = append(results, childResults...)
		if err != nil {
			return results, err
		}
	}
	return results, nil
}

// RunNode runs one fixture test through the dispatch every caller shares —
// `gavel fixtures run` and RunNodes alike, so a kind registered once runs
// everywhere: a fixture that declares traces but runs without a
// trace host is refused, a skip declaration honoured, then the node runs through its Kind
// (DefaultKinds) — markdown fences and rows lower to exec/test/lint/ai, a
// YAML/JSON step names its kind.
//
// Given no opts.Scope, the node is a fixture of its own: it gets a fresh scope
// that is torn down before RunNode returns, folding a background verdict into
// the result's children and a teardown failure into its error.
func RunNode(ctx context.Context, test FixtureTest, opts RunOptions) FixtureResult {
	ctx = withRunSecrets(ctx)
	var result FixtureResult
	if opts.Scope == nil {
		var release func() error
		opts.Runners, release = executionRunners(opts.Runners)
		opts.Scope = NewStepScope(scopeSeed(opts.Setup, test.FrontMatter, opts.ProcessRuntime.Env, nil))
		opts.Setup.addSecrets(opts.Scope)
		result = foldTeardown(dispatchNode(ctx, test, opts), teardownResults(ctx, opts.Scope))
		if err := release(); err != nil {
			result = foldTeardown(result, []FixtureResult{nodeError(test, "release runners: "+err.Error())})
		}
	} else {
		result = dispatchNode(ctx, test, opts)
	}
	if len(opts.Changed) > 0 {
		if result.Metadata == nil {
			result.Metadata = map[string]interface{}{}
		}
		result.Metadata["changed_files"] = opts.Changed
	}
	return result
}

func dispatchNode(ctx context.Context, test FixtureTest, opts RunOptions) FixtureResult {
	if declared := test.DeclaredTraces(); declared != nil && len(*declared) > 0 && opts.Traces == nil {
		return nodeError(test, "declares traces: but runs without a trace host; run it through a fixture runner (gavel fixtures, gavel test)")
	}
	reason, skipErr := test.ShouldSkip(opts)
	if skipErr != nil {
		return nodeError(test, skipErr.Error())
	}
	if reason != "" {
		return FixtureResult{Name: test.Name, Status: task.StatusSKIP, Test: test, Error: reason}
	}
	return runStep(ctx, test, opts)
}

func nodeError(test FixtureTest, msg string) FixtureResult {
	return FixtureResult{Name: test.Name, Status: task.StatusERR, Test: test, Error: msg}
}

// ParseMarkdownDocument parses a complete fixture markdown document — YAML front
// matter included — into a fixture tree. It is the string twin of
// ParseMarkdownFixturesWithTree, for callers whose document never touched disk
// (a workflow's `verify.fixture`, an issue body, a document on stdin).
func ParseMarkdownDocument(name, markdown, sourceDir string, opts ParseOptions) (*FixtureNode, error) {
	frontMatter, body, err := SplitFrontMatter(markdown)
	if err != nil {
		return nil, err
	}
	if frontMatter != nil {
		frontMatter.CleanMetadata()
	}
	return ParseMarkdownContentWithTree(name, body, sourceDir, frontMatter, opts)
}

// SplitFrontMatter separates a markdown document's leading `---` YAML block from
// its body. A document that does not open with a delimiter has no front matter,
// which is not an error; malformed YAML inside one is.
func SplitFrontMatter(markdown string) (*FrontMatter, string, error) {
	scanner := bufio.NewScanner(strings.NewReader(markdown))
	scanner.Buffer(make([]byte, 0, 64*1024), maxFrontMatterLineBytes)
	if !scanner.Scan() {
		return nil, markdown, nil
	}
	if strings.TrimSpace(scanner.Text()) != "---" {
		return nil, markdown, nil
	}

	var frontMatterLines []string
	closed := false
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "---" {
			closed = true
			break
		}
		frontMatterLines = append(frontMatterLines, scanner.Text())
	}
	if !closed {
		return nil, "", fmt.Errorf("unterminated YAML front matter: no closing --- delimiter")
	}

	frontMatter, err := unmarshalFrontMatter([]byte(strings.Join(frontMatterLines, "\n")))
	if err != nil {
		return nil, "", err
	}

	var contentLines []string
	for scanner.Scan() {
		contentLines = append(contentLines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, "", err
	}
	return frontMatter, strings.Join(contentLines, "\n"), nil
}

// maxFrontMatterLineBytes bounds one scanned line. A fixture document can embed
// a whole YAML config or a base64 payload on one line, so the bound is generous;
// without one bufio's 64KiB default turns a long line into a silent truncation.
const maxFrontMatterLineBytes = 4 << 20
