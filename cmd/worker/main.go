package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourorg/bot-platform-template/internal/platform/bootstrap"
)

func main() {
	ctx := context.Background()
	app, err := bootstrap.NewWorkerApp(ctx)
	if err != nil {
		panic(err)
	}

	app.Logger.Info("worker started", map[string]any{"queue": app.Config.QueueName})
	errCh := make(chan error, 1)
	go func() {
		if runErr := app.Consumer.Start(); runErr != nil {
			errCh <- runErr
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-sigCh:
		app.Logger.Info("worker shutdown signal", map[string]any{"signal": sig.String()})
	case runErr := <-errCh:
		app.Logger.Error("worker stopped with error", runErr, nil)
	}

	if err := app.Shutdown(); err != nil {
		app.Logger.Error("worker shutdown failed", err, nil)
	}
}
