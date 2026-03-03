package service

import (
	"context"
	"fmt"

	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/repository"
)

// ProjectService handles business logic for projects.
type ProjectService struct {
	repo *repository.ProjectRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

// List returns all projects.
func (s *ProjectService) List(ctx context.Context) ([]model.Project, error) {
	return s.repo.List(ctx)
}

// GetByID returns a project by ID.
func (s *ProjectService) GetByID(ctx context.Context, id string) (*model.Project, error) {
	return s.repo.GetByID(ctx, id)
}

// Create validates and creates a new project.
func (s *ProjectService) Create(ctx context.Context, req model.CreateProjectRequest) (*model.Project, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

// Update validates and partially updates a project.
func (s *ProjectService) Update(ctx context.Context, id string, req model.UpdateProjectRequest) (*model.Project, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

// Delete removes a project if no media references it.
func (s *ProjectService) Delete(ctx context.Context, id string) error {
	hasMedia, err := s.repo.HasMedia(ctx, id)
	if err != nil {
		return err
	}
	if hasMedia {
		return fmt.Errorf("cannot delete project with associated media: %w", repository.ErrBusinessRule)
	}
	return s.repo.Delete(ctx, id)
}

// ListSports returns sports linked to a project.
func (s *ProjectService) ListSports(ctx context.Context, projectID string) ([]model.Sport, error) {
	return s.repo.ListSportsByProject(ctx, projectID)
}
