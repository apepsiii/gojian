package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cbt_apep/internal/app"
	"cbt_apep/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("create app: %v", err)
	}

	go func() {
		application.Logger.Info("starting http server", "address", cfg.HTTP.Address)
		if err := application.Echo.Start(cfg.HTTP.Address); err != nil && err != http.ErrServerClosed {
			application.Logger.Error("http server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	application.Logger.Info("shutting down http server")
	if err := application.Echo.Shutdown(ctx); err != nil {
		application.Logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	if application.DB != nil {
		if err := application.DB.Close(); err != nil {
			application.Logger.Error("database close failed", "error", err)
			os.Exit(1)
		}
	}
}
