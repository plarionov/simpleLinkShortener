package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/plarionov/gostudylinkservice/internal/config"
	"github.com/plarionov/gostudylinkservice/internal/database"
	"github.com/plarionov/gostudylinkservice/internal/handler"
	"github.com/plarionov/gostudylinkservice/internal/repository"
)

func main() {
	config := config.NewConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.SetDefault(
		slog.New(
			slog.NewTextHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelInfo},
			),
		),
	)

	db, err := sqlx.Connect("sqlite3", config.DBConnectionURI)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.ApplySchema(db); err != nil {
		slog.Error("failed to apply schema", "error", err)
		os.Exit(1)
	}
	slog.Info("Database connection successful")

	repository := repository.NewRepository(db)

	baseMux := http.NewServeMux()
	handler.RegisterDefaultRoutes(baseMux)
	handler.RegisterLinksRoutes(baseMux, repository)

	server := &http.Server{
		Addr:              ":" + config.HTTPPort,
		Handler:           handler.AddMiddleware(baseMux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       10 * time.Second,
	}

	slog.Info("Server is running on port", "port", config.HTTPPort)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("shutdown failed", "error", err)
	}
	slog.Info("Server shutdown complete")
}
