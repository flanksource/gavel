package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

func runHTTPS(ctx context.Context, opts RunOptions) (*testui.Snapshot, int, error) {
	runnerURL, err := url.Parse(opts.Runner.URL)
	if err != nil || runnerURL.Host == "" || runnerURL.User != nil || runnerURL.RawQuery != "" || runnerURL.Fragment != "" {
		return nil, 0, fmt.Errorf("runner %s: HTTPS URL must name a repository and use Git credentials", opts.Name)
	}
	id, err := randomHex(12)
	if err != nil {
		return nil, 0, err
	}
	opts.Job.Protocol, opts.Job.Ref = ProtocolVersion, OffloadRefPrefix+id
	if opts.Job.EnvNames, err = envNames(opts.Env); err != nil {
		return nil, 0, err
	}
	if err := opts.Job.Validate(); err != nil {
		return nil, 0, err
	}
	commit, err := HTTPSJobCommit(ctx, opts.GitRoot, opts.Job)
	if err != nil {
		return nil, 0, err
	}
	ref := HTTPSRunRefPrefix + id
	push := httpsPushOutput{opts: opts, origin: runnerURL, ref: ref}
	if err := push.run(ctx, commit); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	opts.phase(PhaseResult, "")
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

type httpsPushOutput struct {
	opts   RunOptions
	origin *url.URL
	ref    string
	id     string
	base   string
	token  string
	result PushResult
	err    error
}

func (p *httpsPushOutput) run(ctx context.Context, commit string) (pushErr error) {
	env, err := pushEnvOption(os.Environ(), p.opts.Env)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "--no-follow-tags", "--", p.opts.Runner.URL, commit+":"+p.ref)
	lines := &LineWriter{Emit: p.line}
	cmd.Dir, cmd.Env = p.opts.GitRoot, append(env, "LC_ALL=C")
	cmd.Stdout, cmd.Stderr = lines, lines
	p.opts.phase(PhasePush, "")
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

func (p *httpsPushOutput) line(line string) {
	if run, ok, err := ParsePushRun(line); ok {
		if err == nil {
			err = p.announce(run)
		}
		p.err = errors.Join(p.err, err)
		return
	}
	if result, ok, err := ParsePushResult(line); ok {
		if err != nil {
			p.err = errors.Join(p.err, errors.New("invalid gavel-result from HTTPS push"))
		} else if result.Status == PushRejected {
			p.err = errors.Join(p.err, fmt.Errorf("push rejected: %s", result.Error))
		} else if result.Ref == p.ref && result.SHA == p.opts.Job.SHA && result.Kind == p.opts.Job.Kind {
			p.result = result
		}
		return
	}
	if _, err := fmt.Fprintln(p.opts.gitOutput(), line); err != nil {
		p.err = errors.Join(p.err, fmt.Errorf("write Git push output: %w", err))
	}
}

func (p *httpsPushOutput) announce(run PushRun) error {
	base, token, err := run.Endpoint()
	if err != nil || p.id != "" || run.Kind != p.opts.Job.Kind {
		return fmt.Errorf("unexpected HTTPS run announcement")
	}
	u, _ := url.Parse(base)
	if !strings.EqualFold(u.Host, p.origin.Host) {
		return fmt.Errorf("HTTPS run endpoint must use the configured runner origin")
	}
	p.id, p.base, p.token = run.ID, base, token
	p.opts.phase(PhaseRunning, "")
	if p.opts.OnUI != nil {
		p.opts.OnUI(base, token)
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
