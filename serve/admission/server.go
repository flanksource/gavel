package admission

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/flanksource/commons/logger"
)

// Serve starts certs and serves webhook at Path on addr over TLS until ctx ends. It returns once
// the listener is bound, or the first error.
func Serve(ctx context.Context, addr string, webhook http.Handler, certs *Certificates) error {
	if err := certs.Start(ctx); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen for the workspace webhook on %s: %w", addr, err)
	}
	mux := http.NewServeMux()
	mux.Handle(Path, webhook)
	server := &http.Server{
		Handler:           mux,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: certs.GetCertificate},
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	go func() {
		if err := server.ServeTLS(listener, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Errorf("workspace webhook stopped: %v", err)
		}
	}()
	logger.Infof("Workspace webhook listening on %s%s", listener.Addr(), Path)
	return nil
}
