package testui

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
)

// TokenEnv names the environment variable a gavel run reads the token its
// --ui server requires from.
const TokenEnv = "GAVEL_UI_TOKEN"

// TokenCookie is the cookie a valid ?token= query is exchanged for, so the
// page's own fetch and EventSource requests carry the token too.
const TokenCookie = "gavel_ui_token"

// SetToken makes every request to Handler present token as a Bearer header,
// a ?token= query or the TokenCookie; "" leaves the UI open.
func (s *Server) SetToken(token string) {
	s.mu.Lock()
	s.token = token
	s.mu.Unlock()
}

func (s *Server) requiredToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token
}

// RequireToken serves next to requests that present the token Handler requires.
func (s *Server) RequireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveWithToken(s.requiredToken(), next, w, r)
	})
}

// Authorized reports whether r presents token in one of the ways that SetToken
// takes it.
func Authorized(r *http.Request, token string) bool {
	if query := r.URL.Query().Get("token"); query != "" {
		return tokenMatches(query, token)
	}
	return tokenMatches(bearerToken(r), token) || tokenMatches(cookieToken(r), token)
}

func serveWithToken(token string, next http.Handler, w http.ResponseWriter, r *http.Request) {
	switch {
	case token == "":
	case !Authorized(r, token):
		Unauthorized(w)
		return
	case r.URL.Query().Get("token") != "":
		http.SetCookie(w, &http.Cookie{Name: TokenCookie, Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	next.ServeHTTP(w, r)
}

// Unauthorized answers a request that is not Authorized.
func Unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="gavel"`)
	http.Error(w, "unauthorized: this gavel UI requires its token (Authorization: Bearer, ?token= or the "+TokenCookie+" cookie)", http.StatusUnauthorized)
}

func tokenMatches(presented, token string) bool {
	return presented != "" && subtle.ConstantTimeCompare([]byte(presented), []byte(token)) == 1
}

func bearerToken(r *http.Request) string {
	scheme, value, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}

func cookieToken(r *http.Request) string {
	cookie, err := r.Cookie(TokenCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// WithToken appends token as the ?token= query a browser opening rawURL
// authenticates with; "" returns rawURL unchanged.
func WithToken(rawURL, token string) string {
	if token == "" || rawURL == "" {
		return rawURL
	}
	return rawURL + "/?token=" + url.QueryEscape(token)
}
