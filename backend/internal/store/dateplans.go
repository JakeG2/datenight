package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jake/datenight/backend/internal/models"
)

var ErrInvalidRestaurant = errors.New("date plan references an unknown or duplicate restaurant")

type DatePlanStore struct {
	pool *pgxpool.Pool
}

func NewDatePlanStore(pool *pgxpool.Pool) *DatePlanStore {
	return &DatePlanStore{pool: pool}
}

const datePlanStopsQuery = `
	SELECT p.id, p.title, p.notes, p.created_at,
	       s.id, s.restaurant_id, s.position, r.name
	FROM date_plans p
	LEFT JOIN date_plan_stops s ON s.date_plan_id = p.id
	LEFT JOIN restaurants r ON r.id = s.restaurant_id
	`

func (s *DatePlanStore) List(ctx context.Context) ([]models.DatePlan, error) {
	rows, err := s.pool.Query(ctx, datePlanStopsQuery+"ORDER BY p.created_at, p.id")
	if err != nil {
		return nil, fmt.Errorf("list date plans: %w", err)
	}
	defer rows.Close()

	plans := make([]models.DatePlan, 0)
	index := map[int64]int{}

	for rows.Next() {
		var (
			planID, stopID, restaurantID int64
			title, notes, restaurantName string
			createdAt                    time.Time
			position                     int
			hasStop                      bool
		)

		// pgx scans NULL into *T as nil; stop columns are NULL for
		// plans without any stops.
		var (
			pStopID, pRestaurantID *int64
			pPosition              *int
			pRestaurantName        *string
		)
		if err := rows.Scan(
			&planID, &title, &notes, &createdAt,
			&pStopID, &pRestaurantID, &pPosition, &pRestaurantName,
		); err != nil {
			return nil, fmt.Errorf("scan date plan row: %w", err)
		}

		if pStopID != nil {
			stopID, restaurantID = *pStopID, *pRestaurantID
			position, restaurantName = *pPosition, *pRestaurantName
			hasStop = true
		}

		idx, ok := index[planID]
		if !ok {
			plans = append(plans, models.DatePlan{
				ID:        planID,
				Title:     title,
				Notes:     notes,
				CreatedAt: createdAt,
				Stops:     make([]models.DatePlanStop, 0),
			})
			idx = len(plans) - 1
			index[planID] = idx
		}

		if hasStop {
			plans[idx].Stops = append(plans[idx].Stops, models.DatePlanStop{
				ID:             stopID,
				RestaurantID:   restaurantID,
				RestaurantName: restaurantName,
				Position:       position,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate date plans: %w", err)
	}
	return plans, nil
}

func (s *DatePlanStore) Get(ctx context.Context, id int64) (models.DatePlan, error) {
	rows, err := s.pool.Query(ctx, datePlanStopsQuery+"WHERE p.id = $1 ORDER BY s.position", id)
	if err != nil {
		return models.DatePlan{}, fmt.Errorf("get date plan %d: %w", id, err)
	}
	defer rows.Close()

	plan := models.DatePlan{Stops: make([]models.DatePlanStop, 0)}
	found := false

	for rows.Next() {
		var (
			stopID, restaurantID int64
			restaurantName       string
			position             int
			hasStop              bool
		)
		var (
			pStopID, pRestaurantID *int64
			pPosition              *int
			pRestaurantName        *string
		)
		if err := rows.Scan(
			&plan.ID, &plan.Title, &plan.Notes, &plan.CreatedAt,
			&pStopID, &pRestaurantID, &pPosition, &pRestaurantName,
		); err != nil {
			return models.DatePlan{}, fmt.Errorf("scan date plan: %w", err)
		}

		if !found {
			found = true
		}
		if pStopID != nil {
			hasStop = true
			stopID, restaurantID = *pStopID, *pRestaurantID
			position, restaurantName = *pPosition, *pRestaurantName
		}

		if hasStop {
			plan.Stops = append(plan.Stops, models.DatePlanStop{
				ID:             stopID,
				RestaurantID:   restaurantID,
				RestaurantName: restaurantName,
				Position:       position,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return models.DatePlan{}, fmt.Errorf("iterate date plan: %w", err)
	}
	if !found {
		return models.DatePlan{}, ErrNotFound
	}
	return plan, nil
}

func (s *DatePlanStore) Create(ctx context.Context, input models.DatePlanInput) (models.DatePlan, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.DatePlan{}, fmt.Errorf("begin create date plan: %w", err)
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(
		ctx,
		"INSERT INTO date_plans (title, notes) VALUES ($1, $2) RETURNING id",
		input.Title, input.Notes,
	).Scan(&id)
	if err != nil {
		return models.DatePlan{}, fmt.Errorf("insert date plan: %w", err)
	}

	if err := s.insertStops(ctx, tx, id, input.RestaurantIDs); err != nil {
		return models.DatePlan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.DatePlan{}, fmt.Errorf("commit create date plan: %w", err)
	}

	return s.Get(ctx, id)
}

func (s *DatePlanStore) Update(ctx context.Context, id int64, input models.DatePlanInput) (models.DatePlan, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.DatePlan{}, fmt.Errorf("begin update date plan: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(
		ctx,
		"UPDATE date_plans SET title = $1, notes = $2 WHERE id = $3",
		input.Title, input.Notes, id,
	)
	if err != nil {
		return models.DatePlan{}, fmt.Errorf("update date plan %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return models.DatePlan{}, ErrNotFound
	}

	if _, err := tx.Exec(ctx, "DELETE FROM date_plan_stops WHERE date_plan_id = $1", id); err != nil {
		return models.DatePlan{}, fmt.Errorf("clear stops: %w", err)
	}

	if err := s.insertStops(ctx, tx, id, input.RestaurantIDs); err != nil {
		return models.DatePlan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.DatePlan{}, fmt.Errorf("commit update date plan: %w", err)
	}

	return s.Get(ctx, id)
}

func (s *DatePlanStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM date_plans WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete date plan %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *DatePlanStore) RemoveStop(ctx context.Context, planID, stopID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin remove stop: %w", err)
	}
	defer tx.Rollback(ctx)

	var position int
	err = tx.QueryRow(
		ctx,
		"SELECT position FROM date_plan_stops WHERE id = $1 AND date_plan_id = $2",
		stopID, planID,
	).Scan(&position)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("find stop %d: %w", stopID, err)
	}

	if _, err := tx.Exec(
		ctx,
		"DELETE FROM date_plan_stops WHERE id = $1 AND date_plan_id = $2",
		stopID, planID,
	); err != nil {
		return fmt.Errorf("delete stop %d: %w", stopID, err)
	}

	if _, err := tx.Exec(
		ctx,
		"UPDATE date_plan_stops SET position = position - 1 WHERE date_plan_id = $1 AND position > $2",
		planID, position,
	); err != nil {
		return fmt.Errorf("renumber stops: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit remove stop: %w", err)
	}
	return nil
}

func (s *DatePlanStore) insertStops(ctx context.Context, tx pgx.Tx, planID int64, restaurantIDs []int64) error {
	for i, restaurantID := range restaurantIDs {
		if _, err := tx.Exec(
			ctx,
			"INSERT INTO date_plan_stops (date_plan_id, restaurant_id, position) VALUES ($1, $2, $3)",
			planID, restaurantID, i+1,
		); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23505") {
				return ErrInvalidRestaurant
			}
			return fmt.Errorf("insert stop %d: %w", i, err)
		}
	}
	return nil
}
