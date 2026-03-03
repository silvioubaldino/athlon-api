package model

import "time"

// Sport represents a sport category.
type Sport struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSportRequest is the payload for creating a sport.
type CreateSportRequest struct {
	Name string `json:"name" validate:"required,max=100"`
}

// UpdateSportRequest is the payload for partially updating a sport.
type UpdateSportRequest struct {
	Name *string `json:"name" validate:"omitempty,max=100"`
}
