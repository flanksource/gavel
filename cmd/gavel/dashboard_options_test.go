// Tests `gavel serve` dashboard option handling: env fallbacks for Clerk settings and
// secrets, and Validate's rules for --auth none and --auth clerk.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSecretKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func clerkDashboardOptions() DashboardOptions {
	return DashboardOptions{
		Auth:                "clerk",
		PublicURL:           "https://gavel.example.com",
		ClerkIssuer:         "https://clerk.example.com",
		ClerkPublishableKey: "pk_test_abc",
		ClerkClientID:       "cli",
		clerkSecretKey:      "sk_test_abc",
		secretKey:           testSecretKey,
	}
}

func workspaceWebhookOptions(o *DashboardOptions) {
	o.WorkspaceWebhookAddr, o.WorkspaceWebhookNamespace, o.WorkspacePrepareImage = ":9443", "gavel", "runner:1"
	o.WorkspaceWebhookService, o.WorkspaceWebhookSecret, o.WorkspaceWebhookConfig = "webhook", "webhook-tls", "webhook"
	o.SandboxNamespace = "gavel-sandbox"
}

type dashboardValidationCase struct {
	name   string
	modify func(*DashboardOptions)
	want   []string
}

func dashboardAuthCases() []dashboardValidationCase {
	return []dashboardValidationCase{
		{"none by default", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "none"} }, nil},
		{"clerk fully configured", func(*DashboardOptions) {}, nil},
		{"clerk with an origin-only public URL and port", func(o *DashboardOptions) { o.PublicURL = "http://localhost:9092" }, nil},
		{"unknown auth mode", func(o *DashboardOptions) { o.Auth = "oauth" }, []string{`--auth must be "none" or "clerk", got "oauth"`}},
		{"clerk without anything", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "clerk"} }, []string{
			"--auth clerk requires --public-url",
			"--auth clerk requires --clerk-issuer or GAVEL_CLERK_ISSUER",
			"--auth clerk requires --clerk-publishable-key or GAVEL_CLERK_PUBLISHABLE_KEY",
			"--auth clerk requires --clerk-client-id or GAVEL_CLERK_CLIENT_ID",
			"--auth clerk requires the CLERK_SECRET_KEY environment variable",
			"--auth clerk requires the GAVEL_SECRET_KEY environment variable",
		}},
		{"MCP clients with clerk", func(o *DashboardOptions) { o.MCPClients = []string{"claude"} }, nil},
		{"MCP clients without clerk", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "none", MCPClients: []string{"claude"}} }, []string{
			"--mcp-clients serves hosted organizations over MCP and needs --auth clerk; gavel mcp serve is the local MCP server",
		}},
		{"menu bar with clerk", func(o *DashboardOptions) { o.MenuBar = true }, []string{"--menu-bar is local-only and can't be used with --auth clerk"}},
		{"dev mode with clerk", func(o *DashboardOptions) { o.Dev = true }, []string{"--dev is local-only and can't be used with --auth clerk"}},
		{"gh CLI account with named repositories", func(o *DashboardOptions) {
			o.GitHubAuth, o.GitHubRepos = githubAuthGH, []string{"acme/api", "acme/web"}
		}, nil},
		{"gh CLI account with every repository", func(o *DashboardOptions) { o.GitHubAuth, o.GitHubRepos = githubAuthGH, []string{"all"} }, nil},
		{"gh CLI account without repositories", func(o *DashboardOptions) { o.GitHubAuth = githubAuthGH }, []string{
			"--github-auth gh requires --github-repos: owner/name repositories, or all",
		}},
		{"gh CLI account with the App's flags", func(o *DashboardOptions) {
			o.GitHubAuth, o.GitHubRepos, o.GitHubAppID = githubAuthGH, []string{"acme/api"}, "123"
		}, []string{"--github-auth gh serves orgs from the gh CLI's login instead of the GitHub App; drop the --github-app-* flags"}},
		{"gh CLI repositories that aren't owner/name", func(o *DashboardOptions) {
			o.GitHubAuth, o.GitHubRepos = githubAuthGH, []string{"acme", "acme/api/extra"}
		}, []string{`--github-repos takes owner/name or all, got "acme"`, `--github-repos takes owner/name or all, got "acme/api/extra"`}},
		{"gh CLI every repository and named ones", func(o *DashboardOptions) {
			o.GitHubAuth, o.GitHubRepos = githubAuthGH, []string{"all", "acme/api"}
		}, []string{"--github-repos all already serves every repository the gh CLI's login can see; drop the named ones"}},
		{"repositories without the gh CLI account", func(o *DashboardOptions) { o.GitHubRepos = []string{"acme/api"} }, []string{
			"--github-repos names the repositories of --github-auth gh",
		}},
		{"unknown GitHub auth", func(o *DashboardOptions) { o.GitHubAuth = "token" }, []string{`--github-auth must be "app" or "gh", got "token"`}},
		{"gh CLI account without clerk", func(o *DashboardOptions) {
			*o = DashboardOptions{Auth: "none", GitHubAuth: githubAuthGH, GitHubRepos: []string{"acme/api"}}
		}, []string{"--github-auth gh serves hosted orgs and needs --auth clerk"}},
		{"push server with clerk", func(o *DashboardOptions) { o.SSHAddr = ":2222" }, nil},
		{"workspace webhook", func(o *DashboardOptions) {
			workspaceWebhookOptions(o)
			o.ProxyGrantPrivateKey, o.ProxyGrantAudience = "/keys/signing.pem", "gavel-proxy"
		}, nil},
		{"workspace webhook without its grant settings, namespace or a port", func(o *DashboardOptions) {
			workspaceWebhookOptions(o)
			o.WorkspaceWebhookAddr, o.WorkspaceWebhookNamespace = "9443", ""
		}, []string{
			`--workspace-webhook-addr must be host:port like :9443, got "9443"`,
			"--workspace-webhook-addr requires --proxy-grant-private-key",
			"--workspace-webhook-addr requires --proxy-grant-audience",
			"--workspace-webhook-addr requires --workspace-webhook-namespace",
		}},
		{"workspace webhook settings without its address", func(o *DashboardOptions) { o.WorkspacePrepareImage = "runner:1" }, []string{
			"--workspace-webhook-namespace and --workspace-prepare-image need --workspace-webhook-addr",
		}},
		{"workspace webhook without clerk", func(o *DashboardOptions) {
			*o = DashboardOptions{Auth: "none", ProxyGrantPrivateKey: "/keys/signing.pem", ProxyGrantAudience: "gavel-proxy"}
			workspaceWebhookOptions(o)
		}, []string{"--workspace-webhook-addr serves hosted organizations' pods and needs --auth clerk"}},
		{"push server without clerk", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "none", SSHAddr: ":2222"} }, []string{
			"--ssh-addr serves hosted pushes and needs --auth clerk; use gavel ssh serve locally",
		}},
		{"push server address without a port", func(o *DashboardOptions) { o.SSHAddr = "localhost" }, []string{
			`--ssh-addr must be host:port like :2222, got "localhost"`,
		}},
	}
}

func dashboardSandboxCases() []dashboardValidationCase {
	return []dashboardValidationCase{
		{"docker sandbox", func(o *DashboardOptions) {
			o.Sandbox, o.SandboxImage, o.SandboxServeAddr = "docker", "ghcr.io/flanksource/gavel-runner:1", "10.0.0.5:9092"
		}, nil},
		{"kubernetes sandbox", func(o *DashboardOptions) { o.Sandbox, o.SandboxImage = "kubernetes", "runner:1" }, nil},
		{"substrate sandbox", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
		}, nil},
		{"substrate sandbox without a template", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "beta", "provider-token"
		}, []string{"--sandbox substrate requires --substrate-template, the image template its environments are created from (ate-env manifest template --rootfs-image)"}},
		{"substrate sandbox with its release's runner image", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SandboxImage, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "runner@sha256:1", "beta", "provider-token"
		}, nil},
		{"substrate sandbox without a gavel name or provider token", func(o *DashboardOptions) { o.Sandbox, o.SubstrateTemplate = "substrate", "gavel-runner" }, []string{
			"--sandbox substrate requires --substrate-gavel-name, the name substrate's credential provider knows this gavel by",
			"--sandbox substrate requires the GAVEL_CREDENTIAL_PROVIDER_TOKEN environment variable, the token substrate's credential provider fetches model keys with",
		}},
		{"substrate gavel name too long for its organizations' template names", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "gavel-staging-01", "provider-token"
		}, []string{`--substrate-gavel-name must be at most 15 characters, since it names each organization's substrate template, got "gavel-staging-01" (16)`}},
		{"substrate gavel name that isn't a DNS label", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "Beta/1", "provider-token"
		}, []string{`--substrate-gavel-name must be a DNS label like beta, got "Beta/1"`}},
		{"unknown sandbox", func(o *DashboardOptions) { o.Sandbox, o.SandboxImage = "firecracker", "runner:1" }, []string{
			`--sandbox must be docker, podman, kubernetes or substrate, got "firecracker"`,
		}},
		{"sandbox without an image", func(o *DashboardOptions) { o.Sandbox = "kubernetes" }, []string{"--sandbox requires --sandbox-image"}},
		{"model keys for sandbox jobs", func(o *DashboardOptions) {
			o.Sandbox, o.SandboxImage, o.SandboxSecretEnv = "kubernetes", "runner:1", []string{"ANTHROPIC_API_KEY", "OPENAI_API_KEY"}
		}, nil},
		{"secrets without a sandbox", func(o *DashboardOptions) { o.SandboxSecretEnv = []string{"ANTHROPIC_API_KEY"} }, []string{
			"--sandbox-secret-env copies secrets into sandbox jobs and needs --sandbox",
		}},
		{"a secret named like a job's own", func(o *DashboardOptions) {
			o.Sandbox, o.SandboxImage, o.SandboxSecretEnv = "kubernetes", "runner:1", []string{"GAVEL_RUN_TOKEN", "not a name"}
		}, []string{
			"--sandbox-secret-env GAVEL_RUN_TOKEN: a job's GAVEL_ variables are its own",
			`--sandbox-secret-env "not a name" is not an environment variable name`,
		}},
		{"container sandbox without the serve address", func(o *DashboardOptions) { o.Sandbox, o.SandboxImage = "podman", "runner:1" }, []string{
			"--sandbox podman requires --sandbox-serve-addr, the IP:port sandbox containers reach gavel serve at",
		}},
		{"sandbox without clerk", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "none", Sandbox: "docker"} }, []string{
			"--sandbox runs hosted push checks and needs --auth clerk",
		}},
	}
}

func dashboardCredentialCases() []dashboardValidationCase {
	return []dashboardValidationCase{
		{"GitHub App with clerk", func(o *DashboardOptions) {
			o.GitHubAppID, o.GitHubAppSlug, o.GitHubAppPrivateKey = "123", "gavel-dev", "/keys/app.pem"
		}, nil},
		{"GitHub App without clerk", func(o *DashboardOptions) { *o = DashboardOptions{Auth: "none", GitHubAppID: "123"} }, []string{
			"--github-app-* flags serve hosted orgs and need --auth clerk",
		}},
		{"GitHub App ID that isn't a number", func(o *DashboardOptions) {
			o.GitHubAppID, o.GitHubAppSlug, o.GitHubAppPrivateKey = "gavel-dev", "gavel-dev", "/keys/app.pem"
		}, []string{`--github-app-id must be the App's numeric ID (from its settings page), got "gavel-dev"`}},
		{"partial GitHub App", func(o *DashboardOptions) { o.GitHubAppID = "123" }, []string{
			"--github-app-id, --github-app-slug and --github-app-private-key (or GAVEL_GITHUB_APP_PRIVATE_KEY_FILE) go together; missing --github-app-slug, --github-app-private-key",
		}},
		{"public URL with a path", func(o *DashboardOptions) { o.PublicURL = "https://gavel.example.com/app" }, []string{
			`--public-url must be an origin like https://gavel.example.com, got "https://gavel.example.com/app"`,
		}},
		{"public URL without a scheme", func(o *DashboardOptions) { o.PublicURL = "gavel.example.com" }, []string{
			`--public-url must be an origin like https://gavel.example.com, got "gavel.example.com"`,
		}},
		{"plain HTTP issuer", func(o *DashboardOptions) { o.ClerkIssuer = "http://clerk.example.com" }, []string{
			`--clerk-issuer must be an https URL, got "http://clerk.example.com"`,
		}},
		{"secret key as publishable key", func(o *DashboardOptions) { o.ClerkPublishableKey = "sk_test_abc" }, []string{
			"--clerk-publishable-key must start with pk_",
		}},
		{"publishable key as secret key", func(o *DashboardOptions) { o.clerkSecretKey = "pk_test_abc" }, []string{
			"CLERK_SECRET_KEY must start with sk_",
		}},
		{"short GAVEL_SECRET_KEY", func(o *DashboardOptions) { o.secretKey = base64.StdEncoding.EncodeToString([]byte("short")) }, []string{
			"GAVEL_SECRET_KEY must be at least 32 random bytes, base64-encoded (got 5 bytes)",
		}},
		{"GAVEL_SECRET_KEY not base64", func(o *DashboardOptions) { o.secretKey = "not base64!" }, []string{
			"GAVEL_SECRET_KEY must be at least 32 random bytes, base64-encoded (it isn't valid base64)",
		}},
	}
}

func dashboardInfrastructureCases() []dashboardValidationCase {
	return []dashboardValidationCase{
		{"mission control configured", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "https://mc.example.com/api", "namespace=gavel", "mc-token"
		}, nil},
		{"mission control without its token", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra = "https://mc.example.com/api", "namespace=gavel"
		}, []string{"--mission-control-url requires the GAVEL_MISSION_CONTROL_TOKEN environment variable, a Mission Control access token with the viewer role"}},
		{"mission control without a search", func(o *DashboardOptions) {
			o.MissionControlURL, o.missionControlToken = "https://mc.example.com/api", "mc-token"
		}, []string{"--mission-control-url requires --mission-control-infra, the Mission Control search selecting gavel's infrastructure, e.g. namespace=gavel"}},
		{"mission control URL without a scheme", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "mc.example.com", "namespace=gavel", "mc-token"
		}, []string{`--mission-control-url must be an http or https URL, got "mc.example.com"`}},
		{"mission control search without its URL", func(o *DashboardOptions) { o.MissionControlInfra = "namespace=gavel" }, []string{
			"--mission-control-infra needs --mission-control-url",
		}},
		{"mission control with substrate's metrics view", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "https://mc.example.com/api", "namespace=gavel", "mc-token"
			o.MissionControlSubstrateView = "substrate/capacity"
		}, nil},
		{"substrate's metrics view without its namespace", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "https://mc.example.com/api", "namespace=gavel", "mc-token"
			o.MissionControlSubstrateView = "capacity"
		}, []string{`--mission-control-substrate-view must name a View as namespace/name, got "capacity"`}},
		{"substrate's metrics view without its URL", func(o *DashboardOptions) { o.MissionControlSubstrateView = "substrate/capacity" }, []string{
			"--mission-control-substrate-view needs --mission-control-url",
		}},
		{"mission control with the organizations' measured use view", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "https://mc.example.com/api", "namespace=gavel", "mc-token"
			o.MissionControlOrgView = "substrate/org-usage"
		}, nil},
		{"organizations' measured use view without its namespace", func(o *DashboardOptions) {
			o.MissionControlURL, o.MissionControlInfra, o.missionControlToken = "https://mc.example.com/api", "namespace=gavel", "mc-token"
			o.MissionControlOrgView = "org-usage"
		}, []string{`--mission-control-org-view must name a View as namespace/name, got "org-usage"`}},
		{"organizations' measured use view without its URL", func(o *DashboardOptions) { o.MissionControlOrgView = "substrate/org-usage" }, []string{
			"--mission-control-org-view needs --mission-control-url",
		}},
		{"organizations' measured use view without clerk", func(o *DashboardOptions) {
			*o = DashboardOptions{Auth: "none", MissionControlOrgView: "substrate/org-usage"}
		}, []string{"--mission-control-* flags serve the platform dashboard and need --auth clerk"}},
		{"substrate environments at a size of their own", func(o *DashboardOptions) { o.SubstrateCPU, o.SubstrateMemory = "500m", "2Gi" }, nil},
		{"substrate size that isn't a quantity", func(o *DashboardOptions) { o.SubstrateCPU, o.SubstrateMemory = "two", "-1Gi" }, []string{
			`--substrate-cpu must be a positive Kubernetes quantity such as 2 or 500m, got "two"`,
			`--substrate-memory must be a positive Kubernetes quantity such as 4Gi, got "-1Gi"`,
		}},
		{"organization admins capped at a size", func(o *DashboardOptions) {
			o.SubstrateCPU, o.SubstrateMemory, o.SubstrateMaxCPU, o.SubstrateMaxMemory = "2", "4Gi", "4", "8Gi"
		}, nil},
		{"max size that isn't a quantity", func(o *DashboardOptions) { o.SubstrateMaxCPU, o.SubstrateMaxMemory = "four", "0" }, []string{
			`--substrate-max-cpu must be a positive Kubernetes quantity such as 4 or 500m, got "four"`,
			`--substrate-max-memory must be a positive Kubernetes quantity such as 8Gi, got "0"`,
		}},
		{"default size above the max", func(o *DashboardOptions) {
			o.SubstrateCPU, o.SubstrateMemory, o.SubstrateMaxCPU, o.SubstrateMaxMemory = "4", "16Gi", "2", "8Gi"
		}, []string{
			`--substrate-cpu "4" is above --substrate-max-cpu "2": an organization's default size must be one its admins could set`,
			`--substrate-memory "16Gi" is above --substrate-max-memory "8Gi": an organization's default size must be one its admins could set`,
		}},
		{"mission control without clerk", func(o *DashboardOptions) {
			*o = DashboardOptions{Auth: "none", MissionControlURL: "https://mc.example.com/api"}
		}, []string{"--mission-control-* flags serve the platform dashboard and need --auth clerk"}},
	}
}

func dashboardCacheCases() []dashboardValidationCase {
	cached := func(o *DashboardOptions) {
		o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
		o.SubstrateCacheProxyURL = "https://gavel-proxy.gavel.svc"
		o.ProxyGrantPrivateKey, o.ProxyGrantAudience, o.proxyServiceToken = "/etc/gavel/workspace/signing.pem", "gavel-proxy", strings.Repeat("t", 32)
	}
	return []dashboardValidationCase{
		{"runs' caches without SSH workspaces", cached, nil},
		{"runs' caches without a sandbox", func(o *DashboardOptions) { cached(o); o.Sandbox = "" }, []string{
			"--substrate-cache-proxy-url gives runs in substrate's environments their caches and needs --sandbox substrate",
		}},
		{"runs' caches over cleartext", func(o *DashboardOptions) { cached(o); o.SubstrateCacheProxyURL = "http://gavel-proxy.gavel.svc" }, []string{
			`--substrate-cache-proxy-url must be an https:// origin, got "http://gavel-proxy.gavel.svc"`,
		}},
		{"runs' caches without the proxy's credentials", func(o *DashboardOptions) {
			cached(o)
			o.ProxyGrantPrivateKey, o.ProxyGrantAudience, o.proxyServiceToken = "", "", "short"
		}, []string{
			"--substrate-cache-proxy-url requires proxy grant key, audience and a GAVEL_PROXY_SERVICE_TOKEN of at least 32 characters without whitespace",
		}},
		{"runs' caches and SSH workspaces on two proxies", func(o *DashboardOptions) {
			cached(o)
			o.WorkspaceSSH, o.ProxyURL, o.proxyRedis = true, "https://control.example.com", "redis://redis:6379"
		}, []string{
			"--substrate-cache-proxy-url and --workspace-proxy-url must be the same gavel-proxy, as a cluster has one",
		}},
	}
}

func dashboardBillingCases() []dashboardValidationCase {
	return []dashboardValidationCase{
		{"billing on substrate", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
			o.Billing, o.BillingPlans, o.clerkWebhookSecret = "clerk", "/etc/gavel/billing/plans.yaml", "whsec_abc"
		}, nil},
		{"billing without its plan catalog", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
			o.Billing, o.clerkWebhookSecret = "clerk", "whsec_abc"
		}, []string{"--billing clerk requires --billing-plans, the catalog of each Clerk Billing plan's minutes, storage and sticky sandboxes"}},
		{"billing without its webhook's signing secret", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
			o.Billing, o.BillingPlans = "clerk", "plans.yaml"
		}, []string{"--billing clerk requires the CLERK_WEBHOOK_SIGNING_SECRET environment variable, the signing secret of the Clerk webhook endpoint https://gavel.example.com/api/billing/clerk/webhook"}},
		{"billing with a webhook secret that isn't one", func(o *DashboardOptions) {
			o.Sandbox, o.SubstrateTemplate, o.SubstrateGavelName, o.credentialProviderToken = "substrate", "gavel-runner", "beta", "provider-token"
			o.Billing, o.BillingPlans, o.clerkWebhookSecret = "clerk", "plans.yaml", "sk_test_abc"
		}, []string{"CLERK_WEBHOOK_SIGNING_SECRET must start with whsec_"}},
		{"billing without substrate", func(o *DashboardOptions) { o.Billing, o.BillingPlans = "clerk", "plans.yaml" }, []string{
			"--billing clerk counts the minutes of substrate runs and needs --sandbox substrate",
		}},
		{"plan catalog without billing", func(o *DashboardOptions) { o.BillingPlans = "plans.yaml" }, []string{
			"--billing-plans is the plan catalog of --billing clerk",
		}},
		{"unknown billing", func(o *DashboardOptions) { o.Billing = "stripe" }, []string{`--billing must be "clerk" or empty, got "stripe"`}},
		{"billing without clerk", func(o *DashboardOptions) {
			*o = DashboardOptions{Auth: "none", Billing: "clerk", BillingPlans: "plans.yaml"}
		}, []string{"--billing clerk bills hosted organizations and needs --auth clerk"}},
	}
}

func TestDashboardOptionsValidate(t *testing.T) {
	tests := append(dashboardAuthCases(), dashboardSandboxCases()...)
	tests = append(tests, dashboardCredentialCases()...)
	tests = append(tests, dashboardInfrastructureCases()...)
	tests = append(tests, dashboardBillingCases()...)
	tests = append(tests, dashboardCacheCases()...)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := clerkDashboardOptions()
			test.modify(&opts)
			err := opts.Validate()
			if len(test.want) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, want := range test.want {
				assert.Contains(t, err.Error(), want)
			}
			assert.NotContains(t, err.Error(), "sk_test_abc", "errors must not echo secrets")
			assert.NotContains(t, err.Error(), "mc-token", "errors must not echo secrets")
		})
	}
}

func TestDashboardOptionsFromEnv(t *testing.T) {
	env := map[string]string{
		"GAVEL_CLERK_ISSUER":                "https://env-clerk.example.com",
		"GAVEL_CLERK_PUBLISHABLE_KEY":       "pk_env",
		"GAVEL_CLERK_CLIENT_ID":             "env-client",
		"CLERK_SECRET_KEY":                  "sk_env",
		"GAVEL_SECRET_KEY":                  testSecretKey,
		"GAVEL_GITHUB_APP_PRIVATE_KEY_FILE": "/keys/app.pem",
		"GAVEL_MISSION_CONTROL_URL":         "https://mc.example.com/api",
		"GAVEL_MISSION_CONTROL_TOKEN":       "mc-token",
		"CLERK_WEBHOOK_SIGNING_SECRET":      "whsec_env",
	}
	got := DashboardOptions{ClerkIssuer: "https://flag-clerk.example.com"}.withEnv(func(key string) string { return env[key] })
	assert.Equal(t, "https://flag-clerk.example.com", got.ClerkIssuer, "a flag wins over its env var")
	assert.Equal(t, "pk_env", got.ClerkPublishableKey)
	assert.Equal(t, "env-client", got.ClerkClientID)
	assert.Equal(t, "sk_env", got.clerkSecretKey)
	assert.Equal(t, testSecretKey, got.secretKey)
	assert.Equal(t, "whsec_env", got.clerkWebhookSecret)
	assert.Equal(t, "/keys/app.pem", got.GitHubAppPrivateKey)
	assert.Equal(t, "https://mc.example.com/api", got.MissionControlURL)
	assert.Equal(t, "mc-token", got.missionControlToken, "the token comes from the environment only")
}

func TestServeCommandHasAuthFlags(t *testing.T) {
	serve := findCommand(rootCmd, "serve")
	require.NotNil(t, serve)
	for _, name := range []string{"auth", "public-url", "clerk-issuer", "clerk-publishable-key", "clerk-client-id", "ssh-addr", "ssh-host-key", "data-dir", "github-app-id", "github-app-slug", "github-app-private-key", "dev", "port"} {
		assert.NotNilf(t, serve.Flags().Lookup(name), "serve should expose --%s", name)
	}
	assert.Nil(t, serve.Flags().Lookup("trusted-proxy"), "nothing reads forwarded headers: hosted origins come from --public-url")
	assert.Equal(t, "none", serve.Flags().Lookup("auth").DefValue)
	for _, name := range []string{"clerk-secret-key", "secret-key"} {
		assert.Nilf(t, serve.Flags().Lookup(name), "secrets come from env only, not --%s", name)
	}
}

func TestSandboxSecretsCopyServesEnvironment(t *testing.T) {
	env := map[string]string{"ANTHROPIC_API_KEY": "sk-ant", "OPENAI_API_KEY": ""}
	getenv := func(name string) string { return env[name] }

	secrets, err := sandboxSecrets([]string{"ANTHROPIC_API_KEY"}, getenv)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"ANTHROPIC_API_KEY": "sk-ant"}, secrets)

	_, err = sandboxSecrets([]string{"ANTHROPIC_API_KEY", "OPENAI_API_KEY"}, getenv)
	require.EqualError(t, err, "--sandbox-secret-env OPENAI_API_KEY is not set in gavel serve's environment")
}

func TestSubstrateSandboxRefusesSecretsInItsJobs(t *testing.T) {
	opts := DashboardOptions{Sandbox: "substrate", SandboxSecretEnv: []string{"ANTHROPIC_API_KEY"},
		SubstrateEnvAPI: "ate-env-api.ate-env.svc:7777", SubstrateControl: "api.ate-system.svc:443",
		SubstrateAtespace: "ate-env", SubstrateTemplate: "gavel-runner"}
	sources := &sandbox.Sources{DataDir: t.TempDir()}
	_, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.EqualError(t, err, "--sandbox substrate keeps secrets out of its jobs: drop --sandbox-secret-env; organizations set their own model keys, which substrate's egress gateway injects")

	opts.SandboxSecretEnv = nil
	opts.SubstrateGavelName = "beta"
	dispatcher, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.NoError(t, err)
	assert.Equal(t, "substrate", dispatcher.Executor.Name())
	assert.Same(t, sources, dispatcher.Sources, "substrate jobs run in a checkout of their commit, which the executor brings in")
	run := uuid.MustParse("6f1c2d3e-4a5b-6c7d-8e9f-0a1b2c3d4e5f")
	require.NotNil(t, dispatcher.CredentialURI, "substrate jobs get their organization's keys")
	assert.Equal(t, "ate-secret://gavel/beta/6f1c2d3e-4a5b-6c7d-8e9f-0a1b2c3d4e5f/anthropic", dispatcher.CredentialURI(run, "anthropic"))
	require.NotNil(t, dispatcher.Templates, "each organization's runs come from its own template")
	assert.Equal(t, "ate-env", dispatcher.Templates.Atespace)
	assert.Equal(t, "gavel-runner", dispatcher.Templates.Base)
	assert.Equal(t, substrate.Size{}, dispatcher.Templates.Size, "without --substrate-cpu and --substrate-memory an organization runs at the base template's size")

	opts.SubstrateCPU, opts.SubstrateMemory = "500m", "2Gi"
	sized, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.NoError(t, err)
	assert.Equal(t, substrate.Size{CPUMillicores: 500, MemoryBytes: 2 << 30}, sized.Templates.Size)
	assert.Equal(t, substrate.Size{}, sized.Templates.MaxSize, "without --substrate-max-cpu and --substrate-max-memory organization admins size freely")

	opts.SubstrateMaxCPU, opts.SubstrateMaxMemory = "4", "8Gi"
	capped, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.NoError(t, err)
	assert.Equal(t, substrate.Size{CPUMillicores: 4000, MemoryBytes: 8 << 30}, capped.Templates.MaxSize)

	require.NotNil(t, dispatcher.Admission, "each run is admitted within its organization's budgets")
	assert.Equal(t, 15*time.Minute, dispatcher.Admission.Wait, "sandbox.queue.timeout: a run waits at most 15 minutes for room")
	assert.Equal(t, 30*time.Second, dispatcher.Admission.Recheck, "sandbox.budget.interval")
	assert.Equal(t, dispatcher.RunLifetime(), dispatcher.Admission.RunLifetime)
}

func TestBillingHoldsSubstrateRunsToThePlanCatalog(t *testing.T) {
	opts := DashboardOptions{Sandbox: "substrate", SubstrateEnvAPI: "ate-env-api.ate-env.svc:7777", SubstrateControl: "api.ate-system.svc:443",
		SubstrateAtespace: "ate-env", SubstrateTemplate: "gavel-runner", SubstrateGavelName: "beta"}
	sources := &sandbox.Sources{DataDir: t.TempDir()}
	unbilled, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.NoError(t, err)
	assert.Nil(t, unbilled.Plans, "without --billing organizations have no plans")
	assert.Nil(t, unbilled.Admission.Budgets.Plans)

	plans := filepath.Join(t.TempDir(), "plans.yaml")
	require.NoError(t, os.WriteFile(plans, []byte("default: free\nplans:\n  - {slug: free, name: Free, minutes: 15, once: true, storage: 20Gi}\n"), 0o600))
	opts.Billing, opts.BillingPlans, opts.clerkSecretKey = "clerk", plans, "sk_test_billing"
	billed, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.NoError(t, err)
	require.NotNil(t, billed.Plans)
	assert.Equal(t, "free", billed.Plans.DefaultPlan().Slug)
	assert.Equal(t, billing.Plans{Catalog: *billed.Plans, Clerk: api.ClerkOrganizations{SecretKey: "sk_test_billing"}}, billed.Admission.Budgets.Plans,
		"runs are admitted within their organization's plan, read again from Clerk when its period ends")

	require.NoError(t, os.WriteFile(plans, []byte("default: free\nplans: []\n"), 0o600))
	_, err = newSandboxDispatcher(t.Context(), opts, nil, nil, nil, sources, http.NotFoundHandler())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--billing-plans: plan catalog "+plans+": the plan catalog has no plans")
}

func TestStickySandboxesNoRunUsesAreSuspendedAfterAQuarterHour(t *testing.T) {
	opts := DashboardOptions{Sandbox: "substrate", SubstrateEnvAPI: "ate-env-api.ate-env.svc:7777", SubstrateControl: "api.ate-system.svc:443",
		SubstrateAtespace: "ate-env", SubstrateTemplate: "gavel-runner", SubstrateGavelName: "beta"}
	dispatcher, err := newSandboxDispatcher(t.Context(), opts, nil, nil, nil, &sandbox.Sources{DataDir: t.TempDir()}, http.NotFoundHandler())
	require.NoError(t, err)
	require.NotNil(t, dispatcher.Sticky)
	assert.Equal(t, 15*time.Minute, dispatcher.Sticky.IdleSuspend, "sandbox.sticky.idleSuspend's default")
}

func TestContainerAndKubernetesSandboxesWarnTheyUseServesKeys(t *testing.T) {
	for _, test := range []struct {
		opts DashboardOptions
		want string
	}{
		{DashboardOptions{Sandbox: "kubernetes", SandboxSecretEnv: []string{"ANTHROPIC_API_KEY", "OPENAI_API_KEY"}},
			"--sandbox kubernetes: every organization's runs use serve's --sandbox-secret-env keys (ANTHROPIC_API_KEY, OPENAI_API_KEY), not their own; organization model keys need --sandbox substrate"},
		{DashboardOptions{Sandbox: "docker"},
			"--sandbox docker: runs get no model keys, since --sandbox-secret-env is unset; organization model keys need --sandbox substrate"},
		{DashboardOptions{Sandbox: "substrate"}, ""},
	} {
		assert.Equal(t, test.want, sandboxKeysWarning(test.opts), test.opts.Sandbox)
	}

	logged := logtest.Capture(t)
	_, err := newSandboxDispatcher(t.Context(), DashboardOptions{
		Sandbox: "docker", SandboxImage: "runner:1", SandboxServeAddr: "10.0.0.5:9092",
		SandboxNetwork: "gavel-sandbox-missing-" + uuid.NewString()[:8],
	}, nil, nil, nil, nil, nil)
	require.Error(t, err, "the network doesn't exist")
	assert.Contains(t, logged.String(), "--sandbox docker: runs get no model keys", "logged at startup, before the executor is checked")
}

// The chart passes serve its release's runner digest, which each organization's template copy runs,
// under serve's gavel name.
func TestSubstrateOrganizationTemplatesRunTheSandboxImage(t *testing.T) {
	templates, err := orgTemplates(DashboardOptions{
		Sandbox: "substrate", SubstrateEnvAPI: "ate-env-api.ate-env.svc:7777", SubstrateControl: "api.ate-system.svc:443",
		SubstrateAtespace: "ate-env", SubstrateTemplate: "gavel-runner", SandboxImage: "ghcr.io/flanksource/gavel-runner@sha256:8c91",
		SubstrateGavelName: "beta",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = templates.Client.Close() })
	assert.Equal(t, "gavel-runner", templates.Base)
	assert.Equal(t, "ghcr.io/flanksource/gavel-runner@sha256:8c91", templates.Image)
	assert.Equal(t, "beta", templates.Gavel, "each gavel names and sweeps only its own organizations' templates")
}

func TestSubstrateAgentBackendIsTheJobsSubstrateAsCaptainTakesIt(t *testing.T) {
	opts := DashboardOptions{
		Sandbox: "substrate", PublicURL: "http://gavel.gavel.svc:8080/",
		SubstrateEnvAPI: "ate-env-api.ate-env.svc:7777", SubstrateControl: "api.ate-system.svc:443",
		SubstrateTokenFile: "/var/run/secrets/ate/token", SubstrateAtespace: "ate-env", SubstrateTemplate: "gavel-runner",
		SubstrateTrustBundle: "/run/ate/trust-bundle.pem", SubstrateEgress: []string{"goproxy.example.com"},
	}
	backend, err := substrateAgentBackend(opts)
	require.NoError(t, err)
	assert.Equal(t, "ate-env-api.ate-env.svc:7777", backend["envAPI"])
	assert.Equal(t, "api.ate-system.svc:443", backend["control"])
	assert.Equal(t, "/var/run/secrets/ate/token", backend["tokenFile"])
	assert.Equal(t, "ate-env", backend["atespace"])
	assert.Equal(t, "gavel-runner", backend["template"])
	assert.NotContains(t, backend, "image", "the template sets the image")
	assert.Equal(t, "/run/ate/trust-bundle.pem", backend["trustBundle"])
	egress := backend["egress"].([]string)
	assert.NotContains(t, egress, "http://gavel.gavel.svc:8080", "an agent run asks serve over its own channel")
	assert.Contains(t, egress, "goproxy.example.com:443")
	assert.NotContains(t, backend, "clientCert", "an option the flags leave empty is left out")

	none, err := substrateAgentBackend(DashboardOptions{Sandbox: "docker"})
	require.NoError(t, err)
	assert.Nil(t, none, "agent runs execute through captain's substrate sandbox alone")
}

// fakeSweeper sweeps the names it was given once, and fails with err.
type fakeSweeper struct {
	names     []string
	err       error
	lifetimes []time.Duration
}

func (s *fakeSweeper) Sweep(_ context.Context, lifetime time.Duration) ([]string, error) {
	s.lifetimes = append(s.lifetimes, lifetime)
	return s.names, s.err
}

func TestSweepingSaysWhatRunsLeftBehind(t *testing.T) {
	logged := logtest.Capture(t)
	sweeper := &fakeSweeper{names: []string{"gavel-run-1", "gavel-run-2"}}
	var recorded [][]string
	record := func(_ context.Context, swept []string) { recorded = append(recorded, swept) }

	sweepSandbox(context.Background(), sweeper, 75*time.Minute, record)
	assert.Equal(t, []time.Duration{75 * time.Minute}, sweeper.lifetimes)
	assert.Contains(t, logged.String(), "deleted 2 sandbox environments that runs older than 1h15m0s left behind: gavel-run-1, gavel-run-2")
	assert.Equal(t, [][]string{{"gavel-run-1", "gavel-run-2"}}, recorded, "what was swept is recorded on the runs that left it")

	sweeper.names, sweeper.err = nil, errors.New("permission denied")
	sweepSandbox(context.Background(), sweeper, time.Hour, record)
	assert.Contains(t, logged.String(), "sweep the sandbox environments runs left behind: permission denied")
	assert.Len(t, recorded, 1, "a sweep that deleted nothing records nothing")
}

// fakeTemplateSweeper sweeps the names it was given, and fails with err.
type fakeTemplateSweeper struct {
	names []string
	err   error
}

func (s *fakeTemplateSweeper) Sweep(context.Context) ([]string, error) { return s.names, s.err }

func TestSweepingSaysWhichOrganizationTemplatesItDeleted(t *testing.T) {
	logged := logtest.Capture(t)

	sweepOrgTemplates(context.Background(), &fakeTemplateSweeper{names: []string{"gavel-org-a-1", "gavel-org-b-2"}})
	assert.Contains(t, logged.String(), "deleted 2 organization substrate templates no run uses any more: gavel-org-a-1, gavel-org-b-2")

	sweepOrgTemplates(context.Background(), &fakeTemplateSweeper{err: errors.New("permission denied")})
	assert.Contains(t, logged.String(), "sweep the organizations' substrate templates: permission denied")
}

func TestReconcilingPlansSaysWhichOrganizationsItCorrected(t *testing.T) {
	logged := logtest.Capture(t)

	reconcilePlans(context.Background(), func(context.Context) ([]string, error) { return []string{"org_a", "org_b"}, nil })
	assert.Contains(t, logged.String(), "billing: corrected the plan of 2 organizations that no webhook had told gavel about: org_a, org_b")

	reconcilePlans(context.Background(), func(context.Context) ([]string, error) { return nil, errors.New("Clerk Backend API returned HTTP 429") })
	assert.Contains(t, logged.String(), "billing: reconcile the organizations' plans with Clerk: Clerk Backend API returned HTTP 429")
}
