package models

import "time"

type Restaurant struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Neighborhood string    `json:"neighborhood"`
	Cuisine      string    `json:"cuisine"`
	Notes        string    `json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
}
