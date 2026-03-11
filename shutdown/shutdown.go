package shutdown

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

// Graceful waits for termination signals and shuts down the server gracefully.
func Graceful(srv *http.Server, timeout time.Duration) {
	{
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()
		<-ctx.Done()
	}

	slog.Info(fmt.Sprintf("shutting down in %s", timeout))
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Info("HTTP server Shutdown: " + err.Error())
	}
}
