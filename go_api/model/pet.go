package model

import (
	"time"
)

type Pet struct {
	ID        int       `json:"id"`
	OwnerID   int       `json:"owner_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Breed     string    `json:"breed"` // порода
	Sex       string    `json:"sex"`
	BirthDate time.Time `json:"birth_date"`
	WeightKg  float64   `json:"weight_kg"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
