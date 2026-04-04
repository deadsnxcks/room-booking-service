package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/app"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/config"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

func main() {
	cfg := config.MustLoad()

	log := sl.NewLogger(cfg.Env)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
    defer stop()

	application := app.New(log, cfg)	

	application.StartBackgroundWorkers(ctx)

	go application.HTTPServer.MustRun()

	<-ctx.Done()
	
	log.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := application.Stop(shutdownCtx); err != nil {
        log.Error("failed to stop server gracefully", sl.Err(err))
    }

	log.Info("server stopped")
}