package models

import "time"

// UserAddress represents a user's delivery address.
type UserAddress struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Lat         float64   `json:"lat"`
	Lng         float64   `json:"lng"`
	City        string    `json:"city"`
	AddressText string    `json:"address_text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
