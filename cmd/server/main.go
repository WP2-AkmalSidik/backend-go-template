package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-enterprise-template/internal/app"
)

func main() {
	// Initialize Container
	container, err := app.New()
	if err != nil {
		panic(err)
	}
	defer container.Close()

	// Start Server
	go func() {
		container.Logger.Info("Starting server on port " + container.Config.App.Port)
		if err := container.HTTPServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			container.Logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	container.Logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := container.HTTPServer.Shutdown(ctx); err != nil {
		container.Logger.Error("Server forced to shutdown", "error", err)
	}

	container.Logger.Info("Server exited properly")
}
