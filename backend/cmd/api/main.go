package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jake/datenight/backend/internal/config"
	"github.com/jake/datenight/backend/internal/db"
	"github.com/jake/datenight/backend/internal/handlers"
	"github.com/jake/datenight/backend/internal/store"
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

	restaurantStore := store.NewRestaurantStore(pool)
	restaurants := handlers.NewRestaurants(restaurantStore)
	mux.HandleFunc("GET /api/restaurants", restaurants.List)
	mux.HandleFunc("GET /api/restaurants/{id}", restaurants.Get)
	mux.HandleFunc("POST /api/restaurants", restaurants.Create)
	mux.HandleFunc("PUT /api/restaurants/{id}", restaurants.Update)
	mux.HandleFunc("DELETE /api/restaurants/{id}", restaurants.Delete)

	datePlanStore := store.NewDatePlanStore(pool)
	datePlans := handlers.NewDatePlans(datePlanStore)
	mux.HandleFunc("GET /api/date-plans", datePlans.List)
	mux.HandleFunc("POST /api/date-plans", datePlans.Create)
	mux.HandleFunc("GET /api/date-plans/{id}", datePlans.Get)
	mux.HandleFunc("PUT /api/date-plans/{id}", datePlans.Update)
	mux.HandleFunc("DELETE /api/date-plans/{id}", datePlans.Delete)
	mux.HandleFunc("DELETE /api/date-plans/{id}/stops/{stopId}", datePlans.DeleteStop)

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
