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
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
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
	j, env, err := decodeHTTPSJob(ctx, req, update, id, options)
	if err != nil {
		return reject(req.Out, err)
	}
	if req.Phase == HookPreReceive {
		return 0, nil
	}
	defer deleteOffloadRef(req.Out, req.GitDir, update.Name)
	if err := retainOffloadBase(ctx, req.GitDir, j.SHA, j.Base, time.Now()); err != nil {
		return 0, err
	}
	root, err := os.MkdirTemp("", "gavel-push-*")
	if err != nil {
		return 0, err
	}
	defer removeRunDir(req.Out, root)
	dir := filepath.Join(root, "src")
	if err := checkoutPush(req.GitDir, dir, j.SHA, req.Env); err != nil {
		return 0, err
	}
	var failed string
	if len(j.Failed) != 0 {
		failed = filepath.Join(root, "failed.json")
		if err := os.WriteFile(failed, j.Failed, 0o600); err != nil {
			return 0, err
		}
	}
	update.New = j.SHA
	args := job.ChildArgs(req.GavelPath, j, dir, failed)
	runnerEnv := []string{"CI=1", "GAVEL_PUSH_REF=" + update.Name, verify.PushedCommitEnv + "=" + j.SHA,
		prepare.CacheScopeEnv + "=" + req.GitDir + ":" + envValue(req.Env, "GAVEL_PUSH_USER")}
	return runHTTPPushStep(ctx, req.Out, pushStep{Kind: j.Kind, Label: "gavel " + j.Kind, Args: args, Native: true}, pushStepRun{
		Dir: dir, Env: independentJobEnv(slices.Concat(withoutGitEnv(req.Env), env, runnerEnv)),
		Update: update, ResultFile: filepath.Join(root, "result.json"),
	})
}

func decodeHTTPSJob(ctx context.Context, req HookRequest, update RefUpdate, id string, options []string) (job.Job, []string, error) {
	var j job.Job
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", req.GitDir}, args...)...)
		cmd.Env = req.Env
		return cmd.Output()
	}
	obj := update.New + ":" + remote.HTTPSJobFile
	size, err := git("cat-file", "-s", obj)
	n, sizeErr := strconv.Atoi(strings.TrimSpace(string(size)))
	if err != nil || sizeErr != nil || n <= 0 || n > remote.MaxHTTPSJobSize {
		return j, nil, errors.New("missing or oversized HTTPS job metadata")
	}
	data, err := git("cat-file", "blob", obj)
	if err != nil || json.Unmarshal(data, &j) != nil {
		return j, nil, errors.New("invalid HTTPS job metadata")
	}
	parents, err := git("show", "-s", "--format=%P", update.New)
	if err != nil || strings.TrimSpace(string(parents)) != j.SHA || j.Ref != remote.OffloadRefPrefix+id || j.Protocol != job.ProtocolVersion {
		return j, nil, errors.New("HTTPS job source, ref or protocol does not match its push")
	}
	if len(j.Env) > 0 {
		return j, nil, errors.New("HTTPS job metadata carries env values; they travel only in the push option")
	}
	if err := remote.ValidatePushedJob(j); err != nil {
		return j, nil, err
	}
	var encoded string
	for _, opt := range options {
		if value, ok := strings.CutPrefix(opt, remote.EnvPushOption); ok && encoded == "" {
			encoded = value
		} else {
			return j, nil, errors.New("unexpected HTTPS offload push option")
		}
	}
	if encoded == "" && len(j.EnvNames) == 0 {
		return j, nil, nil
	}
	env, err := remote.DecodeEnv([]byte(encoded), j.EnvNames)
	return j, env, err
}
