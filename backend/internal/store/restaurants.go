package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jake/datenight/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type RestaurantFilters struct {
	Query       string
	Cuisine     string
	Latitude    *float64
	Longitude   *float64
	WithinMiles float64
}

func (f RestaurantFilters) HasAny() bool {
	return f.Query != "" || f.Cuisine != "" || f.Latitude != nil || f.Longitude != nil || f.WithinMiles != 0
}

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

func (s *RestaurantStore) Search(ctx context.Context, f RestaurantFilters) ([]models.Restaurant, error) {
	var (
		clauses []string
		args    []any
	)

	if f.Query != "" {
		idx := len(args) + 1
		args = append(args, "%"+f.Query+"%")
		clauses = append(clauses, fmt.Sprintf(
			"(name ILIKE $%d OR cuisine ILIKE $%d OR neighborhood ILIKE $%d OR notes ILIKE $%d)",
			idx, idx, idx, idx,
		))
	}

	if f.Cuisine != "" {
		idx := len(args) + 1
		args = append(args, "%"+f.Cuisine+"%")
		clauses = append(clauses, fmt.Sprintf("cuisine ILIKE $%d", idx))
	}

	located := f.Latitude != nil && f.Longitude != nil && f.WithinMiles > 0

	selectList := restaurantColumns
	where := strings.Join(clauses, " AND ")

	if located {
		latIdx := len(args) + 1
		lonIdx := len(args) + 2
		milesIdx := len(args) + 3
		args = append(args, *f.Latitude, *f.Longitude, f.WithinMiles)

		haversine := fmt.Sprintf(
			"(3958.8 * acos(least(1.0, cos(radians(latitude)) * cos(radians($%d)) * cos(radians($%d) - radians(longitude)) + sin(radians(latitude)) * sin(radians($%d)))))",
			latIdx, lonIdx, latIdx,
		)
		selectList += ", " + haversine + " AS distance_miles"

		distanceClause := "latitude IS NOT NULL AND longitude IS NOT NULL AND " + haversine + " <= $" + strconv.Itoa(milesIdx)
		if where != "" {
			where = "(" + where + ") AND " + distanceClause
		} else {
			where = distanceClause
		}
	}

	query := "SELECT " + selectList + " FROM restaurants"
	if where != "" {
		query += " WHERE " + where
	}
	if located {
		query += " ORDER BY distance_miles"
	} else {
		query += " ORDER BY name"
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search restaurants: %w", err)
	}
	defer rows.Close()

	restaurants := make([]models.Restaurant, 0)
	for rows.Next() {
		var r models.Restaurant
		if located {
			err := rows.Scan(&r.ID, &r.Name, &r.Neighborhood, &r.Cuisine, &r.Notes, &r.CreatedAt, &r.DistanceMiles)
			if err != nil {
				return nil, fmt.Errorf("scan restaurant: %w", err)
			}
		} else {
			err := rows.Scan(&r.ID, &r.Name, &r.Neighborhood, &r.Cuisine, &r.Notes, &r.CreatedAt)
			if err != nil {
				return nil, fmt.Errorf("scan restaurant: %w", err)
			}
		}
		restaurants = append(restaurants, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate restaurants: %w", err)
	}
	return restaurants, nil
}

func scanRestaurant(row pgx.Row) (models.Restaurant, error) {
	var r models.Restaurant
	err := row.Scan(&r.ID, &r.Name, &r.Neighborhood, &r.Cuisine, &r.Notes, &r.CreatedAt)
	return r, err
}

func (s *RestaurantStore) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	r, err := scanRestaurant(s.pool.QueryRow(
		ctx,
		"SELECT "+restaurantColumns+" FROM restaurants WHERE id = $1",
		id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Restaurant{}, ErrNotFound
	}
	if err != nil {
		return models.Restaurant{}, fmt.Errorf("get restaurant %d: %w", id, err)
	}
	return r, nil
}

func (s *RestaurantStore) Create(ctx context.Context, input models.RestaurantInput) (models.Restaurant, error) {
	r, err := scanRestaurant(s.pool.QueryRow(
		ctx,
		"INSERT INTO restaurants (name, neighborhood, cuisine, notes) VALUES ($1, $2, $3, $4) RETURNING "+restaurantColumns,
		input.Name, input.Neighborhood, input.Cuisine, input.Notes,
	))
	if err != nil {
		return models.Restaurant{}, fmt.Errorf("create restaurant: %w", err)
	}
	return r, nil
}

func (s *RestaurantStore) Update(ctx context.Context, id int64, input models.RestaurantInput) (models.Restaurant, error) {
	r, err := scanRestaurant(s.pool.QueryRow(
		ctx,
		"UPDATE restaurants SET name = $1, neighborhood = $2, cuisine = $3, notes = $4 WHERE id = $5 RETURNING "+restaurantColumns,
		input.Name, input.Neighborhood, input.Cuisine, input.Notes, id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Restaurant{}, ErrNotFound
	}
	if err != nil {
		return models.Restaurant{}, fmt.Errorf("update restaurant %d: %w", id, err)
	}
	return r, nil
}

func (s *RestaurantStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM restaurants WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete restaurant %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
