// Package proxygrant issues signed SSH proxy permissions for hosted organizations.
package proxygrant

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/api"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Path is the service endpoint the SSH proxy uses to obtain a grant.
const Path = "/api/proxy/authorize"

const (
	grantType           = "gavel-proxy-grant+jwt"
	grantVersion        = 1
	grantTTL            = time.Hour
	requestMaxBytes     = 4096
	minServiceTokenSize = 32
)

var errDenied = errors.New("proxy authorization denied")

var repositoryPart = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// Config binds the service to the hosted issuer, a proxy audience and its service credential.
type Config struct {
	Issuer, Audience, PrivateKeyFile, ServiceToken string
	ClerkIssuer                                    string
	DB                                             *gorm.DB
	Members                                        *api.Members
}

// New returns a POST-only handler after validating its dependencies and signing credential.
func New(cfg Config) (http.Handler, error) {
	switch {
	case cfg.Issuer == "" || cfg.Audience == "" || cfg.ClerkIssuer == "" || cfg.DB == nil || cfg.Members == nil:
		return nil, errors.New("proxy authorization requires issuer, audience, database and organization membership resolver")
	case len(cfg.Audience) > 256 || strings.TrimSpace(cfg.Audience) != cfg.Audience || strings.ContainsAny(cfg.Audience, "\x00\r\n\t"):
		return nil, errors.New("invalid SSH proxy grant audience")
	case len(cfg.ServiceToken) < minServiceTokenSize || strings.ContainsAny(cfg.ServiceToken, " \t\r\n\x00"):
		return nil, errors.New("GAVEL_PROXY_SERVICE_TOKEN must be at least 32 characters with no whitespace")
	}
	key, err := readPrivateKey(cfg.PrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("load proxy signing key: %w", err)
	}
	resolver := store{db: cfg.DB, members: cfg.Members, issuer: cfg.ClerkIssuer}
	return handler{
		issuer: cfg.Issuer, audience: cfg.Audience, serviceToken: cfg.ServiceToken,
		key: key, now: time.Now, resolve: resolver.entitlement,
	}, nil
}

func readPrivateKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "PRIVATE KEY" || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, errors.New("expected one PKCS#8 private key PEM")
	}
	private, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := private.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("expected an Ed25519 private key")
	}
	return key, nil
}

type request struct {
	SSHFingerprint string `json:"sshFingerprint"`
	Repository     string `json:"repository"`
}

type snapshot struct {
	Grants []string `json:"grants"`
}

type claims struct {
	jwt.RegisteredClaims
	Version        int      `json:"version"`
	Org            string   `json:"org"`
	SSHFingerprint string   `json:"sshFingerprint"`
	Permissions    []string `json:"permissions"`
	Repositories   []string `json:"repositories"`
	PolicyVersion  int64    `json:"policyVersion"`
	Limits         limits   `json:"limits"`
}

type limits struct {
	StorageBytes          int64 `json:"storageBytes"`
	CPUMillicores         int64 `json:"cpuMillicores"`
	MemoryBytes           int64 `json:"memoryBytes"`
	ConcurrentJobs        int   `json:"concurrentJobs"`
	ConcurrentWarms       int   `json:"concurrentWarms"`
	JobTimeoutSeconds     int   `json:"jobTimeoutSeconds"`
	MaxTemplates          int   `json:"maxTemplates"`
	MaxTemplateAgeSeconds int   `json:"maxTemplateAgeSeconds"`
}

type entitlement struct {
	Org, User     uuid.UUID
	Permissions   []string
	PolicyVersion int64
	Limits        limits
}

type handler struct {
	issuer, audience string
	serviceToken     string
	key              ed25519.PrivateKey
	now              func() time.Time
	resolve          func(context.Context, request) (entitlement, error)
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	raw, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	provided, expected := sha256.Sum256([]byte(raw)), sha256.Sum256([]byte(h.serviceToken))
	if !bearer || subtle.ConstantTimeCompare(provided[:], expected[:]) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "proxy service authentication required", http.StatusUnauthorized)
		return
	}
	req, err := parseRequest(http.MaxBytesReader(w, r.Body, requestMaxBytes))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	scope, err := h.resolve(r.Context(), req)
	if errors.Is(err, errDenied) {
		http.Error(w, errDenied.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		logger.Warnf("resolve proxy authorization: %v", err)
		http.Error(w, "proxy authorization unavailable", http.StatusServiceUnavailable)
		return
	}
	signed, err := h.sign(req, scope)
	if err != nil {
		logger.Warnf("sign proxy authorization: %v", err)
		http.Error(w, "proxy authorization unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(snapshot{Grants: []string{signed}}); err != nil {
		logger.Warnf("write proxy authorization: %v", err)
	}
}

func parseRequest(body io.Reader) (request, error) {
	var req request
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return request{}, errors.New("expected one proxy authorization request")
	}
	value, ok := strings.CutPrefix(req.SSHFingerprint, "SHA256:")
	digest, err := base64.RawStdEncoding.Strict().DecodeString(value)
	if !ok || err != nil || len(digest) != sha256.Size || len(value) != base64.RawStdEncoding.EncodedLen(sha256.Size) {
		return request{}, errors.New("sshFingerprint must be an OpenSSH SHA256 fingerprint")
	}
	owner, name, ok := strings.Cut(req.Repository, "/")
	for _, part := range []string{owner, name} {
		if !ok || len(req.Repository) > 256 || !repositoryPart.MatchString(part) || part == "." || part == ".." {
			return request{}, errors.New("repository must be a specific owner/name")
		}
	}
	req.Repository = strings.ToLower(req.Repository)
	return req, nil
}

func (h handler) sign(req request, scope entitlement) (string, error) {
	now := h.now()
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: h.issuer, Subject: scope.User.String(), Audience: jwt.ClaimStrings{h.audience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(grantTTL)), ID: uuid.NewString(),
		},
		Version: grantVersion, Org: scope.Org.String(), SSHFingerprint: req.SSHFingerprint,
		Permissions: scope.Permissions, Repositories: []string{req.Repository},
		PolicyVersion: scope.PolicyVersion, Limits: scope.Limits,
	})
	token.Header["typ"] = grantType
	return token.SignedString(h.key)
}
