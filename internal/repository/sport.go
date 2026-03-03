package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// SportRepository handles database operations for sports.
type SportRepository struct {
	pool *pgxpool.Pool
}

// NewSportRepository creates a new SportRepository.
func NewSportRepository(pool *pgxpool.Pool) *SportRepository {
	return &SportRepository{pool: pool}
}

// List returns all sports.
func (r *SportRepository) List(ctx context.Context) ([]model.Sport, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, created_at FROM sports ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list sports: %w", err)
	}
	defer rows.Close()

	var result []model.Sport
	for rows.Next() {
		var s model.Sport
		if err := rows.Scan(&s.ID, &s.Name, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan sport: %w", err)
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

// GetByID returns a sport by ID.
func (r *SportRepository) GetByID(ctx context.Context, id string) (*model.Sport, error) {
	var s model.Sport
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, created_at FROM sports WHERE id = $1`, id).
		Scan(&s.ID, &s.Name, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("sport %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get sport: %w", err)
	}
	return &s, nil
}

// Create inserts a new sport.
func (r *SportRepository) Create(ctx context.Context, req model.CreateSportRequest) (*model.Sport, error) {
	var s model.Sport
	err := r.pool.QueryRow(ctx,
		`INSERT INTO sports (name) VALUES ($1) RETURNING id, name, created_at`,
		req.Name).Scan(&s.ID, &s.Name, &s.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("sport name already exists: %w", ErrDuplicate)
		}
		return nil, fmt.Errorf("create sport: %w", err)
	}
	return &s, nil
}

// Update partially updates a sport.
func (r *SportRepository) Update(ctx context.Context, id string, req model.UpdateSportRequest) (*model.Sport, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}

	var s model.Sport
	err = r.pool.QueryRow(ctx,
		`UPDATE sports SET name = $2 WHERE id = $1 RETURNING id, name, created_at`,
		id, existing.Name).Scan(&s.ID, &s.Name, &s.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("sport name already exists: %w", ErrDuplicate)
		}
		return nil, fmt.Errorf("update sport: %w", err)
	}
	return &s, nil
}

// Delete removes a sport by ID.
func (r *SportRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM sports WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete sport: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("sport %s: %w", id, ErrNotFound)
	}
	return nil
}
