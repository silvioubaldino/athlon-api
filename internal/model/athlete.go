package model

import "time"

// Athlete represents an athlete.
type Athlete struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	PrimarySportID *string   `json:"primary_sport_id"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateAthleteRequest is the payload for creating an athlete.
type CreateAthleteRequest struct {
	Name           string  `json:"name"             validate:"required,max=200"`
	PrimarySportID *string `json:"primary_sport_id" validate:"omitempty,uuid4"`
	Active         *bool   `json:"active"`
}

// UpdateAthleteRequest is the payload for partially updating an athlete.
type UpdateAthleteRequest struct {
	Name           *string `json:"name"             validate:"omitempty,max=200"`
	PrimarySportID *string `json:"primary_sport_id" validate:"omitempty,uuid4"`
	Active         *bool   `json:"active"`
}
