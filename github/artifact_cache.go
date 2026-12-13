package github

import (
	"archive/zip"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// DownloadArtifact reads the results from an immutable Actions archive. Only
// the selected entries are decompressed for the caller. The ZIP stays on disk.
func DownloadArtifact(opts Options, artifactID int64) ([]byte, error) {
	token, err := opts.token()
	if err != nil {
		return nil, fmt.Errorf("cannot download artifact: %w", err)
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, fmt.Errorf("cannot resolve repo for artifact: %w", err)
	}
	repo, err = repoAPIPath(repo)
	if err != nil {
		return nil, err
	}
	if artifactID <= 0 {
		return nil, fmt.Errorf("invalid artifact ID %d", artifactID)
	}
	ctx, err := opts.actionsBlobContext()
	if err != nil {
		return nil, err
	}
	provider, err := opts.Cache.ArtifactProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("open GitHub artifact provider: %w", err)
	}
	path := fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", strings.ToLower(repo), artifactID)
	var data []byte
	err = readActionsBlob(ctx, opts, actionsBlobRead{
		name: "artifacts", token: token, path: path, provider: provider,
		validate: func(f *os.File) error {
			_, err := readArchive(f)
			if errors.Is(err, ErrArtifactResultsNotFound) {
				return nil
			}
			return err
		},
		consume: func(f *os.File) error {
			var err error
			data, err = readArchive(f)
			return err
		},
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

func readArchive(file *os.File) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	r, err := zip.NewReader(file, info.Size())
	if err != nil {
		return nil, fmt.Errorf("open artifact zip: %w", err)
	}
	return extractJSONFromZip(r)
}

func corruptArchive(err error) bool {
	_, badDeflate := errors.AsType[flate.CorruptInputError](err)
	return badDeflate || errors.Is(err, zip.ErrFormat) || errors.Is(err, zip.ErrChecksum) || errors.Is(err, io.ErrUnexpectedEOF)
}
