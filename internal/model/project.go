package model

import "time"

// Project represents a sports project funded by a funding source.
type Project struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	FundingSourceID string    `json:"funding_source_id"`
	Active          bool      `json:"active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CreateProjectRequest is the payload for creating a project.
type CreateProjectRequest struct {
	Name            string  `json:"name"             validate:"required,max=200"`
	Description     *string `json:"description"`
	FundingSourceID string  `json:"funding_source_id" validate:"required,uuid4"`
	Active          *bool   `json:"active"`
}

// UpdateProjectRequest is the payload for partially updating a project.
type UpdateProjectRequest struct {
	Name            *string `json:"name"             validate:"omitempty,max=200"`
	Description     *string `json:"description"`
	FundingSourceID *string `json:"funding_source_id" validate:"omitempty,uuid4"`
	Active          *bool   `json:"active"`
}
