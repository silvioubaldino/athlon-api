package model

import "time"

// FundingSource represents a source of funding for projects.
type FundingSource struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // municipal | state | federal | sponsorship
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateFundingSourceRequest is the payload for creating a funding source.
type CreateFundingSourceRequest struct {
	Name string `json:"name" validate:"required,max=100"`
	Type string `json:"type" validate:"required,oneof=municipal state federal sponsorship"`
}

// UpdateFundingSourceRequest is the payload for partially updating a funding source.
type UpdateFundingSourceRequest struct {
	Name *string `json:"name" validate:"omitempty,max=100"`
	Type *string `json:"type" validate:"omitempty,oneof=municipal state federal sponsorship"`
}
