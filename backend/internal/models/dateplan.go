package models

import (
	"errors"
	"strings"
	"time"
)

type DatePlanStop struct {
	ID             int64  `json:"id"`
	RestaurantID   int64  `json:"restaurant_id"`
	RestaurantName string `json:"restaurant_name"`
	Position       int    `json:"position"`
}

type DatePlan struct {
	ID        int64          `json:"id"`
	Title     string         `json:"title"`
	Notes     string         `json:"notes"`
	Stops     []DatePlanStop `json:"stops"`
	CreatedAt time.Time      `json:"created_at"`
}

type DatePlanInput struct {
	Title         string  `json:"title"`
	Notes         string  `json:"notes"`
	RestaurantIDs []int64 `json:"restaurant_ids"`
}

func (i DatePlanInput) Validate() error {
	if strings.TrimSpace(i.Title) == "" {
		return errors.New("title is required")
	}
	if len(i.Title) > 255 {
		return errors.New("title must be 255 characters or fewer")
	}
	if len(i.Notes) > 1000 {
		return errors.New("notes must be 1000 characters or fewer")
	}
	return nil
}
