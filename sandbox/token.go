// Run tokens authenticate a sandbox job to the run API: an HMAC-signed run ID, organization,
// expiry and scope, so a job can only read its own spec and source and report its own results,
// and a source-scoped token, as a workspace grant carries, can only download the run's source.
package sandbox

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidRunToken wraps every reason VerifyRunToken refuses a token.
var ErrInvalidRunToken = errors.New("invalid run token")

// RunTokenScope is what a run token may do with its run.
type RunTokenScope string

const (
	// RunScope is the whole run API of the run: its spec, source, results and PR.
	RunScope RunTokenScope = "run"
	// SourceScope is only downloading the run's source: GET /api/runs/<id>/source, and serve's
	// workspace source endpoint resolving a workspace grant of the run.
	SourceScope RunTokenScope = "source"
)

// Allows reports whether a token of scope s may be used for something needing scope want.
func (s RunTokenScope) Allows(want RunTokenScope) bool {
	return s == RunScope || s == want
}

type runTokenClaims struct {
	Run     uuid.UUID     `json:"run"`
	Org     uuid.UUID     `json:"org"`
	Expires int64         `json:"exp"`
	Scope   RunTokenScope `json:"scope,omitempty"`
}

// RunTokenOptions are what a run token is signed with and for: run in org, until Expires, with
// Scope.
type RunTokenOptions struct {
	Key      []byte
	Run, Org uuid.UUID
	Expires  time.Time
	Scope    RunTokenScope
}

// RunToken is what a verified run token is for.
type RunToken struct {
	Run, Org uuid.UUID
	Scope    RunTokenScope
}

// SignRunToken returns a token for opts.Run in opts.Org that expires at opts.Expires, with
// opts.Scope, which is required: base64url(json) "." base64url(HMAC-SHA256 of the first part).
func SignRunToken(opts RunTokenOptions) (string, error) {
	if opts.Scope != RunScope && opts.Scope != SourceScope {
		return "", fmt.Errorf("sign a token for run %s: scope %q must be %s or %s", opts.Run, opts.Scope, RunScope, SourceScope)
	}
	if len(opts.Key) == 0 {
		return "", fmt.Errorf("sign a token for run %s: the run token key is required", opts.Run)
	}
	data, err := json.Marshal(runTokenClaims{Run: opts.Run, Org: opts.Org, Expires: opts.Expires.Unix(), Scope: opts.Scope})
	if err != nil {
		return "", fmt.Errorf("sign a token for run %s: %w", opts.Run, err)
	}
	payload := base64.RawURLEncoding.EncodeToString(data)
	return payload + "." + base64.RawURLEncoding.EncodeToString(runTokenMAC(opts.Key, payload)), nil
}

// SignSourceToken returns a SourceScope token for opts.Run, as a workspace grant carries: the node
// plugin holding it can download the run's source and nothing else. opts.Scope must be unset.
func SignSourceToken(opts RunTokenOptions) (string, error) {
	if opts.Scope != "" {
		return "", fmt.Errorf("sign a source token for run %s: it is always %s scoped, not %q", opts.Run, SourceScope, opts.Scope)
	}
	opts.Scope = SourceScope
	return SignRunToken(opts)
}

// VerifyRunTokenOptions are the key a run token is checked with, the token, and the time it is
// checked at.
type VerifyRunTokenOptions struct {
	Key   []byte
	Token string
	Now   time.Time
}

// VerifyRunToken checks opts.Token's signature, expiry and scope, and returns what it is for.
func VerifyRunToken(opts VerifyRunTokenOptions) (RunToken, error) {
	malformed := fmt.Errorf("%w: run token is malformed", ErrInvalidRunToken)
	payload, encodedSignature, ok := strings.Cut(opts.Token, ".")
	if !ok {
		return RunToken{}, malformed
	}
	// Strict, so a signature has one encoding: its last character's unused bits must be zero.
	signature, err := base64.RawURLEncoding.Strict().DecodeString(encodedSignature)
	if err != nil {
		return RunToken{}, malformed
	}
	if !hmac.Equal(signature, runTokenMAC(opts.Key, payload)) {
		return RunToken{}, fmt.Errorf("%w: run token signature doesn't match", ErrInvalidRunToken)
	}
	data, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return RunToken{}, malformed
	}
	var claims runTokenClaims
	if err := json.Unmarshal(data, &claims); err != nil {
		return RunToken{}, malformed
	}
	if expires := time.Unix(claims.Expires, 0).UTC(); !opts.Now.Before(expires) {
		return RunToken{}, fmt.Errorf("%w: run token expired at %s", ErrInvalidRunToken, expires.Format(time.RFC3339))
	}
	switch claims.Scope {
	case "":
		// Compatibility rule, not a fallback: tokens signed before scopes existed carry no scope
		// claim and were full run tokens. Jobs still in flight hold them until they expire, at
		// most a run's lifetime, so a token without a scope keeps meaning RunScope.
		claims.Scope = RunScope
	case RunScope, SourceScope:
	default:
		return RunToken{}, fmt.Errorf("%w: run token scope %q is not %s or %s", ErrInvalidRunToken, claims.Scope, RunScope, SourceScope)
	}
	return RunToken{Run: claims.Run, Org: claims.Org, Scope: claims.Scope}, nil
}

func runTokenMAC(key []byte, payload string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}
