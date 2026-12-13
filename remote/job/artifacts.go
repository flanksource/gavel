package job

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/snapshots"
)

type outputs struct {
	endpoint *url.URL
	dir, run string
}

func newOutputs(endpoint, dir string) (*outputs, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("expected a local Gavel artifact endpoint")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 3 || parts[1] != "artifacts" || !fs.ValidPath(strings.Join(parts, "/")) {
		return nil, errors.New("invalid Gavel artifact endpoint path")
	}
	for _, kind := range []string{"build", "coverage"} {
		if err := os.Mkdir(filepath.Join(dir, kind), 0700); err != nil {
			return nil, err
		}
	}
	return &outputs{endpoint: u, dir: dir, run: parts[2]}, nil
}

func (o *outputs) env() []string {
	if o == nil {
		return nil
	}
	return []string{"GAVEL_COVERAGE_DIR=" + filepath.Join(o.dir, "coverage"), "GAVEL_ARTIFACT_DIR=" + filepath.Join(o.dir, "build")}
}

func (o *outputs) upload(ctx context.Context, kind string, payload []byte) error {
	result, err := snapshots.DecodeZstd(bytes.NewReader(payload))
	if err != nil {
		return err
	}
	if err := errors.Join(o.put(ctx, "result/"+kind+".json", result), result.Close()); err != nil {
		return err
	}
	return o.uploadFiles(ctx)
}

func (o *outputs) uploadFiles(ctx context.Context) error {
	root, err := os.OpenRoot(o.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, folder := range []string{"coverage", "build"} {
		err := fs.WalkDir(root.FS(), folder, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("artifact %q must be a regular file", name)
			}
			file, err := root.Open(name)
			if err != nil {
				return err
			}
			defer file.Close()
			info, err := file.Stat()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("artifact %q must be a regular file", name)
			}
			return o.put(ctx, name, file)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (o *outputs) put(ctx context.Context, name string, body io.Reader) error {
	u := *o.endpoint
	u.Path = strings.TrimSuffix(u.Path, "/") + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), struct{ io.Reader }{body})
	if err != nil {
		return err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		var e *url.Error
		if errors.As(err, &e) {
			err = e.Err
		}
		return fmt.Errorf("upload %q: %w", name, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return fmt.Errorf("upload %q: %s", name, res.Status)
	}
	_, err = io.Copy(io.Discard, res.Body)
	return err
}
