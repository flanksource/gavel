// Options for `gavel serve`: the PR dashboard flags plus authentication. --auth none
// serves one local user; --auth clerk serves many organizations behind Clerk sign-in.
package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/github/sharedaccount"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/sandbox"
)

const (
	authNone  = "none"
	authClerk = "clerk"

	// githubAuthApp serves hosted orgs the repositories their GitHub App installations grant;
	// githubAuthGH serves every org the --github-repos the server's gh CLI login reaches.
	githubAuthApp = "app"
	githubAuthGH  = "gh"

	// billingClerk bills hosted organizations through Clerk Billing.
	billingClerk = "clerk"
	// billingWebhookPath is where Clerk delivers Clerk Billing's events.
	billingWebhookPath = "/api/billing/clerk/webhook"
)

// DashboardOptions configures `gavel serve`. Secrets are read from the environment
// only (withEnv), so they never appear in flags, shell history or process lists.
type DashboardOptions struct {
	WorkspaceSSH         bool   `flag:"workspace-ssh" help:"Enable private SSH workspaces on Substrate using the proxy CSI controller"`
	ProxyURL             string `flag:"workspace-proxy-url" help:"Gavel Proxy control service HTTPS origin"`
	proxyRedis           string
	ProxyGrantPrivateKey string `flag:"proxy-grant-private-key" help:"Ed25519 PKCS#8 key for workspace grants"`
	ProxyGrantAudience   string `flag:"proxy-grant-audience" help:"Audience of workspace grants"`
	proxyServiceToken    string
	prepareHostedAssets  func(*ui.Server) error
	PRListOptions
	Auth                        string   `flag:"auth" help:"Authentication: none (local, single user) or clerk (hosted, one dashboard per Clerk organization)" default:"none"`
	PublicURL                   string   `flag:"public-url" help:"Origin users reach the dashboard at, e.g. https://gavel.example.com (required with --auth clerk)"`
	ChromeExtensionID           string   `flag:"chrome-extension-id" help:"ID of the Gavel Chrome extension whose cookie-signed writes the hosted dashboard accepts (--auth clerk)"`
	TrustAnyChromeExtension     bool     `flag:"trust-any-chrome-extension" help:"Accept cookie-signed writes from any Chrome extension, for unpacked builds whose ID varies (--auth clerk; not with --chrome-extension-id)"`
	ClerkIssuer                 string   `flag:"clerk-issuer" help:"Clerk Frontend API URL (or GAVEL_CLERK_ISSUER)"`
	ClerkPublishableKey         string   `flag:"clerk-publishable-key" help:"Clerk publishable key for the browser sign-in (or GAVEL_CLERK_PUBLISHABLE_KEY)"`
	ClerkClientID               string   `flag:"clerk-client-id" help:"Clerk public OAuth client ID that gavel login uses (or GAVEL_CLERK_CLIENT_ID)"`
	MCPClients                  []string `flag:"mcp-clients" help:"Serve hosted MCP at <public-url>/mcp to these Clerk OAuth client IDs, whose users can then test and lint their organizations' repositories; * is every client of the Clerk instance; repeat for each (or GAVEL_MCP_CLIENTS, comma-separated); empty serves none (--auth clerk)"`
	SSHAddr                     string   `flag:"ssh-addr" help:"Address for the hosted git push server, e.g. :2222 (--auth clerk only; gavel ssh serve is the local one)"`
	SSHHostKey                  string   `flag:"ssh-host-key" help:"Push server host key file; created if missing (default <data-dir>/ssh_host_key)"`
	DataDir                     string   `flag:"data-dir" help:"Directory for hosted repositories" default:"/var/lib/gavel"`
	GitHubAppID                 string   `flag:"github-app-id" help:"ID of the GitHub App organizations install to show their pull requests (--auth clerk)"`
	GitHubAppSlug               string   `flag:"github-app-slug" help:"URL name of the GitHub App, as in github.com/apps/<slug>"`
	GitHubAppPrivateKey         string   `flag:"github-app-private-key" help:"Path to the GitHub App's private key PEM (or GAVEL_GITHUB_APP_PRIVATE_KEY_FILE)"`
	GitHubAuth                  string   `flag:"github-auth" help:"How hosted orgs reach GitHub: app (their GitHub App installations) or gh (for development: every org shares this server's gh CLI login and --github-repos)" default:"app"`
	GitHubRepos                 []string `flag:"github-repos" help:"Repositories (owner/name) every org gets with --github-auth gh, or all for every one the gh CLI login can see; repeat for each"`
	Sandbox                     string   `flag:"sandbox" help:"Run hosted push checks and agent runs in a sandbox: docker, podman, kubernetes or substrate (--auth clerk); empty runs none"`
	SandboxImage                string   `flag:"sandbox-image" help:"Runner image sandbox jobs start from, e.g. ghcr.io/flanksource/gavel-runner:<version> (docker, podman, kubernetes); with substrate, the image each organization's copy of --substrate-template runs, by digest, or the template's own when empty"`
	SandboxNetwork              string   `flag:"sandbox-network" help:"Bridge network sandbox containers join (docker, podman); see docs/sandbox.md" default:"gavel-sandbox"`
	SandboxServeAddr            string   `flag:"sandbox-serve-addr" help:"IP:port sandbox containers reach gavel serve at, the one private address the firewall allows (docker, podman)"`
	SandboxNamespace            string   `flag:"sandbox-namespace" help:"Namespace sandbox Jobs run in (kubernetes)" default:"gavel-sandbox"`
	ServePodSelector            string   `flag:"serve-pod-selector" help:"Labels of gavel serve's pods, which sandbox Jobs may reach (kubernetes)" default:"app.kubernetes.io/name=gavel"`
	SandboxSecretEnv            []string `flag:"sandbox-secret-env" help:"Environment variables copied from gavel serve into every sandbox job's secrets, such as ANTHROPIC_API_KEY for agent runs; repeat for each"`
	SandboxExtraDeny            []string `flag:"sandbox-extra-deny" help:"More CIDRs sandbox Jobs may not reach, such as cluster pod and service ranges outside RFC 1918 (kubernetes)"`
	SubstrateEnvAPI             string   `flag:"substrate-env-api" help:"ate-env-api gRPC address sandbox environments are created through (substrate)" default:"ate-env-api.ate-env.svc.cluster.local:7777"`
	SubstrateControl            string   `flag:"substrate-control" help:"ate-api-server gRPC address egress policies are set through (substrate)" default:"api.ate-system.svc.cluster.local:443"`
	SubstrateTokenFile          string   `flag:"substrate-token-file" help:"Bearer token file for ate-api-server, such as a projected ServiceAccount token with the api.ate-system.svc audience (substrate)"`
	SubstrateCAFile             string   `flag:"substrate-ca-file" help:"CA substrate's certificates chain to; without it or a client certificate, ate-api-server's isn't verified (substrate)"`
	SubstrateClientCert         string   `flag:"substrate-client-cert" help:"Client certificate the ingress in front of a substrate in another cluster requires; with it both APIs are reached over verified TLS (substrate)"`
	SubstrateClientKey          string   `flag:"substrate-client-key" help:"Key of --substrate-client-cert (substrate)"`
	SubstrateAtespace           string   `flag:"substrate-atespace" help:"Atespace sandbox environments are created in (substrate)" default:"ate-env"`
	SubstrateTemplate           string   `flag:"substrate-template" help:"Image template sandbox environments are created from, registered with ate-env manifest template --rootfs-image (substrate)"`
	SubstrateCPU                string   `flag:"substrate-cpu" help:"CPU of an organization's sandbox environments unless a platform admin set its own, such as 2 or 500m; empty is --substrate-template's (substrate)"`
	SubstrateMemory             string   `flag:"substrate-memory" help:"Memory of an organization's sandbox environments unless a platform admin set its own, such as 4Gi; empty is --substrate-template's (substrate)"`
	SubstrateMaxCPU             string   `flag:"substrate-max-cpu" help:"Largest CPU an organization admin can give their organization's sandbox environments, such as 4; empty caps nothing; platform admins aren't capped (substrate)"`
	SubstrateMaxMemory          string   `flag:"substrate-max-memory" help:"Largest memory an organization admin can give their organization's sandbox environments, such as 8Gi; empty caps nothing; platform admins aren't capped (substrate)"`
	SubstrateEgress             []string `flag:"substrate-egress" help:"More hosts sandbox environments may reach besides the Go, npm and Python registries and GitHub; repeat for each (substrate)"`
	SubstrateGavelName          string   `flag:"substrate-gavel-name" help:"The name substrate's credential provider knows this gavel by, in each run's model key URI, e.g. beta (substrate)"`
	SubstrateTrustBundle        string   `flag:"substrate-trust-bundle" help:"Path in the environment of the egress gateway's CA, which jobs trust for hosts with an injected credential (substrate)"`
	SubstrateCacheProxyURL      string   `flag:"substrate-cache-proxy-url" help:"gavel-proxy control service, an https:// origin, whose CSI driver mounts each organization's Go, golangci-lint and pnpm caches in its runs; empty mounts none (substrate)"`
	TelltaleProxy               string   `flag:"telltale-proxy" help:"telltale's proxy, http:// or https://host:port, the egress credential proxy runs reach the services it fronts through, with a JWT gavel signs and a placeholder credential; empty uses none (substrate)"`
	TelltaleCAFile              string   `flag:"telltale-ca-file" help:"telltale's MITM CA certificate, which runs trust besides their own CAs (--telltale-proxy)"`
	TelltaleSigningKey          string   `flag:"telltale-signing-key" help:"Directory with the key runs' telltale JWTs are signed with: key.pem (PKCS#8 ECDSA P-256), kid, issuer and audience (--telltale-proxy)"`
	TelltaleEnv                 []string `flag:"telltale-env" help:"NAME=placeholder a run's clients read as their credential, which telltale swaps for the real one; repeat for each (--telltale-proxy)"`
	MissionControlURL           string   `flag:"mission-control-url" help:"Mission Control backend the platform dashboard reads gavel's infrastructure from, e.g. https://mc.example.com/api (or GAVEL_MISSION_CONTROL_URL; its token is GAVEL_MISSION_CONTROL_TOKEN; --auth clerk)"`
	MissionControlInfra         string   `flag:"mission-control-infra" help:"Mission Control resource search selecting gavel's infrastructure for the platform dashboard, e.g. namespace=gavel"`
	MissionControlSubstrateView string   `flag:"mission-control-substrate-view" help:"Mission Control View, as namespace/name, whose panels graph substrate's metrics on the platform dashboard"`
	MissionControlOrgView       string   `flag:"mission-control-org-view" help:"Mission Control View, as namespace/name, whose panels measure one organization's CPU and memory from its variable org, the organization's ID, for platform admins and the organization's admins"`
	Billing                     string   `flag:"billing" help:"Bill hosted organizations: clerk (they subscribe to plans in Clerk Billing, whose compute minutes, storage and sticky sandboxes gavel holds them to; --sandbox substrate) or empty for none"`
	BillingPlans                string   `flag:"billing-plans" help:"Plan catalog file: each Clerk Billing plan's compute minutes, storage and sticky sandboxes (--billing clerk)"`
	WorkspaceWebhookAddr        string   `flag:"workspace-webhook-addr" help:"Address the workspace admission webhook serves TLS on, e.g. :9443, which gives Kubernetes pods labelled gavel.dev/workspace a prepared checkout and warm caches; empty runs none (--auth clerk; needs --proxy-grant-private-key and --proxy-grant-audience)"`
	WorkspaceWebhookNamespace   string   `flag:"workspace-webhook-namespace" help:"Namespace of gavel serve, its webhook Service and TLS Secret (--workspace-webhook-addr)"`
	WorkspaceWebhookService     string   `flag:"workspace-webhook-service" help:"Service the API server reaches the workspace webhook through, which its certificate names (--workspace-webhook-addr)" default:"gavel-workspace-webhook"`
	WorkspaceWebhookSecret      string   `flag:"workspace-webhook-secret" help:"Secret holding the workspace webhook's CA and certificate, which serve creates and renews (--workspace-webhook-addr)" default:"gavel-workspace-webhook-tls"`
	WorkspaceWebhookConfig      string   `flag:"workspace-webhook-config" help:"MutatingWebhookConfiguration whose caBundle serve keeps trusting that CA (--workspace-webhook-addr)" default:"gavel-workspace-webhook"`
	WorkspacePrepareImage       string   `flag:"workspace-prepare-image" help:"Runner image the gavel-prepare init container of opt-in workspace pods runs; sandbox jobs use their runner's (--workspace-webhook-addr)"`
	PropertiesFile              string   `flag:"properties-file" help:"Properties file with retention.* windows such as retention.job_logs=60d (default /etc/gavel/gavel.properties when it exists)"`

	clerkSecretKey string
	secretKey      string
	// credentialProviderToken authenticates the credential provider in substrate's cluster.
	credentialProviderToken string
	// missionControlToken is the Mission Control access token the platform dashboard reads with.
	missionControlToken string
	// clerkWebhookSecret is the signing secret of the Clerk webhook endpoint Clerk Billing's
	// events arrive at (--billing clerk).
	clerkWebhookSecret string
}

// withEnv fills settings left empty by flags from getenv, and reads the secrets.
func (o DashboardOptions) withEnv(getenv func(string) string) DashboardOptions {
	for _, setting := range []struct {
		value *string
		env   string
	}{
		{&o.ClerkIssuer, "GAVEL_CLERK_ISSUER"},
		{&o.ClerkPublishableKey, "GAVEL_CLERK_PUBLISHABLE_KEY"},
		{&o.ClerkClientID, "GAVEL_CLERK_CLIENT_ID"},
		{&o.GitHubAppPrivateKey, "GAVEL_GITHUB_APP_PRIVATE_KEY_FILE"},
		{&o.MissionControlURL, "GAVEL_MISSION_CONTROL_URL"},
	} {
		if *setting.value == "" {
			*setting.value = getenv(setting.env)
		}
	}
	if len(o.MCPClients) == 0 {
		o.MCPClients = splitList(getenv("GAVEL_MCP_CLIENTS"))
	}
	o.proxyServiceToken = getenv("GAVEL_PROXY_SERVICE_TOKEN")
	o.proxyRedis = getenv("GAVEL_PROXY_REDIS_URL")
	o.clerkSecretKey = getenv("CLERK_SECRET_KEY")
	o.secretKey = getenv("GAVEL_SECRET_KEY")
	o.credentialProviderToken = getenv("GAVEL_CREDENTIAL_PROVIDER_TOKEN")
	o.missionControlToken = getenv("GAVEL_MISSION_CONTROL_TOKEN")
	o.clerkWebhookSecret = getenv("CLERK_WEBHOOK_SIGNING_SECRET")
	return o
}

// splitList is a comma-separated setting's values, without empty ones.
func splitList(value string) []string {
	var values []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}

// gitHubAppID is --github-app-id as GitHub's numeric App ID.
// gitHubRepoProblems checks --github-repos for --github-auth gh: owner/name repositories, or
// just all.
func gitHubRepoProblems(repos []string) []error {
	if len(repos) == 0 {
		return []error{errors.New("--github-auth gh requires --github-repos: owner/name repositories, or all")}
	}
	if slices.Contains(repos, sharedaccount.AllRepos) {
		if len(repos) > 1 {
			return []error{errors.New("--github-repos all already serves every repository the gh CLI's login can see; drop the named ones")}
		}
		return nil
	}
	var problems []error
	for _, repo := range repos {
		if owner, name, ok := strings.Cut(repo, "/"); !ok || owner == "" || name == "" || strings.Contains(name, "/") {
			problems = append(problems, fmt.Errorf("--github-repos takes owner/name or all, got %q", repo))
		}
	}
	return problems
}

func (o DashboardOptions) gitHubAppID() (int64, error) {
	id, err := strconv.ParseInt(o.GitHubAppID, 10, 64)
	if err == nil && id <= 0 {
		err = errors.New("not positive")
	}
	return id, err
}

// hasProxyCredentials reports whether gavel can sign grants for gavel-proxy and call it.
func (o DashboardOptions) hasProxyCredentials() bool {
	return o.ProxyGrantPrivateKey != "" && o.ProxyGrantAudience != "" && len(o.proxyServiceToken) >= 32 && !strings.ContainsAny(o.proxyServiceToken, " \n\t\r")
}

// Validate reports every problem with the options at once. Messages never include secrets.
func (o DashboardOptions) Validate() error {
	var problems []error
	add := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	if o.WorkspaceSSH {
		if o.Auth != authClerk || !strings.HasPrefix(o.ProxyURL, "https://") || o.proxyRedis == "" {
			add("--workspace-ssh requires Clerk, --workspace-proxy-url with HTTPS and GAVEL_PROXY_REDIS_URL")
		}
		if !o.hasProxyCredentials() {
			add("--workspace-ssh requires proxy grant key, audience and a GAVEL_PROXY_SERVICE_TOKEN of at least 32 characters without whitespace")
		}
	}
	if o.SubstrateCacheProxyURL != "" {
		if o.Sandbox != "substrate" {
			add("--substrate-cache-proxy-url gives runs in substrate's environments their caches and needs --sandbox substrate")
		}
		if !strings.HasPrefix(o.SubstrateCacheProxyURL, "https://") {
			add("--substrate-cache-proxy-url must be an https:// origin, got %q", o.SubstrateCacheProxyURL)
		}
		if !o.hasProxyCredentials() {
			add("--substrate-cache-proxy-url requires proxy grant key, audience and a GAVEL_PROXY_SERVICE_TOKEN of at least 32 characters without whitespace")
		}
		if o.WorkspaceSSH && strings.TrimRight(o.ProxyURL, "/") != strings.TrimRight(o.SubstrateCacheProxyURL, "/") {
			add("--substrate-cache-proxy-url and --workspace-proxy-url must be the same gavel-proxy, as a cluster has one")
		}
	}
	if o.SSHAddr != "" {
		if _, port, err := net.SplitHostPort(o.SSHAddr); err != nil || port == "" {
			add("--ssh-addr must be host:port like :2222, got %q", o.SSHAddr)
		}
	}
	githubApp := o.GitHubAppID != "" || o.GitHubAppSlug != "" || o.GitHubAppPrivateKey != ""
	switch o.GitHubAuth {
	case "", githubAuthApp:
		if len(o.GitHubRepos) > 0 {
			add("--github-repos names the repositories of --github-auth gh")
		}
	case githubAuthGH:
		if o.Auth != authClerk {
			add("--github-auth gh serves hosted orgs and needs --auth clerk")
		}
		if githubApp {
			add("--github-auth gh serves orgs from the gh CLI's login instead of the GitHub App; drop the --github-app-* flags")
		}
		problems = append(problems, gitHubRepoProblems(o.GitHubRepos)...)
	default:
		add("--github-auth must be %q or %q, got %q", githubAuthApp, githubAuthGH, o.GitHubAuth)
	}
	o.validateBilling(add)
	o.validateWorkspaceWebhook(add)
	o.validateAuth(githubApp, add)
	return errors.Join(problems...)
}

func (o DashboardOptions) validateAuth(githubApp bool, add func(string, ...any)) {
	switch o.Auth {
	case authNone:
		if o.Sandbox != "" {
			add("--sandbox runs hosted push checks and needs --auth clerk")
		}
		if o.SSHAddr != "" {
			add("--ssh-addr serves hosted pushes and needs --auth clerk; use gavel ssh serve locally")
		}
		if githubApp {
			add("--github-app-* flags serve hosted orgs and need --auth clerk")
		}
		if o.ChromeExtensionID != "" || o.TrustAnyChromeExtension {
			add("--chrome-extension-id and --trust-any-chrome-extension trust the extension's hosted sign-in and need --auth clerk")
		}
		if len(o.MCPClients) > 0 {
			add("--mcp-clients serves hosted organizations over MCP and needs --auth clerk; gavel mcp serve is the local MCP server")
		}
		if o.MissionControlURL != "" || o.MissionControlInfra != "" || o.MissionControlSubstrateView != "" || o.MissionControlOrgView != "" {
			add("--mission-control-* flags serve the platform dashboard and need --auth clerk")
		}
	case authClerk:
		o.validateClerkIdentity(githubApp, add)
		o.validateMissionControl(add)
		o.validateHostedSandbox(add)
		for _, local := range []struct {
			flag string
			set  bool
		}{{"--dev", o.Dev}, {"--menu-bar", o.MenuBar}} {
			if local.set {
				add("%s is local-only and can't be used with --auth clerk", local.flag)
			}
		}
		if o.clerkSecretKey == "" {
			add("--auth clerk requires the CLERK_SECRET_KEY environment variable")
		} else if !strings.HasPrefix(o.clerkSecretKey, "sk_") {
			add("CLERK_SECRET_KEY must start with sk_")
		}
		if o.secretKey == "" {
			add("--auth clerk requires the GAVEL_SECRET_KEY environment variable")
		} else if key, err := base64.StdEncoding.DecodeString(o.secretKey); err != nil {
			add("GAVEL_SECRET_KEY must be at least 32 random bytes, base64-encoded (it isn't valid base64)")
		} else if len(key) < 32 {
			add("GAVEL_SECRET_KEY must be at least 32 random bytes, base64-encoded (got %d bytes)", len(key))
		}
	default:
		add("--auth must be %q or %q, got %q", authNone, authClerk, o.Auth)
	}
}

func (o DashboardOptions) validateClerkIdentity(githubApp bool, add func(string, ...any)) {
	if o.PublicURL == "" {
		add("--auth clerk requires --public-url")
	} else if u, err := url.Parse(o.PublicURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
		strings.TrimSuffix(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		add("--public-url must be an origin like https://gavel.example.com, got %q", o.PublicURL)
	}
	if o.ChromeExtensionID != "" && o.TrustAnyChromeExtension {
		add("--chrome-extension-id trusts one extension and --trust-any-chrome-extension trusts every one; set only one")
	}
	if o.ChromeExtensionID != "" && !chromeExtensionID.MatchString(o.ChromeExtensionID) {
		add("--chrome-extension-id must be a Chrome extension ID, 32 letters a to p, got %q", o.ChromeExtensionID)
	}
	if o.ClerkIssuer == "" {
		add("--auth clerk requires --clerk-issuer or GAVEL_CLERK_ISSUER")
	} else if u, err := url.Parse(o.ClerkIssuer); err != nil || u.Scheme != "https" || u.Host == "" {
		add("--clerk-issuer must be an https URL, got %q", o.ClerkIssuer)
	}
	if o.ClerkPublishableKey == "" {
		add("--auth clerk requires --clerk-publishable-key or GAVEL_CLERK_PUBLISHABLE_KEY")
	} else if !strings.HasPrefix(o.ClerkPublishableKey, "pk_") {
		add("--clerk-publishable-key must start with pk_")
	}
	if githubApp {
		var missing []string
		if o.GitHubAppID == "" {
			missing = append(missing, "--github-app-id")
		} else if _, err := o.gitHubAppID(); err != nil {
			add("--github-app-id must be the App's numeric ID (from its settings page), got %q", o.GitHubAppID)
		}
		if o.GitHubAppSlug == "" {
			missing = append(missing, "--github-app-slug")
		}
		if o.GitHubAppPrivateKey == "" {
			missing = append(missing, "--github-app-private-key")
		}
		if len(missing) > 0 {
			add("--github-app-id, --github-app-slug and --github-app-private-key (or GAVEL_GITHUB_APP_PRIVATE_KEY_FILE) go together; missing %s", strings.Join(missing, ", "))
		}
	}
	if o.ClerkClientID == "" {
		add("--auth clerk requires --clerk-client-id or GAVEL_CLERK_CLIENT_ID")
	}
}

func (o DashboardOptions) validateHostedSandbox(add func(string, ...any)) {
	switch o.Sandbox {
	case "":
	case "substrate":
		if o.SubstrateTemplate == "" {
			add("--sandbox substrate requires --substrate-template, the image template its environments are created from (ate-env manifest template --rootfs-image)")
		}
	case "docker", "podman", "kubernetes":
		if o.SandboxImage == "" {
			add("--sandbox requires --sandbox-image")
		}
		if (o.Sandbox == "docker" || o.Sandbox == "podman") && o.SandboxServeAddr == "" {
			add("--sandbox %s requires --sandbox-serve-addr, the IP:port sandbox containers reach gavel serve at", o.Sandbox)
		}
	default:
		add("--sandbox must be docker, podman, kubernetes or substrate, got %q", o.Sandbox)
	}
	if _, _, err := substrateSizes(o); err != nil {
		add("%v", err)
	}
	if o.Sandbox == "substrate" {
		switch {
		case o.SubstrateGavelName == "":
			add("--sandbox substrate requires --substrate-gavel-name, the name substrate's credential provider knows this gavel by")
		case !dnsLabel.MatchString(o.SubstrateGavelName):
			add("--substrate-gavel-name must be a DNS label like beta, got %q", o.SubstrateGavelName)
		case len(o.SubstrateGavelName) > sandbox.MaxGavelNameLength:
			add("--substrate-gavel-name must be at most %d characters, since it names each organization's substrate template, got %q (%d)",
				sandbox.MaxGavelNameLength, o.SubstrateGavelName, len(o.SubstrateGavelName))
		}
		if o.credentialProviderToken == "" {
			add("--sandbox substrate requires the GAVEL_CREDENTIAL_PROVIDER_TOKEN environment variable, the token substrate's credential provider fetches model keys with")
		}
	}
	switch {
	case o.TelltaleProxy == "":
		if o.TelltaleCAFile != "" || o.TelltaleSigningKey != "" || len(o.TelltaleEnv) > 0 {
			add("--telltale-ca-file, --telltale-signing-key and --telltale-env need --telltale-proxy")
		}
	case o.Sandbox != "substrate":
		add("--telltale-proxy is reached from substrate's environments and needs --sandbox substrate")
	default:
		if _, err := sandbox.ParseTelltaleProxy(o.TelltaleProxy); err != nil {
			add("--telltale-proxy: %v", err)
		}
		if o.TelltaleCAFile == "" || o.TelltaleSigningKey == "" || len(o.TelltaleEnv) == 0 {
			add("--telltale-proxy requires --telltale-ca-file, --telltale-signing-key and --telltale-env")
		}
	}
	if len(o.SandboxSecretEnv) > 0 && o.Sandbox == "" {
		add("--sandbox-secret-env copies secrets into sandbox jobs and needs --sandbox")
	}
	for _, name := range o.SandboxSecretEnv {
		switch {
		case !envName.MatchString(name):
			add("--sandbox-secret-env %q is not an environment variable name", name)
		case strings.HasPrefix(name, "GAVEL_"):
			add("--sandbox-secret-env %s: a job's GAVEL_ variables are its own", name)
		}
	}
}

// chromeExtensionID is a Chrome extension ID: 32 letters a to p.
var chromeExtensionID = regexp.MustCompile(`^[a-p]{32}$`)

// dnsLabel is what a substrate gavel name may be: one segment of a credential URI.
var dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// envName is what an environment variable may be named.
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// validateBilling checks --billing: Clerk Billing needs hosted organizations on substrate, whose
// runs' minutes it counts, and the plan catalog.
func (o DashboardOptions) validateBilling(add func(format string, args ...any)) {
	switch o.Billing {
	case "":
		if o.BillingPlans != "" {
			add("--billing-plans is the plan catalog of --billing %s", billingClerk)
		}
	case billingClerk:
		if o.Auth != authClerk {
			add("--billing clerk bills hosted organizations and needs --auth clerk")
			return
		}
		if o.Sandbox != "substrate" {
			add("--billing clerk counts the minutes of substrate runs and needs --sandbox substrate")
		}
		if o.BillingPlans == "" {
			add("--billing clerk requires --billing-plans, the catalog of each Clerk Billing plan's minutes, storage and sticky sandboxes")
		}
		switch {
		case o.clerkWebhookSecret == "":
			add("--billing clerk requires the CLERK_WEBHOOK_SIGNING_SECRET environment variable, the signing secret of the Clerk webhook endpoint %s%s",
				strings.TrimRight(o.PublicURL, "/"), billingWebhookPath)
		case !strings.HasPrefix(o.clerkWebhookSecret, "whsec_"):
			add("CLERK_WEBHOOK_SIGNING_SECRET must start with whsec_, as the Clerk dashboard shows the webhook endpoint's signing secret")
		}
	default:
		add("--billing must be %q or empty, got %q", billingClerk, o.Billing)
	}
}

// validateMissionControl checks the Mission Control the platform dashboard reads: a URL
// needs its token and the search selecting gavel's infrastructure.
func (o DashboardOptions) validateMissionControl(add func(format string, args ...any)) {
	views := []struct{ flag, view string }{
		{"--mission-control-substrate-view", o.MissionControlSubstrateView},
		{"--mission-control-org-view", o.MissionControlOrgView},
	}
	if o.MissionControlURL == "" {
		if o.MissionControlInfra != "" {
			add("--mission-control-infra needs --mission-control-url")
		}
		for _, v := range views {
			if v.view != "" {
				add("%s needs --mission-control-url", v.flag)
			}
		}
		return
	}
	for _, v := range views {
		if namespace, name, ok := strings.Cut(v.view, "/"); v.view != "" && (!ok || namespace == "" || name == "" || strings.Contains(name, "/")) {
			add("%s must name a View as namespace/name, got %q", v.flag, v.view)
		}
	}
	if u, err := url.Parse(o.MissionControlURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		add("--mission-control-url must be an http or https URL, got %q", o.MissionControlURL)
	}
	if o.missionControlToken == "" {
		add("--mission-control-url requires the GAVEL_MISSION_CONTROL_TOKEN environment variable, a Mission Control access token with the viewer role")
	}
	if o.MissionControlInfra == "" {
		add("--mission-control-url requires --mission-control-infra, the Mission Control search selecting gavel's infrastructure, e.g. namespace=gavel")
	}
}
