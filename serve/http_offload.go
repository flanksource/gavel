package serve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
)

func runHTTPSOffload(ctx context.Context, req HookRequest, updates []RefUpdate, options []string) (int, error) {
	if len(updates) != 1 || envValue(req.Env, httpPushRunURLEnv) == "" || req.PushConfig != nil {
		return reject(req.Out, errors.New("HTTPS offload needs one ref and a native test/lint HTTPS push server"))
	}
	update := updates[0]
	id := strings.TrimPrefix(update.Name, remote.HTTPSRunRefPrefix)
	if !httpRunID.MatchString(id) || !isZeroOID(update.Old) || isZeroOID(update.New) {
		return reject(req.Out, errors.New("HTTPS offload requires a new private run ref"))
	}
	job, env, err := decodeHTTPSJob(ctx, req, update, id, options)
	if err != nil {
		return reject(req.Out, err)
	}
	if req.Phase == HookPreReceive {
		return 0, nil
	}
	defer deleteOffloadRef(req.Out, req.GitDir, update.Name)
	if err := retainOffloadBase(ctx, req.GitDir, job.SHA, job.Base, time.Now()); err != nil {
		return 0, err
	}
	root, err := os.MkdirTemp("", "gavel-push-*")
	if err != nil {
		return 0, err
	}
	defer removeRunDir(req.Out, root)
	dir := filepath.Join(root, "src")
	if err := checkoutPush(req.GitDir, dir, job.SHA, req.Env); err != nil {
		return 0, err
	}
	var failed string
	if len(job.Failed) != 0 {
		failed = filepath.Join(root, "failed.json")
		if err := os.WriteFile(failed, job.Failed, 0o600); err != nil {
			return 0, err
		}
	}
	update.New = job.SHA
	args := childArgs(Options{GavelPath: req.GavelPath}, job, dir, failed)
	runnerEnv := []string{"CI=1", "GAVEL_PUSH_REF=" + update.Name, "GAVEL_PUSH_SHA=" + job.SHA,
		prepare.CacheScopeEnv + "=" + req.GitDir + ":" + envValue(req.Env, "GAVEL_PUSH_USER")}
	return runHTTPPushStep(ctx, req.Out, pushStep{Kind: job.Kind, Label: "gavel " + job.Kind, Args: args, Native: true}, pushStepRun{
		Dir: dir, Env: independentJobEnv(slices.Concat(withoutGitEnv(req.Env), env, runnerEnv)),
		Update: update, ResultFile: filepath.Join(root, "result.json"),
	})
}

func decodeHTTPSJob(ctx context.Context, req HookRequest, update RefUpdate, id string, options []string) (remote.Job, []string, error) {
	var job remote.Job
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", req.GitDir}, args...)...)
		cmd.Env = req.Env
		return cmd.Output()
	}
	obj := update.New + ":" + remote.HTTPSJobFile
	size, err := git("cat-file", "-s", obj)
	n, sizeErr := strconv.Atoi(strings.TrimSpace(string(size)))
	if err != nil || sizeErr != nil || n <= 0 || n > remote.MaxHTTPSJobSize {
		return job, nil, errors.New("missing or oversized HTTPS job metadata")
	}
	data, err := git("cat-file", "blob", obj)
	if err != nil || json.Unmarshal(data, &job) != nil {
		return job, nil, errors.New("invalid HTTPS job metadata")
	}
	parents, err := git("show", "-s", "--format=%P", update.New)
	if err != nil || strings.TrimSpace(string(parents)) != job.SHA || job.Ref != remote.OffloadRefPrefix+id || job.Protocol != remote.ProtocolVersion {
		return job, nil, errors.New("HTTPS job source, ref or protocol does not match its push")
	}
	if err := job.Validate(); err != nil {
		return job, nil, err
	}
	var encoded string
	for _, opt := range options {
		if value, ok := strings.CutPrefix(opt, remote.EnvPushOption); ok && encoded == "" {
			encoded = value
		} else {
			return job, nil, errors.New("unexpected HTTPS offload push option")
		}
	}
	if encoded == "" && len(job.EnvNames) == 0 {
		return job, nil, nil
	}
	env, err := remote.DecodeEnv([]byte(encoded), job.EnvNames)
	return job, env, err
}
