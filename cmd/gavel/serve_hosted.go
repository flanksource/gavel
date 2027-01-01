// Runs `gavel serve --auth clerk`: Clerk sign-in in front of one dashboard per
// organization, with no host-local features (sessions, git, processes) exposed.
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/git"
	commonssecret "github.com/flanksource/commons-db/secret"
	commonshttp "github.com/flanksource/commons/http"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/budget"
	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/forge"
	"github.com/flanksource/gavel/github"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/github/installations"
	"github.com/flanksource/gavel/github/sharedaccount"
	shared "github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/telemetry"
	"github.com/flanksource/gavel/internal/webassets"
	"github.com/flanksource/gavel/missioncontrol"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/platform"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// clerkBackendHTTPClient reaches Clerk's Backend API; nil is the default client. It is a
// package variable so tests can route it to a fake Clerk.
var clerkBackendHTTPClient *http.Client

// clerkBackend reaches Clerk's Backend API with the instance's secret key.
func clerkBackend(opts DashboardOptions) api.ClerkOrganizations {
	return api.ClerkOrganizations{SecretKey: opts.clerkSecretKey, HTTPClient: clerkBackendHTTPClient}
}

const (
	// orgIdleTTL is how long an organization's dashboard stays built without requests.
	orgIdleTTL = 30 * time.Minute
	// membershipMaxAge is how stale gavel's copy of a user's Clerk memberships may get.
	membershipMaxAge = 5 * time.Minute
)

// githubNotConnected is every hosted org's GitHub credential until M5 mints App
// installation tokens; the host's own token is never used for an organization.
func githubNotConnected() (string, error) {
	return "", errors.New("connect GitHub to this organization to see its pull requests")
}

func runHostedDashboard(opts DashboardOptions) error {
	tenant.SetHosted(true)
	defer tenant.SetHosted(false)
	if _, err := webassets.Resolve(); err != nil {
		return err
	}
	stopTelltale, err := telemetry.StartTelltale(false, version)
	if err != nil {
		return err
	}
	defer stopTelltale()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opened, err := shared.Shared(ctx, shared.WithMigrations())
	if err != nil {
		return fmt.Errorf("open the database: %w", err)
	}
	db, err := shared.Require(ctx, "gavel serve --auth clerk")
	if err != nil {
		return err
	}
	logger.Infof("%s", serveDatabaseStartupMessage(opened, 0))
	opts.prepareHostedAssets = (*ui.Server).PrepareAssets
	stack, err := hostedDashboard(ctx, opts, db, ghcache.Shared())
	if err != nil {
		return err
	}
	defer stack.stop()
	if err := startRetention(ctx, db, ghcache.Shared(), ui.TranscriptsDir(opts.DataDir)); err != nil {
		return err
	}
	var runLifetime time.Duration
	if stack.dispatcher != nil {
		runLifetime = stack.dispatcher.RunLifetime()
	}
	if err := startUsageRollups(ctx, db, runLifetime); err != nil {
		return err
	}
	ui.Build = ui.BuildInfo{Version: version, Commit: commit, Date: date}

	_, listener, err := bindUIListener(opts.Addr, opts.Port)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: telemetry.HTTPHandler(stack.handler), ReadHeaderTimeout: 10 * time.Second}
	go server.Serve(listener) //nolint:errcheck
	defer server.Close()      //nolint:errcheck
	logger.Infof("Hosted dashboard at %s (listening on %s)", opts.PublicURL, listener.Addr())

	var pushListener net.Listener
	if opts.SSHAddr != "" {
		push, err := hostedPushServer(opts, db, stack)
		if err != nil {
			return err
		}
		defer push.Close() //nolint:errcheck
		pushListener, err = net.Listen("tcp", opts.SSHAddr)
		if err != nil {
			return fmt.Errorf("listen for pushes on %s: %w", opts.SSHAddr, err)
		}
		go push.Serve(pushListener) //nolint:errcheck
		logger.Infof("Hosted push server listening on %s", pushListener.Addr())
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)
	<-sig
	stack.stopRecovery()
	run.Shared().StopAdmission()
	if stack.dispatcher != nil {
		stack.dispatcher.StopAdmission()
	}
	server.SetKeepAlivesEnabled(false)
	if err := listener.Close(); err != nil {
		logger.Warnf("stop hosted HTTP listener: %v", err)
	}
	if pushListener != nil {
		if err := pushListener.Close(); err != nil {
			logger.Warnf("stop hosted SSH listener: %v", err)
		}
	}
	detachRuns(run.Shared(), stack.dispatcher)
	return nil
}

// takeOverJobs takes over each of jobs through takeOver.
func takeOverJobs(ctx context.Context, jobs []sandbox.DetachedJob, takeOver func(context.Context, sandbox.DetachedJob) error) {
	taken := 0
	for _, job := range jobs {
		if err := takeOver(ctx, job); err != nil {
			logger.Warnf("take over the job the serve before left running: %v", err)
			continue
		}
		taken++
	}
	if taken > 0 {
		logger.Infof("took over %d sandbox jobs the serve before left running", taken)
	}
}

// runDetachTimeout bounds how long a stopping serve waits for its runs to let go, within the
// 30 seconds Kubernetes gives a pod to stop.
const runDetachTimeout = 20 * time.Second

// detachRuns lets go of the runs in flight before anything else stops, and of the jobs
// dispatcher follows when it is set, so they run on in their environments for the serve after this
// one to take over rather than being stopped with it.
func detachRuns(runs *run.Registry, dispatcher *sandbox.Dispatcher) {
	ctx, cancel := context.WithTimeout(context.Background(), runDetachTimeout)
	defer cancel()
	if err := runs.Detach(ctx); err != nil {
		logger.Warnf("detach the runs in flight: %v", err)
	}
	if dispatcher == nil {
		return
	}
	if err := dispatcher.DetachJobs(ctx); err != nil {
		logger.Warnf("%v", err)
	}
}

// hostedStack is what --auth clerk serves over HTTP, and the membership resolver the
// push server shares with it.
type hostedStack struct {
	handler      http.Handler
	members      *api.Members
	stopRecovery context.CancelFunc
	// dispatcher runs push checks; nil without --sandbox.
	dispatcher *sandbox.Dispatcher
	// stop releases every organization's Server.
	stop func()
}

// hostedDashboard builds the handler --auth clerk serves: the Authenticator in front of
// one dashboard Server per organization, and an org-less Server for page loads.
func hostedDashboard(ctx context.Context, opts DashboardOptions, db *gorm.DB, cache *ghcache.Store) (hostedStack, error) {
	// Each organization reaches its repositories with its own credentials, never the host's
	// connection files or local catalog.
	useLocalConnections(false)
	interval, err := time.ParseDuration(opts.Interval)
	if err != nil {
		return hostedStack{}, fmt.Errorf("invalid interval %q: %w", opts.Interval, err)
	}
	authConfig, backend, auth := hostedAuth(opts, db)
	billingWebhook, err := hostedBilling(ctx, opts, db, backend, authConfig.Issuer)
	if err != nil {
		return hostedStack{}, err
	}

	app, account, err := hostedGitHubAccount(opts, db)
	if err != nil {
		return hostedStack{}, err
	}
	sources, err := hostedSources(opts.DataDir, db, account)
	if err != nil {
		return hostedStack{}, err
	}
	// Before anything here runs git: a lock found now was left by a git killed with the
	// previous serve, as the chart replaces serve only once the old one has stopped.
	if err := sources.RemoveStaleLocks(); err != nil {
		return hostedStack{}, err
	}
	blobs, err := verify.OpenGlobalStorage(ctx)
	if err != nil {
		return hostedStack{}, err
	}
	secret, err := base64.StdEncoding.DecodeString(opts.secretKey)
	if err != nil {
		return hostedStack{}, fmt.Errorf("decode GAVEL_SECRET_KEY: %w", err)
	}
	// Organizations' model keys are encrypted with a local key derived from the secret.
	commonssecret.KMSConnection = modelkeys.KeeperConnection(secret)
	commonssecret.InvalidateKeeper()
	// Sandbox jobs authenticate with their run token; runs on substrate reach it through serve,
	// as their run.
	runs := &ui.RunsAPI{DB: db, TokenKey: runTokenKey(secret), Cache: cache, Sources: sources}
	runs.PRs = func(ctx context.Context, org uuid.UUID, url string) (provider.Client, int, error) {
		var token func() (string, error)
		if account != nil {
			token = account.TokenSource(org)
		}
		return ui.OrganizationPRs(token, cache.ForOrg(org), ui.OrgConnections{DB: db, Scope: tenant.Scope{OrgID: org},
			Options: git.ClientOptions{Defensive: true}})(ctx, url)
	}
	dispatcher, err := newSandboxDispatcher(ctx, opts, db, cache, secret, sources, runs.Handler())
	if err != nil {
		return hostedStack{}, err
	}
	substrateBackend, err := substrateAgentBackend(opts)
	if err != nil {
		return hostedStack{}, err
	}

	var missionControl *missioncontrol.Source
	if opts.MissionControlURL != "" {
		missionControl = missioncontrol.New(opts.MissionControlURL, opts.missionControlToken, opts.MissionControlInfra)
	}

	listings, closeListings, err := openDashboardListings(ctx, opts.cacheURL())
	if err != nil {
		return hostedStack{}, err
	}
	host := &hostedDashboards{
		opts: opts, db: db, cache: cache, interval: interval, account: account, sources: sources,
		blobs: blobs, runs: runs, dispatcher: dispatcher, substrateBackend: substrateBackend,
		measured:   ui.MeasuredUsage{MissionControl: missionControl, View: opts.MissionControlOrgView},
		authConfig: authConfig, listings: listings, billingWebhook: billingWebhook,
	}
	return host.start(ctx, hostedStartup{
		auth: auth, backend: backend, app: app, secret: secret, closeListings: closeListings,
	})
}

type hostedStartup struct {
	auth          *ui.Authenticator
	backend       api.ClerkOrganizations
	app           *github.App
	secret        []byte
	closeListings func()
}

func (host *hostedDashboards) start(ctx context.Context, startup hostedStartup) (hostedStack, error) {
	dispatcher := host.dispatcher
	orgs := ui.NewOrgServers(host.newServer, orgIdleTTL)
	shellCtx, stopShell := context.WithCancel(ctx)
	recoveryCtx, stopRecovery := context.WithCancel(ctx)
	shell := ui.NewServer(gavelctx.New(shellCtx), host.interval, github.Options{TokenSource: githubNotConnected}, ui.SearchConfig{})
	stop := func() {
		stopRecovery()
		orgs.Close()
		stopShell()
		host.orgWork.Wait()
		startup.closeListings()
	}
	if host.opts.prepareHostedAssets != nil {
		if err := host.opts.prepareHostedAssets(shell); err != nil {
			stop()
			return hostedStack{}, err
		}
	}
	shell.SetHostedMode(true)
	disablePlugins()
	shell.SetAuthConfig(host.authConfig)
	if dispatcher != nil {
		if err := startSandboxWorkers(ctx, dispatcher, orgs.TakeOverJob); err != nil {
			stop()
			return hostedStack{}, err
		}
	}
	captain, err := captaindb.Use(host.db)
	if err != nil {
		stop()
		return hostedStack{}, fmt.Errorf("open Captain's prompt runs: %w", err)
	}
	// A deploy replaces serve's pod; the agent runs the old one left running are taken over, and
	// the other runs it drove are reclaimed once it stops reporting, and their sandboxes deleted.
	var takeOver, release func(context.Context) (int, error)
	if dispatcher != nil {
		takeOver = func(ctx context.Context) (int, error) { return takeOverDetachedRuns(ctx, host.db, orgs) }
		release = dispatcher.ReleaseReclaimedRuns
	}
	go reclaimOrphanedRunsEvery(recoveryCtx, captain, takeOver, release)
	handler, err := host.handler(ctx, startup.auth, startup.backend, startup.app, startup.secret, orgs, shell)
	if err != nil {
		stop()
		return hostedStack{}, err
	}
	if dispatcher != nil && dispatcher.Sticky != nil {
		go dispatcher.Sticky.Watch(ctx, stickyInterval)
	}
	return hostedStack{handler: handler, members: startup.auth.Members, stop: stop, stopRecovery: stopRecovery, dispatcher: dispatcher}, nil
}

func hostedAuth(opts DashboardOptions, db *gorm.DB) (ui.AuthConfigResponse, api.ClerkOrganizations, *ui.Authenticator) {
	issuer := strings.TrimRight(opts.ClerkIssuer, "/")
	authConfig := ui.AuthConfigResponse{Mode: authClerk, PublishableKey: opts.ClerkPublishableKey, Issuer: issuer, ClientID: opts.ClerkClientID}
	backend := clerkBackend(opts)
	jwks := api.NewJWKSCache(issuer+"/.well-known/jwks.json", authHTTPClient, 10*time.Minute)
	auth := &ui.Authenticator{
		Session:   api.SessionVerifier{Issuer: issuer, AuthorizedParties: []string{strings.TrimRight(opts.PublicURL, "/")}, JWKS: jwks},
		Access:    api.NewAccessTokenVerifier(issuer, opts.ClerkClientID, jwks, backend, properties.Duration(10*time.Minute, "auth.token.cache.ttl")),
		Members:   api.NewMembers(db, backend, issuer, membershipMaxAge),
		PublicURL: opts.PublicURL,

		ChromeExtensionID:       opts.ChromeExtensionID,
		TrustAnyChromeExtension: opts.TrustAnyChromeExtension,
	}
	return authConfig, backend, auth
}

// hostedBilling serves Clerk Billing's webhook and keeps plans reconciled, or is nil without it.
func hostedBilling(ctx context.Context, opts DashboardOptions, db *gorm.DB, backend api.ClerkOrganizations, issuer string) (*ui.BillingWebhook, error) {
	if opts.Billing != billingClerk {
		return nil, nil
	}
	verifier, err := api.NewClerkWebhook(opts.clerkWebhookSecret)
	if err != nil {
		return nil, fmt.Errorf("CLERK_WEBHOOK_SIGNING_SECRET: %w", err)
	}
	store := billing.Store{DB: db}
	go reconcilePlansEvery(ctx, func(ctx context.Context) ([]string, error) { return store.Reconcile(ctx, backend, issuer) })
	return &ui.BillingWebhook{Webhook: verifier, Clerk: backend, Store: store, Issuer: issuer}, nil
}

func hostedGitHubAccount(opts DashboardOptions, db *gorm.DB) (*github.App, hostedGitHub, error) {
	var app *github.App
	var account hostedGitHub
	switch {
	case opts.GitHubAuth == githubAuthGH:
		if _, err := sharedaccount.GHToken(); err != nil {
			return nil, nil, fmt.Errorf("--github-auth gh: %w", err)
		}
		account = sharedaccount.New(db, opts.GitHubRepos, sharedaccount.GHToken)
	case opts.GitHubAppID != "":
		id, err := opts.gitHubAppID()
		if err != nil {
			return nil, nil, fmt.Errorf("--github-app-id %q: %w", opts.GitHubAppID, err)
		}
		if app, err = github.LoadApp(id, opts.GitHubAppSlug, opts.GitHubAppPrivateKey); err != nil {
			return nil, nil, err
		}
		account = installations.Store{DB: db, App: app}
	}
	return app, account, nil
}

// startSandboxWorkers readies the sandbox for serve to take requests: the jobs the serve before
// left running are taken over through takeOver, when set, and the other runs it left are failed.
func startSandboxWorkers(ctx context.Context, dispatcher *sandbox.Dispatcher, takeOver func(context.Context, sandbox.DetachedJob) error) error {
	// A run left waiting for room when serve stopped lost its caller with it.
	if failed, err := dispatcher.FailQueuedRuns(ctx); err != nil {
		return err
	} else if failed > 0 {
		logger.Infof("failed %d sandbox runs left waiting for room when serve stopped", failed)
	}
	// Another run serve was following when it stopped can't report how it ended; it is failed
	// before serve takes a request that could start another, and its environment deleted meanwhile.
	failed, environments, err := dispatcher.FailInterruptedRuns(ctx)
	if err != nil {
		return err
	} else if failed > 0 {
		logger.Infof("failed %d sandbox runs serve was following when it stopped", failed)
	}
	if len(environments) > 0 {
		go func() {
			if err := dispatcher.DeleteEnvironments(ctx, environments); err != nil && ctx.Err() == nil {
				logger.Warnf("%v", err)
			}
		}()
	}
	// Recovery must see interrupted group members as finished. ResumeJob reserves
	// capacity synchronously and follows each job in the background.
	if takeOver != nil {
		jobs, err := sandbox.DetachedJobs(ctx, dispatcher.DB)
		if err != nil {
			return err
		}
		takeOverJobs(ctx, jobs, takeOver)
	}
	sweeper, _ := dispatcher.Executor.(sandbox.Sweeper)
	var templates templateSweeper
	if dispatcher.Templates != nil {
		templates = dispatcher.Templates
	}
	go sweepSandboxEvery(ctx, dispatcher, sweeper, templates)
	if dispatcher.Admission != nil {
		// Running runs stop once a cumulative budget of their organization is used up.
		go dispatcher.WatchBudgets(ctx, dispatcher.Admission.Recheck)
	}
	return nil
}

type hostedDashboards struct {
	opts             DashboardOptions
	db               *gorm.DB
	cache            *ghcache.Store
	interval         time.Duration
	account          hostedGitHub
	sources          *sandbox.Sources
	blobs            blob.Store
	runs             *ui.RunsAPI
	dispatcher       *sandbox.Dispatcher
	substrateBackend map[string]any
	measured         ui.MeasuredUsage
	authConfig       ui.AuthConfigResponse
	listings         *ui.Listings
	billingWebhook   *ui.BillingWebhook
	orgWork          sync.WaitGroup
}

func (h *hostedDashboards) newServer(ctx context.Context, scope tenant.Scope) (*ui.Server, error) {
	cfg, err := ui.LoadOrgSearchConfig(ctx, h.db, scope.OrgID)
	if err != nil {
		return nil, err
	}
	ghOpts := github.Options{Context: ctx, TokenSource: githubNotConnected, Cache: h.cache.ForOrg(scope.OrgID),
		RepoTokenSource: hostedRepoToken(h.db, h.account, scope)}
	if h.account != nil {
		ghOpts.TokenSource = h.account.TokenSource(scope.OrgID)
	}
	srv := ui.NewServer(gavelctx.New(ctx), h.interval, ghOpts, cfg)
	if h.opts.prepareHostedAssets != nil {
		if err := h.opts.prepareHostedAssets(srv); err != nil {
			return nil, err
		}
	}
	srv.SetOrg(scope.OrgID, h.db)
	srv.SetBlobStore(h.blobs)
	srv.SetHostedMode(true)
	srv.SetHostedWorkspaces(ui.HostedWorkspaces{DB: h.db, Sources: h.sources, PublicURL: h.opts.PublicURL})
	if h.dispatcher != nil && h.account != nil {
		go func() {
			if err := srv.RecoverHostedChecks(ctx); err != nil {
				logger.Errorf("recover hosted checks: %v", err)
			}
		}()
	}
	// Each org keeps its own git cache: a cache serves a commit it already holds without fetching
	// it again, so a cache two orgs shared would let one read the other's repository.
	srv.SetGitCache(&git.Cache{Root: filepath.Join(h.sources.DataDir, "git-cache", scope.OrgID.String())})
	srv.SetFixtureSchemaProvider(func() (any, error) { return fixtureFormSchema() })
	srv.SetMeasuredUsage(h.measured)
	if h.dispatcher != nil {
		srv.SetAgentRuns(ui.AgentRuns{
			Dispatcher: h.dispatcher, Substrate: h.substrateBackend, Sources: h.sources,
			Transcripts: ui.RunTranscripts{DB: h.db, DataDir: h.sources.DataDir}, RunAPI: h.runs.Handler(),
		})
	}
	srv.SetAuthConfig(h.authConfig)
	srv.SetListings(ctx, h.listings)
	if err := srv.StartWorkspaceData(ctx, h.db); err != nil {
		return nil, err
	}
	srv.SetPRRemote(func(ctx context.Context, pr github.PRListItem) (*git.Repository, error) {
		return forge.PullRequestRemote(ctx, h.db, scope, pr.URL, git.ClientOptions{Defensive: true})
	})
	syncer := ui.NewDetailSyncer(srv, srv.DetailCache(), ghOpts)
	syncer.SetSources(func(ctx context.Context) ([]ui.PRDetailSource, error) {
		groups, err := orgGitHubGroups(ctx, h.account, h.db, scope.OrgID)
		if err != nil {
			return nil, err
		}
		details := make([]ui.PRDetailSource, 0, len(groups))
		for _, group := range groups {
			options := group.Options()
			options.Context = ghOpts.Context
			options.Cache = h.cache.ForOrg(scope.OrgID)
			details = append(details, ui.PRDetailSource{Repos: group.Repos, Options: options})
		}
		return details, nil
	})
	srv.SetDetailSyncer(syncer)
	syncer.Start(ctx)
	poller := ui.NewPoller(srv, orgPRSearch(srv, h.account, h.cache, h.db, scope.OrgID), h.interval)
	h.orgWork.Go(func() { poller.Run(ctx) })
	changed := make(chan struct{}, 1)
	srv.SetConnectionsChanged(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	sync := orgRepoSync(h.db, h.account, scope.OrgID)
	h.orgWork.Go(func() { syncReposEvery(ctx, sync, srv, scope.OrgID, changed, repoSyncInterval) })
	return srv, nil
}

func (h *hostedDashboards) handler(ctx context.Context, auth *ui.Authenticator, backend api.ClerkOrganizations, app *github.App, secret []byte, orgs *ui.OrgServers, shell *ui.Server) (http.Handler, error) {
	opts, db, dispatcher := h.opts, h.db, h.dispatcher
	// The platform dashboard reads across organizations, so it is served beside the
	// per-org servers, not by them.
	platformAPI := &ui.PlatformAPI{
		Store: platform.Store{DB: db, Issuer: h.authConfig.Issuer}, Clerk: backend, App: app,
		MissionControl: h.measured.MissionControl, SubstrateView: opts.MissionControlSubstrateView, OrgView: opts.MissionControlOrgView,
	}
	// With --sandbox substrate the executor lists substrate's inventory over its own connection.
	if dispatcher != nil {
		if inventory, ok := dispatcher.Executor.(ui.SubstrateInventory); ok {
			platformAPI.Substrate = inventory
		}
		platformAPI.RunLifetime, platformAPI.Plans = dispatcher.RunLifetime(), dispatcher.Plans
		if dispatcher.Templates != nil {
			platformAPI.Sizes = dispatcher.Templates
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/api/platform/", platformAPI.Handler())
	if app != nil {
		link := &ui.GitHubLink{App: app, Store: installations.Store{DB: db, App: app}, Clerk: backend, SecretKey: secret}
		mux.Handle("/api/github/", link.Handler())
	} else {
		mux.Handle("/api/github/", ui.GitHubWithoutApp())
	}
	mux.Handle("/", orgs.Handler())

	// CI jobs authenticate with their own credential, not a Clerk session: a GitHub Actions OIDC
	// token, a GitLab CI ID token, or an Azure Pipelines job's access token. GitLab keys come only
	// from public addresses.
	gitlabKeys := api.NewJWKSCaches(&http.Client{Timeout: 10 * time.Second,
		Transport: commonshttp.Defensive(commonshttp.DefensiveOptions{Public: true})(http.DefaultTransport)}, 10*time.Minute)
	ciResults := &ui.CIResults{
		DB:   db,
		OIDC: api.GitHubOIDCVerifier{Audience: opts.PublicURL, JWKS: api.NewJWKSCache(api.GitHubOIDCJWKSURL, &http.Client{Timeout: 10 * time.Second}, 10*time.Minute)},
		GitLab: api.GitLabOIDCVerifier{Audience: opts.PublicURL, JWKS: func(issuer string) *api.JWKSCache {
			return gitlabKeys.For(strings.TrimRight(issuer, "/") + api.GitLabJWKSPath)
		}},
		ClientOptions: git.ClientOptions{Defensive: true},
		Cache:         h.cache,
	}
	root := http.NewServeMux()
	if opts.WorkspaceSSH || opts.SubstrateCacheProxyURL != "" {
		access := &workspaceauth.Service{DB: db, Members: auth.Members, Access: auth.Access, Issuer: h.authConfig.Issuer, Sources: h.sources, CachesOnly: !opts.WorkspaceSSH}
		if dispatcher != nil && dispatcher.Admission != nil {
			access.Plans = dispatcher.Admission.Budgets.Plans
			access.RunLifetime = dispatcher.RunLifetime()
		}
		if err := serveWorkspaceSource(opts, root, access, runTokenKey(secret)); err != nil {
			return nil, err
		}
		if opts.WorkspaceSSH {
			if err := serveWorkspaceAccess(ctx, opts, root, access); err != nil {
				return nil, err
			}
			if dispatcher != nil && dispatcher.Sticky != nil {
				dispatcher.Sticky.Proxy = access
			}
		}
		if dispatcher != nil && opts.SubstrateCacheProxyURL != "" {
			dispatcher.Cache = access
		}
	}
	root.Handle("/api/ci/", ciResults.Handler())
	root.Handle("/api/runs/", h.runs.Handler())
	// Substrate's credential provider fetches organizations' model keys, and GitHub tokens, for
	// their runs.
	if dispatcher != nil && opts.Sandbox == "substrate" && opts.credentialProviderToken != "" {
		credentials := &ui.CredentialsAPI{
			DB: db, Keys: modelkeys.Store{DB: db}, Atespace: opts.SubstrateAtespace,
			RunLifetime: dispatcher.RunLifetime(), Token: opts.credentialProviderToken,
			Budgets: &budget.Store{DB: db},
		}
		if app != nil {
			credentials.GitHubToken = app.ReadOnlyInstallationToken
		}
		root.Handle("/api/credentials/", credentials.Handler())
	}
	// Clerk Billing's events arrive signed by Clerk, not with a session.
	if h.billingWebhook != nil {
		root.Handle(billingWebhookPath, h.billingWebhook)
	}
	if len(opts.MCPClients) > 0 {
		(&ui.MCP{Auth: auth, Clients: opts.MCPClients, Issuer: h.authConfig.Issuer, Dashboard: orgs.Handler()}).Register(root)
		logger.Infof("Hosted MCP at %s%s", strings.TrimSuffix(opts.PublicURL, "/"), ui.MCPPath)
	}
	root.Handle("/", auth.Middleware(mux, shell.Handler()))
	return root, nil
}

// hostedSources is where sandbox jobs and hosted todo workspaces read repositories from: the
// pushed ones, and mirrors of the rest, fetched with the GitHub account's tokens or the
// repository's own git connection, whose remote is reached only at public addresses since the
// organization, not the operator, chose it. Mirrors named by GitHub repository id are removed.
func hostedSources(dataDir string, db *gorm.DB, account hostedGitHub) (*sandbox.Sources, error) {
	sources := &sandbox.Sources{DataDir: dataDir}
	if account != nil {
		sources.Token = account.RepoToken
	}
	sources.Connection = func(ctx context.Context, repo sandbox.Repo) (*git.Repository, error) {
		return forge.Remote(ctx, db, tenant.Scope{OrgID: repo.Org}, *repo.ConnectionID, repo.RemoteURL, git.ClientOptions{Defensive: true})
	}
	if err := sources.RemoveGitHubIDMirrors(); err != nil {
		return nil, err
	}
	return sources, nil
}

// hostedGitHub is how hosted orgs reach GitHub: their GitHub App installations
// (installations.Store), or one gh CLI login every org shares (sharedaccount.Account).
type hostedGitHub interface {
	// TokenSource is org's token for its PR dashboard and runs.
	TokenSource(org uuid.UUID) func() (string, error)
	// RepoToken is a token for a repository recorded with installationID.
	RepoToken(ctx context.Context, installationID int64) (string, error)
	// SearchGroups is org's repositories, grouped by the token they are searched with.
	SearchGroups(ctx context.Context, org uuid.UUID) ([]github.RepoGroup, error)
	// SyncAll re-reads org's repositories from GitHub.
	SyncAll(ctx context.Context, org uuid.UUID) error
}

// repoSyncInterval is how often an active organization's repositories are re-read from
// GitHub.
const repoSyncInterval = 10 * time.Minute

// repoSyncTimeout bounds one sync of an organization's repositories, which is also how long
// stopping the organization's dashboard can wait for it.
const repoSyncTimeout = 2 * time.Minute

// orgRepoSync re-reads org's repositories: from the server's GitHub account, when it has one,
// and from org's git connections, whose clients reach only public addresses since the
// organization, not the operator, chose them.
func orgRepoSync(db *gorm.DB, account hostedGitHub, org uuid.UUID) func(context.Context) error {
	return func(ctx context.Context) error {
		var errs []error
		if account != nil {
			errs = append(errs, account.SyncAll(ctx, org))
		}
		errs = append(errs, forge.SyncRepos(ctx, db, tenant.Scope{OrgID: org}, git.ClientOptions{Defensive: true}))
		return errors.Join(errs...)
	}
}

// syncReposEvery re-reads org's repositories with sync now, refreshing srv's PRs from them,
// then whenever changed signals and every interval until ctx ends. A sync in flight when ctx
// ends runs to completion rather than being cancelled partway through its queries.
func syncReposEvery(ctx context.Context, sync func(context.Context) error, srv *ui.Server, org uuid.UUID, changed <-chan struct{}, every time.Duration) {
	syncRepos := func() {
		syncCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), repoSyncTimeout)
		defer cancel()
		if err := sync(syncCtx); err != nil {
			logger.Warnf("sync the repositories of org %s: %v", org, err)
		}
	}
	syncRepos()
	select {
	case srv.RefreshCh() <- struct{}{}:
	default:
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			syncRepos()
		case <-changed:
			syncRepos()
		}
	}
}

// connectionPRsTimeout bounds one listing of an org's pull requests from its git connections.
const connectionPRsTimeout = 2 * time.Minute

func orgGitHubGroups(ctx context.Context, account hostedGitHub, db *gorm.DB, org uuid.UUID) ([]github.RepoGroup, error) {
	var groups []github.RepoGroup
	if account != nil {
		var err error
		if groups, err = account.SearchGroups(ctx, org); err != nil {
			return nil, err
		}
	}
	connectionGroups, err := forge.GitHubConnectionRepos(ctx, db, tenant.Scope{OrgID: org})
	if err != nil {
		return nil, fmt.Errorf("list the GitHub repositories of the organization's git connections: %w", err)
	}
	for _, group := range connectionGroups {
		token := group.Token
		groups = append(groups, github.RepoGroup{Name: fmt.Sprintf("git connection %q", group.Connection), Repos: group.Repos,
			Token: func() (string, error) { return token, nil }})
	}
	return groups, nil
}

// orgPRSearch is an org's PR poller search: each group of its GitHub repositories, searched with
// that group's token, then the open pull requests of the repositories its git connections bring,
// each listed through its connection with public addresses only. The GitHub repositories only a
// github.com connection brings are searched with that connection's token. An org without a GitHub
// account or such connections searches no GitHub repositories, and one without repositories has
// no PRs.
func orgPRSearch(srv *ui.Server, account hostedGitHub, cache *ghcache.Store, db *gorm.DB, org uuid.UUID) func(context.Context, time.Time) (github.PRSearchResults, *github.RateLimit, error) {
	return func(parent context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error) {
		ctx, cancel := context.WithTimeout(tenant.WithScope(context.WithoutCancel(parent), tenant.Scope{OrgID: org}), connectionPRsTimeout)
		defer cancel()
		groups, err := orgGitHubGroups(ctx, account, db, org)
		if err != nil {
			return nil, nil, err
		}
		all, rateLimit, err := searchGitHubPRs(ctx, srv, groups, cache, org, since)
		if err != nil {
			return all, rateLimit, err
		}
		listed, err := forge.PullRequests(ctx, db, tenant.Scope{OrgID: org}, git.ClientOptions{Defensive: true})
		all = append(all, ui.ConnectionPRItems(listed)...)
		if err != nil {
			return all, rateLimit, fmt.Errorf("list the pull requests of the organization's git connections: %w", err)
		}
		return all, rateLimit, nil
	}
}

// searchGitHubPRs searches each group of org's GitHub repositories with that group's token.
func searchGitHubPRs(ctx context.Context, srv *ui.Server, groups []github.RepoGroup, cache *ghcache.Store, org uuid.UUID, since time.Time) (github.PRSearchResults, *github.RateLimit, error) {
	if len(groups) == 0 {
		return nil, nil, nil
	}
	search := github.PRSearchOptions{State: "open", Since: since, Status: true, ShowAuthor: true}
	if srv.ShowClosed() {
		search.State = "all"
		if since.IsZero() {
			search.Since = time.Now().Add(-closedPRLookback)
		}
	}
	if !srv.IncludeBots() {
		search.ExcludeAuthors = srv.KnownBots()
	}
	var all github.PRSearchResults
	var rateLimit *github.RateLimit
	for _, group := range groups {
		search.Repos = group.Repos
		opts := group.Options()
		opts.Context = ctx
		opts.Cache = cache.ForOrg(org)
		results, rl, err := github.SearchPRs(opts, search)
		srv.NoteRateLimits(opts, rl)
		if err != nil {
			return all, rl, fmt.Errorf("search the pull requests of %s: %w", group.Name, err)
		}
		all = append(all, results...)
		rateLimit = rl
	}
	return all, rateLimit, nil
}

// hostedPushServer is the git push server for --auth clerk: registered SSH keys only,
// pushes to <org>/<repo> for the org's members, and no hook ever runs on the host.
func hostedPushServer(opts DashboardOptions, db *gorm.DB, stack hostedStack) (*serve.Server, error) {
	hostKey := opts.SSHHostKey
	if hostKey == "" {
		hostKey = filepath.Join(opts.DataDir, "ssh_host_key")
	}
	return serve.NewServer(serve.Options{
		HostKeyPath: hostKey,
		RepoDir:     filepath.Join(opts.DataDir, "repos"),
		Authorizer:  serve.DBAuthorizer{DB: db, Members: stack.members, Issuer: strings.TrimRight(opts.ClerkIssuer, "/"), DataDir: opts.DataDir},
		OnPushed:    pushChecks(stack.dispatcher), Version: version,
	})
}

// runTokenKey derives the key run tokens are signed with from GAVEL_SECRET_KEY, so a run token
// can't be mistaken for another value signed with the secret.
func runTokenKey(secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("gavel-run-token"))
	return mac.Sum(nil)
}

// hostedRepoToken is a hosted org's token for one of its GitHub repositories: the App
// installation that grants it, else the git connection that brings it; "" for a repository it
// holds neither way, which the org's own token answers for.
func hostedRepoToken(db *gorm.DB, account hostedGitHub, scope tenant.Scope) func(string) (string, error) {
	return func(repo string) (string, error) {
		access, err := forge.GitHubRepo(context.Background(), db, scope, repo)
		if err != nil {
			return "", err
		}
		if access.InstallationID == 0 {
			return access.ConnectionToken, nil
		}
		if account == nil {
			return "", fmt.Errorf("a GitHub App installation grants %s, but this server has no GitHub App", repo)
		}
		return account.RepoToken(context.Background(), access.InstallationID)
	}
}
