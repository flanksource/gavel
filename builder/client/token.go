package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/flanksource/gavel/builder/workspace"
)

const (
	// loginTimeout leaves time to touch a hardware key.
	loginTimeout = 2 * time.Minute
	// renewMargin is how long before its end a token is replaced, or a quarter of its life if that is shorter.
	renewMargin = time.Minute
)

// tokens logs in when a token is needed, once for all the calls that need one meanwhile.
type tokens struct {
	api *api

	mu      sync.Mutex
	token   string
	renew   time.Time
	running *login
	// key is the one that logged in first. Workspaces and jobs belong to it, so no other may take its place.
	key ssh.PublicKey
}

// login is under way until done closes.
type login struct {
	done  chan struct{}
	token string
	err   error
}

// get returns a token other than refused, which the builder no longer takes.
func (t *tokens) get(ctx context.Context, refused string) (string, error) {
	t.mu.Lock()
	if t.token != "" && t.token != refused && time.Now().Before(t.renew) {
		defer t.mu.Unlock()
		return t.token, nil
	}
	running := t.running
	if running == nil {
		running = &login{done: make(chan struct{})}
		t.running = running
		go t.run(running)
	}
	t.mu.Unlock()
	select {
	case <-running.done:
		return running.token, running.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// run belongs to the client and not to the call that started it, because others wait for it too.
func (t *tokens) run(l *login) {
	ctx, cancel := context.WithTimeout(t.api.life, loginTimeout)
	defer cancel()
	token, key, life, err := t.login(ctx)
	t.mu.Lock()
	defer t.mu.Unlock()
	if l.token, l.err = token, err; err == nil {
		t.token, t.key, t.renew = token, key, time.Now().Add(life-min(renewMargin, life/4))
	}
	t.running = nil
	close(l.done)
}

func (t *tokens) login(ctx context.Context) (token string, key ssh.PublicKey, life time.Duration, err error) {
	signers, release, err := t.api.ssh.signers(ctx)
	if err != nil {
		return "", nil, 0, err
	}
	defer release()
	t.mu.Lock()
	first := t.key
	t.mu.Unlock()
	var refusals []error
	for _, signer := range signers {
		if key = signer.PublicKey(); first != nil && string(key.Marshal()) != string(first.Marshal()) {
			continue
		}
		token, life, err = t.loginWith(ctx, signer)
		if err == nil {
			return token, key, life, nil
		}
		if err = fmt.Errorf("log in to the builder with key %s: %w", ssh.FingerprintSHA256(key), err); !tryNext(err) {
			return "", nil, 0, err
		}
		refusals = append(refusals, err)
	}
	if len(refusals) == 0 {
		return "", nil, 0, fmt.Errorf("the SSH agent no longer has key %s, which logged in to the builder", ssh.FingerprintSHA256(first))
	}
	return "", nil, 0, fmt.Errorf("%w: %w", workspace.ErrDenied, errors.Join(refusals...))
}

// tryNext reports whether another key could still log in after err.
func tryNext(err error) bool {
	var refused Failure
	if !errors.As(err, &refused) {
		var unusable signingError
		return errors.As(err, &unusable)
	}
	return refused.Code == workspace.ReasonDenied || refused.Code == CodeUnauthorized || refused.Code == CodeInvalid
}

// signingError is a key that the SSH agent has but doesn't sign with.
type signingError struct{ error }

func (e signingError) Unwrap() error { return e.error }

func (t *tokens) loginWith(ctx context.Context, signer ssh.Signer) (string, time.Duration, error) {
	public := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	var challenge Challenge
	if _, err := t.api.public(ctx, ChallengePath, ChallengeRequest{PublicKey: public}, &challenge); err != nil {
		return "", 0, err
	}
	host, err := t.api.host.verifyChallenge(challenge, signer.PublicKey())
	if err != nil {
		return "", 0, err
	}
	text, err := LoginProof{Host: host, Key: signer.PublicKey(), Nonce: challenge.Nonce}.LoginText()
	if err != nil {
		return "", 0, err
	}
	signature, err := sign(signer, text)
	if err != nil {
		return "", 0, signingError{fmt.Errorf("sign the login: %w", err)}
	}
	var token Token
	header, err := t.api.public(ctx, LoginPath, Login{PublicKey: public, Nonce: challenge.Nonce, Signature: signature}, &token)
	if err != nil {
		return "", 0, err
	}
	// The builder's own time, because the clock here can differ.
	issued, err := http.ParseTime(header.Get("Date"))
	if err != nil {
		return "", 0, fmt.Errorf("the builder's answer to a login has no date: %w", err)
	}
	life := token.Expires.Sub(issued)
	if token.Token == "" || life <= 0 {
		return "", 0, errors.New("the builder's answer to a login has no valid token")
	}
	return token.Token, life, nil
}
