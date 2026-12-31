package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// runHTTPS runs j on an https runner, where the push is the run: the job
// travels as a metadata commit on top of the snapshot, its environment as the
// push's EnvPushOption, and the result is read from the run API the push
// announces.
func runHTTPS(ctx context.Context, name string, cfg verify.RemoteRunner, j job.Job, opts RunJobOptions) (*testui.Snapshot, int, error) {
	runnerURL, err := url.Parse(cfg.URL())
	if err != nil || runnerURL.Host == "" || runnerURL.User != nil || runnerURL.RawQuery != "" || runnerURL.Fragment != "" {
		return nil, 0, fmt.Errorf("runner %s: HTTPS URL must name a repository and use Git credentials", name)
	}
	id, err := randomHex(12)
	if err != nil {
		return nil, 0, err
	}
	env := j.Env
	j.Env, j.Protocol, j.Ref = nil, job.ProtocolVersion, remote.OffloadRefPrefix+id
	if len(env) > 0 {
		if _, j.EnvNames, err = remote.EncodeEnv(env); err != nil {
			return nil, 0, fmt.Errorf("runner %s: %w", name, err)
		}
	}
	if err := remote.ValidatePushedJob(j); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", name, err)
	}
	commit, err := remote.HTTPSJobCommit(ctx, opts.GitRoot, j)
	if err != nil {
		return nil, 0, err
	}
	push := httpsPush{opts: opts, url: cfg.URL(), origin: runnerURL, ref: remote.HTTPSRunRefPrefix + id, job: j, env: env}
	if err := push.run(ctx, commit); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", name, err)
	}
	opts.phase(remote.PhaseResult, "")
	snapshot, err := fetchHTTPSResult(ctx, opts.HTTPClient, push.base, push.token)
	if err != nil {
		return nil, 0, err
	}
	code := *push.result.ExitCode
	if opts.OnResult != nil {
		if err := opts.OnResult(snapshot); err != nil {
			return nil, code, err
		}
	}
	return snapshot, code, nil
}

// httpsPush is the push of one https job and what its output announced.
type httpsPush struct {
	opts   RunJobOptions
	url    string
	origin *url.URL
	ref    string
	job    job.Job
	env    map[string]string
	id     string
	base   string
	token  string
	result remote.PushResult
	err    error
}

func (p *httpsPush) run(ctx context.Context, commit string) (pushErr error) {
	env, err := pushEnvOption(os.Environ(), p.env)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "--no-follow-tags", "--", p.url, commit+":"+p.ref)
	lines := &remote.LineWriter{Emit: p.line}
	cmd.Dir, cmd.Env = p.opts.GitRoot, append(env, "LC_ALL=C")
	cmd.Stdout, cmd.Stderr = lines, lines
	p.opts.phase(remote.PhasePush, "")
	defer func() { p.opts.finishPush(pushErr) }()
	err = cmd.Run()
	lines.Flush()
	if err != nil || p.err != nil {
		return errors.Join(err, p.err)
	}
	if p.id == "" || p.result.RunID != p.id || p.result.ExitCode == nil {
		return errors.New("HTTPS push ended without a matching gavel-run and gavel-result")
	}
	return nil
}

func (p *httpsPush) line(line string) {
	if run, ok, err := remote.ParsePushRun(line); ok {
		if err == nil {
			err = p.announce(run)
		}
		p.err = errors.Join(p.err, err)
		return
	}
	if result, ok, err := remote.ParsePushResult(line); ok {
		if err != nil {
			p.err = errors.Join(p.err, errors.New("invalid gavel-result from HTTPS push"))
		} else if result.Status == remote.PushRejected {
			p.err = errors.Join(p.err, fmt.Errorf("push rejected: %s", result.Error))
		} else if result.Ref == p.ref && result.SHA == p.job.SHA && result.Kind == p.job.Kind {
			p.result = result
		}
		return
	}
	if p.id == "" && strings.HasPrefix(strings.TrimPrefix(line, "remote: "), queueNotice) {
		p.opts.phase(remote.PhaseQueue, "")
		return
	}
	if _, err := fmt.Fprintln(p.opts.gitOutput(), line); err != nil {
		p.err = errors.Join(p.err, fmt.Errorf("write Git push output: %w", err))
	}
}

func (p *httpsPush) announce(run remote.PushRun) error {
	base, token, err := run.Endpoint()
	if err != nil || p.id != "" || run.Kind != p.job.Kind {
		return fmt.Errorf("unexpected HTTPS run announcement")
	}
	u, _ := url.Parse(base)
	if !strings.EqualFold(u.Host, p.origin.Host) {
		return fmt.Errorf("HTTPS run endpoint must use the configured runner origin")
	}
	p.id, p.base, p.token = run.ID, base, token
	p.opts.phase(remote.PhaseRunning, "")
	if p.opts.OnUI != nil {
		p.opts.OnUI(UI{URL: base, Token: token, Client: p.opts.httpClient()})
	}
	return nil
}

func fetchHTTPSResult(ctx context.Context, client *http.Client, base, token string) (*testui.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/tests", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if client == nil {
		client = http.DefaultClient
	}
	readClient := *client
	readClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	res, err := readClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close() //nolint:errcheck
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("read HTTPS run result: %s", res.Status)
	}
	var snap testui.Snapshot
	if err := json.NewDecoder(res.Body).Decode(&snap); err != nil {
		return nil, fmt.Errorf("decode HTTPS run result: %w", err)
	}
	if snap.Status.Running {
		return nil, errors.New("HTTPS run still running after Git push completed")
	}
	return &snap, nil
}

// pushEnvOption appends env as the push.pushOption config, through
// GIT_CONFIG_* rather than a -o argument, so its values never appear in the
// process list; it follows any GIT_CONFIG_* entries already in out.
func pushEnvOption(out []string, env map[string]string) ([]string, error) {
	if len(env) == 0 {
		return out, nil
	}
	option, _, err := remote.EncodeEnv(env)
	if err != nil {
		return nil, err
	}
	count := 0
	if raw, ok := lookupEnviron(out, "GIT_CONFIG_COUNT"); ok && raw != "" {
		if count, err = strconv.Atoi(raw); err != nil || count < 0 {
			return nil, fmt.Errorf("GIT_CONFIG_COUNT %q: not a count", raw)
		}
	}
	return append(out,
		fmt.Sprintf("GIT_CONFIG_KEY_%d=push.pushOption", count),
		fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", count, option),
		fmt.Sprintf("GIT_CONFIG_COUNT=%d", count+1),
	), nil
}

// lookupEnviron is the last value of name in environ, as exec uses it.
func lookupEnviron(environ []string, name string) (string, bool) {
	for i := len(environ) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(environ[i], name+"="); ok {
			return value, true
		}
	}
	return "", false
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("random offload id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
