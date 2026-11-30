// The GitHub credential: a run of a repository linked from GitHub fetches its private dependencies
// with a read-only token of the repository's installation, which the egress gateway injects.
package sandbox

import "encoding/base64"

// GitHubCredentialProvider is the provider the GitHub credential's URI names.
const GitHubCredentialProvider = "github"

// GitHubCredentialValue is what the gateway puts after "Basic " in git's Authorization header to
// GitHub for token: GitHub takes an installation token as the password of user x-access-token.
func GitHubCredentialValue(token string) string {
	return base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
}
