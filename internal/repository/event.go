package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// EventRepository handles database operations for events.
type EventRepository struct {
	pool *pgxpool.Pool
}

// NewEventRepository creates a new EventRepository.
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

// List returns all events.
func (r *EventRepository) List(ctx context.Context) ([]model.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description,
                TO_CHAR(start_date, 'YYYY-MM-DD'),
                TO_CHAR(end_date, 'YYYY-MM-DD'),
                created_at, updated_at
         FROM events ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var result []model.Event
	for rows.Next() {
		var e model.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// GetByID returns an event by ID.
func (r *EventRepository) GetByID(ctx context.Context, id string) (*model.Event, error) {
	var e model.Event
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description,
                TO_CHAR(start_date, 'YYYY-MM-DD'),
                TO_CHAR(end_date, 'YYYY-MM-DD'),
                created_at, updated_at
         FROM events WHERE id = $1`, id).
		Scan(&e.ID, &e.Name, &e.Description, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("event %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get event: %w", err)
	}
	return &e, nil
}

// Create inserts a new event.
func (r *EventRepository) Create(ctx context.Context, req model.CreateEventRequest) (*model.Event, error) {
	var e model.Event
	err := r.pool.QueryRow(ctx,
		`INSERT INTO events (name, description, start_date, end_date)
         VALUES ($1, $2, $3::date, $4::date)
         RETURNING id, name, description,
                   TO_CHAR(start_date, 'YYYY-MM-DD'),
                   TO_CHAR(end_date, 'YYYY-MM-DD'),
                   created_at, updated_at`,
		req.Name, req.Description, req.StartDate, req.EndDate).
		Scan(&e.ID, &e.Name, &e.Description, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return &e, nil
}

// Update partially updates an event.
func (r *EventRepository) Update(ctx context.Context, id string, req model.UpdateEventRequest) (*model.Event, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = req.Description
	}
	if req.StartDate != nil {
		existing.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		existing.EndDate = req.EndDate
	}

	var e model.Event
	err = r.pool.QueryRow(ctx,
		`UPDATE events SET name = $2, description = $3, start_date = $4::date, end_date = $5::date, updated_at = NOW()
         WHERE id = $1
         RETURNING id, name, description,
                   TO_CHAR(start_date, 'YYYY-MM-DD'),
                   TO_CHAR(end_date, 'YYYY-MM-DD'),
                   created_at, updated_at`,
		id, existing.Name, existing.Description, existing.StartDate, existing.EndDate).
		Scan(&e.ID, &e.Name, &e.Description, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}
	return &e, nil
}

// Delete removes an event by ID.
func (r *EventRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("event %s: %w", id, ErrNotFound)
	}
	return nil
}
