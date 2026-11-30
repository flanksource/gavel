// The GitHub credential: a run of a repository linked from GitHub fetches its private dependencies
// with a read-only token of the repository's installation, which the egress gateway injects.
package sandbox

import (
	"encoding/base64"

	"github.com/flanksource/captain/pkg/substrate"
)

// GitHubCredentialProvider is the provider the GitHub credential's URI names.
const GitHubCredentialProvider = "github"

// GitHubCredentialValue is what the gateway puts after "Basic " in git's Authorization header to
// GitHub for token: GitHub takes an installation token as the password of user x-access-token.
func GitHubCredentialValue(token string) string {
	return base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
}

// GitHubCredential is the credential the gateway puts in git's requests to GitHub, as uri names it.
func GitHubCredential(uri string) substrate.Credential {
	return substrate.Credential{Host: "github.com", Header: "Authorization", Prefix: "Basic ", URI: uri}
}

// GitHubCredentialEnv has git send GitHub the Authorization header the gateway puts the token in,
// so only git's requests carry it, and has go fetch owner's modules from GitHub with git, since
// the public module proxy and checksum database don't have private ones.
func GitHubCredentialEnv(owner string) map[string]string {
	return map[string]string{
		"GIT_CONFIG_COUNT":   "1",
		"GIT_CONFIG_KEY_0":   "http.https://github.com/.extraHeader",
		"GIT_CONFIG_VALUE_0": "Authorization: " + substrate.Placeholder,
		"GOPRIVATE":          "github.com/" + owner + "/*",
	}
}
