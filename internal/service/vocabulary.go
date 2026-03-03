package service

import (
	"context"

	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/repository"
)

// SportService handles business logic for sports.
type SportService struct {
	repo *repository.SportRepository
}

func NewSportService(repo *repository.SportRepository) *SportService {
	return &SportService{repo: repo}
}

func (s *SportService) List(ctx context.Context) ([]model.Sport, error) {
	return s.repo.List(ctx)
}

func (s *SportService) GetByID(ctx context.Context, id string) (*model.Sport, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SportService) Create(ctx context.Context, req model.CreateSportRequest) (*model.Sport, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

func (s *SportService) Update(ctx context.Context, id string, req model.UpdateSportRequest) (*model.Sport, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *SportService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// AthleteService handles business logic for athletes.
type AthleteService struct {
	repo *repository.AthleteRepository
}

func NewAthleteService(repo *repository.AthleteRepository) *AthleteService {
	return &AthleteService{repo: repo}
}

func (s *AthleteService) List(ctx context.Context) ([]model.Athlete, error) {
	return s.repo.List(ctx)
}

func (s *AthleteService) GetByID(ctx context.Context, id string) (*model.Athlete, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *AthleteService) Create(ctx context.Context, req model.CreateAthleteRequest) (*model.Athlete, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

func (s *AthleteService) Update(ctx context.Context, id string, req model.UpdateAthleteRequest) (*model.Athlete, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *AthleteService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// EventService handles business logic for events.
type EventService struct {
	repo *repository.EventRepository
}

func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) List(ctx context.Context) ([]model.Event, error) {
	return s.repo.List(ctx)
}

func (s *EventService) GetByID(ctx context.Context, id string) (*model.Event, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *EventService) Create(ctx context.Context, req model.CreateEventRequest) (*model.Event, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

func (s *EventService) Update(ctx context.Context, id string, req model.UpdateEventRequest) (*model.Event, error) {
	if err := validateStruct(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *EventService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
