package model

import "time"

// Media represents a media item (photo/video) stored in Google Drive.
type Media struct {
	ID         string    `json:"id"`
	DriveURL   string    `json:"drive_url"`
	Title      *string   `json:"title"`
	Caption    *string   `json:"caption"`
	MediaDate    *string   `json:"media_date"`
	Author       *string   `json:"author"`
	ThumbnailURL *string   `json:"thumbnail_url"`
	MimeType     *string   `json:"mime_type"`
	Classified   bool      `json:"classified"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Associations (populated on detail fetch)
	Projects []Project `json:"projects,omitempty"`
	Sports   []Sport   `json:"sports,omitempty"`
	Athletes []Athlete `json:"athletes,omitempty"`
	Events   []Event   `json:"events,omitempty"`

	// Derived from projects
	FundingSources []FundingSource `json:"funding_sources,omitempty"`
}

// MediaCreateRequest is the payload for creating a media item.
type MediaCreateRequest struct {
	DriveURL   string   `json:"drive_url"   validate:"required,url"`
	Title      *string  `json:"title"       validate:"omitempty,max=300"`
	Caption    *string  `json:"caption"`
	MediaDate    *string  `json:"media_date"    validate:"omitempty"`
	Author       *string  `json:"author"        validate:"omitempty,max=200"`
	ThumbnailURL *string  `json:"thumbnail_url" validate:"omitempty"`
	MimeType     *string  `json:"mime_type"     validate:"omitempty,max=100"`
	ProjectIDs []string `json:"project_ids" validate:"dive,uuid4"`
	SportIDs   []string `json:"sport_ids"   validate:"dive,uuid4"`
	AthleteIDs []string `json:"athlete_ids" validate:"dive,uuid4"`
	EventIDs   []string `json:"event_ids"   validate:"dive,uuid4"`
}

// MediaUpdateRequest is the payload for partially updating a media item.
type MediaUpdateRequest struct {
	Title      *string   `json:"title"       validate:"omitempty,max=300"`
	Caption    *string   `json:"caption"`
	MediaDate    *string   `json:"media_date"`
	Author       *string   `json:"author"        validate:"omitempty,max=200"`
	ThumbnailURL *string   `json:"thumbnail_url" validate:"omitempty"`
	MimeType     *string   `json:"mime_type"     validate:"omitempty,max=100"`
	ProjectIDs *[]string `json:"project_ids" validate:"omitempty,dive,uuid4"`
	SportIDs   *[]string `json:"sport_ids"   validate:"omitempty,dive,uuid4"`
	AthleteIDs *[]string `json:"athlete_ids" validate:"omitempty,dive,uuid4"`
	EventIDs   *[]string `json:"event_ids"   validate:"omitempty,dive,uuid4"`
	Classified *bool     `json:"classified"`
}

// MediaListParams holds filter and pagination parameters for listing media.
type MediaListParams struct {
	Q                string
	FundingSourceIDs []string
	ProjectIDs       []string
	SportIDs         []string
	AthleteIDs       []string
	EventIDs         []string
	DateFrom         *string
	DateTo           *string
	Classified       *bool
	Page             int
	PageSize         int
	OrderBy          string // media_date_desc | media_date_asc | created_at_desc
}

// MediaBatchCreateRequest is the payload for batch-importing media items.
type MediaBatchCreateRequest struct {
	Items []MediaCreateRequest `json:"items" validate:"required,max=50,dive"`
}

// MediaBatchResult is the result of a batch import operation.
type MediaBatchResult struct {
	Created    int                   `json:"created"`
	Duplicates []MediaBatchDuplicate `json:"duplicates"`
	Errors     []MediaBatchError     `json:"errors"`
}

// MediaBatchDuplicate records a duplicate URL in a batch import.
type MediaBatchDuplicate struct {
	DriveURL   string `json:"drive_url"`
	ExistingID string `json:"existing_id"`
}

// MediaBatchError records an error for a single item in a batch import.
type MediaBatchError struct {
	DriveURL string `json:"drive_url"`
	Error    string `json:"error"`
}
