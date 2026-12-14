package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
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
	links, err := storeHTTPSLinks(ctx, name, cfg, runnerURL, &j, env, opts)
	if err != nil {
		return nil, 0, err
	}
	if err := remote.ValidatePushedJob(j); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", name, err)
	}
	commit, err := remote.HTTPSJobCommit(ctx, opts.GitRoot, j)
	if err != nil {
		return nil, 0, err
	}
	push := httpsPush{opts: opts, url: cfg.URL(), origin: runnerURL, ref: remote.HTTPSRunRefPrefix + id, job: j, env: env, links: links}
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
	// links are the gavel.link push options naming the stored linked checkouts.
	links  []string
	id     string
	base   string
	token  string
	result remote.PushResult
	err    error
}

func (p *httpsPush) run(ctx context.Context, commit string) (pushErr error) {
	options := p.links
	if len(p.env) > 0 {
		option, _, err := remote.EncodeEnv(p.env)
		if err != nil {
			return err
		}
		options = append(slices.Clone(options), option)
	}
	env, err := appendPushOptions(os.Environ(), options)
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

// appendPushOptions appends options as the push.pushOption config, through
// GIT_CONFIG_* rather than -o arguments: the env option's values never
// appear in the process list, and a -o argument would make git drop the
// configured ones. It follows any GIT_CONFIG_* entries already in out.
func appendPushOptions(out []string, options []string) ([]string, error) {
	if len(options) == 0 {
		return out, nil
	}
	count := 0
	if raw, ok := lookupEnviron(out, "GIT_CONFIG_COUNT"); ok && raw != "" {
		var err error
		if count, err = strconv.Atoi(raw); err != nil || count < 0 {
			return nil, fmt.Errorf("GIT_CONFIG_COUNT %q: not a count", raw)
		}
	}
	for i, option := range options {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=push.pushOption", count+i), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", count+i, option))
	}
	return append(out, fmt.Sprintf("GIT_CONFIG_COUNT=%d", count+len(options))), nil
}

// storeHTTPSLinks re-snapshots j's source with the files that wire its
// linked checkouts (sync.links), stores each linked checkout on the runner,
// and returns the gavel.link push options that check them out beside it.
// env is the job's environment, which runHTTPS moves out of j.
func storeHTTPSLinks(ctx context.Context, name string, cfg verify.RemoteRunner, runnerURL *url.URL, j *job.Job, env map[string]string, opts RunJobOptions) ([]string, error) {
	links, err := discoverLinks(name, cfg, opts.GitRoot, env)
	if err != nil || links.Empty() && len(links.Include) == 0 && len(links.Rewrite) == 0 {
		return nil, err
	}
	snapshot, err := remote.SnapshotCommit(ctx, remote.SnapshotOptions{GitRoot: opts.GitRoot, Include: links.Include, Rewrite: links.Rewrite})
	if err != nil {
		return nil, fmt.Errorf("runner %s: %w", name, err)
	}
	j.SHA, j.Base, j.NodeLinks = snapshot.SHA, &snapshot.Base, links.Node
	checkouts, err := snapshotLinks(ctx, name, links.Repos)
	if err != nil {
		return nil, err
	}
	planGitPushes(ctx, "", checkouts)
	options := make([]string, 0, len(checkouts))
	for _, c := range checkouts {
		if err := storeHTTPSLink(ctx, *runnerURL, c, opts); err != nil {
			return nil, fmt.Errorf("runner %s: linked checkout %s: %w", name, c.link.Path, err)
		}
		options = append(options, remote.PushOptionLink+"="+c.link.String())
	}
	return options, nil
}

// storeHTTPSLink pushes a linked checkout's snapshot to its repository on
// the https runner, the runner URL with its path set to the repository, at
// an offload ref the run push's gavel.link resolves.
func storeHTTPSLink(ctx context.Context, target url.URL, c linkedCheckout, opts RunJobOptions) error {
	ref, err := newOffloadRef(c.snapshot.SHA)
	if err != nil {
		return err
	}
	target.Path = "/" + c.link.Repo
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "-o", remote.PushOptionStore+"=true",
		"--", target.String(), c.snapshot.SHA+":"+ref)
	cmd.Dir, cmd.Env = c.root, append(os.Environ(), "LC_ALL=C")
	if err := runGitPush(ctx, c.link.Repo, opts.gitOutput(), func(out io.Writer) error {
		cmd.Stdout, cmd.Stderr = out, out
		return cmd.Run()
	}); err != nil {
		return fmt.Errorf("git push %s to %s: %w", c.snapshot.SHA, target.String(), err)
	}
	return nil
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
