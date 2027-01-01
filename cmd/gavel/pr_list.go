package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/captain/pkg/timeexpr"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/filters"
	"github.com/flanksource/gavel/github"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/telemetry"
	"github.com/flanksource/gavel/internal/webassets"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/tenant"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
)

type PRListOptions struct {
	Author           string   `flag:"author" help:"GitHub username (default: @me)"`
	Since            string   `flag:"since" help:"Show PRs updated since (e.g. 7d, now-30d, 2024-01-01)" default:"7d"`
	State            string   `flag:"state" help:"PR state: open, closed, merged, all" default:"open"`
	All              bool     `flag:"all" help:"List PRs across all repos in the org"`
	Any              bool     `flag:"any" help:"Show PRs from all authors (remove @me filter)"`
	Bots             bool     `flag:"bots" help:"Include bot-authored PRs" default:"false"`
	Org              string   `flag:"org" help:"GitHub org for --all (auto-detected from git remote)"`
	Limit            int      `flag:"limit" help:"Maximum PRs to return" default:"50"`
	Status           bool     `flag:"status" help:"Show GitHub Actions check status counts"`
	CI               bool     `flag:"ci" help:"List default-branch (main) CI status across the org's repos pushed within --since (incl. private; needs repo scope)"`
	FailedOnly       bool     `flag:"failed-only" help:"With --ci, show only repos whose default branch is currently failing"`
	Logs             bool     `flag:"logs" help:"Fetch failed job log tails (requires --status -v, uses extra API quota)"`
	URL              bool     `flag:"url" help:"Show PR URL instead of number"`
	UI               bool     `flag:"ui" help:"Open PR dashboard in browser with live updates"`
	Open             bool     `flag:"open" help:"Open the PR dashboard in the browser"`
	MenuBar          bool     `flag:"menu-bar" help:"Launch gavel-menu-bar for this dashboard on macOS"`
	Interval         string   `flag:"interval" help:"Poll interval for --ui/--menu-bar (e.g. 30s, 1m, 5m)" default:"60s"`
	Addr             string   `flag:"addr" help:"Interface to bind the --ui/--menu-bar HTTP server. Defaults to 0.0.0.0 (all interfaces); set localhost to restrict to this machine." default:"0.0.0.0"`
	Port             int      `flag:"port" help:"UI port (default 9092, use 0 to auto-scan from 9092 upward for the first free port)" default:"9092"`
	PersistPort      bool     `flag:"persist-port" help:"Write the bound port to ~/.config/gavel/pr-ui.port so gavel system status and WaitForReady can find it — set automatically by the launchd/systemd service files"`
	Dev              bool     `flag:"dev" help:"Dev mode: spawn the Vite dev server and reverse-proxy to it for hot-module-reload (requires a source checkout)"`
	DevDir           string   `flag:"dev-dir" help:"pr/ui source directory for the Vite dev server" default:"pr/ui"`
	Repos            []string `args:"true"`
	LaunchRoot       string   `flag:"launch-root" help:"Launch storage root" default:"."`
	LaunchLocalRoots []string `flag:"launch-local-root" help:"Enable local launch workspaces under these roots"`
	LaunchStore      string   `flag:"launch-store" help:"Result store: json or sqlite" default:"json"`
	CacheURL         string   `flag:"cache-url" help:"Valkey/Redis URL the dashboard's listing cache shares across processes, e.g. redis://localhost:6379/0 (or GAVEL_CACHE_URL); empty keeps it in this process"`

	// retention runs the retention cleanup alongside the dashboard; gavel serve sets it.
	retention bool
}

func (o PRListOptions) Help() api.Textable {
	return clicky.Text(`List GitHub pull requests — the gavel alternative to gh pr list.

Defaults to your open PRs (--author @me) updated in the last --since window (7d).
Optional positional args restrict to specific repos. Add check status with
--status, widen to the whole org with --all, or open a live browser dashboard
with --ui. --ci switches to default-branch CI health across the org's repos.
With positional repositories, --ci queries only those repositories.

Examples:
  gavel pr list                    # your open PRs from the last 7 days
  gavel pr list --status           # with Actions check status counts
  gavel pr list --all --org acme   # every open PR across the org
  gavel pr list --state all --any  # all states, all authors
  gavel pr list --ui               # live browser dashboard (port 9092)
  gavel pr list --ci acme/widgets  # default-branch checks for one repository
  gavel pr list --ci --failed-only # org repos whose default branch is red`)
}

var bareDurationRe = regexp.MustCompile(`^\d+[dhms]$`)

// closedPRLookback bounds how far back an on-demand closed-PR sync reaches on a
// full fetch. Closed/merged PRs accumulate without limit, so the UI's "show
// closed" opt-in caps the window at 30 days rather than pulling the whole history.
const closedPRLookback = 30 * 24 * time.Hour

func parseSince(s string) (parsed time.Time, err error) {
	// go-datemath may panic on malformed lexer input. Treat that the same as a
	// parse failure so CLI flags never crash the process.
	defer func() {
		if recover() != nil {
			parsed = time.Time{}
			err = fmt.Errorf("unable to parse since: %s", s)
		}
	}()
	if bareDurationRe.MatchString(s) {
		s = "now-" + s
	}
	parsed, err = timeexpr.Evaluate(s, time.Now())
	if err != nil {
		t, err2 := time.Parse("2006-01-02", s)
		if err2 != nil {
			return time.Time{}, fmt.Errorf("unable to parse since: %s", s)
		}
		return t, nil
	}
	return parsed, nil
}

// bindUIListener opens the TCP listener for the PR UI on the given interface
// and handles the --port=0 auto-scan contract: 0 means "start at DefaultUIPort
// and try the next 50 ports". Any other value is a fixed bind — a conflict is
// surfaced as an error so the user knows why the daemon couldn't start.
//
// host is the interface to bind (e.g. 0.0.0.0 for the LAN, localhost to
// restrict to this machine). Returns the bound listener so the caller doesn't
// have to re-bind (which could race-lose the port).
func bindUIListener(host string, requested int) (int, net.Listener, error) {
	if requested == 0 {
		port, l, err := service.ScanFreePort(host, service.DefaultUIPort, 50)
		if err != nil {
			return 0, nil, fmt.Errorf("scan for free UI port: %w", err)
		}
		return port, l, nil
	}
	addr := net.JoinHostPort(host, strconv.Itoa(requested))
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return 0, nil, fmt.Errorf("start PR UI server on %s: %w", addr, err)
	}
	return requested, l, nil
}

// resolveRepoArg is the repository a command argument names: a GitHub owner/name, or the URL of an
// Azure DevOps or GitLab repository, which the search config names it by.
func resolveRepoArg(arg string) (string, error) {
	if _, connectionRepos, err := splitConnectionRepos(context.Background(), []string{arg}); err != nil {
		return "", err
	} else if len(connectionRepos) == 1 {
		return arg, nil
	}
	if strings.HasPrefix(arg, "https://") || strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "github.com/") {
		return github.ParseRepoURL(arg)
	}

	if strings.Contains(arg, "/") {
		if info, err := os.Stat(arg); err == nil && info.IsDir() {
			return github.ResolveRepoFromDir(arg)
		}
		return arg, nil
	}

	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", arg, err)
	}
	return github.ResolveRepoFromDir(abs)
}

func buildPRSearchOpts(ctx context.Context, opts PRListOptions) (github.Options, github.PRSearchOptions, error) {
	author := opts.Author
	if author == "" && !opts.Any {
		author = "@me"
	}

	var since time.Time
	if opts.Since != "" {
		var err error
		since, err = parseSince(opts.Since)
		if err != nil {
			return github.Options{}, github.PRSearchOptions{}, err
		}
	}

	searchOpts := github.PRSearchOptions{
		Author:     author,
		Since:      since,
		State:      opts.State,
		All:        opts.All,
		Org:        opts.Org,
		Limit:      opts.Limit,
		Status:     opts.Status,
		Verbose:    clicky.Flags.LevelCount > 0,
		FetchLogs:  opts.Logs,
		ShowURL:    opts.URL,
		ShowAuthor: author != "@me",
	}

	if len(opts.Repos) > 0 {
		for _, arg := range opts.Repos {
			repo, err := resolveRepoArg(arg)
			if err != nil {
				return github.Options{}, github.PRSearchOptions{}, fmt.Errorf("cannot resolve %q: %w", arg, err)
			}
			searchOpts.Repos = append(searchOpts.Repos, repo)
		}
	}

	var ghOpts github.Options
	if len(searchOpts.Repos) == 0 {
		workDir, err := getWorkingDir(ctx)
		if err != nil {
			return github.Options{}, github.PRSearchOptions{}, fmt.Errorf("failed to get working directory: %w", err)
		}
		ghOpts.WorkDir = workDir
	}

	return ghOpts, searchOpts, nil
}

func runPRList(ctx context.Context, opts PRListOptions) (any, error) {
	if opts.UI || opts.MenuBar {
		return nil, runPRUI(opts, serveDatabaseNoMigrations)
	}

	if opts.CI {
		return runOrgBranchStatus(ctx, opts)
	}

	ghOpts, searchOpts, err := buildPRSearchOpts(ctx, opts)
	if err != nil {
		return nil, err
	}

	results, _, err := github.SearchPRs(ghOpts, searchOpts)
	if err != nil {
		return nil, err
	}

	if !opts.Bots {
		results = filterByBot(results, false)
	}

	return results, nil
}

// runOrgBranchStatus drives `gavel pr list --ci`: it reports default-branch CI
// status across an org's repos pushed within the --since window. Org is taken
// from --org or resolved the same way `--all` resolves it, so it works from any
// directory. Reuses --since/--failed-only so the recency filter matches the PR
// list's age semantics.
func runOrgBranchStatus(ctx context.Context, opts PRListOptions) (any, error) {
	var since time.Time
	if opts.Since != "" {
		var err error
		since, err = parseSince(opts.Since)
		if err != nil {
			return nil, err
		}
	}
	if len(opts.Repos) > 0 {
		return runRepoBranchStatus(opts, since)
	}

	ghOpts := github.Options{}
	org := opts.Org
	if org == "" {
		hidden, err := localHiddenOrgs(context.Background())
		if err != nil {
			return nil, err
		}
		resolved, err := github.ResolveDefaultOrg(ghOpts, hidden)
		if err != nil {
			return nil, fmt.Errorf("cannot determine org for --ci (use --org): %w", err)
		}
		org = resolved
	}

	results, _, err := github.FetchOrgDefaultBranchStatus(ghOpts, github.OrgStatusOptions{
		Org:        org,
		Since:      since,
		FailedOnly: opts.FailedOnly,
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func runRepoBranchStatus(opts PRListOptions, since time.Time) (any, error) {
	results := github.OrgBranchStatusResults{Org: opts.Org}
	for _, arg := range opts.Repos {
		repo, err := resolveRepoArg(arg)
		if err != nil {
			return nil, err
		}
		status, err := github.FetchDefaultBranchStatus(github.Options{Repo: repo})
		if err != nil {
			return nil, err
		}
		if !since.IsZero() && status.PushedAt.Before(since) {
			continue
		}
		if !opts.FailedOnly || status.CheckStatus != nil && status.CheckStatus.Failed > 0 {
			results.Repos = append(results.Repos, status)
		}
	}
	return results, nil
}

// scopePRSearch applies the dashboard's current scope to the startup search.
// The config's repos are the whole repo scope: the startup repo list only seeds
// the config, so clearing the repos in the dashboard returns the search to the
// startup mode (org-wide for `gavel serve`) instead of the startup repos.
func scopePRSearch(so github.PRSearchOptions, cfg ui.SearchConfig, hiddenOrgs []string) github.PRSearchOptions {
	so.Repos = cfg.Repos
	if len(cfg.Repos) > 0 {
		so.All = false
	}
	// IgnoredOrgs lets ResolveDefaultOrg skip hidden orgs when --all is set
	// without an explicit --org.
	so.IgnoredOrgs = hiddenOrgs
	if cfg.Org != "" {
		so.Org = cfg.Org
	}
	return so
}

// localHiddenOrgs is the local org's hidden-github-orgs filter, the orgs the
// dashboard's org chooser hides.
func localHiddenOrgs(ctx context.Context) ([]string, error) {
	store, err := localFilterStore(ctx, "hidden GitHub orgs")
	if err != nil {
		return nil, err
	}
	filter, err := store.Get(ctx, tenant.Local(), filters.HiddenGitHubOrgs)
	if err != nil {
		return nil, err
	}
	return filter.Values, nil
}

func runPRUI(opts PRListOptions, databaseMode serveDatabaseMode) error {
	if !opts.Dev {
		if _, err := webassets.Resolve(); err != nil {
			return err
		}
	}
	// The dashboard serves from the process's own working directory.
	ghOpts, searchOpts, err := buildPRSearchOpts(context.Background(), opts)
	if err != nil {
		return err
	}

	interval, err := time.ParseDuration(opts.Interval)
	if err != nil {
		return fmt.Errorf("invalid interval %q: %w", opts.Interval, err)
	}
	stopTelltale, err := telemetry.StartTelltale(true, version)
	if err != nil {
		return err
	}
	defer stopTelltale()

	searchOpts.Status = true

	// The UI always fetches every author (including bots) and narrows the list
	// client-side via the Authors filter (which carries @me / @bots chips), so
	// there is no server-side author or bot scoping here.
	searchOpts.Author = ""

	saved := ui.LoadSettings()
	if len(searchOpts.Repos) == 0 && len(saved.Repos) > 0 {
		searchOpts.Repos = saved.Repos
	}

	ctx, cancel := dashboardContext()
	defer cancel()
	// The dashboard mounts captain's SessionHandler, whose message route starts
	// chat runs in this process: prune them, and stop them when the server exits.
	stopSessionHost := captaincli.StartSessionHost(ctx)
	defer stopSessionHost()
	runtime, err := startServeRuntime(ctx, defaultServeRuntimeDependencies, databaseMode)
	if err != nil {
		return err
	}
	filterStore, err := dashboardFilters(ctx, runtime, databaseMode)
	if err != nil {
		return err
	}
	// Without a database there is no store, and artifact.Blobs reports ErrNoStore where it is used.
	if runtime.DB != nil {
		if ctx, err = attachArtifactStore(ctx, runtime.DB); err != nil {
			return err
		}
	}
	tracker, err := startGitTracker(ctx, runtime.DB)
	if err != nil {
		return err
	}
	if tracker != nil {
		// No scan starts once the dashboard exits, and one running finishes first.
		defer tracker.Close()
	}
	if opts.retention && runtime.DB != nil {
		if err := startRetention(ctx, runtime.DB, ghcache.Shared(), ""); err != nil {
			return err
		}
	}
	srv := ui.NewServer(serveContext(ctx, tracker), interval, ghOpts, ui.SearchConfig{
		Repos:   searchOpts.Repos,
		All:     searchOpts.All,
		Org:     searchOpts.Org,
		Project: saved.Project,
	})
	if err := configureLocalDashboard(ctx, srv, runtime, databaseMode, filterStore); err != nil {
		return err
	}
	launchService, err := newLaunchService(ctx, opts.LaunchRoot, opts.LaunchStore, opts.LaunchLocalRoots, 30*time.Second)
	if err != nil {
		return err
	}
	defer func() {
		if err := launchService.Close(); err != nil {
			logger.Errorf("close launch service: %v", err)
		}
	}()
	srv.SetLaunchService(launchService)
	listings, closeListings, err := openDashboardListings(ctx, opts.cacheURL())
	if err != nil {
		return err
	}
	defer closeListings()
	srv.SetListings(ctx, listings)
	if runtime.DB != nil {
		if err := srv.StartWorkspaceData(ctx, runtime.DB); err != nil {
			return err
		}
	}
	if err := startGitChangeFeed(ctx, srv, tracker, runtime.DB); err != nil {
		return err
	}
	startDashboardSync(ctx, srv, ghOpts, searchOpts, interval)
	return serveLocalDashboard(ctx, srv, opts)
}

func dashboardFilters(ctx context.Context, runtime serveRuntime, databaseMode serveDatabaseMode) (*filters.Store, error) {
	// The hidden projects and orgs an earlier gavel kept in its config files move
	// into the filters table the migrations just created.
	var filterStore *filters.Store
	if runtime.DB != nil {
		filterStore = filters.NewStore(runtime.DB)
	}
	if databaseMode == serveDatabaseWithMigrations && filterStore != nil {
		if err := ui.ImportFileFilters(ctx, filterStore); err != nil {
			return nil, err
		}
	}
	return filterStore, nil
}

func configureLocalDashboard(ctx context.Context, srv *ui.Server, runtime serveRuntime, databaseMode serveDatabaseMode, filterStore *filters.Store) error {
	blobs, err := verify.OpenGlobalStorage(ctx)
	if err != nil {
		return err
	}
	srv.SetBlobStore(blobs)
	if filterStore != nil {
		srv.SetFilterStore(filterStore)
	}
	// The catalog lives in the migrated database `gavel serve` opens; `pr list --ui` doesn't
	// migrate, so its database may predate the catalog.
	if databaseMode == serveDatabaseWithMigrations && runtime.DB != nil {
		srv.SetConnectionCatalog(runtime.DB)
		useConnectionCatalog(runtime.DB)
	}
	srv.SetFixtureSchemaProvider(func() (any, error) {
		return fixtureFormSchema()
	})
	srv.SetProjectActionOptionsProvider(projectActionCommandProvider{})
	srv.SetProjectCommitRunner(runDashboardCommit)
	catalog, err := dashboardToolCatalog()
	if err != nil {
		return err
	}
	srv.SetToolCatalog(catalog)
	// Surface the backend build metadata to the dashboard (window.__GAVEL__).
	ui.Build = ui.BuildInfo{Version: version, Commit: commit, Date: date}
	if runtime.IngestStats != nil {
		srv.SetIngestStats(runtime.IngestStats)
	}
	srv.SetPRRemote(localPRRemote)
	if cacheDir, err := os.UserCacheDir(); err == nil {
		srv.SetGitCache(&git.Cache{Root: filepath.Join(cacheDir, "gavel", "git-cache")})
	} else {
		logger.Warnf("no git cache for the commits and patches of Azure DevOps pull requests: %v", err)
	}
	return nil
}

func localPRSearch(srv *ui.Server, ghOpts github.Options, searchOpts github.PRSearchOptions) func(context.Context, time.Time) (github.PRSearchResults, *github.RateLimit, error) {
	return func(ctx context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error) {
		cfg := srv.GetConfig()
		so := searchOpts
		if !since.IsZero() {
			so.Since = since
		}
		// When the user opts into closed PRs, widen the fetch from open-only to
		// every state. Cap the lookback at closedPRLookback on a full fetch so an
		// on-demand sync pulls a bounded recent window rather than the whole
		// closed history; incremental fetches keep their narrower `since`.
		if srv.ShowClosed() {
			so.State = "all"
			if since.IsZero() {
				so.Since = time.Now().Add(-closedPRLookback)
			}
		}
		hiddenOrgs, err := localHiddenOrgs(ctx)
		if err != nil {
			return github.PRSearchResults{}, nil, err
		}
		// Azure DevOps and GitLab repositories named by URL are listed through their
		// connections; a config naming only those searches no GitHub repositories.
		var connectionRepos []connectionRepo
		if cfg.Repos, connectionRepos, err = splitConnectionRepos(ctx, cfg.Repos); err != nil {
			return github.PRSearchResults{}, nil, err
		}
		so = scopePRSearch(so, cfg, hiddenOrgs)
		so.ShowAuthor = true
		// Drop known bots at the source unless the user asked to see them via
		// the @bots author chip. The bot set is learned from prior fetches, so
		// it tracks newly-appearing bots without a hardcoded list.
		if !srv.IncludeBots() {
			so.ExcludeAuthors = srv.KnownBots()
		}
		opts := ghOpts
		opts.Context = ctx
		return searchConfiguredPRs(ctx, opts, so, connectionRepos)
	}
}

func startDashboardSync(ctx context.Context, srv *ui.Server, ghOpts github.Options, searchOpts github.PRSearchOptions, interval time.Duration) {
	srv.RepoSearchFn = func() (github.PRSearchResults, error) {
		since, _ := parseSince("30d")
		results, _, err := github.SearchPRs(ghOpts, github.PRSearchOptions{
			All:   true,
			Org:   searchOpts.Org,
			State: "open",
			Since: since,
			Limit: 100,
		})
		return results, err
	}

	poller := ui.NewPoller(srv, localPRSearch(srv, ghOpts, searchOpts), interval)
	poller.Start(ctx)

	syncer := ui.NewDetailSyncer(srv, srv.DetailCache(), ghOpts)
	srv.SetDetailSyncer(syncer)
	syncer.Start(ctx)

	testRunSyncer := ui.NewTestRunSyncer(srv)
	srv.SetTestRunSyncer(testRunSyncer)
	testRunSyncer.Start(ctx)
}

func serveLocalDashboard(ctx context.Context, srv *ui.Server, opts PRListOptions) error {
	if opts.Dev {
		proxy, err := devProxy(ctx, prDashboardDev, opts.DevDir)
		if err != nil {
			return err
		}
		srv.SetDevProxy(proxy)
	} else if err := srv.PrepareAssets(); err != nil {
		return err
	}

	var dashboardURL, networkURL string
	if opts.UI || opts.MenuBar {
		port, listener, err := bindUIListener(opts.Addr, opts.Port)
		if err != nil {
			return err
		}
		// dashboardURL is loopback for wildcard binds — see localHost; the
		// menu-bar webview renders a blank popover on a private IP.
		dashboardURL, networkURL = testui.URLs(opts.Addr, port)
		if opts.PersistPort {
			// Only the managed daemon (launchd/systemd) writes to the port
			// file — foreground `pr list --ui` runs skip this to avoid
			// clobbering the daemon's entry on shared dev machines.
			if err := service.WriteUIPort(port); err != nil {
				// Consumers fall back to DefaultUIPort when the port file
				// is unreadable; a write failure is a warning not a fatal.
				logger.Warnf("persist pr-ui port: %v", err)
			}
		}

		go serveHTTP(ctx, listener, telemetry.HTTPHandler(srv.Handler()))

		logger.Infof("%s", testui.Banner("PR Dashboard", dashboardURL, networkURL))
	}

	return runDashboardFrontend(ctx, dashboardURL, opts)
}

func runDashboardFrontend(ctx context.Context, dashboardURL string, opts PRListOptions) error {
	if opts.Open {
		if err := testui.OpenBrowser(dashboardURL); err != nil {
			logger.Warnf("open the dashboard in a browser: %v", err)
		}
	}
	if opts.MenuBar {
		return serveWithMenuBar(ctx, dashboardURL)
	}

	<-ctx.Done()
	return nil
}

func filterByBot(items github.PRSearchResults, botsOnly bool) github.PRSearchResults {
	var filtered github.PRSearchResults
	for _, item := range items {
		if github.IsBotAuthor(item.Author) == botsOnly {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func init() {
	clicky.RegisterSubCommandFn("pr", func(pr *cobra.Command) {
		replaceEntityList(pr)
		clicky.AddNamedCommandWithContext("list", pr, PRListOptions{}, runPRList).Short = "List PRs, optionally with CI status or a live browser dashboard (--ui)"
	}, clicky.SubCommandOptions{Plain: true})
}
