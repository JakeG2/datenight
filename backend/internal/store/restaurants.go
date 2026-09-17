package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jake/datenight/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type RestaurantStore struct {
	pool *pgxpool.Pool
}

func NewRestaurantStore(pool *pgxpool.Pool) *RestaurantStore {
	return &RestaurantStore{pool: pool}
}

const restaurantColumns = "id, name, neighborhood, cuisine, notes, created_at"

func (s *RestaurantStore) List(ctx context.Context) ([]models.Restaurant, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+restaurantColumns+" FROM restaurants ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("list restaurants: %w", err)
	}
	defer rows.Close()

	restaurants := make([]models.Restaurant, 0)
	for rows.Next() {
		var r models.Restaurant
		if err := rows.Scan(&r.ID, &r.Name, &r.Neighborhood, &r.Cuisine, &r.Notes, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan restaurant: %w", err)
		}
		restaurants = append(restaurants, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate restaurants: %w", err)
	}
	return restaurants, nil
}

func (s *RestaurantStore) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	var r models.Restaurant
	err := s.pool.QueryRow(
		ctx,
		"SELECT "+restaurantColumns+" FROM restaurants WHERE id = $1",
		id,
	).Scan(&r.ID, &r.Name, &r.Neighborhood, &r.Cuisine, &r.Notes, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Restaurant{}, ErrNotFound
	}
	if err != nil {
		return models.Restaurant{}, fmt.Errorf("get restaurant %d: %w", id, err)
	}
	return r, nil
}
