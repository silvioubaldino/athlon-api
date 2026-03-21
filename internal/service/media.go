package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/org/athlon/internal/drive"
	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/repository"
)

// MediaService handles business logic for media items.
type MediaService struct {
	repo        *repository.MediaRepository
	projRepo    *repository.ProjectRepository
	driveClient *drive.Client
}

// NewMediaService creates a new MediaService.
func NewMediaService(repo *repository.MediaRepository, projRepo *repository.ProjectRepository, driveClient *drive.Client) *MediaService {
	return &MediaService{repo: repo, projRepo: projRepo, driveClient: driveClient}
}

// Create validates and creates a new media item.
func (s *MediaService) Create(ctx context.Context, req model.MediaCreateRequest, userUID string) (*model.Media, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}

	// Normalize URL and compute hash
	normalized, err := NormalizeDriveURL(req.DriveURL)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", err.Error(), repository.ErrValidation)
	}
	hash := HashURL(normalized)

	// Check for duplicate
	existing, err := s.repo.GetByHash(ctx, hash)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, &DuplicateMediaError{ExistingID: existing.ID}
	}

	// Validate sport IDs belong to selected projects
	if len(req.SportIDs) > 0 && len(req.ProjectIDs) > 0 {
		if err := s.validateSportsForProjects(ctx, req.SportIDs, req.ProjectIDs); err != nil {
			return nil, err
		}
	}

	// Deduplicate association IDs
	req.ProjectIDs = deduplicate(req.ProjectIDs)
	req.SportIDs = deduplicate(req.SportIDs)
	req.AthleteIDs = deduplicate(req.AthleteIDs)
	req.EventIDs = deduplicate(req.EventIDs)

	// Fetch Drive metadata if client is available and we are missing fields
	needsMetadata := req.Title == nil || *req.Title == "" || req.ThumbnailURL == nil || *req.ThumbnailURL == "" || req.MimeType == nil || *req.MimeType == ""
	if s.driveClient != nil && needsMetadata {
		fileID, extractErr := drive.ExtractFileID(req.DriveURL)
		if extractErr == nil {
			meta, metaErr := s.driveClient.GetFileMetadata(ctx, fileID)
			if metaErr == nil && meta != nil {
				if req.Title == nil || *req.Title == "" {
					req.Title = &meta.Name
				}
				if req.ThumbnailURL == nil || *req.ThumbnailURL == "" {
					req.ThumbnailURL = &meta.Thumbnail
				}
				if req.MimeType == nil || *req.MimeType == "" {
					req.MimeType = &meta.MimeType
				}
			}
		}
	}

	return s.repo.Create(ctx, req, hash, userUID)
}

// List returns a paginated list of media items.
func (s *MediaService) List(ctx context.Context, params model.MediaListParams) (*model.PaginatedResponse[model.Media], error) {
	return s.repo.List(ctx, params)
}

// GetByID returns a media item by ID.
func (s *MediaService) GetByID(ctx context.Context, id string) (*model.Media, error) {
	return s.repo.GetByID(ctx, id)
}

// Update validates and applies a partial update to a media item.
func (s *MediaService) Update(ctx context.Context, id string, req model.MediaUpdateRequest) (*model.Media, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}

	// Sport validation
	if req.SportIDs != nil {
		projectIDs := []string{}
		if req.ProjectIDs != nil {
			projectIDs = *req.ProjectIDs
		} else {
			// Use existing projects
			existing, err := s.repo.GetProjectIDsForMedia(ctx, id)
			if err != nil {
				return nil, err
			}
			projectIDs = existing
		}
		if len(*req.SportIDs) > 0 && len(projectIDs) > 0 {
			if err := s.validateSportsForProjects(ctx, *req.SportIDs, projectIDs); err != nil {
				return nil, err
			}
		}
	}

	// Validate classified=true requires projects
	if req.Classified != nil && *req.Classified {
		projectIDs := []string{}
		if req.ProjectIDs != nil {
			projectIDs = *req.ProjectIDs
		} else {
			existing, err := s.repo.GetProjectIDsForMedia(ctx, id)
			if err != nil {
				return nil, err
			}
			projectIDs = existing
		}
		if len(projectIDs) == 0 {
			return nil, fmt.Errorf("cannot classify media without at least one project: %w", repository.ErrBusinessRule)
		}
	}

	return s.repo.Update(ctx, id, req)
}

// Delete removes a media item.
func (s *MediaService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// GetNextUnclassified returns the next unclassified media item.
func (s *MediaService) GetNextUnclassified(ctx context.Context) (*model.Media, error) {
	return s.repo.GetNextUnclassified(ctx)
}

// BatchCreate processes a batch of media creation requests.
func (s *MediaService) BatchCreate(ctx context.Context, items []model.MediaCreateRequest, userUID string) *model.MediaBatchResult {
	result := &model.MediaBatchResult{
		Duplicates: []model.MediaBatchDuplicate{},
		Errors:     []model.MediaBatchError{},
	}

	for _, item := range items {
		media, err := s.Create(ctx, item, userUID)
		if err != nil {
			var dupErr *DuplicateMediaError
			if errors.As(err, &dupErr) {
				result.Duplicates = append(result.Duplicates, model.MediaBatchDuplicate{
					DriveURL:   item.DriveURL,
					ExistingID: dupErr.ExistingID,
				})
			} else {
				result.Errors = append(result.Errors, model.MediaBatchError{
					DriveURL: item.DriveURL,
					Error:    err.Error(),
				})
			}
			continue
		}
		_ = media
		result.Created++
	}

	return result
}

// validateSportsForProjects ensures all sportIDs belong to at least one of the projectIDs.
func (s *MediaService) validateSportsForProjects(ctx context.Context, sportIDs, projectIDs []string) error {
	allowedSportIDs, err := s.projRepo.GetSportIDsForProjects(ctx, projectIDs)
	if err != nil {
		return err
	}

	allowed := make(map[string]struct{})
	for _, id := range allowedSportIDs {
		allowed[id] = struct{}{}
	}

	var invalid []string
	for _, id := range sportIDs {
		if _, ok := allowed[id]; !ok {
			invalid = append(invalid, id)
		}
	}
	if len(invalid) > 0 {
		return fmt.Errorf("sport IDs not linked to any selected project: %v: %w", invalid, repository.ErrBusinessRule)
	}
	return nil
}

// DuplicateMediaError is returned when a media item with the same URL already exists.
type DuplicateMediaError struct {
	ExistingID string
}

func (e *DuplicateMediaError) Error() string {
	return fmt.Sprintf("duplicate media: existing id %s", e.ExistingID)
}

func (e *DuplicateMediaError) Unwrap() error {
	return repository.ErrDuplicate
}

// deduplicate removes duplicate strings from a slice.
func deduplicate(ids []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result
}
