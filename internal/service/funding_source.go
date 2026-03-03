package service

import (
	"context"

	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/repository"
)

// FundingSourceService handles business logic for funding sources.
type FundingSourceService struct {
	repo *repository.FundingSourceRepository
}

// NewFundingSourceService creates a new FundingSourceService.
func NewFundingSourceService(repo *repository.FundingSourceRepository) *FundingSourceService {
	return &FundingSourceService{repo: repo}
}

// List returns all funding sources.
func (s *FundingSourceService) List(ctx context.Context) ([]model.FundingSource, error) {
	return s.repo.List(ctx)
}

// GetByID returns a funding source by ID.
func (s *FundingSourceService) GetByID(ctx context.Context, id string) (*model.FundingSource, error) {
	return s.repo.GetByID(ctx, id)
}

// Create validates and creates a new funding source.
func (s *FundingSourceService) Create(ctx context.Context, req model.CreateFundingSourceRequest) (*model.FundingSource, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

// Update validates and partially updates a funding source.
func (s *FundingSourceService) Update(ctx context.Context, id string, req model.UpdateFundingSourceRequest) (*model.FundingSource, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

// Delete removes a funding source.
func (s *FundingSourceService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// ListProjects returns all projects for a funding source.
func (s *FundingSourceService) ListProjects(ctx context.Context, fsID string) ([]model.Project, error) {
	return s.repo.ListProjectsByFundingSource(ctx, fsID)
}
