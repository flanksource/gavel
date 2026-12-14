package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type substrateDriver struct {
	name        string
	options     substrate.Options
	environment substrate.Environment
}

func newSubstrate(name, backend string) (*substrateDriver, error) {
	config, _, err := captainconfig.Load()
	if err != nil {
		return nil, err
	}
	entry, ok := config.Sandbox.Backends[backend]
	if !ok || entry.Kind != verify.RunnerSubstrate {
		return nil, fmt.Errorf("runner %s requires a Captain substrate backend named %q", name, backend)
	}
	options, err := substraterun.ClientOptions(api.SandboxConfig{Kind: api.SandboxSubstrate, Name: backend, Options: entry.Options})
	if err != nil {
		return nil, err
	}
	return &substrateDriver{name: name, options: options, environment: substrate.Environment{ID: ResourceName(name)}}, nil
}

func (d *substrateDriver) Name() string { return d.name }

func (d *substrateDriver) Status(ctx context.Context) (Status, error) {
	client, err := substrate.Dial(d.options)
	if err != nil {
		return Status{}, err
	}
	defer client.Close()
	result := Status{Name: d.name, Runtime: verify.RunnerSubstrate, State: StateAbsent}
	env, err := client.Open(ctx, d.environment)
	if status.Code(err) == codes.NotFound {
		return result, nil
	}
	if err != nil {
		return Status{}, err
	}
	result.State, result.Ref = StateRunning, env.Actor()
	return result, nil
}

func (d *substrateDriver) Ensure(ctx context.Context) (Status, error) {
	if err := d.Start(ctx, StartOptions{}); err != nil {
		return Status{}, err
	}
	return d.Status(ctx)
}

func (d *substrateDriver) Start(ctx context.Context, opts StartOptions) error {
	if opts.Recreate {
		if err := d.Stop(ctx); err != nil {
			return err
		}
	}
	client, err := substrate.Dial(d.options)
	if err != nil {
		return err
	}
	defer client.Close()
	if _, err := client.Open(ctx, d.environment); status.Code(err) != codes.NotFound {
		return err
	}
	_, err = client.Create(ctx, d.environment)
	return err
}

func (d *substrateDriver) Stop(ctx context.Context) error {
	client, err := substrate.Dial(d.options)
	if err != nil {
		return err
	}
	defer client.Close()
	env, err := client.Open(ctx, d.environment)
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		return err
	}
	return env.Delete(ctx)
}

func (d *substrateDriver) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if req.TTY {
		return 0, errors.New("substrate does not provide a terminal")
	}
	client, err := substrate.Dial(d.options)
	if err != nil {
		return 0, err
	}
	defer client.Close()
	env, err := client.Open(ctx, d.environment)
	if err != nil {
		return 0, err
	}
	proc, err := env.Start(ctx, substrate.Process{Command: req.Argv, Env: req.Env, Cwd: req.Dir, Stdin: req.Stdin != nil})
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	streams, streamCtx := errgroup.WithContext(ctx)
	streams.Go(func() error { return copySubstrateOutput(req.Stdout, proc.Stdout(streamCtx)) })
	streams.Go(func() error { return copySubstrateOutput(req.Stderr, proc.Stderr(streamCtx)) })
	if req.Stdin != nil {
		// A terminal or job pipe can stay open after the remote process exits.
		go func() {
			input := proc.Input(streamCtx)
			_, err := io.Copy(input, req.Stdin)
			if err := errors.Join(err, input.Close()); err != nil {
				cancel(err)
			}
		}()
	}
	exit, err := proc.Wait(streamCtx)
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		err = errors.Join(err, context.Cause(streamCtx), proc.Kill(cleanup))
	}
	return exit, errors.Join(err, streams.Wait())
}

func copySubstrateOutput(dst io.Writer, src io.ReadCloser) error {
	if dst == nil {
		dst = io.Discard
	}
	_, err := io.Copy(dst, src)
	return errors.Join(err, src.Close())
}
