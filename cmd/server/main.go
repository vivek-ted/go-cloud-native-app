// Command server runs the HTTP API.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/vivek-ted/go-cloud-native-app/api/route"
	"github.com/vivek-ted/go-cloud-native-app/api/server"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := bootstrap.App(ctx, os.Getenv, logger)
	if err != nil {
		return err
	}
	defer app.Close()

	mux := http.NewServeMux()
	route.Setup(app, mux)

	return server.New(app.Env, mux, logger).Run(ctx)
}
