package models

import (
	"errors"
	"strings"
	"time"
)

type Restaurant struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Neighborhood  string    `json:"neighborhood"`
	Cuisine       string    `json:"cuisine"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	DistanceMiles *float64  `json:"distance_miles,omitempty"`
}

type RestaurantInput struct {
	Name         string `json:"name"`
	Neighborhood string `json:"neighborhood"`
	Cuisine      string `json:"cuisine"`
	Notes        string `json:"notes"`
}

func (i RestaurantInput) Validate() error {
	if strings.TrimSpace(i.Name) == "" {
		return errors.New("name is required")
	}
	if len(i.Name) > 255 {
		return errors.New("name must be 255 characters or fewer")
	}
	if len(i.Neighborhood) > 255 {
		return errors.New("neighborhood must be 255 characters or fewer")
	}
	if len(i.Cuisine) > 255 {
		return errors.New("cuisine must be 255 characters or fewer")
	}
	if len(i.Notes) > 1000 {
		return errors.New("notes must be 1000 characters or fewer")
	}
	return nil
}
