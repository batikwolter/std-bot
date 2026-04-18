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

	if err := app.Consumer.Start(); err != nil {
		panic(err)
	}
	app.Logger.Info("worker started", map[string]any{"queue": app.Config.QueueName})

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	app.Logger.Info("worker shutdown signal", map[string]any{"signal": sig.String()})

	if err := app.Shutdown(); err != nil {
		app.Logger.Error("worker shutdown failed", err, nil)
	}
}
