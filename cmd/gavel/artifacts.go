// `gavel artifacts list|get|prune`, and the artifact store gavel serve attaches to its root
// context and, through serveHTTP's BaseContext, to every request it serves.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/artifacts"
	shared "github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var artifactsCmd = &cobra.Command{
	Use:   "artifacts",
	Short: "List and download the files gavel stores: todo attachments, GitHub Actions archives and job logs",
}

type ArtifactsListOptions struct {
	Kind      string `flag:"kind" help:"Only artifacts of this kind (todo-attachment, github-actions-zip, github-actions-job-log)"`
	OwnerKind string `flag:"owner-kind" help:"Only artifacts owned by this kind of object, such as todo"`
	OwnerID   string `flag:"owner-id" help:"Only artifacts owned by this object"`
	Limit     int    `flag:"limit" help:"Most artifacts to list; 0 lists all" default:"100"`
}

func (ArtifactsListOptions) Help() api.Textable {
	return clicky.Text(`List the local organization's stored artifacts, newest first.`)
}

type ArtifactsGetOptions struct {
	Output string   `flag:"output" short:"o" help:"Write the content to this file instead of stdout"`
	Args   []string `args:"true"`
}

func (ArtifactsGetOptions) Help() api.Textable {
	return clicky.Text(`Download an artifact's content by its id:

  gavel artifacts get <id> -o out.zip`)
}

type ArtifactsPruneOptions struct {
	DryRun bool `flag:"dry-run" help:"Report what would expire without removing anything"`
}

func (ArtifactsPruneOptions) Help() api.Textable {
	return clicky.Text(`Remove every organization's expired artifacts now, as gavel serve's retention does:
uploads no todo linked within a day, and GitHub content older than GAVEL_GITHUB_CACHE_RETENTION,
which is downloaded again when next opened.`)
}

func init() {
	rootCmd.AddCommand(artifactsCmd)
	clicky.AddNamedCommandWithContext("list", artifactsCmd, ArtifactsListOptions{}, runArtifactsList)
	clicky.AddNamedCommandWithContext("get", artifactsCmd, ArtifactsGetOptions{}, runArtifactsGet)
	clicky.AddNamedCommandWithContext("prune", artifactsCmd, ArtifactsPruneOptions{}, runArtifactsPrune)
}

func runArtifactsPrune(ctx context.Context, opts ArtifactsPruneOptions) (any, error) {
	store, err := cliArtifactStore(ctx, "gavel artifacts prune")
	if err != nil {
		return nil, err
	}
	return artifacts.Expire(ctx, store, artifacts.ExpireOptions{Now: time.Now(), DryRun: opts.DryRun})
}

func runArtifactsList(ctx context.Context, opts ArtifactsListOptions) (any, error) {
	store, err := cliArtifactStore(ctx, "gavel artifacts list")
	if err != nil {
		return nil, err
	}
	return store.List(ctx, artifact.Filter{Kind: opts.Kind, OwnerKind: opts.OwnerKind, OwnerID: opts.OwnerID, Limit: opts.Limit})
}

func runArtifactsGet(ctx context.Context, opts ArtifactsGetOptions) (any, error) {
	if len(opts.Args) != 1 {
		return nil, fmt.Errorf("gavel artifacts get takes one artifact id, got %d arguments", len(opts.Args))
	}
	id, err := uuid.Parse(opts.Args[0])
	if err != nil {
		return nil, fmt.Errorf("artifact id %q is not a UUID: %w", opts.Args[0], err)
	}
	store, err := cliArtifactStore(ctx, "gavel artifacts get")
	if err != nil {
		return nil, err
	}
	a, body, err := store.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	defer body.Close() //nolint:errcheck
	if opts.Output == "" {
		_, err = io.Copy(os.Stdout, body)
		return nil, err
	}
	return a, writeArtifactFile(opts.Output, body)
}

func writeArtifactFile(path string, body io.Reader) (returnErr error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer func() { returnErr = errors.Join(returnErr, file.Close()) }()
	if _, err := io.Copy(file, body); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// cliArtifactStore opens the artifact store on the process database, which feature requires.
func cliArtifactStore(ctx context.Context, feature string) (*artifact.Store, error) {
	db, err := shared.Require(ctx, feature)
	if err != nil {
		return nil, err
	}
	return openArtifactStore(ctx, db)
}

func openArtifactStore(ctx context.Context, db *gorm.DB) (*artifact.Store, error) {
	blobs, err := shared.OpenBlobs(ctx)
	if err != nil {
		return nil, fmt.Errorf("open the artifact blob store: %w", err)
	}
	store, err := artifacts.Open(artifacts.Options{DB: db, Blobs: blobs})
	if err != nil {
		return nil, fmt.Errorf("open the artifact store: %w", err)
	}
	return store, nil
}

// attachArtifactStore opens the artifact store on db and attaches it to ctx, for everything
// derived from ctx to reach through artifact.Blobs.
func attachArtifactStore(ctx context.Context, db *gorm.DB) (context.Context, error) {
	store, err := openArtifactStore(ctx, db)
	if err != nil {
		return nil, err
	}
	return artifact.WithStore(ctx, store), nil
}

// serveHTTP serves handler on listener. Every request's context derives from ctx, so
// handlers see what ctx carries, such as the artifact store.
func serveHTTP(ctx context.Context, listener net.Listener, handler http.Handler) {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Errorf("serve HTTP on %s: %v", listener.Addr(), err)
	}
}
