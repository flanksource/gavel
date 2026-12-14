package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type dashboard struct{ url string }

type trayStatus struct{ label, tooltip string }

func (d dashboard) request(ctx context.Context, method, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, d.url+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		resp.Body.Close()
		return nil, fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
	return resp, nil
}

func (d dashboard) icon(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := d.request(ctx, http.MethodGet, "/brand/menubar.png")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("invalid dashboard icon: %w", err)
	}
	return data, nil
}

func (d dashboard) refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := d.request(ctx, http.MethodPost, "/api/prs/refresh")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("dashboard did not accept refresh: %s", resp.Status)
	}
	return nil
}

func (d dashboard) watch(ctx context.Context, delay time.Duration, update func(trayStatus)) {
	for ctx.Err() == nil {
		err := d.stream(ctx, 10*time.Second, update)
		if ctx.Err() != nil {
			return
		}
		log.Printf("dashboard stream: %v, reconnecting in %s", err, delay)
		update(trayStatus{"offline", "Gavel disconnected"})
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (d dashboard) stream(ctx context.Context, idle time.Duration, update func(trayStatus)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	// Bound the wait for headers first, then allow five missed two-second heartbeats.
	timer := time.AfterFunc(idle, func() { cancel(context.DeadlineExceeded) })
	defer timer.Stop()
	resp, err := d.request(ctx, http.MethodGet, "/api/prs/stream")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/event-stream") {
		return fmt.Errorf("expected dashboard event stream, got %q", contentType)
	}
	reset := func() { timer.Reset(idle) }
	reset()
	return readSnapshots(resp.Body, update, reset)
}

// /api/prs/stream sends one compact JSON object per data line and comment pings.
// A normal dashboard snapshot is already larger than Scanner's 64 KiB default.
func readSnapshots(reader io.Reader, update func(trayStatus), reset func()) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(nil, 32<<20)
	for scanner.Scan() {
		if bytes.Equal(scanner.Bytes(), []byte(": ping")) {
			reset()
			continue
		}
		data, ok := bytes.CutPrefix(scanner.Bytes(), []byte("data:"))
		if !ok {
			continue
		}
		reset()
		var snapshot struct {
			Paused bool            `json:"paused"`
			Unread map[string]bool `json:"unread"`
			PRs    []struct {
				Checks struct {
					Failed int `json:"failed"`
				} `json:"checkStatus"`
			} `json:"prs"`
		}
		if err := json.Unmarshal(data, &snapshot); err != nil {
			return fmt.Errorf("decode PR snapshot: %w", err)
		}
		if snapshot.PRs == nil {
			return fmt.Errorf("dashboard snapshot missing prs")
		}
		failed := 0
		for _, pr := range snapshot.PRs {
			if pr.Checks.Failed > 0 {
				failed++
			}
		}
		total, unread := len(snapshot.PRs), len(snapshot.Unread)
		switch {
		case snapshot.Paused:
			update(trayStatus{"paused", "Gavel paused"})
		case failed > 0:
			update(trayStatus{fmt.Sprintf("%d/%d", failed, total), fmt.Sprintf("Gavel: %d of %d pull requests failing", failed, total)})
		case unread > 0:
			update(trayStatus{fmt.Sprint(unread), fmt.Sprintf("Gavel: %d unread pull requests", unread)})
		default:
			update(trayStatus{"", fmt.Sprintf("Gavel: %d pull requests", total)})
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}
