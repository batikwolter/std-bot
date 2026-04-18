package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourorg/bot-platform-template/internal/platform/bootstrap"
)

func main() {
	ctx := context.Background()
	app, err := bootstrap.NewServerApp(ctx)
	if err != nil {
		panic(err)
	}

	errCh := make(chan error, 1)
	go func() {
		app.Logger.Info("bot-server starting", map[string]any{"addr": app.Config.HTTPAddr})
		if runErr := app.HTTP.ListenAndServe(); runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
			errCh <- runErr
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		app.Logger.Info("bot-server shutdown signal", map[string]any{"signal": sig.String()})
	case runErr := <-errCh:
		app.Logger.Error("bot-server stopped with error", runErr, nil)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error("bot-server shutdown failed", err, nil)
	}
}
