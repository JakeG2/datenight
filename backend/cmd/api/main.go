package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jake/datenight/backend/internal/config"
	"github.com/jake/datenight/backend/internal/db"
	"github.com/jake/datenight/backend/internal/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func run() error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	mux := http.NewServeMux()
	health := handlers.NewHealth(pool)
	mux.HandleFunc("GET /healthz", health.Check)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	log.Printf("listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
