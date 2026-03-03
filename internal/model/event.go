package model

import "time"

// Event represents a sports event.
type Event struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	StartDate   *string   `json:"start_date"`
	EndDate     *string   `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateEventRequest is the payload for creating an event.
type CreateEventRequest struct {
	Name        string  `json:"name"        validate:"required,max=200"`
	Description *string `json:"description"`
	StartDate   *string `json:"start_date"  validate:"omitempty"`
	EndDate     *string `json:"end_date"    validate:"omitempty"`
}

// UpdateEventRequest is the payload for partially updating an event.
type UpdateEventRequest struct {
	Name        *string `json:"name"        validate:"omitempty,max=200"`
	Description *string `json:"description"`
	StartDate   *string `json:"start_date"  validate:"omitempty"`
	EndDate     *string `json:"end_date"    validate:"omitempty"`
}
