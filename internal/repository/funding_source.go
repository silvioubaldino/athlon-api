package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// FundingSourceRepository handles database operations for funding sources.
type FundingSourceRepository struct {
	pool *pgxpool.Pool
}

// NewFundingSourceRepository creates a new FundingSourceRepository.
func NewFundingSourceRepository(pool *pgxpool.Pool) *FundingSourceRepository {
	return &FundingSourceRepository{pool: pool}
}

// List returns all funding sources.
func (r *FundingSourceRepository) List(ctx context.Context) ([]model.FundingSource, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, type, created_at, updated_at FROM funding_sources ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list funding sources: %w", err)
	}
	defer rows.Close()

	var result []model.FundingSource
	for rows.Next() {
		var fs model.FundingSource
		if err := rows.Scan(&fs.ID, &fs.Name, &fs.Type, &fs.CreatedAt, &fs.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan funding source: %w", err)
		}
		result = append(result, fs)
	}
	return result, rows.Err()
}

// GetByID returns a funding source by ID.
func (r *FundingSourceRepository) GetByID(ctx context.Context, id string) (*model.FundingSource, error) {
	var fs model.FundingSource
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, type, created_at, updated_at FROM funding_sources WHERE id = $1`, id).
		Scan(&fs.ID, &fs.Name, &fs.Type, &fs.CreatedAt, &fs.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("funding source %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get funding source: %w", err)
	}
	return &fs, nil
}

// Create inserts a new funding source.
func (r *FundingSourceRepository) Create(ctx context.Context, req model.CreateFundingSourceRequest) (*model.FundingSource, error) {
	var fs model.FundingSource
	err := r.pool.QueryRow(ctx,
		`INSERT INTO funding_sources (name, type) VALUES ($1, $2)
         RETURNING id, name, type, created_at, updated_at`,
		req.Name, req.Type).
		Scan(&fs.ID, &fs.Name, &fs.Type, &fs.CreatedAt, &fs.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("funding source name already exists: %w", ErrDuplicate)
		}
		return nil, fmt.Errorf("create funding source: %w", err)
	}
	return &fs, nil
}

// Update partially updates a funding source.
func (r *FundingSourceRepository) Update(ctx context.Context, id string, req model.UpdateFundingSourceRequest) (*model.FundingSource, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Type != nil {
		existing.Type = *req.Type
	}

	var fs model.FundingSource
	err = r.pool.QueryRow(ctx,
		`UPDATE funding_sources SET name = $2, type = $3, updated_at = NOW()
         WHERE id = $1
         RETURNING id, name, type, created_at, updated_at`,
		id, existing.Name, existing.Type).
		Scan(&fs.ID, &fs.Name, &fs.Type, &fs.CreatedAt, &fs.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("funding source name already exists: %w", ErrDuplicate)
		}
		return nil, fmt.Errorf("update funding source: %w", err)
	}
	return &fs, nil
}

// Delete removes a funding source by ID.
func (r *FundingSourceRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM funding_sources WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete funding source: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("funding source %s: %w", id, ErrNotFound)
	}
	return nil
}

// ListProjectsByFundingSource returns all projects for a given funding source.
func (r *FundingSourceRepository) ListProjectsByFundingSource(ctx context.Context, fsID string) ([]model.Project, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, funding_source_id, active, created_at, updated_at
         FROM projects WHERE funding_source_id = $1 ORDER BY name`, fsID)
	if err != nil {
		return nil, fmt.Errorf("list projects by funding source: %w", err)
	}
	defer rows.Close()

	var result []model.Project
	for rows.Next() {
		var p model.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
