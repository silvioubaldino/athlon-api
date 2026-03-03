package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// AthleteRepository handles database operations for athletes.
type AthleteRepository struct {
	pool *pgxpool.Pool
}

// NewAthleteRepository creates a new AthleteRepository.
func NewAthleteRepository(pool *pgxpool.Pool) *AthleteRepository {
	return &AthleteRepository{pool: pool}
}

// List returns all athletes.
func (r *AthleteRepository) List(ctx context.Context) ([]model.Athlete, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, primary_sport_id, active, created_at, updated_at FROM athletes ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list athletes: %w", err)
	}
	defer rows.Close()

	var result []model.Athlete
	for rows.Next() {
		var a model.Athlete
		if err := rows.Scan(&a.ID, &a.Name, &a.PrimarySportID, &a.Active, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan athlete: %w", err)
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// GetByID returns an athlete by ID.
func (r *AthleteRepository) GetByID(ctx context.Context, id string) (*model.Athlete, error) {
	var a model.Athlete
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, primary_sport_id, active, created_at, updated_at FROM athletes WHERE id = $1`, id).
		Scan(&a.ID, &a.Name, &a.PrimarySportID, &a.Active, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("athlete %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get athlete: %w", err)
	}
	return &a, nil
}

// Create inserts a new athlete.
func (r *AthleteRepository) Create(ctx context.Context, req model.CreateAthleteRequest) (*model.Athlete, error) {
	active := true
	if req.Active != nil {
		active = *req.Active
	}

	var a model.Athlete
	err := r.pool.QueryRow(ctx,
		`INSERT INTO athletes (name, primary_sport_id, active)
         VALUES ($1, $2, $3)
         RETURNING id, name, primary_sport_id, active, created_at, updated_at`,
		req.Name, req.PrimarySportID, active).
		Scan(&a.ID, &a.Name, &a.PrimarySportID, &a.Active, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create athlete: %w", err)
	}
	return &a, nil
}

// Update partially updates an athlete.
func (r *AthleteRepository) Update(ctx context.Context, id string, req model.UpdateAthleteRequest) (*model.Athlete, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.PrimarySportID != nil {
		existing.PrimarySportID = req.PrimarySportID
	}
	if req.Active != nil {
		existing.Active = *req.Active
	}

	var a model.Athlete
	err = r.pool.QueryRow(ctx,
		`UPDATE athletes SET name = $2, primary_sport_id = $3, active = $4, updated_at = NOW()
         WHERE id = $1
         RETURNING id, name, primary_sport_id, active, created_at, updated_at`,
		id, existing.Name, existing.PrimarySportID, existing.Active).
		Scan(&a.ID, &a.Name, &a.PrimarySportID, &a.Active, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update athlete: %w", err)
	}
	return &a, nil
}

// Delete removes an athlete by ID.
func (r *AthleteRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM athletes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete athlete: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("athlete %s: %w", id, ErrNotFound)
	}
	return nil
}
