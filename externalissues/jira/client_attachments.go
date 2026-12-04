package jira

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
)

func (c *Client) Attachments(ctx context.Context, key string) ([]Attachment, error) {
	raw, err := c.api.Attachments(ctx, key)
	if err != nil {
		return nil, err
	}
	return ParseAttachments(raw)
}

type UploadOptions struct {
	Key   string
	Files []string
}

func (c *Client) UploadAttachments(ctx context.Context, options UploadOptions) ([]Attachment, error) {
	raw, err := c.api.UploadAttachments(ctx, options.Key, options.Files)
	if err != nil {
		return nil, err
	}
	return ParseAttachments(raw)
}

type DownloadOptions struct {
	ID     string
	Output string
}

type DownloadResult struct {
	SHA256 string
	ETag   string
}

func (c *Client) DownloadAttachment(ctx context.Context, options DownloadOptions) (DownloadResult, error) {
	if options.ID == "" || options.Output == "" {
		return DownloadResult{}, fmt.Errorf("attachment download requires an ID and output path")
	}
	return runJiraTask(ctx, "Download Jira attachment "+options.ID, func(ctx context.Context, progress *task.Task) (_ DownloadResult, returnErr error) {
		progress.SetDescription("Downloading " + filepath.Base(options.Output))
		response, err := c.api.OpenAttachment(ctx, options.ID)
		if err != nil {
			return DownloadResult{}, err
		}
		defer func() { returnErr = errors.Join(returnErr, response.Body.Close()) }()
		file, err := os.OpenFile(options.Output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return DownloadResult{}, err
		}
		counter := &attachmentProgressWriter{task: progress, name: filepath.Base(options.Output), total: response.ContentLength}
		if counter.total > 0 {
			progress.SetProgress(0, int(counter.total))
		}
		hash := sha256.New()
		written, copyErr := io.Copy(io.MultiWriter(file, counter, hash), response.Body)
		if err := errors.Join(copyErr, file.Close()); err != nil {
			return DownloadResult{}, errors.Join(err, os.Remove(options.Output))
		}
		progress.SetDescription(fmt.Sprintf("Saved %s (%d bytes)", options.Output, written))
		return DownloadResult{SHA256: fmt.Sprintf("%x", hash.Sum(nil)), ETag: response.Header.Get("ETag")}, nil
	})
}

type attachmentProgressWriter struct {
	task    *task.Task
	name    string
	total   int64
	written int64
}

func (w *attachmentProgressWriter) Write(data []byte) (int, error) {
	w.written += int64(len(data))
	if w.total > 0 {
		w.task.SetProgress(int(w.written), int(w.total))
	}
	w.task.SetDescription(fmt.Sprintf("Downloading %s: %d bytes", w.name, w.written))
	return len(data), nil
}

func (c *Client) DeleteAttachment(ctx context.Context, id string) error {
	return c.api.DeleteAttachment(ctx, id)
}
