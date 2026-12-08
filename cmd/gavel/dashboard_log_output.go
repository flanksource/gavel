package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/service"
	"golang.org/x/term"
)

type dashboardLogOutput struct {
	previous io.Writer
	primary  *logger.AsyncOutput
	mirror   *logger.AsyncOutput
	file     *os.File
}

func startDashboardLogOutput() (*dashboardLogOutput, error) {
	previous := logger.GetOutput()
	sink := previous
	out := &dashboardLogOutput{previous: previous}
	if terminal, ok := sink.(interface{ Fd() uintptr }); ok && term.IsTerminal(int(terminal.Fd())) {
		dir, err := service.StateDir()
		if err != nil {
			return nil, err
		}
		path := filepath.Join(dir, "dashboard.log")
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return nil, fmt.Errorf("open dashboard log %s: %w", path, err)
		}
		out.file = file
		sink = file
	}
	primary, err := logger.NewAsyncOutput(sink, logger.AsyncOutputOptions{
		MaxRecords: 1024, MaxBytes: 4 << 20, RecoveryRecord: dashboardLogRecovery(logger.IsJsonLogs()),
	})
	if err != nil {
		if out.file != nil {
			err = errors.Join(err, out.file.Close())
		}
		return nil, err
	}
	out.primary = primary
	if out.file == nil {
		logger.SetOutput(primary)
		return out, nil
	}
	out.mirror, err = logger.NewAsyncOutput(previous, logger.AsyncOutputOptions{MaxRecords: 128, MaxBytes: 256 << 10})
	if err != nil {
		return nil, errors.Join(err, out.close())
	}
	logger.SetOutput(io.MultiWriter(primary, out.mirror))
	logger.Infof("Dashboard log: %s", out.file.Name())
	return out, nil
}

func dashboardLogRecovery(jsonLogs bool) func(logger.AsyncOutputStats) []byte {
	return func(stats logger.AsyncOutputStats) []byte {
		var line bytes.Buffer
		var handler slog.Handler = slog.NewTextHandler(&line, nil)
		if jsonLogs {
			handler = slog.NewJSONHandler(&line, nil)
		}
		slog.New(handler).Warn("Dashboard log output resumed",
			"droppedRecords", stats.DroppedRecords, "writeErrors", stats.WriteErrors)
		return line.Bytes()
	}
}

func (out *dashboardLogOutput) close() error {
	logger.SetOutput(out.previous)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := out.primary.Close(ctx)
	if out.file != nil && err == nil {
		err = errors.Join(err, out.file.Close())
	}
	if out.mirror != nil {
		_ = out.mirror.Close(ctx)
	}
	return err
}

func (out *dashboardLogOutput) status() ui.ComponentStatus {
	stats := out.primary.Stats()
	detail := map[string]any{"primary": stats}
	if out.file != nil {
		detail["path"] = out.file.Name()
	}
	if out.mirror != nil {
		detail["terminal"] = out.mirror.Stats()
	}
	status := ui.ComponentStatus{Severity: ui.SeverityOK, Message: "Service logs available", Detail: detail}
	if stats.DroppedRecords != 0 || stats.WriteErrors != 0 {
		status.Severity, status.Message = ui.SeverityDegraded, "Service log output has lost records"
	}
	return status
}
